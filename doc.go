// Package dian provides an HTTP client for DIAN Colombia web services.
//
// This package sends signed SOAP envelopes to DIAN endpoints and parses
// the responses. It is the final layer in the DIAN integration stack.
//
// # Architecture
//
// The DIAN integration stack is layered:
//
//	go-ubl21          -> UBL 2.1 invoice XML
//	go-xades-dian     -> XAdES-EPES signature on invoice
//	go-soap-builder   -> SOAP envelope with WS-Addressing
//	go-wssecurity     -> WS-Security header and signature
//	go-dian-client    -> HTTP transport (this package)
//
// # Usage
//
//	// Create client
//	client := dian.NewClient()
//
//	// Send signed envelope (from go-wssecurity)
//	response, err := client.Send(signedEnvelope, endpoint, soapAction)
//	if err != nil {
//	    // Handle network or SOAP fault error
//	}
//
//	// Check response
//	if response.IsValid {
//	    fmt.Println("Document accepted:", response.XmlDocumentKey)
//	} else {
//	    fmt.Println("Rejected:", response.StatusDescription)
//	}
//
// # Response Status Codes
//
// DIAN returns these status codes:
//   - 00: Procesado Correctamente (success)
//   - 66: Documento en proceso de validación (pending)
//   - 99: Error en validación (validation error)
//
// # Configuration
//
// The client supports various options:
//
//	client := dian.NewClient(
//	    dian.WithTimeout(60 * time.Second),
//	    dian.WithRetry(3, time.Second),
//	)
package dian
