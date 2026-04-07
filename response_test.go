package dian

import (
	"errors"
	"testing"
)

func TestParseResponseSuccess(t *testing.T) {
	data := []byte(`<s:Envelope>
		<s:Body>
			<GetStatusResponse>
				<GetStatusResult>
					<b:IsValid>true</b:IsValid>
					<b:StatusCode>00</b:StatusCode>
					<b:StatusDescription>Procesado Correctamente</b:StatusDescription>
					<b:StatusMessage>El documento fue procesado</b:StatusMessage>
					<b:XmlDocumentKey>abc123def456</b:XmlDocumentKey>
					<b:XmlBase64Bytes>SGVsbG8gV29ybGQ=</b:XmlBase64Bytes>
				</GetStatusResult>
			</GetStatusResponse>
		</s:Body>
	</s:Envelope>`)

	resp, err := ParseResponse(data)
	if err != nil {
		t.Fatalf("ParseResponse failed: %v", err)
	}

	if !resp.IsValid {
		t.Error("expected IsValid true")
	}
	if resp.StatusCode != "00" {
		t.Errorf("expected StatusCode 00, got %s", resp.StatusCode)
	}
	if resp.StatusDescription != "Procesado Correctamente" {
		t.Errorf("unexpected StatusDescription: %s", resp.StatusDescription)
	}
	if resp.XmlDocumentKey != "abc123def456" {
		t.Errorf("unexpected XmlDocumentKey: %s", resp.XmlDocumentKey)
	}
	if resp.XmlBase64Bytes != "SGVsbG8gV29ybGQ=" {
		t.Errorf("unexpected XmlBase64Bytes: %s", resp.XmlBase64Bytes)
	}
}

func TestParseResponseWithErrors(t *testing.T) {
	data := []byte(`<s:Envelope>
		<s:Body>
			<SendBillSyncResponse>
				<SendBillSyncResult>
					<b:IsValid>false</b:IsValid>
					<b:StatusCode>99</b:StatusCode>
					<b:StatusDescription>Error en validación</b:StatusDescription>
					<b:ErrorMessageList>
						<b:string>Campo requerido faltante: NIT</b:string>
						<b:string>Formato de fecha inválido</b:string>
						<b:string>Valor fuera de rango</b:string>
					</b:ErrorMessageList>
				</SendBillSyncResult>
			</SendBillSyncResponse>
		</s:Body>
	</s:Envelope>`)

	resp, err := ParseResponse(data)
	if err != nil {
		t.Fatalf("ParseResponse failed: %v", err)
	}

	if resp.IsValid {
		t.Error("expected IsValid false")
	}
	if resp.StatusCode != "99" {
		t.Errorf("expected StatusCode 99, got %s", resp.StatusCode)
	}
	if len(resp.ErrorMessages) != 3 {
		t.Errorf("expected 3 error messages, got %d", len(resp.ErrorMessages))
	}
	if resp.ErrorMessages[0] != "Campo requerido faltante: NIT" {
		t.Errorf("unexpected first error: %s", resp.ErrorMessages[0])
	}
}

func TestParseResponseSOAPFault(t *testing.T) {
	data := []byte(`<s:Envelope>
		<s:Body>
			<s:Fault>
				<s:Code><s:Value>s:Sender</s:Value></s:Code>
				<s:Reason><s:Text xml:lang="es">Solicitud inválida</s:Text></s:Reason>
			</s:Fault>
		</s:Body>
	</s:Envelope>`)

	_, err := ParseResponse(data)
	if err == nil {
		t.Fatal("expected error for SOAP fault")
	}

	if !errors.Is(err, ErrSOAPFault) {
		t.Errorf("expected ErrSOAPFault, got %v", err)
	}

	fault, ok := err.(*SOAPFault)
	if !ok {
		t.Fatalf("expected *SOAPFault, got %T", err)
	}

	if fault.Code != "s:Sender" {
		t.Errorf("expected fault code s:Sender, got %s", fault.Code)
	}
	if fault.Reason != "Solicitud inválida" {
		t.Errorf("expected fault reason 'Solicitud inválida', got %s", fault.Reason)
	}
}

