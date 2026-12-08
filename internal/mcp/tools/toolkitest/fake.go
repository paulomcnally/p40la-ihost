// Package toolkitest provee dobles de prueba para las tools MCP de lectura.
package toolkitest

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

// Response es una respuesta simulada de la API.
type Response struct {
	Body any
	Err  error
}

// Fake implementa api.DebtBillsAPI y api.PensionAPI devolviendo respuestas por
// ruta y por cuota/registro.
type Fake struct {
	Responses    map[string]Response
	Calls        []string
	PayResponses map[int64]Response
	PayCalls     []int64
	PayRequests  []api.DebtBillPayRequest

	ReferenceResponses map[int64]Response
	ReferenceCalls     []int64
	ReferenceRequests  []api.DebtBillPaymentReferenceRequest

	PaidAtResponses map[int64]Response
	PaidAtCalls     []int64
	PaidAtRequests  []api.DebtBillPaidAtRequest

	SupportCreateResponse  Response
	SupportCreateRequests  []api.SupportRecordCreateRequest
	SupportUpdateResponses map[int64]Response
	SupportUpdateRequests  []api.SupportRecordUpdateRequest
	SupportDeleteResponses map[int64]Response
	SupportDeleteCalls     []int64
	SupportPayResponses    map[int64]Response
	SupportPayRequests     []api.SupportRecordPayRequest
}

// ReadJSON devuelve la respuesta registrada para la ruta.
func (f *Fake) ReadJSON(_ context.Context, path string, out any) error {
	f.Calls = append(f.Calls, path)
	response, ok := f.Responses[path]
	if !ok {
		return fmt.Errorf("ruta no esperada: %s", path)
	}
	if response.Err != nil {
		return response.Err
	}
	encoded, err := json.Marshal(response.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, out)
}

// PayDebtBill devuelve la respuesta registrada para la cuota.
func (f *Fake) PayDebtBill(_ context.Context, billID int64, request api.DebtBillPayRequest) (*api.DebtBillPayResult, error) {
	f.PayCalls = append(f.PayCalls, billID)
	f.PayRequests = append(f.PayRequests, request)
	response, ok := f.PayResponses[billID]
	if !ok {
		return nil, fmt.Errorf("cuota no esperada: %d", billID)
	}
	if response.Err != nil {
		return nil, response.Err
	}
	var result api.DebtBillPayResult
	encoded, err := json.Marshal(response.Body)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(encoded, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateDebtBillPaymentReference devuelve la respuesta registrada para la cuota.
func (f *Fake) UpdateDebtBillPaymentReference(_ context.Context, billID int64, request api.DebtBillPaymentReferenceRequest) (*api.DebtBillPayResult, error) {
	f.ReferenceCalls = append(f.ReferenceCalls, billID)
	f.ReferenceRequests = append(f.ReferenceRequests, request)
	response, ok := f.ReferenceResponses[billID]
	if !ok {
		return nil, fmt.Errorf("cuota no esperada: %d", billID)
	}
	if response.Err != nil {
		return nil, response.Err
	}
	var result api.DebtBillPayResult
	encoded, err := json.Marshal(response.Body)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(encoded, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateDebtBillPaidAt devuelve la respuesta registrada para la corrección de
// la fecha de pago.
func (f *Fake) UpdateDebtBillPaidAt(_ context.Context, billID int64, request api.DebtBillPaidAtRequest) (*api.DebtBillPayResult, error) {
	f.PaidAtCalls = append(f.PaidAtCalls, billID)
	f.PaidAtRequests = append(f.PaidAtRequests, request)
	response, ok := f.PaidAtResponses[billID]
	if !ok {
		return nil, fmt.Errorf("cuota no esperada: %d", billID)
	}
	if response.Err != nil {
		return nil, response.Err
	}
	var result api.DebtBillPayResult
	encoded, err := json.Marshal(response.Body)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(encoded, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateSupportRecord devuelve la respuesta registrada para el alta.
func (f *Fake) CreateSupportRecord(_ context.Context, request api.SupportRecordCreateRequest) (*api.SupportRecord, error) {
	f.SupportCreateRequests = append(f.SupportCreateRequests, request)
	if f.SupportCreateResponse.Err != nil {
		return nil, f.SupportCreateResponse.Err
	}
	var record api.SupportRecord
	encoded, err := json.Marshal(f.SupportCreateResponse.Body)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(encoded, &record); err != nil {
		return nil, err
	}
	return &record, nil
}

// UpdateSupportRecord devuelve la respuesta registrada para el registro.
func (f *Fake) UpdateSupportRecord(_ context.Context, id int64, request api.SupportRecordUpdateRequest) (*api.SupportRecord, error) {
	f.SupportUpdateRequests = append(f.SupportUpdateRequests, request)
	response, ok := f.SupportUpdateResponses[id]
	if !ok {
		return nil, fmt.Errorf("registro no esperado: %d", id)
	}
	if response.Err != nil {
		return nil, response.Err
	}
	var record api.SupportRecord
	encoded, err := json.Marshal(response.Body)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(encoded, &record); err != nil {
		return nil, err
	}
	return &record, nil
}

// DeleteSupportRecord registra el borrado y devuelve el error configurado.
func (f *Fake) DeleteSupportRecord(_ context.Context, id int64) error {
	f.SupportDeleteCalls = append(f.SupportDeleteCalls, id)
	response, ok := f.SupportDeleteResponses[id]
	if !ok {
		return fmt.Errorf("registro no esperado: %d", id)
	}
	return response.Err
}

// PaySupportRecord devuelve la respuesta registrada para el registro.
func (f *Fake) PaySupportRecord(_ context.Context, id int64, request api.SupportRecordPayRequest) (*api.SupportRecord, error) {
	f.SupportPayRequests = append(f.SupportPayRequests, request)
	response, ok := f.SupportPayResponses[id]
	if !ok {
		return nil, fmt.Errorf("registro no esperado: %d", id)
	}
	if response.Err != nil {
		return nil, response.Err
	}
	var record api.SupportRecord
	encoded, err := json.Marshal(response.Body)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(encoded, &record); err != nil {
		return nil, err
	}
	return &record, nil
}

// NewServer monta las tools de un paquete y conecta un cliente en memoria.
func NewServer(t *testing.T, register func(*mcp.Server)) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "p40la-mcp-test", Version: "0.1.0"}, nil)
	register(server)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)

	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("conectar server: %v", err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("conectar cliente: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// ToolNames devuelve los nombres de tools publicados.
func ToolNames(t *testing.T, session *mcp.ClientSession) map[string]bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	names := make(map[string]bool, len(tools.Tools))
	for _, tool := range tools.Tools {
		names[tool.Name] = true
	}
	return names
}

// Call invoca una tool y devuelve el texto de la respuesta.
func Call(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	if len(result.Content) == 0 {
		t.Fatalf("%s sin contenido", name)
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("%s: contenido inesperado %T", name, result.Content[0])
	}
	return text.Text
}
