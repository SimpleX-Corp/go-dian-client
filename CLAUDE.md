# CLAUDE.md - Development Guidelines for go-dian-client

## Project Overview

**go-dian-client** is a Go HTTP client for DIAN Colombia web services.

### Key Requirements

| Requirement | Value |
|-------------|-------|
| Protocol | HTTPS |
| Content-Type | application/soap+xml; charset=utf-8 |
| SOAPAction | Required header from go-soap-builder |
| Timeout | Configurable (default 30s) |
| Retry | Configurable with exponential backoff |

### Project Structure

```
go-dian-client/
├── doc.go              # Package documentation
├── client.go           # HTTP client implementation
├── response.go         # Response parsing
├── errors.go           # Error definitions
└── *_test.go           # Tests
```

## Architecture

### Stack Position

```
go-ubl21          -> UBL 2.1 invoice XML
go-xades-dian     -> XAdES-EPES signature on invoice
go-soap-builder   -> SOAP envelope with WS-Addressing
go-wssecurity     -> WS-Security header and signature
go-dian-client    -> HTTP transport (THIS)
```

### Responsibilities

This package ONLY:
- Sends signed SOAP envelopes via HTTP POST
- Parses SOAP responses
- Handles connection errors and retries
- Provides response status codes

This package does NOT:
- Build SOAP envelopes (go-soap-builder)
- Sign messages (go-wssecurity)
- Validate business rules

## DIAN Response Structure

### Success Response

```xml
<s:Envelope>
  <s:Body>
    <{Method}Response>
      <{Method}Result>
        <b:ErrorMessageList/>
        <b:IsValid>true</b:IsValid>
        <b:StatusCode>00</b:StatusCode>
        <b:StatusDescription>Procesado Correctamente</b:StatusDescription>
        <b:StatusMessage>...</b:StatusMessage>
        <b:XmlBase64Bytes>...</b:XmlBase64Bytes>
        <b:XmlDocumentKey>...</b:XmlDocumentKey>
      </{Method}Result>
    </{Method}Response>
  </s:Body>
</s:Envelope>
```

### Error Response

```xml
<s:Envelope>
  <s:Body>
    <s:Fault>
      <s:Code><s:Value>s:Sender</s:Value></s:Code>
      <s:Reason><s:Text>Error message</s:Text></s:Reason>
    </s:Fault>
  </s:Body>
</s:Envelope>
```

## Status Codes (DIAN)

| Code | Description |
|------|-------------|
| 00 | Procesado Correctamente |
| 66 | Documento en proceso de validación |
| 99 | Error en validación |

## HTTP Headers

Required headers for all requests:

```
Content-Type: application/soap+xml; charset=utf-8
SOAPAction: {action from go-soap-builder}
```

## Coding Standards

### Error Handling

- Wrap HTTP errors with context
- Parse SOAP faults into typed errors
- Distinguish network vs DIAN errors

### Timeouts

- Connection timeout: 10s
- Request timeout: 30s (configurable)
- Idle connection timeout: 90s

### Connection Pooling

- Reuse HTTP client across requests
- Configure max idle connections
- Support keep-alive

## Testing

- Mock HTTP server for unit tests
- Test response parsing
- Test error handling
- Test retry logic