func TestParseResponseEmpty(t *testing.T) {
	_, err := ParseResponse([]byte{})
	if err != ErrEmptyResponse {
		t.Errorf("expected ErrEmptyResponse, got %v", err)
	}

	_, err = ParseResponse(nil)
	if err != ErrEmptyResponse {
		t.Errorf("expected ErrEmptyResponse for nil, got %v", err)
	}
}

func TestResponseDecodeXmlBase64(t *testing.T) {
	resp := &Response{
		XmlBase64Bytes: "SGVsbG8gV29ybGQ=", // "Hello World"
	}

	decoded, err := resp.DecodeXmlBase64()
	if err != nil {
		t.Fatalf("DecodeXmlBase64 failed: %v", err)
	}

	if string(decoded) != "Hello World" {
		t.Errorf("expected 'Hello World', got '%s'", string(decoded))
	}
}

func TestResponseDecodeXmlBase64Empty(t *testing.T) {
	resp := &Response{}
	decoded, err := resp.DecodeXmlBase64()
	if err != nil {
		t.Fatalf("DecodeXmlBase64 failed: %v", err)
	}
	if decoded != nil {
		t.Error("expected nil for empty XmlBase64Bytes")
	}
}

func TestResponseIsPending(t *testing.T) {
	tests := []struct {
		statusCode string
		expected   bool
	}{
		{"66", true},
		{"00", false},
		{"99", false},
		{"", false},
	}

	for _, tt := range tests {
		resp := &Response{StatusCode: tt.statusCode}
		if resp.IsPending() != tt.expected {
			t.Errorf("IsPending() for code %q: expected %v, got %v", tt.statusCode, tt.expected, resp.IsPending())
		}
	}
}

func TestResponseIsSuccess(t *testing.T) {
	tests := []struct {
		statusCode string
		isValid    bool
		expected   bool
	}{
		{"00", true, true},
		{"00", false, false},
		{"66", true, false},
		{"99", false, false},
	}

	for _, tt := range tests {
		resp := &Response{StatusCode: tt.statusCode, IsValid: tt.isValid}
		if resp.IsSuccess() != tt.expected {
			t.Errorf("IsSuccess() for code %q, valid %v: expected %v, got %v",
				tt.statusCode, tt.isValid, tt.expected, resp.IsSuccess())
		}
	}
}

func TestResponseIsError(t *testing.T) {
	tests := []struct {
		statusCode string
		isValid    bool
		expected   bool
	}{
		{"99", false, true},
		{"00", false, true},
		{"00", true, false},
		{"66", true, false},
	}

	for _, tt := range tests {
		resp := &Response{StatusCode: tt.statusCode, IsValid: tt.isValid}
		if resp.IsError() != tt.expected {
			t.Errorf("IsError() for code %q, valid %v: expected %v, got %v",
				tt.statusCode, tt.isValid, tt.expected, resp.IsError())
		}
	}
}

func TestDecodeXMLEntities(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple", "simple"},
		{"a &amp; b", "a & b"},
		{"a &lt; b", "a < b"},
		{"a &gt; b", "a > b"},
		{"a &quot; b", "a \" b"},
		{"a &apos; b", "a ' b"},
		{"&amp;&lt;&gt;", "&<>"},
	}

	for _, tt := range tests {
		result := decodeXMLEntities(tt.input)
		if result != tt.expected {
			t.Errorf("decodeXMLEntities(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestSOAPFaultError(t *testing.T) {
	fault := &SOAPFault{
		Code:   "s:Sender",
		Reason: "Bad request",
	}

	errStr := fault.Error()
	if errStr != "SOAP fault [s:Sender]: Bad request" {
		t.Errorf("unexpected error string: %s", errStr)
	}

	faultWithDetail := &SOAPFault{
		Code:   "s:Receiver",
		Reason: "Internal error",
		Detail: "Database unavailable",
	}

	errStr = faultWithDetail.Error()
	if errStr != "SOAP fault [s:Receiver]: Internal error - Database unavailable" {
		t.Errorf("unexpected error string with detail: %s", errStr)
	}
}

func TestDIANError(t *testing.T) {
	err := &DIANError{
		Code:        "99",
		Description: "Validation failed",
		Messages:    []string{"Error 1", "Error 2"},
	}

	errStr := err.Error()
	if errStr != "DIAN error [99]: Validation failed" {
		t.Errorf("unexpected error string: %s", errStr)
	}
}
