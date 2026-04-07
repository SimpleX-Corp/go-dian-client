package dian

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	c := NewClient()
	if c == nil {
		t.Fatal("NewClient returned nil")
	}
	if c.timeout != DefaultTimeout {
		t.Errorf("expected timeout %v, got %v", DefaultTimeout, c.timeout)
	}
	if c.maxRetries != DefaultMaxRetries {
		t.Errorf("expected maxRetries %d, got %d", DefaultMaxRetries, c.maxRetries)
	}
}

func TestNewClientWithOptions(t *testing.T) {
	c := NewClient(
		WithTimeout(60*time.Second),
		WithRetry(3, 2*time.Second),
	)

	if c.timeout != 60*time.Second {
		t.Errorf("expected timeout 60s, got %v", c.timeout)
	}
	if c.maxRetries != 3 {
		t.Errorf("expected maxRetries 3, got %d", c.maxRetries)
	}
	if c.retryDelay != 2*time.Second {
		t.Errorf("expected retryDelay 2s, got %v", c.retryDelay)
	}
}

func TestSendSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify headers
		if ct := r.Header.Get("Content-Type"); !strings.Contains(ct, "application/soap+xml") {
			t.Errorf("unexpected Content-Type: %s", ct)
		}
		if sa := r.Header.Get("SOAPAction"); sa != "TestAction" {
			t.Errorf("unexpected SOAPAction: %s", sa)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<s:Envelope>
			<s:Body>
				<GetStatusResponse>
					<GetStatusResult>
						<b:IsValid>true</b:IsValid>
						<b:StatusCode>00</b:StatusCode>
						<b:StatusDescription>Procesado Correctamente</b:StatusDescription>
						<b:XmlDocumentKey>abc123</b:XmlDocumentKey>
					</GetStatusResult>
				</GetStatusResponse>
			</s:Body>
		</s:Envelope>`))
	}))
	defer server.Close()

	client := NewClient()
	resp, err := client.Send([]byte("<soap:Envelope/>"), server.URL, "TestAction")
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	if !resp.IsValid {
		t.Error("expected IsValid true")
	}
	if resp.StatusCode != "00" {
		t.Errorf("expected StatusCode 00, got %s", resp.StatusCode)
	}
	if resp.XmlDocumentKey != "abc123" {
		t.Errorf("expected XmlDocumentKey abc123, got %s", resp.XmlDocumentKey)
	}
}

func TestSendSOAPFault(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`<s:Envelope>
			<s:Body>
				<s:Fault>
					<s:Code><s:Value>s:Sender</s:Value></s:Code>
					<s:Reason><s:Text>Invalid request</s:Text></s:Reason>
				</s:Fault>
			</s:Body>
		</s:Envelope>`))
	}))
	defer server.Close()

	client := NewClient()
	_, err := client.Send([]byte("<soap:Envelope/>"), server.URL, "TestAction")
	if err == nil {
		t.Fatal("expected error for SOAP fault")
	}

	var soapFault *SOAPFault
	if !errors.Is(err, ErrSOAPFault) {
		// Check if it's a SOAPFault directly
		if sf, ok := err.(*SOAPFault); ok {
			soapFault = sf
		} else {
			t.Fatalf("expected SOAPFault, got %T: %v", err, err)
		}
	} else {
		soapFault = err.(*SOAPFault)
	}

	if soapFault.Code != "s:Sender" {
		t.Errorf("expected fault code s:Sender, got %s", soapFault.Code)
	}
}

func TestSendTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(WithTimeout(100 * time.Millisecond))
	_, err := client.Send([]byte("<soap:Envelope/>"), server.URL, "TestAction")
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("expected ErrTimeout, got %v", err)
	}
}

func TestSendWithRetry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			// Simulate temporary failure
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<s:Envelope><s:Body><Response><b:IsValid>true</b:IsValid><b:StatusCode>00</b:StatusCode></Response></s:Body></s:Envelope>`))
	}))
	defer server.Close()

	client := NewClient(WithRetry(3, 10*time.Millisecond))
	resp, err := client.Send([]byte("<soap:Envelope/>"), server.URL, "TestAction")
	if err != nil {
		t.Fatalf("Send failed after retries: %v", err)
	}

	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
	if !resp.IsValid {
		t.Error("expected valid response after retry")
	}
}

func TestSendContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	client := NewClient()
	_, err := client.SendContext(ctx, []byte("<soap:Envelope/>"), server.URL, "TestAction")
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}

func TestSendEmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		// Empty body
	}))
	defer server.Close()

	client := NewClient()
	_, err := client.Send([]byte("<soap:Envelope/>"), server.URL, "TestAction")
	if err == nil {
		t.Fatal("expected error for empty response")
	}
	if !errors.Is(err, ErrEmptyResponse) {
		t.Errorf("expected ErrEmptyResponse, got %v", err)
	}
}

func TestSendPendingResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<s:Envelope><s:Body><Response><b:IsValid>true</b:IsValid><b:StatusCode>66</b:StatusCode><b:StatusDescription>Documento en proceso</b:StatusDescription></Response></s:Body></s:Envelope>`))
	}))
	defer server.Close()

	client := NewClient()
	resp, err := client.Send([]byte("<soap:Envelope/>"), server.URL, "TestAction")
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	if !resp.IsPending() {
		t.Error("expected IsPending true")
	}
	if resp.IsSuccess() {
		t.Error("expected IsSuccess false for pending")
	}
}

func TestSendValidationError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<s:Envelope><s:Body><Response>
			<b:IsValid>false</b:IsValid>
			<b:StatusCode>99</b:StatusCode>
			<b:StatusDescription>Error en validación</b:StatusDescription>
			<b:ErrorMessageList>
				<b:string>Error 1</b:string>
				<b:string>Error 2</b:string>
			</b:ErrorMessageList>
		</Response></s:Body></s:Envelope>`))
	}))
	defer server.Close()

	client := NewClient()
	resp, err := client.Send([]byte("<soap:Envelope/>"), server.URL, "TestAction")
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	if resp.IsSuccess() {
		t.Error("expected IsSuccess false")
	}
	if !resp.IsError() {
		t.Error("expected IsError true")
	}
	if len(resp.ErrorMessages) != 2 {
		t.Errorf("expected 2 error messages, got %d", len(resp.ErrorMessages))
	}
}

func TestClientClose(t *testing.T) {
	client := NewClient()
	client.Close() // Should not panic
}
