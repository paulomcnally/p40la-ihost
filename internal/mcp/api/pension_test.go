package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
)

func newPensionTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := New(config.Config{BaseURL: server.URL, APIKey: "demo-token", Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("cliente: %v", err)
	}
	return client
}

func TestPensionClientCreateSupportRecord(t *testing.T) {
	var gotMethod, gotPath, gotSource string
	var gotBody SupportRecordCreateRequest
	client := newPensionTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotSource = r.Header.Get("X-P40LA-Source")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(SupportRecord{
			ID: 21, ChildID: 1, ChildName: "Hijo Demo", PensionCategoryID: 2,
			CategoryName: "Colegio Demo", Year: 2026, Month: 12, Amount: 150,
			Currency: "NIO", Status: "pending",
		})
	})

	record, err := client.CreateSupportRecord(context.Background(), SupportRecordCreateRequest{
		ChildID: 1, PensionCategoryID: 2, Year: 2026, Month: 12, Amount: 150,
		Currency: "NIO", Notes: "Cuota de diciembre",
	})
	if err != nil {
		t.Fatalf("crear registro: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/pension/records" || gotSource != "mcp" {
		t.Fatalf("request inesperado: %s %s source=%q", gotMethod, gotPath, gotSource)
	}
	if gotBody.ChildID != 1 || gotBody.Year != 2026 || gotBody.Month != 12 || gotBody.Amount != 150 {
		t.Fatalf("body inesperado: %+v", gotBody)
	}
	if record.ID != 21 || record.ChildName != "Hijo Demo" || record.CategoryName != "Colegio Demo" {
		t.Fatalf("registro inesperado: %+v", record)
	}
}

func TestPensionClientUpdateSupportRecord(t *testing.T) {
	var gotMethod, gotPath, gotSource string
	var gotBody SupportRecordUpdateRequest
	client := newPensionTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotSource = r.Header.Get("X-P40LA-Source")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(SupportRecord{ID: 10, Amount: 175, Status: "pending"})
	})

	notes := "Ajuste demo"
	record, err := client.UpdateSupportRecord(context.Background(), 10, SupportRecordUpdateRequest{
		Amount: 175, PensionCategoryID: 2, Notes: &notes,
	})
	if err != nil {
		t.Fatalf("actualizar registro: %v", err)
	}
	if gotMethod != http.MethodPut || gotPath != "/api/pension/records/10" || gotSource != "mcp" {
		t.Fatalf("request inesperado: %s %s source=%q", gotMethod, gotPath, gotSource)
	}
	if gotBody.Amount != 175 || gotBody.Notes == nil || *gotBody.Notes != "Ajuste demo" {
		t.Fatalf("body inesperado: %+v", gotBody)
	}
	if record.Amount != 175 {
		t.Fatalf("registro inesperado: %+v", record)
	}
}

func TestPensionClientDeleteSupportRecord(t *testing.T) {
	var gotMethod, gotPath, gotSource string
	client := newPensionTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotSource = r.Header.Get("X-P40LA-Source")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"message":"Registro eliminado"}`)
	})

	if err := client.DeleteSupportRecord(context.Background(), 10); err != nil {
		t.Fatalf("borrar registro: %v", err)
	}
	if gotMethod != http.MethodDelete || gotPath != "/api/pension/records/10" || gotSource != "mcp" {
		t.Fatalf("request inesperado: %s %s source=%q", gotMethod, gotPath, gotSource)
	}
}

func TestPensionClientPaySupportRecord(t *testing.T) {
	var gotMethod, gotPath, gotSource string
	var gotBody SupportRecordPayRequest
	client := newPensionTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotSource = r.Header.Get("X-P40LA-Source")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(SupportRecord{
			ID: 10, Status: "paid", Amount: 150, Currency: "NIO",
			PaymentReference: ptrString("demo-reference-001"),
		})
	})

	record, err := client.PaySupportRecord(context.Background(), 10, SupportRecordPayRequest{
		PaidAt: "2026-12-01", PaymentMethod: "bank_transfer",
		PaymentReference: "demo-reference-001", EvidenceNotes: "Transferencia demo",
	})
	if err != nil {
		t.Fatalf("pagar registro: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/pension/records/10/mark-paid" || gotSource != "mcp" {
		t.Fatalf("request inesperado: %s %s source=%q", gotMethod, gotPath, gotSource)
	}
	if gotBody.PaidAt != "2026-12-01" || gotBody.PaymentMethod != "bank_transfer" {
		t.Fatalf("body inesperado: %+v", gotBody)
	}
	if record.Status != "paid" || record.PaymentReference == nil || *record.PaymentReference != "demo-reference-001" {
		t.Fatalf("registro inesperado: %+v", record)
	}
}

func TestPensionClientMapsAPIErrors(t *testing.T) {
	client := newPensionTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = io.WriteString(w, `{"error":"duplicate_record","message":"ya existe un registro"}`)
	})

	_, err := client.CreateSupportRecord(context.Background(), SupportRecordCreateRequest{
		ChildID: 1, PensionCategoryID: 2, Year: 2026, Month: 12, Amount: 150,
	})
	if err == nil {
		t.Fatal("se esperaba error")
	}
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.Code != "duplicate_record" || apiErr.Status != http.StatusConflict {
		t.Fatalf("error inesperado: %#v", err)
	}
}

func ptrString(value string) *string { return &value }
