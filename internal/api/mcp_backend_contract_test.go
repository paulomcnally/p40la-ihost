package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	mcpapi "github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/modules"
	homedevice "github.com/paulomcnally/p40la-ihost/internal/modules/home/device"
	homemaintenance "github.com/paulomcnally/p40la-ihost/internal/modules/home/maintenance"
	"github.com/paulomcnally/p40la-ihost/internal/modules/home/residential"
	homeworkrequest "github.com/paulomcnally/p40la-ihost/internal/modules/home/workrequest"
	"github.com/paulomcnally/p40la-ihost/internal/services"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// TestMCPBackendContract recorre la cadena real API key → router → handler →
// servicio → storage → JSON y la compara con los DTO que consume el MCP.
// Detecta drift de rutas, tags JSON, auth y auditoría source=mcp sin depender
// de datos de producción (SPEC-153).
func TestMCPBackendContract(t *testing.T) {
	database, err := db.OpenDB(filepath.Join(t.TempDir(), "test.db"), "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	ctx := context.Background()
	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := database.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("ejecutar SQL de prueba (%q): %v", query, err)
		}
	}
	mustExec("INSERT INTO homes (name) VALUES ('Casa Demo')")
	mustExec(`INSERT INTO services (home_id, name, institution, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring)
		VALUES (1, 'Servicio Demo', 'Proveedor Demo', 1, 'monthly', 100, 1, 'internet', 'fixed', 1)`)
	mustExec(`INSERT INTO institutions (name, category_id, scope)
		VALUES ('Aseguradora Demo', (SELECT id FROM institution_categories WHERE key = 'insurance'), 'auto')`)
	mustExec(`INSERT INTO institutions (name, category_id, scope)
		VALUES ('Centro Demo', (SELECT id FROM institution_categories WHERE key = 'mechanical_inspection'), 'auto')`)
	mustExec(`INSERT INTO institutions (name, category_id, scope)
		VALUES ('Gasolinera Demo', (SELECT id FROM institution_categories WHERE key = 'gas_station'), 'auto')`)
	mustExec("INSERT INTO autos (year, model, brand, color, placa, fuel_type) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001', 'diesel')")
	mustExec("UPDATE autos SET fuel_bars = 8 WHERE id = 1")
	mustExec(`INSERT INTO services (scope, auto_id, name, institution, institution_id, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring)
		VALUES ('auto', 1, 'Seguro Demo', 'Aseguradora Demo', (SELECT id FROM institutions WHERE name = 'Aseguradora Demo'), 1, 'yearly', 300, 1, 'insurance', 'fixed', 1)`)

	billStorage := storage.NewBillStorage(database)
	serviceStorage := storage.NewServiceStorage(database)
	homeStorage := storage.NewHomeStorage(database)
	currencyStorage := storage.NewCurrencyStorage(database)
	billHistoryStorage := storage.NewBillHistoryStorage(database)
	systemSettingsStorage := storage.NewSystemSettingsStorage(database)

	billService := services.NewBillService(billStorage, serviceStorage)
	billService.SetBillHistoryStorage(billHistoryStorage)
	billService.SetCurrencyStorage(currencyStorage)

	serviceService := services.NewServiceService(serviceStorage, homeStorage, currencyStorage, billStorage)
	serviceService.SetAutoStores(storage.NewAutoStorage(database), storage.NewAutoServiceStorage(database))
	homeService := services.NewHomeService(homeStorage)
	serviceHandlers := NewServiceHandlers(
		serviceService,
		homeService,
		storage.NewInstitutionStorage(database),
		nil,
	)
	homeHandlers := NewHomeHandlers(homeService)
	billHandlers := NewBillHandlers(billService)

	// Presupuesto (SPEC-163): la cadena real de /api/budget/* contra el router.
	mustExec("INSERT INTO category_groups (name, icon, sort_order) VALUES ('Necesidades', 'cart', 0)")
	mustExec("INSERT INTO categories (category_group_id, name, icon, sort_order) VALUES (1, 'Comida', 'food', 0)")
	mustExec("INSERT INTO accounts (name, type, currency_id, starting_balance) VALUES ('Cuenta Demo', 'checking', 1, 1000)")

	budgetGroupStorage := storage.NewCategoryGroupStorage(database)
	budgetCategoryStorage := storage.NewCategoryStorage(database)
	budgetAccountStorage := storage.NewAccountStorage(database)
	budgetMonthStorage := storage.NewBudgetMonthStorage(database)
	budgetAssignmentStorage := storage.NewAssignmentStorage(database)
	budgetRuleStorage := storage.NewRecurringRuleStorage(database)
	budgetTransactionStorage := storage.NewTransactionStorage(database)
	budgetTransferStorage := storage.NewTransferStorage(database)
	budgetHandlers := NewBudgetHandlers(
		services.NewBudgetService(budgetGroupStorage, budgetCategoryStorage, budgetMonthStorage,
			budgetAssignmentStorage, budgetRuleStorage, budgetTransactionStorage, currencyStorage),
		services.NewCategoryGroupService(budgetGroupStorage, budgetCategoryStorage),
		services.NewCategoryService(budgetCategoryStorage, budgetGroupStorage),
		services.NewAccountService(budgetAccountStorage, currencyStorage),
		services.NewBudgetTransactionService(budgetTransactionStorage, budgetAccountStorage, budgetCategoryStorage, currencyStorage),
		services.NewTransferService(budgetTransferStorage, budgetAccountStorage, currencyStorage),
	)

	apiKeyService := services.NewAPIKeyService(systemSettingsStorage)
	apiKey, _, err := apiKeyService.Regenerate(ctx)
	if err != nil {
		t.Fatalf("generar API key de prueba: %v", err)
	}

	moduleRegistry := modules.NewRegistry()
	maintenanceModule := homemaintenance.New(database)
	moduleRegistry.Register(maintenanceModule)
	moduleRegistry.Register(homeworkrequest.New(database, maintenanceModule.Service(), t.TempDir(), homeworkrequest.UploadConfig{Secret: "demo-secret-demo-secret-demo-secret", TTL: homeworkrequest.DefaultUploadTTL}))
	moduleRegistry.Register(residential.New(database))
	moduleRegistry.Register(homedevice.New(database))

	autoInsuranceService := services.NewAutoServiceService(storage.NewAutoServiceStorage(database))
	autoInsuranceService.SetAutoStorage(storage.NewAutoStorage(database))
	autoInsuranceService.SetServiceStorage(serviceStorage)
	autoServiceHandlers := NewAutoServiceHandlers(autoInsuranceService)
	institutionHandlers := NewInstitutionHandlers(services.NewInstitutionService(storage.NewInstitutionStorage(database)), nil)
	autoRentalHandlers := NewAutoRentalHandlers(services.NewAutoRentalService(
		storage.NewAutoRentalStorage(database),
		storage.NewAutoStorage(database),
		currencyStorage,
	))
	autoInspectionService := services.NewAutoInspectionService(
		storage.NewAutoInspectionStorage(database),
		storage.NewAutoStorage(database),
		storage.NewInstitutionStorage(database),
		currencyStorage,
		services.NewAutoAttachmentService(storage.NewAutoAttachmentStorage(database), storage.NewAutoStorage(database), t.TempDir()),
	)
	autoInspectionHandlers := NewAutoInspectionHandlers(autoInspectionService)
	autoFuelLogService := services.NewAutoFuelLogService(
		storage.NewAutoFuelLogStorage(database),
		storage.NewAutoStorage(database),
		storage.NewInstitutionStorage(database),
		currencyStorage,
	)
	autoFuelLogHandlers := NewAutoFuelLogHandlers(autoFuelLogService)
	autoMileageLogHandlers := NewAutoMileageLogHandlers(services.NewAutoMileageLogService(
		storage.NewAutoMileageLogStorage(database),
		storage.NewAutoStorage(database),
	))

	debtService := services.NewDebtService(
		storage.NewDebtStorage(database),
		storage.NewDebtBillStorage(database),
		storage.NewInstitutionStorage(database),
		currencyStorage,
		t.TempDir(),
	)
	debtHandlers := NewDebtHandlers(debtService)

	// Pensión (SPEC-179): cadena real de registros y cierre de mes.
	mustExec("INSERT INTO children (first_name, last_name, birth_date) VALUES ('Hijo', 'Demo', '2015-05-01')")
	mustExec("INSERT INTO pension_categories (name, description, auto_generate) VALUES ('Colegio Demo', 'Educación', 0)")
	mustExec("INSERT INTO pension_categories (name, description, auto_generate) VALUES ('Transporte Demo', 'Transporte', 0)")
	closingStorage := storage.NewMonthClosingStorage(database)
	supportRecordHandlers := NewSupportRecordHandlers(
		services.NewSupportRecordService(
			storage.NewSupportRecordStorage(database),
			closingStorage,
			storage.NewChildStorage(database),
			storage.NewPensionCategoryStorage(database),
			t.TempDir(),
		),
		nil,
	)
	monthClosingHandlers := NewMonthClosingHandlers(services.NewMonthClosingService(closingStorage), nil)

	handler := &Handler{
		auto:           NewAutoHandlers(services.NewAutoService(storage.NewAutoStorage(database))),
		service:        serviceHandlers,
		bill:           billHandlers,
		home:           homeHandlers,
		institution:    institutionHandlers,
		autoService:    autoServiceHandlers,
		autoInspection: autoInspectionHandlers,
		autoFuelLog:    autoFuelLogHandlers,
		autoMileageLog: autoMileageLogHandlers,
		autoRental:     autoRentalHandlers,
		budget:         budgetHandlers,
		debt:           debtHandlers,
		supportRecord:  supportRecordHandlers,
		pensionFinance: NewPensionFinanceHandlers(services.NewPensionFinanceService(storage.NewPensionFinanceStorage(database))),
		monthClosing:   monthClosingHandlers,
		webhooks:       &WebhookHandlers{},
		apiKeys:        apiKeyService,
		moduleRegistry: moduleRegistry,
	}
	var sourceSeen atomic.Bool
	var debtPaySource atomic.Value
	var debtReferenceSource atomic.Value
	var debtPaidAtSource atomic.Value
	var transactionSource atomic.Value
	var pensionSource atomic.Value
	router := BuildRouter(handler, nil, t.TempDir())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-P40LA-Source") == "mcp" {
			sourceSeen.Store(true)
		}
		if strings.HasPrefix(r.URL.Path, "/api/pension/records") && r.Header.Get("X-P40LA-Source") == "mcp" {
			pensionSource.Store("mcp")
		}
		if (r.Method == http.MethodPut || r.Method == http.MethodDelete) &&
			strings.HasPrefix(r.URL.Path, "/api/budget/transactions/") {
			transactionSource.Store(r.Header.Get("X-P40LA-Source"))
		}
		if r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/api/debt-bills/") {
			if strings.HasSuffix(r.URL.Path, "/payment-reference") {
				debtReferenceSource.Store(r.Header.Get("X-P40LA-Source"))
			} else if strings.HasSuffix(r.URL.Path, "/paid-at") {
				debtPaidAtSource.Store(r.Header.Get("X-P40LA-Source"))
			} else if strings.HasSuffix(r.URL.Path, "/pay") {
				debtPaySource.Store(r.Header.Get("X-P40LA-Source"))
			}
		}
		router.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	client, err := mcpapi.New(config.Config{
		BaseURL: server.URL,
		APIKey:  apiKey,
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("crear cliente MCP: %v", err)
	}
	requestCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	service, err := client.GetService(requestCtx, 1)
	if err != nil {
		t.Fatalf("GetService: %v", err)
	}
	if service.Name != "Servicio Demo" || service.ID != 1 || service.Scope != "home" || service.HomeID == nil || *service.HomeID != 1 {
		t.Fatalf("servicio inesperado: %+v", service)
	}

	autoService, err := client.GetService(requestCtx, 2)
	if err != nil {
		t.Fatalf("GetService auto: %v", err)
	}
	if autoService.Scope != "auto" || autoService.HomeID != nil || autoService.AutoID == nil || *autoService.AutoID != 1 {
		t.Fatalf("servicio auto inesperado: %+v", autoService)
	}

	// CRUD de instituciones y servicios por MCP (SPEC-167, DELIV-MCP-CRUD).
	createdInstitution, err := client.CreateInstitution(requestCtx, mcpapi.InstitutionCreateRequest{
		Name: "Proveedor CRUD Demo", Scope: "both",
	})
	if err != nil {
		t.Fatalf("CreateInstitution: %v", err)
	}
	updatedInstitution, err := client.UpdateInstitution(requestCtx, createdInstitution.ID, mcpapi.InstitutionCreateRequest{
		Name: "Proveedor CRUD Demo", Scope: "auto",
	})
	if err != nil || updatedInstitution.Scope != "auto" {
		t.Fatalf("UpdateInstitution: %v %+v", err, updatedInstitution)
	}
	if err := client.DeleteInstitution(requestCtx, createdInstitution.ID); err != nil {
		t.Fatalf("DeleteInstitution: %v", err)
	}

	homeIDValue := int64(1)
	institutionIDValue := int64(1)
	createdService, err := client.CreateService(requestCtx, mcpapi.ServiceCreateRequest{
		Scope:         "home",
		HomeID:        &homeIDValue,
		Name:          "Servicio CRUD Demo",
		CurrencyID:    1,
		Frequency:     "monthly",
		Active:        false,
		IconKey:       "other",
		BillingType:   "variable",
		InstitutionID: &institutionIDValue,
	})
	if err != nil {
		t.Fatalf("CreateService CRUD: %v", err)
	}
	updatedService, err := client.UpdateService(requestCtx, createdService.ID, mcpapi.ServiceCreateRequest{
		Scope:         "home",
		HomeID:        &homeIDValue,
		Name:          "Servicio CRUD Demo Editado",
		CurrencyID:    1,
		Frequency:     "monthly",
		Active:        false,
		IconKey:       "other",
		BillingType:   "variable",
		InstitutionID: &institutionIDValue,
	})
	if err != nil || updatedService.Name != "Servicio CRUD Demo Editado" {
		t.Fatalf("UpdateService: %v %+v", err, updatedService)
	}
	if err := client.DeleteService(requestCtx, createdService.ID); err != nil {
		t.Fatalf("DeleteService: %v", err)
	}

	home, err := client.UpdateHome(requestCtx, 1, mcpapi.HomeUpdateRequest{
		Name:    "Casa Demo",
		Address: "Calle Demo 123",
		Usage:   "inhabited",
	})
	if err != nil {
		t.Fatalf("UpdateHome: %v", err)
	}
	if home.ID != 1 || home.Name != "Casa Demo" || home.Address != "Calle Demo 123" || home.Usage != "inhabited" {
		t.Fatalf("hogar inesperado: %+v", home)
	}

	// Residenciales y gastos comunes (SPEC-180): cadena real por MCP.
	name := "Residencial Demo"
	createdResidential, err := client.CreateResidential(requestCtx, mcpapi.ResidentialRequest{Name: &name})
	if err != nil {
		t.Fatalf("CreateResidential: %v", err)
	}
	residentials, err := client.ListResidentials(requestCtx, true, "demo")
	if err != nil || len(residentials) != 1 || residentials[0].ID != createdResidential.ID {
		t.Fatalf("ListResidentials: %v %+v", err, residentials)
	}
	homeWithResidential, err := client.UpdateHome(requestCtx, 1, mcpapi.HomeUpdateRequest{
		Name:          "Casa Demo",
		Address:       "Calle Demo 123",
		Usage:         "inhabited",
		ResidentialID: &createdResidential.ID,
	})
	if err != nil || homeWithResidential.ResidentialID == nil || *homeWithResidential.ResidentialID != createdResidential.ID {
		t.Fatalf("UpdateHome con residencial: %v %+v", err, homeWithResidential)
	}
	readHome, err := client.GetHome(requestCtx, 1)
	if err != nil || readHome.ResidentialName != "Residencial Demo" {
		t.Fatalf("GetHome con residencial: %v %+v", err, readHome)
	}

	concept := "Reparación de portón demo"
	kind := "maintenance"
	amount := 1000.0
	currencyID := int64(1)
	expenseDate := "2026-11-15"
	expensePaid := true
	createdExpense, err := client.CreateResidentialExpense(requestCtx, mcpapi.ResidentialExpenseRequest{
		ResidentialID: &createdResidential.ID,
		HomeID:        &homeIDValue,
		Concept:       &concept,
		Kind:          &kind,
		Amount:        &amount,
		CurrencyID:    &currencyID,
		ExpenseDate:   &expenseDate,
		Paid:          &expensePaid,
	})
	if err != nil {
		t.Fatalf("CreateResidentialExpense: %v", err)
	}
	if !createdExpense.Paid || createdExpense.PaidAt == "" || createdExpense.HomeName != "Casa Demo" {
		t.Fatalf("gasto común inesperado: %+v", createdExpense)
	}

	expenseList, err := client.ListResidentialExpenses(requestCtx, mcpapi.ResidentialExpenseFilter{
		ResidentialID: &createdResidential.ID,
		Year:          2026,
	})
	if err != nil || len(expenseList.Items) != 1 || len(expenseList.Totals.Paid) != 1 {
		t.Fatalf("ListResidentialExpenses: %v %+v", err, expenseList)
	}

	expenseUnpaid := false
	updatedExpense, err := client.UpdateResidentialExpense(requestCtx, createdExpense.ID, mcpapi.ResidentialExpenseRequest{Paid: &expenseUnpaid})
	if err != nil || updatedExpense.Paid {
		t.Fatalf("UpdateResidentialExpense: %v %+v", err, updatedExpense)
	}

	serviceWithResidential, err := client.CreateService(requestCtx, mcpapi.ServiceCreateRequest{
		Scope:         "home",
		HomeID:        &homeIDValue,
		ResidentialID: &createdResidential.ID,
		Name:          "Seguridad Demo",
		CurrencyID:    1,
		Frequency:     "monthly",
		Active:        false,
		IconKey:       "other",
		BillingType:   "variable",
	})
	if err != nil || serviceWithResidential.ResidentialID == nil {
		t.Fatalf("CreateService con residencial: %v %+v", err, serviceWithResidential)
	}
	if err := client.DeleteResidential(requestCtx, createdResidential.ID); err == nil {
		t.Fatal("DeleteResidential en uso debía fallar")
	}
	if err := client.DeleteResidentialExpense(requestCtx, createdExpense.ID); err != nil {
		t.Fatalf("DeleteResidentialExpense: %v", err)
	}
	if err := client.DeleteService(requestCtx, serviceWithResidential.ID); err != nil {
		t.Fatalf("DeleteService con residencial: %v", err)
	}
	tempHome, err := client.CreateHome(requestCtx, mcpapi.HomeCreateRequest{Name: "Casa Temporal Demo", Usage: "unused"})
	if err != nil {
		t.Fatalf("CreateHome temporal: %v", err)
	}
	if err := client.DeleteHome(requestCtx, tempHome.ID); err != nil {
		t.Fatalf("DeleteHome: %v", err)
	}
	noResidential, err := client.UpdateHome(requestCtx, 1, mcpapi.HomeUpdateRequest{
		Name:    "Casa Demo",
		Address: "Calle Demo 123",
		Usage:   "inhabited",
	})
	if err != nil || noResidential.ResidentialID != nil {
		t.Fatalf("UpdateHome sin residencial: %v %+v", err, noResidential)
	}
	if err := client.DeleteResidential(requestCtx, createdResidential.ID); err != nil {
		t.Fatalf("DeleteResidential: %v", err)
	}

	// Reportes de vivienda (SPEC-164/165): cadena real de las tools MCP.
	workRequest, err := client.CreateHomeWorkRequest(requestCtx, 1, mcpapi.HomeWorkRequestRequest{
		Title:       "Filtración demo",
		Description: "Gotea cuando llueve",
		Category:    "repair",
		Priority:    "high",
		ReportedAt:  "2026-03-10",
	})
	if err != nil {
		t.Fatalf("CreateHomeWorkRequest: %v", err)
	}
	if workRequest.Status != "reported" || workRequest.Title != "Filtración demo" || workRequest.AttachmentCount != 0 {
		t.Fatalf("reporte inesperado: %+v", workRequest)
	}

	workRequests, err := client.ListHomeWorkRequests(requestCtx, 1, mcpapi.HomeWorkRequestFilter{Status: "reported", Category: "repair"})
	if err != nil {
		t.Fatalf("ListHomeWorkRequests: %v", err)
	}
	if len(workRequests.Items) != 1 || workRequests.PendingCount != 1 || workRequests.Items[0].ID != workRequest.ID {
		t.Fatalf("listado de reportes inesperado: %+v", workRequests)
	}

	workRequestDetail, err := client.GetHomeWorkRequest(requestCtx, 1, workRequest.ID)
	if err != nil {
		t.Fatalf("GetHomeWorkRequest: %v", err)
	}
	if workRequestDetail.ID != workRequest.ID || workRequestDetail.Status != "reported" {
		t.Fatalf("detalle de reporte inesperado: %+v", workRequestDetail)
	}

	updatedWorkRequest, err := client.UpdateHomeWorkRequest(requestCtx, 1, workRequest.ID, mcpapi.HomeWorkRequestRequest{
		Title:       "Filtración revisada demo",
		Description: "Gotea cuando llueve",
		Category:    "other",
		Priority:    "low",
		ReportedAt:  "2026-03-10",
	})
	if err != nil {
		t.Fatalf("UpdateHomeWorkRequest: %v", err)
	}
	if updatedWorkRequest.Title != "Filtración revisada demo" || updatedWorkRequest.Category != "other" || updatedWorkRequest.Status != "reported" {
		t.Fatalf("edición de reporte inesperada: %+v", updatedWorkRequest)
	}

	convertedWorkRequest, err := client.ConvertHomeWorkRequest(requestCtx, 1, workRequest.ID, mcpapi.HomeWorkRequestConvertRequest{
		Kind: "preventive",
		Area: "roof",
	})
	if err != nil {
		t.Fatalf("ConvertHomeWorkRequest: %v", err)
	}
	if convertedWorkRequest.MaintenanceID == 0 || convertedWorkRequest.WorkRequest == nil || convertedWorkRequest.WorkRequest.Status != "converted" {
		t.Fatalf("conversión inesperada: %+v", convertedWorkRequest)
	}
	if convertedWorkRequest.WorkRequest.MaintenanceID == nil || *convertedWorkRequest.WorkRequest.MaintenanceID != convertedWorkRequest.MaintenanceID {
		t.Fatalf("maintenance_id no enlazado: %+v", convertedWorkRequest.WorkRequest)
	}

	convertedMaintenance, err := client.GetHomeMaintenance(requestCtx, 1, convertedWorkRequest.MaintenanceID)
	if err != nil {
		t.Fatalf("GetHomeMaintenance convertida: %v", err)
	}
	if convertedMaintenance.Kind != "preventive" || convertedMaintenance.Area != "roof" || convertedMaintenance.Description == "" {
		t.Fatalf("reparación convertida inesperada: %+v", convertedMaintenance)
	}
	if len(convertedMaintenance.Items) != 0 {
		t.Fatalf("la reparación convertida debería estar vacía: %+v", convertedMaintenance.Items)
	}

	if _, err := client.ConvertHomeWorkRequest(requestCtx, 1, workRequest.ID, mcpapi.HomeWorkRequestConvertRequest{}); err == nil {
		t.Fatal("la segunda conversión debería fallar")
	} else {
		var apiErr *mcpapi.APIError
		if !errors.As(err, &apiErr) || apiErr.Code != "already_converted" {
			t.Fatalf("segunda conversión = %v, want already_converted", err)
		}
	}

	secondWorkRequest, err := client.CreateHomeWorkRequest(requestCtx, 1, mcpapi.HomeWorkRequestRequest{
		Title:       "Agregar canaleta demo",
		Description: "Para el agua de lluvia",
		Category:    "improvement",
		Priority:    "normal",
		ReportedAt:  "2026-03-11",
	})
	if err != nil {
		t.Fatalf("CreateHomeWorkRequest segunda: %v", err)
	}
	dismissed, err := client.SetHomeWorkRequestStatus(requestCtx, 1, secondWorkRequest.ID, mcpapi.HomeWorkRequestStatusRequest{Status: "dismissed"})
	if err != nil {
		t.Fatalf("SetHomeWorkRequestStatus dismissed: %v", err)
	}
	if dismissed.Status != "dismissed" {
		t.Fatalf("estado descartado inesperado: %+v", dismissed)
	}
	reactivated, err := client.SetHomeWorkRequestStatus(requestCtx, 1, secondWorkRequest.ID, mcpapi.HomeWorkRequestStatusRequest{Status: "reported"})
	if err != nil {
		t.Fatalf("SetHomeWorkRequestStatus reported: %v", err)
	}
	if reactivated.Status != "reported" {
		t.Fatalf("estado reactivado inesperado: %+v", reactivated)
	}

	// SPEC-165 ampliación: idempotencia de alta, link de carga, multipart,
	// deduplicación, listado y borrado de evidencia por la cadena real.
	clientRequestID := "demo-contract-evidence-1"
	evidenceReport, err := client.CreateHomeWorkRequest(requestCtx, 1, mcpapi.HomeWorkRequestRequest{
		Title:           "Filtración demo con evidencia",
		Description:     "Gotea cuando llueve",
		Category:        "repair",
		Priority:        "high",
		ReportedAt:      "2026-03-15",
		ClientRequestID: &clientRequestID,
	})
	if err != nil {
		t.Fatalf("CreateHomeWorkRequest con client_request_id: %v", err)
	}
	duplicated, err := client.CreateHomeWorkRequest(requestCtx, 1, mcpapi.HomeWorkRequestRequest{
		Title:           "Filtración demo con evidencia",
		Description:     "Gotea cuando llueve",
		Category:        "repair",
		Priority:        "high",
		ReportedAt:      "2026-03-15",
		ClientRequestID: &clientRequestID,
	})
	if err != nil {
		t.Fatalf("segunda alta idempotente: %v", err)
	}
	if duplicated.ID != evidenceReport.ID || !duplicated.Deduplicated {
		t.Fatalf("alta idempotente = %+v / %+v", evidenceReport, duplicated)
	}

	uploadLink, err := client.CreateHomeWorkRequestUploadLink(requestCtx, 1, evidenceReport.ID,
		mcpapi.HomeWorkRequestUploadLinkRequest{Count: 3, TTLMinutes: 10})
	if err != nil {
		t.Fatalf("CreateHomeWorkRequestUploadLink: %v", err)
	}
	if uploadLink.Token == "" || uploadLink.Path != "/api/work-request-uploads" || uploadLink.MaxFiles != 3 {
		t.Fatalf("link inesperado: %+v", uploadLink)
	}

	var uploadBody bytes.Buffer
	uploadWriter := multipart.NewWriter(&uploadBody)
	for name, data := range map[string][]byte{
		"foto-demo.jpg":  append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, []byte("demo")...),
		"video-demo.mp4": append([]byte("\x00\x00\x00\x18ftypmp42"), []byte("demo")...),
	} {
		part, err := uploadWriter.CreateFormFile("file", name)
		if err != nil {
			t.Fatalf("parte multipart: %v", err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatalf("escribir parte: %v", err)
		}
	}
	if err := uploadWriter.Close(); err != nil {
		t.Fatalf("cerrar multipart: %v", err)
	}
	uploadRequest, err := http.NewRequestWithContext(requestCtx, http.MethodPost, server.URL+uploadLink.Path, &uploadBody)
	if err != nil {
		t.Fatalf("request de carga: %v", err)
	}
	uploadRequest.Header.Set("Content-Type", uploadWriter.FormDataContentType())
	uploadRequest.Header.Set("Authorization", "Bearer "+uploadLink.Token)
	uploadResponse, err := http.DefaultClient.Do(uploadRequest)
	if err != nil {
		t.Fatalf("carga multipart: %v", err)
	}
	defer uploadResponse.Body.Close()
	var uploadResult struct {
		Added           int `json:"added"`
		Duplicates      int `json:"duplicates"`
		Rejected        int `json:"rejected"`
		AttachmentCount int `json:"attachment_count"`
	}
	if err := json.NewDecoder(uploadResponse.Body).Decode(&uploadResult); err != nil {
		t.Fatalf("decodificar carga: %v", err)
	}
	if uploadResponse.StatusCode != http.StatusOK || uploadResult.Added != 2 ||
		uploadResult.Rejected != 0 || uploadResult.AttachmentCount != 2 {
		t.Fatalf("carga inesperada: status=%d %+v", uploadResponse.StatusCode, uploadResult)
	}

	evidenceDetail, err := client.GetHomeWorkRequest(requestCtx, 1, evidenceReport.ID)
	if err != nil {
		t.Fatalf("GetHomeWorkRequest con evidencia: %v", err)
	}
	if evidenceDetail.AttachmentCount != 2 || len(evidenceDetail.Attachments) != 2 {
		t.Fatalf("evidencia listada = %+v", evidenceDetail)
	}
	for _, attachment := range evidenceDetail.Attachments {
		if attachment.SHA256 == "" {
			t.Fatalf("adjunto sin sha256: %+v", attachment)
		}
	}
	detailJSON, _ := json.Marshal(evidenceDetail)
	if strings.Contains(string(detailJSON), uploadLink.Token) {
		t.Fatal("el token se filtró en el listado")
	}

	if err := client.DeleteHomeWorkRequestAttachment(requestCtx, 1, evidenceReport.ID, evidenceDetail.Attachments[0].ID); err != nil {
		t.Fatalf("DeleteHomeWorkRequestAttachment: %v", err)
	}
	evidenceDetail, err = client.GetHomeWorkRequest(requestCtx, 1, evidenceReport.ID)
	if err != nil || evidenceDetail.AttachmentCount != 1 {
		t.Fatalf("evidencia tras borrar: %v %+v", err, evidenceDetail)
	}

	if _, err := client.ConvertHomeWorkRequest(requestCtx, 1, evidenceReport.ID, mcpapi.HomeWorkRequestConvertRequest{}); err != nil {
		t.Fatalf("convertir reporte con evidencia: %v", err)
	}
	var evidenceAPIErr *mcpapi.APIError
	if _, err := client.CreateHomeWorkRequestUploadLink(requestCtx, 1, evidenceReport.ID,
		mcpapi.HomeWorkRequestUploadLinkRequest{Count: 1}); !errors.As(err, &evidenceAPIErr) || evidenceAPIErr.Code != "invalid_status" {
		t.Fatalf("upload-link sobre convertido = %v", err)
	}
	if err := client.DeleteHomeWorkRequestAttachment(requestCtx, 1, evidenceReport.ID, evidenceDetail.Attachments[0].ID); !errors.As(err, &evidenceAPIErr) || evidenceAPIErr.Code != "invalid_status" {
		t.Fatalf("borrado MCP sobre convertido = %v", err)
	}

	badTokenRequest, err := http.NewRequestWithContext(requestCtx, http.MethodPost, server.URL+"/api/work-request-uploads", nil)
	if err != nil {
		t.Fatalf("request token inválido: %v", err)
	}
	badTokenRequest.Header.Set("Authorization", "Bearer demo-token-invalido")
	badTokenResponse, err := http.DefaultClient.Do(badTokenRequest)
	if err != nil {
		t.Fatalf("token inválido: %v", err)
	}
	defer badTokenResponse.Body.Close()
	if badTokenResponse.StatusCode != http.StatusUnauthorized {
		t.Fatalf("token inválido status = %d", badTokenResponse.StatusCode)
	}
	if !sourceSeen.Load() {
		t.Fatal("no se observó X-P40LA-Source: mcp en la cadena real")
	}

	initialBills, err := client.ListBills(requestCtx, 1)
	if err != nil {
		t.Fatalf("ListBills inicial: %v", err)
	}
	if len(initialBills) != 0 {
		t.Fatalf("facturas iniciales = %d, quiero 0", len(initialBills))
	}

	// Servicio auto (SPEC-167): bills_list no rompe con home_id NULL.
	autoInitialBills, err := client.ListBills(requestCtx, 2)
	if err != nil {
		t.Fatalf("ListBills auto inicial: %v", err)
	}
	if len(autoInitialBills) != 0 {
		t.Fatalf("facturas auto iniciales = %d, quiero 0", len(autoInitialBills))
	}
	autoGenerated, err := client.GenerateBills(requestCtx, 2, mcpapi.GenerateRequest{
		From:   "2026-01",
		To:     "2026-02",
		DryRun: false,
	})
	if err != nil {
		t.Fatalf("GenerateBills auto: %v", err)
	}
	if autoGenerated.Created != 1 || autoGenerated.ServiceName != "Seguro Demo" {
		t.Fatalf("generación auto inesperada: %+v", autoGenerated)
	}
	autoPaid, err := client.PayBills(requestCtx, 2, mcpapi.PayRequest{
		Month:  "2026-01",
		DryRun: true,
	})
	if err != nil {
		t.Fatalf("PayBills auto dry-run: %v", err)
	}
	if !autoPaid.DryRun || len(autoPaid.Items) != 1 {
		t.Fatalf("pago auto inesperado: %+v", autoPaid)
	}

	available, err := client.ListAvailableServices(requestCtx, 1)
	if err != nil {
		t.Fatalf("ListAvailableServices: %v", err)
	}
	foundAuto := false
	for _, item := range available {
		if item.ID == 2 {
			foundAuto = true
		}
		if item.ID == 1 {
			t.Fatalf("un servicio de casa no debe ofrecerse como seguro de auto: %+v", item)
		}
	}
	if !foundAuto {
		t.Fatalf("el servicio auto no apareció en available-services: %+v", available)
	}
	insurance, err := client.CreateInsurance(requestCtx, 1, mcpapi.InsuranceRequest{
		ServiceID:     2,
		CoverageType:  "full_cover",
		PolicyNumber:  "POL-DEMO-001",
		InsurerNumber: "ASE-DEMO-001",
	})
	if err != nil {
		t.Fatalf("CreateInsurance: %v", err)
	}
	if insurance.ServiceID != 2 || insurance.CoverageType != "full_cover" {
		t.Fatalf("seguro inesperado: %+v", insurance)
	}

	// Alquileres diarios y resumen financiero por auto (SPEC-167 ampliación).
	auto, err := client.GetAuto(requestCtx, 1)
	if err != nil {
		t.Fatalf("GetAuto: %v", err)
	}
	if auto.FuelType != "diesel" {
		t.Fatalf("fuel_type del auto: %q", auto.FuelType)
	}

	var gasStationID int64
	if err := database.QueryRowContext(ctx, "SELECT id FROM institutions WHERE name = 'Gasolinera Demo'").Scan(&gasStationID); err != nil {
		t.Fatalf("gas station id: %v", err)
	}
	fuelLog, err := client.CreateFuelLog(requestCtx, 1, mcpapi.AutoFuelLogRequest{
		FilledOn: "2026-11-15", Quantity: 40, Unit: "liters", Amount: 45.5,
		CurrencyID: 1, InstitutionID: gasStationID,
	})
	if err != nil {
		t.Fatalf("CreateFuelLog: %v", err)
	}
	if fuelLog.FuelType != "diesel" || fuelLog.InstitutionName != "Gasolinera Demo" {
		t.Fatalf("carga inesperada: %+v", fuelLog)
	}
	fuelLogs, err := client.ListFuelLogs(requestCtx, 1)
	if err != nil || len(fuelLogs) != 1 || fuelLogs[0].ID != fuelLog.ID {
		t.Fatalf("ListFuelLogs: %v %+v", err, fuelLogs)
	}
	updatedFuelLog, err := client.UpdateFuelLog(requestCtx, 1, fuelLog.ID, mcpapi.AutoFuelLogRequest{Amount: 50})
	if err != nil || updatedFuelLog.Amount != 50 {
		t.Fatalf("UpdateFuelLog: %v %+v", err, updatedFuelLog)
	}
	if err := client.DeleteFuelLog(requestCtx, 1, fuelLog.ID); err != nil {
		t.Fatalf("DeleteFuelLog: %v", err)
	}

	// Kilometraje y nivel de combustible (SPEC-192).
	fuelLevel := 4.5
	mileageNote := "Demo: cambio de aceite"
	mileageLog, err := client.CreateMileageLog(requestCtx, 1, mcpapi.AutoMileageLogRequest{
		Mileage: 15200, RecordedAt: "2026-12-20T09:30", FuelLevel: &fuelLevel, Note: &mileageNote,
	})
	if err != nil {
		t.Fatalf("CreateMileageLog: %v", err)
	}
	if mileageLog.FuelLevel == nil || *mileageLog.FuelLevel != 4.5 || mileageLog.FuelPercent == nil || *mileageLog.FuelPercent != 56.25 ||
		mileageLog.Note == nil || *mileageLog.Note != mileageNote {
		t.Fatalf("registro de kilometraje inesperado: %+v", mileageLog)
	}
	mileageLogs, err := client.ListMileageLogs(requestCtx, 1)
	if err != nil || len(mileageLogs) != 1 || mileageLogs[0].ID != mileageLog.ID {
		t.Fatalf("ListMileageLogs: %v %+v", err, mileageLogs)
	}
	if _, err := client.CreateMileageLog(requestCtx, 1, mcpapi.AutoMileageLogRequest{
		Mileage: 15100, RecordedAt: "2026-12-21T09:30",
	}); err == nil {
		t.Fatal("se esperaba mileage_out_of_order")
	}
	updatedLevel := 4.0
	updatedMileage, err := client.UpdateMileageLog(requestCtx, 1, mileageLog.ID, mcpapi.AutoMileageLogRequest{FuelLevel: &updatedLevel, Note: &mileageNote})
	if err != nil || updatedMileage.FuelPercent == nil || *updatedMileage.FuelPercent != 50 ||
		updatedMileage.Note == nil || *updatedMileage.Note != mileageNote {
		t.Fatalf("UpdateMileageLog: %v %+v", err, updatedMileage)
	}
	emptyNote := ""
	clearedMileage, err := client.UpdateMileageLog(requestCtx, 1, mileageLog.ID, mcpapi.AutoMileageLogRequest{Note: &emptyNote})
	if err != nil || clearedMileage.Note != nil {
		t.Fatalf("UpdateMileageLog limpiar note: %v %+v", err, clearedMileage)
	}
	if err := client.DeleteMileageLog(requestCtx, 1, mileageLog.ID); err != nil {
		t.Fatalf("DeleteMileageLog: %v", err)
	}

	rental, err := client.CreateAutoRental(requestCtx, 1, mcpapi.AutoRentalRequest{
		StartDate:   "2026-01-30",
		EndDate:     "2026-02-02",
		DailyAmount: 100,
		CurrencyID:  1,
		Status:      "paid",
		Tenant:      "Cliente Demo",
	})
	if err != nil {
		t.Fatalf("CreateAutoRental: %v", err)
	}
	if rental.Days != 4 || rental.Total != 400 {
		t.Fatalf("alquiler inesperado: %+v", rental)
	}
	rentals, err := client.ListAutoRentals(requestCtx, 1)
	if err != nil || len(rentals) != 1 || rentals[0].ID != rental.ID {
		t.Fatalf("ListAutoRentals: %v %+v", err, rentals)
	}
	updatedRental, err := client.UpdateAutoRental(requestCtx, 1, rental.ID, mcpapi.AutoRentalRequest{
		StartDate:   "2026-01-30",
		EndDate:     "2026-02-02",
		DailyAmount: 150,
		CurrencyID:  1,
		Status:      "paid",
		Tenant:      "Cliente Demo",
	})
	if err != nil || updatedRental.Total != 600 {
		t.Fatalf("UpdateAutoRental: %v %+v", err, updatedRental)
	}
	finance, err := client.GetAutoFinanceSummary(requestCtx, 2026, 1)
	if err != nil {
		t.Fatalf("GetAutoFinanceSummary: %v", err)
	}
	foundFinance := false
	for _, row := range finance.Autos {
		if row.AutoID == 1 && len(row.Income) == 1 && row.Income[0].Amount == 300 {
			foundFinance = true
		}
	}
	if !foundFinance {
		t.Fatalf("resumen financiero inesperado: %+v", finance.Autos)
	}
	if err := client.DeleteAutoRental(requestCtx, 1, rental.ID); err != nil {
		t.Fatalf("DeleteAutoRental: %v", err)
	}

	// Borrado de vehículos con dependencias y con clasificación (SPEC-191).
	if err := client.DeleteAuto(requestCtx, 1); err == nil {
		t.Fatal("borrar un auto con pólizas debe fallar")
	} else {
		var apiErr *mcpapi.APIError
		if !errors.As(err, &apiErr) || apiErr.Code != "auto_has_dependencies" {
			t.Fatalf("esperado auto_has_dependencies, got %v", err)
		}
	}
	temporary, err := client.CreateAuto(requestCtx, mcpapi.AutoRequest{
		Year: 2024, Brand: "Marca Demo", Model: "Bici Demo", Color: "blue", VehicleType: "bicycle", Icon: "bicycle",
	})
	if err != nil {
		t.Fatalf("CreateAuto bici: %v", err)
	}
	if temporary.VehicleType != "bicycle" {
		t.Fatalf("vehicle_type esperado bicycle, got %q", temporary.VehicleType)
	}
	if err := client.DeleteAuto(requestCtx, temporary.ID); err != nil {
		t.Fatalf("DeleteAuto bici: %v", err)
	}
	if err := client.DeleteAuto(requestCtx, temporary.ID); err == nil {
		t.Fatal("el segundo DeleteAuto debe devolver not_found")
	} else {
		var apiErr *mcpapi.APIError
		if !errors.As(err, &apiErr) || apiErr.Code != "not_found" {
			t.Fatalf("esperado not_found, got %v", err)
		}
	}

	// service-bills incluye el destino auto y projection no rompe con home_id NULL.
	detailReq, err := http.NewRequestWithContext(requestCtx, http.MethodGet, server.URL+"/api/service-bills?year=2026&month=1", nil)
	if err != nil {
		t.Fatal(err)
	}
	detailReq.Header.Set("Authorization", "Bearer "+apiKey)
	detailResp, err := http.DefaultClient.Do(detailReq)
	if err != nil {
		t.Fatalf("service-bills: %v", err)
	}
	defer detailResp.Body.Close()
	if detailResp.StatusCode != http.StatusOK {
		t.Fatalf("service-bills status = %d", detailResp.StatusCode)
	}
	var serviceBills []struct {
		ServiceID   int64  `json:"service_id"`
		HomeID      *int64 `json:"home_id"`
		TargetType  string `json:"target_type"`
		TargetLabel string `json:"target_label"`
	}
	if err := json.NewDecoder(detailResp.Body).Decode(&serviceBills); err != nil {
		t.Fatal(err)
	}
	if len(serviceBills) != 1 || serviceBills[0].ServiceID != 2 || serviceBills[0].HomeID != nil ||
		serviceBills[0].TargetType != "auto" || serviceBills[0].TargetLabel != "Toyota Demo Hilux Demo (DEMO-001)" {
		t.Fatalf("service-bills auto inesperado: %+v", serviceBills)
	}

	projectionReq, err := http.NewRequestWithContext(requestCtx, http.MethodGet, server.URL+"/api/service-bills/projection?from=2026-01&months=2", nil)
	if err != nil {
		t.Fatal(err)
	}
	projectionReq.Header.Set("Authorization", "Bearer "+apiKey)
	projectionResp, err := http.DefaultClient.Do(projectionReq)
	if err != nil {
		t.Fatalf("projection: %v", err)
	}
	defer projectionResp.Body.Close()
	if projectionResp.StatusCode != http.StatusOK {
		t.Fatalf("projection status = %d", projectionResp.StatusCode)
	}

	generated, err := client.GenerateBills(requestCtx, 1, mcpapi.GenerateRequest{
		From:   "2026-01",
		To:     "2026-02",
		DryRun: false,
	})
	if err != nil {
		t.Fatalf("GenerateBills: %v", err)
	}
	if generated.Created != 2 || len(generated.Items) != 2 {
		t.Fatalf("generación inesperada: %+v", generated)
	}
	if generated.ServiceName != "Servicio Demo" {
		t.Fatalf("service_name = %q", generated.ServiceName)
	}

	bills, err := client.ListBills(requestCtx, 1)
	if err != nil {
		t.Fatalf("ListBills posterior: %v", err)
	}
	if len(bills) != 2 {
		t.Fatalf("facturas = %d, quiero 2", len(bills))
	}
	for _, bill := range bills {
		if bill.ServiceID != 1 || bill.Status != "pending" {
			t.Fatalf("factura inesperada: %+v", bill)
		}
	}

	paid, err := client.PayBills(requestCtx, 1, mcpapi.PayRequest{
		Month:  "2026-01",
		DryRun: true,
	})
	if err != nil {
		t.Fatalf("PayBills dry-run: %v", err)
	}
	if !paid.DryRun || paid.Selector != "month" || len(paid.Items) != 1 {
		t.Fatalf("pago dry-run inesperado: %+v", paid)
	}

	maintenance, err := client.CreateHomeMaintenance(requestCtx, 1, mcpapi.HomeMaintenanceRequest{
		PerformedAt: "2026-03-10",
		Kind:        "corrective",
		Area:        "plumbing",
		Description: "Reparación demo",
		Item: &mcpapi.HomeMaintenanceItemRequest{
			ItemType: "labor", Description: "Mano de obra demo", Amount: 50, CurrencyID: 1,
		},
	})
	if err != nil {
		t.Fatalf("CreateHomeMaintenance: %v", err)
	}
	if maintenance.ID == 0 || len(maintenance.Items) != 1 {
		t.Fatalf("mantenimiento inesperado: %+v", maintenance)
	}
	createdItem := maintenance.Items[0]
	if createdItem.ItemType != "labor" || createdItem.Quantity != 1 || createdItem.Unit != "unit" || createdItem.CurrencyID != 1 {
		t.Fatalf("línea inesperada: %+v", createdItem)
	}

	list, err := client.ListHomeMaintenances(requestCtx, 1, mcpapi.HomeMaintenanceFilter{
		Date: "2026-03-10", ItemType: "labor", Query: "demo", IncludeItems: true,
	})
	if err != nil {
		t.Fatalf("ListHomeMaintenances: %v", err)
	}
	if len(list.Items) != 1 || len(list.Items[0].Items) != 1 || list.Truncated {
		t.Fatalf("listado inesperado: %+v", list)
	}
	if len(list.TotalsByCurrency) != 1 || list.TotalsByCurrency[0].LaborCost != 50 {
		t.Fatalf("totales inesperados: %+v", list.TotalsByCurrency)
	}

	detail, err := client.GetHomeMaintenance(requestCtx, 1, maintenance.ID)
	if err != nil {
		t.Fatalf("GetHomeMaintenance: %v", err)
	}
	if len(detail.Items) != 1 || detail.Items[0].ID != createdItem.ID {
		t.Fatalf("detalle inesperado: %+v", detail)
	}

	supplies, err := client.CreateHomeMaintenanceItem(requestCtx, 1, maintenance.ID, mcpapi.HomeMaintenanceItemRequest{
		ItemType: "supplies", Description: "Insumo demo", Quantity: 2, Unit: "kg", Amount: 30, CurrencyID: 1,
	})
	if err != nil {
		t.Fatalf("CreateHomeMaintenanceItem: %v", err)
	}
	if supplies.ItemType != "supplies" || supplies.Quantity != 2 || supplies.Unit != "kg" {
		t.Fatalf("insumo inesperado: %+v", supplies)
	}

	list, err = client.ListHomeMaintenances(requestCtx, 1, mcpapi.HomeMaintenanceFilter{
		Date: "2026-03-10", ItemType: "supplies", IncludeItems: true,
	})
	if err != nil {
		t.Fatalf("ListHomeMaintenances supplies: %v", err)
	}
	if len(list.Items) != 1 || len(list.Items[0].Items) != 2 {
		t.Fatalf("listado con insumos inesperado: %+v", list)
	}
	if len(list.TotalsByCurrency) != 1 || list.TotalsByCurrency[0].LaborCost != 50 || list.TotalsByCurrency[0].SuppliesCost != 30 {
		t.Fatalf("totales con insumos inesperados: %+v", list.TotalsByCurrency)
	}

	empty, err := client.CreateHomeMaintenance(requestCtx, 1, mcpapi.HomeMaintenanceRequest{
		PerformedAt: "2026-03-12", Kind: "preventive", Area: "roof", Description: "Revisión demo de techo",
	})
	if err != nil {
		t.Fatalf("CreateHomeMaintenance sin líneas: %v", err)
	}
	if empty.ID == 0 || len(empty.Items) != 0 {
		t.Fatalf("reparación vacía inesperada: %+v", empty)
	}

	target, err := client.CreateHomeMaintenance(requestCtx, 1, mcpapi.HomeMaintenanceRequest{
		PerformedAt: "2026-03-11", Kind: "corrective", Area: "plumbing", Description: "Reparación demo destino",
	})
	if err != nil {
		t.Fatalf("CreateHomeMaintenance destino: %v", err)
	}
	moved, err := client.MoveHomeMaintenanceItems(requestCtx, 1, maintenance.ID, mcpapi.HomeMaintenanceMoveRequest{
		ItemIDs:             []int64{createdItem.ID, supplies.ID},
		TargetMaintenanceID: &target.ID,
	})
	if err != nil {
		t.Fatalf("MoveHomeMaintenanceItems: %v", err)
	}
	if moved.MovedCount != 2 || moved.SourceMaintenanceID != maintenance.ID || moved.TargetMaintenanceID != target.ID {
		t.Fatalf("movimiento inesperado: %+v", moved)
	}
	if moved.SourceItemCount != 0 || moved.SourceDeleted || moved.TargetCreated {
		t.Fatalf("estado del movimiento inesperado: %+v", moved)
	}
	if len(moved.MovedItems) != 2 {
		t.Fatalf("líneas movidas = %d, quiero 2", len(moved.MovedItems))
	}
	for _, item := range moved.MovedItems {
		if item.MaintenanceID != target.ID {
			t.Fatalf("línea no movida: %+v", item)
		}
	}

	sourceDetail, err := client.GetHomeMaintenance(requestCtx, 1, maintenance.ID)
	if err != nil {
		t.Fatalf("GetHomeMaintenance origen: %v", err)
	}
	if len(sourceDetail.Items) != 0 {
		t.Fatalf("el origen conserva líneas: %+v", sourceDetail.Items)
	}
	targetDetail, err := client.GetHomeMaintenance(requestCtx, 1, target.ID)
	if err != nil {
		t.Fatalf("GetHomeMaintenance destino: %v", err)
	}
	if len(targetDetail.Items) != 2 {
		t.Fatalf("el destino tiene %d líneas, quiero 2", len(targetDetail.Items))
	}
	if len(targetDetail.TotalsByCurrency) != 1 || targetDetail.TotalsByCurrency[0].Total != 80 {
		t.Fatalf("totales del destino inesperados: %+v", targetDetail.TotalsByCurrency)
	}

	emptyItem, err := client.CreateHomeMaintenanceItem(requestCtx, 1, empty.ID, mcpapi.HomeMaintenanceItemRequest{
		ItemType: "labor", Description: "Mano de obra demo", Amount: 10, CurrencyID: 1,
	})
	if err != nil {
		t.Fatalf("CreateHomeMaintenanceItem en reparación vacía: %v", err)
	}
	createdTarget, err := client.MoveHomeMaintenanceItems(requestCtx, 1, empty.ID, mcpapi.HomeMaintenanceMoveRequest{
		ItemIDs: []int64{emptyItem.ID},
		Target: &mcpapi.HomeMaintenanceTargetRequest{
			PerformedAt: "2026-03-13", Kind: "corrective", Area: "other", Description: "Reparación demo creada al mover",
		},
		DeleteSourceIfEmpty: true,
	})
	if err != nil {
		t.Fatalf("MoveHomeMaintenanceItems con destino nuevo: %v", err)
	}
	if !createdTarget.TargetCreated || !createdTarget.SourceDeleted || createdTarget.Target == nil {
		t.Fatalf("destino nuevo inesperado: %+v", createdTarget)
	}

	_, err = client.CreateHomeMaintenance(requestCtx, 1, mcpapi.HomeMaintenanceRequest{
		PerformedAt: "2026-03-11", Kind: "corrective", Area: "other", Description: "Reparación demo",
		Item: &mcpapi.HomeMaintenanceItemRequest{
			ItemType: "labor", Description: "Mano de obra demo", Amount: 10, CurrencyID: 999999,
		},
	})
	var apiErr *mcpapi.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "currency_not_found" {
		t.Fatalf("esperaba currency_not_found: %v", err)
	}

	_, err = client.CreateHomeMaintenance(requestCtx, 1, mcpapi.HomeMaintenanceRequest{
		PerformedAt: "2999-01-01", Kind: "corrective", Area: "other", Description: "Reparación demo",
		Item: &mcpapi.HomeMaintenanceItemRequest{
			ItemType: "labor", Description: "Mano de obra demo", Amount: 10, CurrencyID: 1,
		},
	})
	if !errors.As(err, &apiErr) || apiErr.Code != "future_date" {
		t.Fatalf("esperaba future_date: %v", err)
	}

	editDemo, err := client.CreateHomeMaintenance(requestCtx, 1, mcpapi.HomeMaintenanceRequest{
		PerformedAt: "2026-03-14", Kind: "corrective", Area: "other", Description: "Reparación demo para editar",
	})
	if err != nil {
		t.Fatalf("CreateHomeMaintenance para editar: %v", err)
	}
	updatedDemo, err := client.UpdateHomeMaintenance(requestCtx, 1, editDemo.ID, mcpapi.HomeMaintenanceUpdateRequest{
		PerformedAt: "2026-03-14",
		Kind:        "corrective",
		Area:        "paint",
		Description: "Reparación demo de pintura",
	})
	if err != nil {
		t.Fatalf("UpdateHomeMaintenance: %v", err)
	}
	if updatedDemo.Area != "paint" || updatedDemo.Description != "Reparación demo de pintura" {
		t.Fatalf("cabecera editada inesperada: %+v", updatedDemo)
	}

	editLabor, err := client.CreateHomeMaintenanceItem(requestCtx, 1, editDemo.ID, mcpapi.HomeMaintenanceItemRequest{
		ItemType: "labor", Description: "Mano de obra demo", Amount: 50, CurrencyID: 1,
	})
	if err != nil {
		t.Fatalf("CreateHomeMaintenanceItem labor para editar: %v", err)
	}
	editSupplies, err := client.CreateHomeMaintenanceItem(requestCtx, 1, editDemo.ID, mcpapi.HomeMaintenanceItemRequest{
		ItemType: "supplies", Description: "Insumo demo", Quantity: 1, Unit: "unit", Amount: 30, CurrencyID: 1,
	})
	if err != nil {
		t.Fatalf("CreateHomeMaintenanceItem supplies para editar: %v", err)
	}
	updatedLabor, err := client.UpdateHomeMaintenanceItem(requestCtx, 1, editDemo.ID, editLabor.ID, mcpapi.HomeMaintenanceItemRequest{
		ItemType: "labor", Description: "Mano de obra demo", Quantity: 1, Unit: "unit", Amount: 75, CurrencyID: 1,
	})
	if err != nil {
		t.Fatalf("UpdateHomeMaintenanceItem: %v", err)
	}
	if updatedLabor.Amount != 75 || updatedLabor.Quantity != 1 || updatedLabor.Unit != "unit" {
		t.Fatalf("línea editada inesperada: %+v", updatedLabor)
	}
	editDetail, err := client.GetHomeMaintenance(requestCtx, 1, editDemo.ID)
	if err != nil {
		t.Fatalf("GetHomeMaintenance para editar: %v", err)
	}
	if len(editDetail.TotalsByCurrency) != 1 ||
		editDetail.TotalsByCurrency[0].LaborCost != 75 ||
		editDetail.TotalsByCurrency[0].SuppliesCost != 30 ||
		editDetail.TotalsByCurrency[0].Total != 105 {
		t.Fatalf("totales tras editar inesperados: %+v", editDetail.TotalsByCurrency)
	}

	if err := client.DeleteHomeMaintenanceItem(requestCtx, 1, editDemo.ID, editSupplies.ID); err != nil {
		t.Fatalf("DeleteHomeMaintenanceItem: %v", err)
	}
	editDetail, err = client.GetHomeMaintenance(requestCtx, 1, editDemo.ID)
	if err != nil {
		t.Fatalf("GetHomeMaintenance tras borrar: %v", err)
	}
	if len(editDetail.Items) != 1 || len(editDetail.TotalsByCurrency) != 1 || editDetail.TotalsByCurrency[0].Total != 75 {
		t.Fatalf("detalle tras borrar inesperado: %+v", editDetail)
	}

	_, err = client.UpdateHomeMaintenanceItem(requestCtx, 1, editDemo.ID, editLabor.ID, mcpapi.HomeMaintenanceItemRequest{
		ItemType: "labor", Description: "Mano de obra demo", Quantity: 1, Unit: "unit", Amount: -1, CurrencyID: 1,
	})
	if !errors.As(err, &apiErr) || apiErr.Code != "invalid_amount" {
		t.Fatalf("esperaba invalid_amount: %v", err)
	}

	var source string
	if err := database.QueryRowContext(ctx,
		"SELECT source FROM bill_history WHERE action = 'created' ORDER BY id DESC LIMIT 1",
	).Scan(&source); err != nil {
		t.Fatalf("leer bill_history.source: %v", err)
	}
	if source != "mcp" {
		t.Fatalf("source = %q, quiero mcp", source)
	}

	// Cuotas de deuda (SPEC-177): listado y pago por la cadena real API key →
	// router → handler → servicio → storage → JSON, con datos sintéticos.
	mustExec("INSERT INTO institutions (name) VALUES ('Banco Demo')")
	var debtBankID int64
	if err := database.QueryRowContext(ctx, "SELECT id FROM institutions WHERE name = 'Banco Demo'").Scan(&debtBankID); err != nil {
		t.Fatalf("leer institución de deuda: %v", err)
	}
	debt, err := debtService.Create(requestCtx, &models.Debt{
		InstitutionID:     debtBankID,
		Identifier:        "D-DEMO-177",
		Description:       "Deuda Demo",
		Total:             200,
		Principal:         200,
		CurrencyID:        1,
		InstallmentsTotal: 2,
		InstallmentAmount: 100,
		PaymentDay:        5,
		StartDate:         "2025-01-01",
		Status:            services.DebtStatusActive,
	})
	if err != nil {
		t.Fatalf("crear deuda sintética: %v", err)
	}

	var debtBills []mcpapi.DebtBillPayResult
	if err := client.ReadJSON(requestCtx, fmt.Sprintf("/api/debts/%d/bills", debt.ID), &debtBills); err != nil {
		t.Fatalf("listar cuotas de deuda: %v", err)
	}
	if len(debtBills) != 2 {
		t.Fatalf("cuotas de deuda = %d, quiero 2", len(debtBills))
	}
	firstBill := debtBills[0]
	if firstBill.DebtID != debt.ID || firstBill.DebtDescription != "Deuda Demo" ||
		firstBill.InstitutionName != "Banco Demo" || firstBill.CurrencyCode != "NIO" ||
		firstBill.Status != "pending" || firstBill.DueDate == "" {
		t.Fatalf("cuota de deuda inesperada: %+v", firstBill)
	}

	paidDebtBill, err := client.PayDebtBill(requestCtx, firstBill.ID, mcpapi.DebtBillPayRequest{
		PaidAt:           "2025-01-05",
		PaymentReference: "demo-reference-001",
	})
	if err != nil {
		t.Fatalf("PayDebtBill: %v", err)
	}
	if paidDebtBill.ID != firstBill.ID || paidDebtBill.DebtID != debt.ID || paidDebtBill.Status != "paid" ||
		paidDebtBill.PaidAt == nil || paidDebtBill.PaymentReference != "demo-reference-001" ||
		paidDebtBill.DebtDescription != "Deuda Demo" || paidDebtBill.CurrencyCode != "NIO" ||
		paidDebtBill.InstitutionName != "Banco Demo" || paidDebtBill.InstallmentNumber != firstBill.InstallmentNumber {
		t.Fatalf("pago de cuota inesperado: %+v", paidDebtBill)
	}
	if paidSource, _ := debtPaySource.Load().(string); paidSource != "mcp" {
		t.Fatalf("PUT de deuda sin X-P40LA-Source=mcp: %q", paidSource)
	}

	var debtErr *mcpapi.APIError
	if _, err := client.PayDebtBill(requestCtx, firstBill.ID, mcpapi.DebtBillPayRequest{PaidAt: "2025-01-06"}); !errors.As(err, &debtErr) || debtErr.Code != "already_paid" {
		t.Fatalf("segundo pago de cuota = %v, quiero already_paid", err)
	}

	var storedStatus string
	if err := database.QueryRowContext(ctx, "SELECT status FROM debt_bills WHERE id = ?", firstBill.ID).Scan(&storedStatus); err != nil {
		t.Fatalf("leer estado de la cuota: %v", err)
	}
	if storedStatus != "paid" {
		t.Fatalf("estado persistido = %q, quiero paid", storedStatus)
	}

	// Edición de la referencia de pago de la cuota pagada (SPEC-178), por la
	// misma cadena real API key → router → handler → servicio → storage → JSON.
	referenceBill, err := client.UpdateDebtBillPaymentReference(requestCtx, firstBill.ID,
		mcpapi.DebtBillPaymentReferenceRequest{PaymentReference: "demo-reference-002"})
	if err != nil {
		t.Fatalf("UpdateDebtBillPaymentReference: %v", err)
	}
	if referenceBill.ID != firstBill.ID || referenceBill.DebtID != debt.ID ||
		referenceBill.Status != "paid" || referenceBill.PaymentReference != "demo-reference-002" {
		t.Fatalf("edición de referencia inesperada: %+v", referenceBill)
	}
	if referenceBill.PaidAt == nil || paidDebtBill.PaidAt == nil || !referenceBill.PaidAt.Equal(*paidDebtBill.PaidAt) {
		t.Fatalf("paid_at cambió al editar la referencia: antes %v, después %v", paidDebtBill.PaidAt, referenceBill.PaidAt)
	}
	if referenceBill.Amount != paidDebtBill.Amount || referenceBill.DueDate != paidDebtBill.DueDate {
		t.Fatalf("monto o vencimiento cambiaron: antes %+v, después %+v", paidDebtBill, referenceBill)
	}
	if referenceSource, _ := debtReferenceSource.Load().(string); referenceSource != "mcp" {
		t.Fatalf("PUT de referencia sin X-P40LA-Source=mcp: %q", referenceSource)
	}

	var storedReference, storedPaidStatus string
	var storedPaidAt sql.NullTime
	if err := database.QueryRowContext(ctx,
		"SELECT payment_reference, status, paid_at FROM debt_bills WHERE id = ?", firstBill.ID,
	).Scan(&storedReference, &storedPaidStatus, &storedPaidAt); err != nil {
		t.Fatalf("leer referencia persistida: %v", err)
	}
	if storedReference != "demo-reference-002" || storedPaidStatus != "paid" || !storedPaidAt.Valid {
		t.Fatalf("persistencia inesperada: reference=%q status=%q paid_at=%v", storedReference, storedPaidStatus, storedPaidAt)
	}

	if _, err := client.UpdateDebtBillPaymentReference(requestCtx, debtBills[1].ID,
		mcpapi.DebtBillPaymentReferenceRequest{PaymentReference: "demo-reference-003"}); !errors.As(err, &debtErr) || debtErr.Code != "bill_not_paid" {
		t.Fatalf("editar cuota pendiente = %v, quiero bill_not_paid", err)
	}

	// Corrección de la fecha de pago de la cuota pagada (SPEC-185), por la misma
	// cadena real API key → router → handler → servicio → storage → JSON.
	paidAtBill, err := client.UpdateDebtBillPaidAt(requestCtx, firstBill.ID,
		mcpapi.DebtBillPaidAtRequest{PaidAt: "2025-01-10"})
	if err != nil {
		t.Fatalf("UpdateDebtBillPaidAt: %v", err)
	}
	if paidAtBill.ID != firstBill.ID || paidAtBill.DebtID != debt.ID || paidAtBill.Status != "paid" {
		t.Fatalf("corrección de fecha inesperada: %+v", paidAtBill)
	}
	if paidAtBill.PaidAt == nil || paidAtBill.PaidAt.Format("2006-01-02") != "2025-01-10" {
		t.Fatalf("paid_at = %v, quiero 2025-01-10", paidAtBill.PaidAt)
	}
	if paidAtBill.PaymentReference != "demo-reference-002" {
		t.Fatalf("la referencia cambió al corregir la fecha: %q", paidAtBill.PaymentReference)
	}
	if paidAtBill.Amount != paidDebtBill.Amount || paidAtBill.DueDate != paidDebtBill.DueDate {
		t.Fatalf("monto o vencimiento cambiaron: antes %+v, después %+v", paidDebtBill, paidAtBill)
	}
	if paidAtSource, _ := debtPaidAtSource.Load().(string); paidAtSource != "mcp" {
		t.Fatalf("PUT de fecha sin X-P40LA-Source=mcp: %q", paidAtSource)
	}

	var storedPaidAtDate string
	if err := database.QueryRowContext(ctx,
		"SELECT substr(paid_at, 1, 10) FROM debt_bills WHERE id = ?", firstBill.ID,
	).Scan(&storedPaidAtDate); err != nil {
		t.Fatalf("leer fecha de pago persistida: %v", err)
	}
	if storedPaidAtDate != "2025-01-10" {
		t.Fatalf("fecha persistida = %q, quiero 2025-01-10", storedPaidAtDate)
	}
	if _, err := client.UpdateDebtBillPaidAt(requestCtx, debtBills[1].ID,
		mcpapi.DebtBillPaidAtRequest{PaidAt: "2025-01-10"}); !errors.As(err, &debtErr) || debtErr.Code != "bill_not_paid" {
		t.Fatalf("corregir fecha de cuota pendiente = %v, quiero bill_not_paid", err)
	}

	// Presupuesto (SPEC-163): categorías, cuentas, transacciones y vista mensual.
	groups, err := client.ListCategoryGroups(requestCtx)
	if err != nil {
		t.Fatalf("ListCategoryGroups: %v", err)
	}
	if len(groups) != 1 || groups[0].Name != "Necesidades" || len(groups[0].Categories) != 1 {
		t.Fatalf("grupos inesperados: %+v", groups)
	}
	category := groups[0].Categories[0]
	if category.ID != 1 || category.Name != "Comida" || category.CategoryGroupID != 1 {
		t.Fatalf("categoría inesperada: %+v", category)
	}

	budgetAccounts, err := client.ListAccounts(requestCtx)
	if err != nil {
		t.Fatalf("ListAccounts: %v", err)
	}
	if len(budgetAccounts) != 1 {
		t.Fatalf("cuentas = %d, quiero 1", len(budgetAccounts))
	}
	if account := budgetAccounts[0]; account.ID != 1 || account.Name != "Cuenta Demo" ||
		account.Type != "checking" || account.CurrencyID != 1 || account.CurrencyCode != "NIO" ||
		account.StartingBalance != 1000 || account.Balance != 1000 {
		t.Fatalf("cuenta inesperada: %+v", account)
	}

	initialTransactions, err := client.ListTransactions(requestCtx, 2026, 3)
	if err != nil {
		t.Fatalf("ListTransactions inicial: %v", err)
	}
	if len(initialTransactions) != 0 {
		t.Fatalf("transacciones iniciales = %d, quiero 0", len(initialTransactions))
	}

	categoryID := category.ID
	createdTransaction, err := client.CreateTransaction(requestCtx, mcpapi.TransactionRequest{
		AccountID:  1,
		CategoryID: &categoryID,
		CurrencyID: 1,
		Date:       "2026-03-10",
		Payee:      "Proveedor Demo",
		Memo:       "Compra demo",
		Outflow:    1200,
		Inflow:     0,
		Cleared:    false,
	})
	if err != nil {
		t.Fatalf("CreateTransaction: %v", err)
	}
	if createdTransaction.ID == 0 || createdTransaction.AccountID != 1 || createdTransaction.AccountName != "Cuenta Demo" ||
		createdTransaction.CategoryID == nil || *createdTransaction.CategoryID != 1 ||
		createdTransaction.CategoryName != "Comida" || createdTransaction.CurrencyID != 1 ||
		createdTransaction.CurrencyCode != "NIO" || createdTransaction.Date != "2026-03-10" ||
		createdTransaction.Payee != "Proveedor Demo" || createdTransaction.Memo != "Compra demo" ||
		createdTransaction.Outflow != 1200 || createdTransaction.Inflow != 0 || createdTransaction.Cleared {
		t.Fatalf("transacción creada inesperada: %+v", createdTransaction)
	}

	transactions, err := client.ListTransactions(requestCtx, 2026, 3)
	if err != nil {
		t.Fatalf("ListTransactions posterior: %v", err)
	}
	if len(transactions) != 1 || transactions[0].ID != createdTransaction.ID {
		t.Fatalf("transacciones del mes inesperadas: %+v", transactions)
	}

	view, err := client.MonthView(requestCtx, 2026, 3)
	if err != nil {
		t.Fatalf("MonthView: %v", err)
	}
	if view.Year != 2026 || view.Month != 3 || len(view.Groups) != 1 || len(view.Groups[0].Categories) != 1 {
		t.Fatalf("vista mensual inesperada: %+v", view)
	}
	row := view.Groups[0].Categories[0]
	if row.ID != 1 || row.Name != "Comida" {
		t.Fatalf("fila de categoría inesperada: %+v", row)
	}
	if row.Activity[1] != 1200 || row.Available[1] != -1200 {
		t.Fatalf("activity/available inesperados: activity=%v available=%v", row.Activity, row.Available)
	}
	if len(view.CurrencyTotals) != 1 || view.CurrencyTotals[0].CurrencyID != 1 ||
		view.CurrencyTotals[0].Code != "NIO" || view.CurrencyTotals[0].Unassigned != 0 {
		t.Fatalf("totales por moneda inesperados: %+v", view.CurrencyTotals)
	}

	_, err = client.CreateTransaction(requestCtx, mcpapi.TransactionRequest{
		AccountID:  999999,
		CurrencyID: 1,
		Date:       "2026-03-10",
		Outflow:    10,
	})
	if !errors.As(err, &apiErr) || apiErr.Code != "invalid_request" {
		t.Fatalf("esperaba invalid_request por cuenta inexistente: %v", err)
	}

	// Referencia de documento (SPEC-176): normalización, GET por id, filtro
	// global, preservación en el PUT de la UI y borrado lógico.
	documentRef := "f000000000000001"
	withRef, err := client.CreateTransaction(requestCtx, mcpapi.TransactionRequest{
		AccountID:   1,
		CategoryID:  &categoryID,
		CurrencyID:  1,
		Date:        "2026-03-11",
		Payee:       "Proveedor Demo",
		Memo:        "Factura demo",
		DocumentRef: &documentRef,
		Outflow:     1200,
	})
	if err != nil {
		t.Fatalf("CreateTransaction con document_ref: %v", err)
	}
	if withRef.DocumentRef != "F000000000000001" {
		t.Fatalf("document_ref no normalizado: %q", withRef.DocumentRef)
	}

	fetched, err := client.GetTransaction(requestCtx, withRef.ID)
	if err != nil {
		t.Fatalf("GetTransaction: %v", err)
	}
	if fetched.ID != withRef.ID || fetched.DocumentRef != "F000000000000001" ||
		fetched.AccountName != "Cuenta Demo" || fetched.CategoryName != "Comida" {
		t.Fatalf("transacción por id inesperada: %+v", fetched)
	}

	byRef, err := client.ListTransactionsByDocumentRef(requestCtx, "F000000000000001")
	if err != nil {
		t.Fatalf("ListTransactionsByDocumentRef: %v", err)
	}
	if len(byRef) != 1 || byRef[0].ID != withRef.ID {
		t.Fatalf("transacciones por referencia inesperadas: %+v", byRef)
	}

	if _, err := client.GetTransaction(requestCtx, 999999); !errors.As(err, &apiErr) || apiErr.Code != "not_found" {
		t.Fatalf("GET de transacción inexistente = %v, quiero not_found", err)
	}

	// PUT sin document_ref (payload de la UI): conserva la referencia.
	preserved, err := client.UpdateTransaction(requestCtx, withRef.ID, mcpapi.TransactionRequest{
		AccountID:  1,
		CategoryID: &categoryID,
		CurrencyID: 1,
		Date:       "2026-03-11",
		Payee:      "Proveedor Demo",
		Memo:       "Factura demo editada",
		Outflow:    1250,
	})
	if err != nil {
		t.Fatalf("UpdateTransaction sin document_ref: %v", err)
	}
	if preserved.DocumentRef != "F000000000000001" {
		t.Fatalf("el PUT sin document_ref borró la referencia: %q", preserved.DocumentRef)
	}
	if preserved.Outflow != 1250 || preserved.Memo != "Factura demo editada" {
		t.Fatalf("el PUT no aplicó los demás campos: %+v", preserved)
	}
	if source, _ := transactionSource.Load().(string); source != "mcp" {
		t.Fatalf("PUT de transacción sin X-P40LA-Source=mcp: %q", source)
	}

	// PUT con document_ref="" la limpia.
	emptyRef := ""
	cleared, err := client.UpdateTransaction(requestCtx, withRef.ID, mcpapi.TransactionRequest{
		AccountID:   1,
		CategoryID:  &categoryID,
		CurrencyID:  1,
		Date:        "2026-03-11",
		Payee:       "Proveedor Demo",
		DocumentRef: &emptyRef,
		Outflow:     1250,
	})
	if err != nil {
		t.Fatalf("UpdateTransaction con document_ref vacío: %v", err)
	}
	if cleared.DocumentRef != "" {
		t.Fatalf("document_ref no se limpió: %q", cleared.DocumentRef)
	}

	if err := client.DeleteTransaction(requestCtx, withRef.ID); err != nil {
		t.Fatalf("DeleteTransaction: %v", err)
	}
	if source, _ := transactionSource.Load().(string); source != "mcp" {
		t.Fatalf("DELETE de transacción sin X-P40LA-Source=mcp: %q", source)
	}
	if _, err := client.GetTransaction(requestCtx, withRef.ID); !errors.As(err, &apiErr) || apiErr.Code != "not_found" {
		t.Fatalf("GET tras borrado = %v, quiero not_found", err)
	}
	afterDelete, err := client.ListTransactions(requestCtx, 2026, 3)
	if err != nil {
		t.Fatalf("ListTransactions tras borrado: %v", err)
	}
	if len(afterDelete) != 1 || afterDelete[0].ID == withRef.ID {
		t.Fatalf("la transacción borrada sigue en el listado: %+v", afterDelete)
	}

	// Inspecciones mecánicas (SPEC-169): listado y alta de un año ignorado.
	emptyInspections, err := client.ListInspections(requestCtx, 1)
	if err != nil {
		t.Fatalf("ListInspections inicial: %v", err)
	}
	if len(emptyInspections.Items) != 0 || len(emptyInspections.Schedule.IgnoredYears) != 0 {
		t.Fatalf("inspecciones iniciales inesperadas: %+v", emptyInspections)
	}
	ignoredInspection, err := client.IgnoreInspection(requestCtx, 1, mcpapi.InspectionIgnoreRequest{
		InspectionYear: 2026,
		Reason:         "demo: se realizó sin comprobante",
	})
	if err != nil {
		t.Fatalf("IgnoreInspection: %v", err)
	}
	if ignoredInspection.Result != "ignored" || ignoredInspection.PerformedAt != "" ||
		ignoredInspection.InstitutionID != 0 || ignoredInspection.Amount != 0 || ignoredInspection.Notes != "demo: se realizó sin comprobante" {
		t.Fatalf("inspección ignorada inesperada: %+v", ignoredInspection)
	}
	inspections, err := client.ListInspections(requestCtx, 1)
	if err != nil {
		t.Fatalf("ListInspections posterior: %v", err)
	}
	if len(inspections.Items) != 1 || inspections.Items[0].Result != "ignored" {
		t.Fatalf("items de inspección inesperados: %+v", inspections.Items)
	}
	if len(inspections.Schedule.IgnoredYears) != 1 || inspections.Schedule.IgnoredYears[0] != 2026 {
		t.Fatalf("ignored_years inesperados: %+v", inspections.Schedule)
	}

	// Pensión (SPEC-179): create → list → get → update → pay → delete.
	createdRecord, err := client.CreateSupportRecord(requestCtx, mcpapi.SupportRecordCreateRequest{
		ChildID: 1, PensionCategoryID: 1, Year: 2026, Month: 12,
		Amount: 150, Currency: "NIO", Notes: "Cuota demo de diciembre",
	})
	if err != nil {
		t.Fatalf("CreateSupportRecord: %v", err)
	}
	if createdRecord.Status != "pending" || createdRecord.ChildName == "" || createdRecord.CategoryName != "Colegio Demo" {
		t.Fatalf("registro creado inesperado: %+v", createdRecord)
	}
	if source, _ := pensionSource.Load().(string); source != "mcp" {
		t.Fatalf("POST de pensión sin X-P40LA-Source=mcp: %q", source)
	}

	var recordList []mcpapi.SupportRecord
	if err := client.ReadJSON(requestCtx, "/api/pension/records?year=2026&month=12&child_id=1", &recordList); err != nil {
		t.Fatalf("listar registros de pensión: %v", err)
	}
	if len(recordList) != 1 || recordList[0].ID != createdRecord.ID {
		t.Fatalf("listado de pensión inesperado: %+v", recordList)
	}

	var fetchedRecord mcpapi.SupportRecord
	if err := client.ReadJSON(requestCtx, fmt.Sprintf("/api/pension/records/%d", createdRecord.ID), &fetchedRecord); err != nil {
		t.Fatalf("leer registro de pensión: %v", err)
	}
	if fetchedRecord.Notes == nil || *fetchedRecord.Notes != "Cuota demo de diciembre" {
		t.Fatalf("notas del registro inesperadas: %+v", fetchedRecord)
	}

	updatedNotes := "Ajuste demo de diciembre"
	updatedRecord, err := client.UpdateSupportRecord(requestCtx, createdRecord.ID, mcpapi.SupportRecordUpdateRequest{
		Amount: 175, PensionCategoryID: 1, Notes: &updatedNotes,
	})
	if err != nil {
		t.Fatalf("UpdateSupportRecord: %v", err)
	}
	if updatedRecord.Amount != 175 || updatedRecord.Notes == nil || *updatedRecord.Notes != "Ajuste demo de diciembre" {
		t.Fatalf("registro actualizado inesperado: %+v", updatedRecord)
	}

	paidRecord, err := client.PaySupportRecord(requestCtx, createdRecord.ID, mcpapi.SupportRecordPayRequest{
		PaidAt: "2026-12-01", PaymentMethod: "bank_transfer",
		PaymentReference: "demo-reference-001", EvidenceNotes: "Transferencia demo",
	})
	if err != nil {
		t.Fatalf("PaySupportRecord: %v", err)
	}
	if paidRecord.Status != "paid" || paidRecord.PaidAt == nil ||
		paidRecord.PaymentReference == nil || *paidRecord.PaymentReference != "demo-reference-001" ||
		paidRecord.PaymentMethod == nil || *paidRecord.PaymentMethod != "bank_transfer" {
		t.Fatalf("registro pagado inesperado: %+v", paidRecord)
	}
	if err := client.ReadJSON(requestCtx, fmt.Sprintf("/api/pension/records/%d", createdRecord.ID), &fetchedRecord); err != nil {
		t.Fatalf("releer registro pagado: %v", err)
	}
	if fetchedRecord.Status != "paid" {
		t.Fatalf("el registro no quedó pagado en la DB: %+v", fetchedRecord)
	}
	if source, _ := pensionSource.Load().(string); source != "mcp" {
		t.Fatalf("pago de pensión sin X-P40LA-Source=mcp: %q", source)
	}

	secondRecord, err := client.CreateSupportRecord(requestCtx, mcpapi.SupportRecordCreateRequest{
		ChildID: 1, PensionCategoryID: 2, Year: 2026, Month: 12,
		Amount: 50, Currency: "NIO",
	})
	if err != nil {
		t.Fatalf("CreateSupportRecord segundo: %v", err)
	}
	if secondRecord.Status != "pending" {
		t.Fatalf("segundo registro inesperado: %+v", secondRecord)
	}
	if err := client.DeleteSupportRecord(requestCtx, secondRecord.ID); err != nil {
		t.Fatalf("DeleteSupportRecord: %v", err)
	}
	if source, _ := pensionSource.Load().(string); source != "mcp" {
		t.Fatalf("DELETE de pensión sin X-P40LA-Source=mcp: %q", source)
	}
	var deletedRecord mcpapi.SupportRecord
	if err := client.ReadJSON(requestCtx, fmt.Sprintf("/api/pension/records/%d", secondRecord.ID), &deletedRecord); !errors.As(err, &apiErr) || apiErr.Code != "not_found" {
		t.Fatalf("GET tras borrado = %v, quiero not_found", err)
	}

	// Finanzas de pensión (SPEC-182): resumen agregado de solo lectura.
	var financeSummary models.PensionFinanceSummary
	if err := client.ReadJSON(requestCtx, "/api/pension/finance/summary?from=2026-01&to=2026-12", &financeSummary); err != nil {
		t.Fatalf("resumen de finanzas de pensión: %v", err)
	}
	if financeSummary.Range.From != "2026-01" || financeSummary.Range.To != "2026-12" || financeSummary.Range.Months != 12 {
		t.Fatalf("rango de finanzas inesperado: %+v", financeSummary.Range)
	}
	if financeSummary.RecordsCount != 1 || len(financeSummary.Totals) != 1 {
		t.Fatalf("resumen de finanzas inesperado: %+v", financeSummary)
	}
	if financeSummary.Totals[0].Currency != "NIO" || financeSummary.Totals[0].Total != 175 || financeSummary.Totals[0].Paid != 175 {
		t.Fatalf("totales de finanzas inesperados: %+v", financeSummary.Totals[0])
	}
	if len(financeSummary.ByCategory) != 1 || financeSummary.ByCategory[0].CategoryName != "Colegio Demo" {
		t.Fatalf("categorías de finanzas inesperadas: %+v", financeSummary.ByCategory)
	}

	// Dispositivos por vivienda (SPEC-183): catálogo, alta, listado, detalle,
	// edición, archivo/restauración, conflicto de unicidad y borrado por MCP.
	deviceTypes, err := client.ListHomeDeviceTypes(requestCtx)
	if err != nil {
		t.Fatalf("ListHomeDeviceTypes: %v", err)
	}
	if len(deviceTypes) < 16 {
		t.Fatalf("catálogo de tipos inesperado: %d", len(deviceTypes))
	}
	var lightTypeID int64
	for _, deviceType := range deviceTypes {
		if deviceType.Slug == "light" {
			lightTypeID = deviceType.ID
		}
	}
	if lightTypeID == 0 {
		t.Fatalf("no se encontró el tipo light: %+v", deviceTypes)
	}
	customType, err := client.CreateHomeDeviceType(requestCtx, mcpapi.HomeDeviceTypeRequest{Name: "Purificador Demo", Icon: "other"})
	if err != nil {
		t.Fatalf("CreateHomeDeviceType: %v", err)
	}
	if customType.ID == 0 || customType.Slug != "purificador-demo" || customType.IsSystem {
		t.Fatalf("tipo propio inesperado: %+v", customType)
	}
	var deviceAPIErr *mcpapi.APIError
	if _, err := client.CreateHomeDeviceType(requestCtx, mcpapi.HomeDeviceTypeRequest{Name: "Purificador Demo"}); !errors.As(err, &deviceAPIErr) || deviceAPIErr.Code != "type_exists" {
		t.Fatalf("tipo duplicado = %v, quiero type_exists", err)
	}

	deviceYear := 2024
	createdDevice, err := client.CreateHomeDevice(requestCtx, 1, mcpapi.HomeDeviceRequest{
		Name:           "Luz Sala Demo",
		TypeID:         lightTypeID,
		Brand:          "Proveedor Demo",
		Model:          "Modelo Demo",
		Year:           &deviceYear,
		SerialNumber:   "demo-serial-001",
		Location:       "Sala",
		Protocol:       "ewelink-ihost",
		Host:           "192.0.2.10",
		MAC:            "02:00:00:00:00:01",
		IntegrationRef: "demo-hub-001",
		Attributes: []mcpapi.HomeDeviceAttributeRequest{
			{Label: "Voltaje", Value: "110", Unit: "V"},
		},
		Capabilities: []mcpapi.HomeDeviceCapabilityRequest{
			{Capability: "power.onoff", Source: "template"},
		},
	})
	if err != nil {
		t.Fatalf("CreateHomeDevice: %v", err)
	}
	if createdDevice.Name != "Luz Sala Demo" || createdDevice.Type == nil || createdDevice.Type.Slug != "light" ||
		createdDevice.Status != "active" || createdDevice.AttributeCount != 1 || createdDevice.CapabilityCount != 1 ||
		createdDevice.Year == nil || *createdDevice.Year != 2024 {
		t.Fatalf("dispositivo inesperado: %+v", createdDevice)
	}

	deviceList, err := client.ListHomeDevices(requestCtx, 1, mcpapi.HomeDeviceFilter{Status: "active", Query: "luz", Limit: 100})
	if err != nil {
		t.Fatalf("ListHomeDevices: %v", err)
	}
	if len(deviceList.Items) != 1 || deviceList.Total != 1 || deviceList.ActiveCount != 1 || deviceList.ArchivedCount != 0 {
		t.Fatalf("listado de dispositivos inesperado: %+v", deviceList)
	}

	deviceDetail, err := client.GetHomeDevice(requestCtx, 1, createdDevice.ID)
	if err != nil {
		t.Fatalf("GetHomeDevice: %v", err)
	}
	if len(deviceDetail.Attributes) != 1 || len(deviceDetail.Capabilities) != 1 || deviceDetail.Host != "192.0.2.10" {
		t.Fatalf("detalle de dispositivo inesperado: %+v", deviceDetail)
	}

	updatedDevice, err := client.UpdateHomeDevice(requestCtx, 1, createdDevice.ID, mcpapi.HomeDeviceRequest{
		Name:           "Luz Sala Demo",
		TypeID:         lightTypeID,
		Brand:          "Proveedor Demo",
		Model:          "Modelo Demo",
		Year:           &deviceYear,
		SerialNumber:   "demo-serial-001",
		Location:       "Comedor",
		Protocol:       "ewelink-ihost",
		Host:           "192.0.2.10",
		MAC:            "02:00:00:00:00:01",
		IntegrationRef: "demo-hub-001",
		Attributes: []mcpapi.HomeDeviceAttributeRequest{
			{Label: "Voltaje", Value: "110", Unit: "V"},
		},
		Capabilities: []mcpapi.HomeDeviceCapabilityRequest{
			{Capability: "power.onoff", Source: "template"},
		},
	})
	if err != nil {
		t.Fatalf("UpdateHomeDevice: %v", err)
	}
	if updatedDevice.Location != "Comedor" || updatedDevice.AttributeCount != 1 || updatedDevice.CapabilityCount != 1 {
		t.Fatalf("edición de dispositivo inesperada: %+v", updatedDevice)
	}

	if _, err := client.CreateHomeDevice(requestCtx, 1, mcpapi.HomeDeviceRequest{
		Name: "Luz Sala Demo", TypeID: lightTypeID,
	}); !errors.As(err, &deviceAPIErr) || deviceAPIErr.Code != "device_name_taken" {
		t.Fatalf("nombre duplicado = %v, quiero device_name_taken", err)
	}

	archivedDevice, err := client.SetHomeDeviceStatus(requestCtx, 1, createdDevice.ID, "archived")
	if err != nil {
		t.Fatalf("SetHomeDeviceStatus archived: %v", err)
	}
	if archivedDevice.Status != "archived" {
		t.Fatalf("estado archivado inesperado: %+v", archivedDevice)
	}
	restoredDevice, err := client.SetHomeDeviceStatus(requestCtx, 1, createdDevice.ID, "active")
	if err != nil {
		t.Fatalf("SetHomeDeviceStatus active: %v", err)
	}
	if restoredDevice.Status != "active" {
		t.Fatalf("estado restaurado inesperado: %+v", restoredDevice)
	}

	if err := client.DeleteHomeDevice(requestCtx, 1, createdDevice.ID); err != nil {
		t.Fatalf("DeleteHomeDevice: %v", err)
	}
	if _, err := client.GetHomeDevice(requestCtx, 1, createdDevice.ID); !errors.As(err, &deviceAPIErr) || deviceAPIErr.Code != "device_not_found" {
		t.Fatalf("GetHomeDevice tras borrado = %v, quiero device_not_found", err)
	}
}
