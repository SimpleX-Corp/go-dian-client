package dian

import (
	"errors"
	"fmt"
)

// Sentinel errors for DIAN client operations.
var (
	// ErrTimeout indicates the request timed out.
	ErrTimeout = errors.New("dian: request timeout")

	// ErrConnection indicates a connection error.
	ErrConnection = errors.New("dian: connection error")

	// ErrInvalidResponse indicates the response could not be parsed.
	ErrInvalidResponse = errors.New("dian: invalid response format")

	// ErrEmptyResponse indicates an empty response from DIAN.
	ErrEmptyResponse = errors.New("dian: empty response")

	// ErrSOAPFault indicates a SOAP fault was returned.
	ErrSOAPFault = errors.New("dian: SOAP fault")
)

// SOAPFault represents a SOAP fault returned by DIAN.
type SOAPFault struct {
	Code   string
	Reason string
	Detail string
}

// Error implements the error interface.
func (f *SOAPFault) Error() string {
	if f.Detail != "" {
		return fmt.Sprintf("SOAP fault [%s]: %s - %s", f.Code, f.Reason, f.Detail)
	}
	return fmt.Sprintf("SOAP fault [%s]: %s", f.Code, f.Reason)
}

// Is implements errors.Is for SOAPFault.
func (f *SOAPFault) Is(target error) bool {
	return target == ErrSOAPFault
}

// DIANError represents an error returned in the DIAN response.
type DIANError struct {
	Code        string
	Description string
	Messages    []string
}

// Error implements the error interface.
func (e *DIANError) Error() string {
	return fmt.Sprintf("DIAN error [%s]: %s", e.Code, e.Description)
}
