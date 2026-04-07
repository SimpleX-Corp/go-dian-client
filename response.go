package dian

import (
	"encoding/base64"
	"regexp"
	"strings"
)

// Response represents a parsed DIAN web service response.
type Response struct {
	// IsValid indicates if the document was accepted.
	IsValid bool

	// StatusCode is the DIAN status code (00=success, 66=pending, 99=error).
	StatusCode string

	// StatusDescription is the human-readable status.
	StatusDescription string

	// StatusMessage contains additional status information.
	StatusMessage string

	// XmlDocumentKey is the unique document identifier (CUFE/CUDE).
	XmlDocumentKey string

	// XmlBase64Bytes contains the response XML (base64 encoded).
	XmlBase64Bytes string

	// ErrorMessages contains validation error messages if any.
	ErrorMessages []string

	// RawXML is the complete raw response for debugging.
	RawXML []byte
}

// Pre-compiled regex patterns for response parsing.
var (
	isValidPattern      = regexp.MustCompile(`<b:IsValid>(\w+)</b:IsValid>`)
	statusCodePattern   = regexp.MustCompile(`<b:StatusCode>([^<]*)</b:StatusCode>`)
	statusDescPattern   = regexp.MustCompile(`<b:StatusDescription>([^<]*)</b:StatusDescription>`)
	statusMsgPattern    = regexp.MustCompile(`<b:StatusMessage>([^<]*)</b:StatusMessage>`)
	xmlDocKeyPattern    = regexp.MustCompile(`<b:XmlDocumentKey>([^<]*)</b:XmlDocumentKey>`)
	xmlBase64Pattern    = regexp.MustCompile(`<b:XmlBase64Bytes>([^<]*)</b:XmlBase64Bytes>`)
	errorMsgPattern     = regexp.MustCompile(`<b:string>([^<]*)</b:string>`)
	faultCodePattern    = regexp.MustCompile(`<s:Value>([^<]*)</s:Value>`)
	faultReasonPattern  = regexp.MustCompile(`<s:Text[^>]*>([^<]*)</s:Text>`)
	faultDetailPattern  = regexp.MustCompile(`<s:Detail>([^<]*)</s:Detail>`)
)

// ParseResponse parses a DIAN SOAP response.
func ParseResponse(data []byte) (*Response, error) {
	if len(data) == 0 {
		return nil, ErrEmptyResponse
	}

	// Check for SOAP fault first
	if strings.Contains(string(data), "<s:Fault>") || strings.Contains(string(data), ":Fault>") {
		return nil, parseSOAPFault(data)
	}

	resp := &Response{
		RawXML: data,
	}

	// Parse IsValid
	if match := isValidPattern.FindSubmatch(data); match != nil {
		resp.IsValid = strings.EqualFold(string(match[1]), "true")
	}

	// Parse StatusCode
	if match := statusCodePattern.FindSubmatch(data); match != nil {
		resp.StatusCode = string(match[1])
	}

	// Parse StatusDescription
	if match := statusDescPattern.FindSubmatch(data); match != nil {
		resp.StatusDescription = decodeXMLEntities(string(match[1]))
	}

	// Parse StatusMessage
	if match := statusMsgPattern.FindSubmatch(data); match != nil {
		resp.StatusMessage = decodeXMLEntities(string(match[1]))
	}

	// Parse XmlDocumentKey
	if match := xmlDocKeyPattern.FindSubmatch(data); match != nil {
		resp.XmlDocumentKey = string(match[1])
	}

	// Parse XmlBase64Bytes
	if match := xmlBase64Pattern.FindSubmatch(data); match != nil {
		resp.XmlBase64Bytes = string(match[1])
	}

	// Parse error messages
	matches := errorMsgPattern.FindAllSubmatch(data, -1)
	for _, match := range matches {
		resp.ErrorMessages = append(resp.ErrorMessages, decodeXMLEntities(string(match[1])))
	}

	return resp, nil
}

// parseSOAPFault extracts SOAP fault information.
func parseSOAPFault(data []byte) error {
	fault := &SOAPFault{}

	if match := faultCodePattern.FindSubmatch(data); match != nil {
		fault.Code = string(match[1])
	}

	if match := faultReasonPattern.FindSubmatch(data); match != nil {
		fault.Reason = decodeXMLEntities(string(match[1]))
	}

	if match := faultDetailPattern.FindSubmatch(data); match != nil {
		fault.Detail = decodeXMLEntities(string(match[1]))
	}

	if fault.Code == "" && fault.Reason == "" {
		fault.Reason = "Unknown SOAP fault"
	}

	return fault
}

// decodeXMLEntities decodes common XML entities.
func decodeXMLEntities(s string) string {
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", "\"")
	s = strings.ReplaceAll(s, "&apos;", "'")
	return s
}

// DecodeXmlBase64 decodes the XmlBase64Bytes field.
func (r *Response) DecodeXmlBase64() ([]byte, error) {
	if r.XmlBase64Bytes == "" {
		return nil, nil
	}
	return base64.StdEncoding.DecodeString(r.XmlBase64Bytes)
}

// IsPending returns true if the document is still being processed.
func (r *Response) IsPending() bool {
	return r.StatusCode == "66"
}

// IsSuccess returns true if the document was processed successfully.
func (r *Response) IsSuccess() bool {
	return r.StatusCode == "00" && r.IsValid
}

// IsError returns true if there was a validation error.
func (r *Response) IsError() bool {
	return r.StatusCode == "99" || !r.IsValid
}
