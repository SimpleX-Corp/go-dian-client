package dian

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

var successResponse = []byte(`<s:Envelope>
	<s:Body>
		<GetStatusResponse>
			<GetStatusResult>
				<b:IsValid>true</b:IsValid>
				<b:StatusCode>00</b:StatusCode>
				<b:StatusDescription>Procesado Correctamente</b:StatusDescription>
				<b:StatusMessage>El documento fue procesado exitosamente</b:StatusMessage>
				<b:XmlDocumentKey>abc123def456ghi789</b:XmlDocumentKey>
				<b:XmlBase64Bytes>SGVsbG8gV29ybGQgdGhpcyBpcyBhIGxvbmdlciBiYXNlNjQgc3RyaW5n</b:XmlBase64Bytes>
			</GetStatusResult>
		</GetStatusResponse>
	</s:Body>
</s:Envelope>`)

var errorResponse = []byte(`<s:Envelope>
	<s:Body>
		<SendBillSyncResponse>
			<SendBillSyncResult>
				<b:IsValid>false</b:IsValid>
				<b:StatusCode>99</b:StatusCode>
				<b:StatusDescription>Error en validación</b:StatusDescription>
				<b:ErrorMessageList>
					<b:string>Campo requerido faltante: NIT</b:string>
					<b:string>Formato de fecha inválido</b:string>
					<b:string>Valor fuera de rango permitido</b:string>
				</b:ErrorMessageList>
			</SendBillSyncResult>
		</SendBillSyncResponse>
	</s:Body>
</s:Envelope>`)

func BenchmarkParseResponseSuccess(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ParseResponse(successResponse)
	}
}

func BenchmarkParseResponseError(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ParseResponse(errorResponse)
	}
}

func BenchmarkSend(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(successResponse)
	}))
	defer server.Close()

	client := NewClient()
	envelope := []byte("<soap:Envelope/>")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = client.Send(envelope, server.URL, "TestAction")
	}
}

func BenchmarkSendParallel(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(successResponse)
	}))
	defer server.Close()

	client := NewClient()
	envelope := []byte("<soap:Envelope/>")

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = client.Send(envelope, server.URL, "TestAction")
		}
	})
}

func BenchmarkDecodeXMLEntities(b *testing.B) {
	input := "This is a &amp; test with &lt;special&gt; &quot;characters&quot;"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = decodeXMLEntities(input)
	}
}
