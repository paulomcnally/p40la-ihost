package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

func newServiceScopeHandlers(t *testing.T, withHome bool) (*ServiceHandlers, *InstitutionHandlers, *BillHandlers, *sql.DB) {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	ctx := context.Background()
	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := database.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("ejecutar %q: %v", query, err)
		}
	}
	if withHome {
		mustExec("INSERT INTO homes (name) VALUES ('Casa Demo')")
	}
	mustExec("INSERT INTO autos (year, model, brand, color, placa) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')")
	mustExec("INSERT INTO institutions (name, scope) VALUES ('Aseguradora Home Demo', 'home')")
	mustExec("INSERT INTO institutions (name, scope) VALUES ('Aseguradora Auto Demo', 'auto')")
	mustExec("INSERT INTO institutions (name, scope) VALUES ('Proveedor Demo', 'both')")

	serviceStore := storage.NewServiceStorage(database)
	billStore := storage.NewBillStorage(database)
	institutionStore := storage.NewInstitutionStorage(database)
	serviceSvc := services.NewServiceService(serviceStore, storage.NewHomeStorage(database), storage.NewCurrencyStorage(database), billStore)
	serviceSvc.SetAutoStores(storage.NewAutoStorage(database), storage.NewAutoServiceStorage(database))
	billSvc := services.NewBillService(billStore, serviceStore)
	billSvc.SetCurrencyStorage(storage.NewCurrencyStorage(database))

	serviceHandlers := NewServiceHandlers(serviceSvc, services.NewHomeService(storage.NewHomeStorage(database)), institutionStore, nil)
	institutionHandlers := NewInstitutionHandlers(services.NewInstitutionService(institutionStore), nil)
	billHandlers := NewBillHandlers(billSvc)
	return serviceHandlers, institutionHandlers, billHandlers, database
}

func TestCreateAutoServiceWithoutHomes(t *testing.T) {
	serviceHandlers, _, _, _ := newServiceScopeHandlers(t, false)
	body := `{
		"scope": "auto",
		"auto_id": 1,
		"name": "Seguro Demo",
		"institution_id": 2,
		"institution": "Aseguradora Auto Demo",
		"currency_id": 1,
		"frequency": "yearly",
		"suggested_amount": 300,
		"active": false,
		"icon_key": "insurance",
		"billing_type": "fixed",
		"policy": {
			"coverage_type": "full_cover",
			"policy_number": "POL-DEMO-001",
			"insurer_number": "ASE-DEMO-001"
		}
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/services", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	serviceHandlers.CreateService(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var created models.Service
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Scope != models.ScopeAuto || created.HomeID != nil || created.AutoID == nil || *created.AutoID != 1 {
		t.Fatalf("servicio = %+v", created)
	}

	// Listado filtrado por scope sin casas.
	req = httptest.NewRequest(http.MethodGet, "/api/services?scope=auto", nil)
	rr = httptest.NewRecorder()
	serviceHandlers.ListServices(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var list []models.Service
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("listado = %+v", list)
	}
}

func TestCreateServiceScopeValidation(t *testing.T) {
	serviceHandlers, _, _, _ := newServiceScopeHandlers(t, true)

	cases := []struct {
		name string
		body string
		code int
	}{
		{
			name: "auto sin auto_id",
			body: `{"scope":"auto","name":"Seguro Demo","currency_id":1,"frequency":"yearly","suggested_amount":100,"icon_key":"insurance"}`,
			code: http.StatusBadRequest,
		},
		{
			name: "home sin home_id",
			body: `{"scope":"home","name":"Internet Demo","currency_id":1,"frequency":"monthly","suggested_amount":50,"icon_key":"internet"}`,
			code: http.StatusBadRequest,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/services", bytes.NewBufferString(tc.body))
			rr := httptest.NewRecorder()
			serviceHandlers.CreateService(rr, req)
			if rr.Code != tc.code {
				t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestInstitutionsListByScope(t *testing.T) {
	_, institutionHandlers, _, _ := newServiceScopeHandlers(t, true)

	req := httptest.NewRequest(http.MethodGet, "/api/institutions?scope=auto", nil)
	rr := httptest.NewRecorder()
	institutionHandlers.ListInstitutions(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var list []models.Institution
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("instituciones auto/both = %d, quiero 2", len(list))
	}
	for _, inst := range list {
		if inst.Scope != models.InstitutionScopeAuto && inst.Scope != models.InstitutionScopeBoth {
			t.Fatalf("institución %q con scope %q", inst.Name, inst.Scope)
		}
	}
}

func TestServiceBillsEndpointIncludesAutoTarget(t *testing.T) {
	serviceHandlers, _, billHandlers, database := newServiceScopeHandlers(t, true)
	body := `{
		"scope": "auto",
		"auto_id": 1,
		"name": "Seguro Demo",
		"institution_id": 2,
		"currency_id": 1,
		"frequency": "yearly",
		"suggested_amount": 300,
		"active": false,
		"icon_key": "insurance",
		"billing_type": "fixed"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/services", bytes.NewBufferString(body))
	rr := httptest.NewRecorder()
	serviceHandlers.CreateService(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear servicio: %d %s", rr.Code, rr.Body.String())
	}
	var created models.Service
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`
		INSERT INTO bills (service_id, year, month, amount, status)
		VALUES (?, 2026, 11, 300, 'pending')
	`, created.ID); err != nil {
		t.Fatal(err)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/service-bills?year=2026&month=11", nil)
	rr = httptest.NewRecorder()
	billHandlers.ListServiceBillsByMonth(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("service-bills: %d %s", rr.Code, rr.Body.String())
	}
	var details []models.ServiceBillDetail
	if err := json.Unmarshal(rr.Body.Bytes(), &details); err != nil {
		t.Fatal(err)
	}
	if len(details) != 1 {
		t.Fatalf("facturas = %d, quiero 1", len(details))
	}
	if details[0].TargetType != models.ScopeAuto || details[0].TargetLabel != "Toyota Demo Hilux Demo (DEMO-001)" {
		t.Fatalf("target = %+v", details[0])
	}
	if details[0].HomeID != nil {
		t.Fatalf("home_id = %v, quiero nil", details[0].HomeID)
	}
}
