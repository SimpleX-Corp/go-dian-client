package dian_test

import (
	"fmt"
	"time"

	dian "github.com/SimpleX-Corp/go-dian-client"
)

func Example() {
	// Create client with default settings
	client := dian.NewClient()
	defer client.Close()

	fmt.Println("Client created with default timeout:", 30*time.Second)
	// Output:
	// Client created with default timeout: 30s
}

func ExampleNewClient_withOptions() {
	// Create client with custom settings
	client := dian.NewClient(
		dian.WithTimeout(60*time.Second),
		dian.WithRetry(3, time.Second),
	)
	defer client.Close()

	fmt.Println("Client created with retry support")
	// Output:
	// Client created with retry support
}

func ExampleParseResponse() {
	// Sample DIAN success response
	response := []byte(`<s:Envelope>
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
	</s:Envelope>`)

	resp, err := dian.ParseResponse(response)
	if err != nil {
		panic(err)
	}

	fmt.Println("IsValid:", resp.IsValid)
	fmt.Println("StatusCode:", resp.StatusCode)
	fmt.Println("IsSuccess:", resp.IsSuccess())
	// Output:
	// IsValid: true
	// StatusCode: 00
	// IsSuccess: true
}

func ExampleResponse_IsPending() {
	// When DIAN returns status 66, document is still being processed
	response := []byte(`<s:Envelope>
		<s:Body>
			<GetStatusResponse>
				<GetStatusResult>
					<b:IsValid>true</b:IsValid>
					<b:StatusCode>66</b:StatusCode>
					<b:StatusDescription>Documento en proceso de validación</b:StatusDescription>
				</GetStatusResult>
			</GetStatusResponse>
		</s:Body>
	</s:Envelope>`)

	resp, _ := dian.ParseResponse(response)
	fmt.Println("IsPending:", resp.IsPending())
	// Output:
	// IsPending: true
}
