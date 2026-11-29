package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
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

func TestUpdateServicePreservesWebhookUUIDAndAutomationLink(t *testing.T) {
	serviceHandlers, _, _, database := newServiceScopeHandlers(t, true)

	create := func(name string) models.Service {
		t.Helper()
		body := `{"scope":"home","home_id":1,"name":"` + name + `","currency_id":1,"frequency":"monthly",` +
			`"suggested_amount":67.39,"active":true,"icon_key":"insurance_car","billing_type":"fixed"}`
		req := httptest.NewRequest(http.MethodPost, "/api/services", bytes.NewBufferString(body))
		rr := httptest.NewRecorder()
		serviceHandlers.CreateService(rr, req)
		if rr.Code != http.StatusCreated {
			t.Fatalf("crear %q: status %d, body %s", name, rr.Code, rr.Body.String())
		}
		var svc models.Service
		if err := json.Unmarshal(rr.Body.Bytes(), &svc); err != nil {
			t.Fatal(err)
		}
		return svc
	}

	svc := create("Seguro Autos - Vehículo Demo")
	other := create("Otro servicio")
	if svc.WebhookUUID == "" {
		t.Fatal("el servicio creado debe tener webhook_uuid")
	}

	// Dato legacy: otro servicio con webhook_uuid vacío. El índice único parcial
	// permite varios NULL, pero no varias cadenas vacías.
	if _, err := database.Exec("UPDATE services SET webhook_uuid = '' WHERE id = ?", other.ID); err != nil {
		t.Fatal(err)
	}
	accountID := int64(900)
	if _, err := database.Exec(
		"INSERT INTO automation_accounts (id, institution_id, identifier, credentials) VALUES (?, 2, 'demo', '{}')",
		accountID,
	); err != nil {
		t.Fatal(err)
	}
	otherAccountID := int64(901)
	if _, err := database.Exec(
		"INSERT INTO automation_accounts (id, institution_id, identifier, credentials) VALUES (?, 3, 'demo-2', '{}')",
		otherAccountID,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec("UPDATE services SET automation_account_id = ? WHERE id = ?", accountID, svc.ID); err != nil {
		t.Fatal(err)
	}

	// Payload equivalente al formulario de edición: no incluye webhook_uuid ni
	// automation_account_id.
	body := `{
		"scope": "auto",
		"auto_id": 1,
		"name": "Seguro Autos - Vehículo Demo",
		"institution": "",
		"currency_id": 1,
		"frequency": "monthly",
		"suggested_amount": 67.39,
		"active": true,
		"icon_key": "insurance_car",
		"billing_type": "fixed",
		"billing_day": 30,
		"auto_generate": false,
		"institution_id": 2,
		"is_recurring": true,
		"start_date": "2025-10-20",
		"end_date": "2026-10-19",
		"policy": {
			"coverage_type": "daños_a_terceros",
			"policy_number": "",
			"certificate": null,
			"insurer_number": ""
		},
		"confirm_scope_change": true
	}`
	req := httptest.NewRequest(http.MethodPut, "/api/services/"+strconv.FormatInt(svc.ID, 10), bytes.NewBufferString(body))
	req.SetPathValue("id", strconv.FormatInt(svc.ID, 10))
	rr := httptest.NewRecorder()
	serviceHandlers.UpdateService(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("editar servicio: status %d, body %s", rr.Code, rr.Body.String())
	}

	var updated models.Service
	if err := json.Unmarshal(rr.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Scope != models.ScopeAuto || updated.AutoID == nil || *updated.AutoID != 1 {
		t.Fatalf("servicio actualizado = %+v", updated)
	}
	if updated.WebhookUUID != svc.WebhookUUID {
		t.Fatalf("webhook_uuid cambió: %q → %q", svc.WebhookUUID, updated.WebhookUUID)
	}
	if updated.AutomationAccountID == nil || *updated.AutomationAccountID != accountID {
		t.Fatalf("automation_account_id = %v, quiero %d", updated.AutomationAccountID, accountID)
	}

	var storedUUID string
	if err := database.QueryRow("SELECT webhook_uuid FROM services WHERE id = ?", svc.ID).Scan(&storedUUID); err != nil {
		t.Fatal(err)
	}
	if storedUUID != svc.WebhookUUID {
		t.Fatalf("webhook_uuid persistido = %q, quiero %q", storedUUID, svc.WebhookUUID)
	}

	// Si el payload sí envía automation_account_id, la edición lo actualiza.
	bodyWithAccount := strings.Replace(body, `"confirm_scope_change": true`,
		`"confirm_scope_change": true, "automation_account_id": 901`, 1)
	req = httptest.NewRequest(http.MethodPut, "/api/services/"+strconv.FormatInt(svc.ID, 10), bytes.NewBufferString(bodyWithAccount))
	req.SetPathValue("id", strconv.FormatInt(svc.ID, 10))
	rr = httptest.NewRecorder()
	serviceHandlers.UpdateService(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("editar automation_account_id: status %d, body %s", rr.Code, rr.Body.String())
	}
	var relinked models.Service
	if err := json.Unmarshal(rr.Body.Bytes(), &relinked); err != nil {
		t.Fatal(err)
	}
	if relinked.AutomationAccountID == nil || *relinked.AutomationAccountID != otherAccountID {
		t.Fatalf("automation_account_id = %v, quiero %d", relinked.AutomationAccountID, otherAccountID)
	}
	if relinked.WebhookUUID != svc.WebhookUUID {
		t.Fatalf("webhook_uuid cambió al re-vincular automation: %q → %q", svc.WebhookUUID, relinked.WebhookUUID)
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
