package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/config"
	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

type autoClaimHandlerFixture struct {
	claims       *AutoClaimHandlers
	events       *AutoClaimEventHandlers
	maintenances *AutoMaintenanceHandlers
	autoServices *AutoServiceHandlers
	services     *ServiceHandlers
	auth         *services.AuthService
	cookie       *http.Cookie
	dataDir      string
	autoID       int64
	serviceID    int64
	currencyID   int64
	workshopID   int64
}

func newAutoClaimHandlerFixture(t *testing.T) *autoClaimHandlerFixture {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	ctx := context.Background()

	autoStorage := storage.NewAutoStorage(database)
	serviceStorage := storage.NewServiceStorage(database)
	autoServiceStorage := storage.NewAutoServiceStorage(database)
	currencyStorage := storage.NewCurrencyStorage(database)
	institutionStorage := storage.NewInstitutionStorage(database)
	categoryStorage := storage.NewInstitutionCategoryStorage(database)
	claimStorage := storage.NewAutoClaimStorage(database)
	maintenanceStorage := storage.NewAutoMaintenanceStorage(database)
	attachmentStorage := storage.NewAutoAttachmentStorage(database)
	homeStorage := storage.NewHomeStorage(database)
	billStorage := storage.NewBillStorage(database)

	auto, err := autoStorage.Create(ctx, 2024, "Hilux Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-001", "", "car")
	if err != nil {
		t.Fatalf("crear auto: %v", err)
	}
	currencies, err := currencyStorage.List(ctx)
	if err != nil || len(currencies) == 0 {
		t.Fatalf("listar monedas: %v", err)
	}
	workshopCategory, err := categoryStorage.GetByKey(ctx, "workshop")
	if err != nil || workshopCategory == nil {
		t.Fatalf("categoría workshop: %v", err)
	}
	workshop, err := institutionStorage.Create(ctx, &models.Institution{Name: "Taller Demo", CategoryID: &workshopCategory.ID})
	if err != nil {
		t.Fatalf("crear taller: %v", err)
	}
	service, err := serviceStorage.CreateWithPolicy(ctx, &models.Service{
		Scope:           models.ScopeAuto,
		AutoID:          &auto.ID,
		Name:            "Seguro Todo Riesgo Demo",
		CurrencyID:      currencies[0].ID,
		Frequency:       "yearly",
		SuggestedAmount: 100,
		Active:          true,
		IconKey:         "insurance",
		BillingType:     "fixed",
		IsRecurring:     true,
	}, &models.AutoServicePolicy{CoverageType: "full_cover", PolicyNumber: "POL-DEMO-001", InsurerNumber: "INS-DEMO-001"})
	if err != nil {
		t.Fatalf("crear servicio con póliza: %v", err)
	}

	claims := services.NewAutoClaimService(claimStorage, autoStorage, serviceStorage, autoServiceStorage, currencyStorage)
	dataDir := t.TempDir()
	eventService := services.NewAutoClaimEventService(storage.NewAutoClaimEventStorage(database), claimStorage, autoStorage, dataDir)
	claims.SetEventFilesCleaner(eventService)
	attachments := services.NewAutoAttachmentService(attachmentStorage, autoStorage, t.TempDir())
	maintenance := services.NewAutoMaintenanceService(maintenanceStorage, autoStorage, institutionStorage, currencyStorage, attachments)
	maintenance.SetClaimStorage(claimStorage)
	autoServices := services.NewAutoServiceService(autoServiceStorage)
	autoServices.SetServiceStorage(serviceStorage)
	autoServices.SetClaimStorage(claimStorage)
	serviceSvc := services.NewServiceService(serviceStorage, homeStorage, currencyStorage, billStorage)
	serviceSvc.SetClaimStorage(claimStorage)

	cfg := &config.Config{BcryptCost: 10, SessionDuration: time.Hour, SecureCookie: false}
	auth := services.NewAuthService(storage.NewUserStorage(database), storage.NewSettingsStorage(database), cfg)
	_, cookie, err := auth.CreateFirstUser(ctx, "test@test.com", "Password123", "Password123")
	if err != nil {
		t.Fatalf("crear usuario: %v", err)
	}

	return &autoClaimHandlerFixture{
		claims:       NewAutoClaimHandlers(claims),
		events:       NewAutoClaimEventHandlers(eventService),
		maintenances: NewAutoMaintenanceHandlers(maintenance),
		autoServices: NewAutoServiceHandlers(autoServices),
		services:     NewServiceHandlers(serviceSvc, nil, institutionStorage, nil),
		auth:         auth,
		cookie:       cookie,
		dataDir:      dataDir,
		autoID:       auto.ID,
		serviceID:    service.ID,
		currencyID:   currencies[0].ID,
		workshopID:   workshop.ID,
	}
}

func (f *autoClaimHandlerFixture) call(t *testing.T, handler http.HandlerFunc, method, target string, body any, pathValues map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var payload *bytes.Buffer
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		payload = bytes.NewBuffer(encoded)
	} else {
		payload = bytes.NewBuffer(nil)
	}
	req := httptest.NewRequest(method, target, payload)
	req.AddCookie(f.cookie)
	for key, value := range pathValues {
		req.SetPathValue(key, value)
	}
	rr := httptest.NewRecorder()
	AuthMiddleware(f.auth)(handler).ServeHTTP(rr, req)
	return rr
}

func (f *autoClaimHandlerFixture) claimBody() map[string]any {
	return map[string]any{
		"service_id":     f.serviceID,
		"claim_number":   "SIN-DEMO-001",
		"occurred_on":    "2026-11-20",
		"submitted_on":   "2026-11-21",
		"description":    "Daño demo en paragolpes",
		"claimed_amount": 120000,
		"currency_id":    f.currencyID,
	}
}

func TestAutoClaimHandlersFlow(t *testing.T) {
	f := newAutoClaimHandlerFixture(t)
	autoPath := strconv.FormatInt(f.autoID, 10)
	base := "/api/autos/" + autoPath + "/claims"

	rr := f.call(t, f.claims.CreateClaim, http.MethodPost, base, f.claimBody(), map[string]string{"id": autoPath})
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear: %d %s", rr.Code, rr.Body.String())
	}
	var created models.AutoClaimDetail
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("decodificar reclamo: %v", err)
	}
	if created.CoverageType != "full_cover" || created.Status != models.ClaimStatusInProgress {
		t.Fatalf("reclamo creado: %+v", created)
	}
	claimPath := strconv.FormatInt(created.ID, 10)

	rr = f.call(t, f.claims.ListClaims, http.MethodGet, base, nil, map[string]string{"id": autoPath})
	if rr.Code != http.StatusOK {
		t.Fatalf("listar: %d %s", rr.Code, rr.Body.String())
	}
	var list []models.AutoClaim
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil || len(list) != 1 {
		t.Fatalf("listar: %v, items=%d", err, len(list))
	}

	invalid := f.claimBody()
	invalid["submitted_on"] = "2026-11-19"
	rr = f.call(t, f.claims.CreateClaim, http.MethodPost, base, invalid, map[string]string{"id": autoPath})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("fecha inválida: %d %s", rr.Code, rr.Body.String())
	}
	var errResp errorResponse
	_ = json.Unmarshal(rr.Body.Bytes(), &errResp)
	if errResp.Error != "invalid_date" {
		t.Fatalf("código de fecha: %+v", errResp)
	}

	approve := map[string]any{
		"occurred_on": "2026-11-20", "submitted_on": "2026-11-21",
		"description": "Daño demo en paragolpes", "status": "approved",
		"claimed_amount": 120000, "currency_id": f.currencyID,
	}
	values := map[string]string{"id": autoPath, "claim_id": claimPath}
	rr = f.call(t, f.claims.UpdateClaim, http.MethodPut, base+"/"+claimPath, approve, values)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("aprobar sin resolución: %d %s", rr.Code, rr.Body.String())
	}

	// Cancelar exige resolución y deja el reclamo en estado terminal.
	cancel := map[string]any{
		"occurred_on": "2026-11-20", "submitted_on": "2026-11-21",
		"description": "Daño demo en paragolpes", "status": "cancelled",
		"claimed_amount": 120000, "currency_id": f.currencyID,
	}
	rr = f.call(t, f.claims.UpdateClaim, http.MethodPut, base+"/"+claimPath, cancel, values)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("cancelar sin resolución: %d %s", rr.Code, rr.Body.String())
	}
	cancel["resolved_on"] = "2026-11-30"
	rr = f.call(t, f.claims.UpdateClaim, http.MethodPut, base+"/"+claimPath, cancel, values)
	if rr.Code != http.StatusOK {
		t.Fatalf("cancelar: %d %s", rr.Code, rr.Body.String())
	}
	var cancelled models.AutoClaimDetail
	if err := json.Unmarshal(rr.Body.Bytes(), &cancelled); err != nil {
		t.Fatalf("decodificar cancelado: %v", err)
	}
	if cancelled.Status != models.ClaimStatusCancelled || cancelled.ResolvedOn == nil {
		t.Fatalf("reclamo cancelado inesperado: %+v", cancelled)
	}

	// Volver a En progreso limpia la resolución.
	inProgress := map[string]any{
		"occurred_on": "2026-11-20", "submitted_on": "2026-11-21",
		"description": "Daño demo en paragolpes", "status": "in_progress",
		"claimed_amount": 120000, "currency_id": f.currencyID,
	}
	rr = f.call(t, f.claims.UpdateClaim, http.MethodPut, base+"/"+claimPath, inProgress, values)
	if rr.Code != http.StatusOK {
		t.Fatalf("volver a en progreso: %d %s", rr.Code, rr.Body.String())
	}
	var inProgressClaim models.AutoClaimDetail
	if err := json.Unmarshal(rr.Body.Bytes(), &inProgressClaim); err != nil {
		t.Fatalf("decodificar en progreso: %v", err)
	}
	if inProgressClaim.Status != models.ClaimStatusInProgress || inProgressClaim.ResolvedOn != nil || inProgressClaim.ApprovedAmount != 0 {
		t.Fatalf("reclamo en progreso inesperado: %+v", inProgressClaim)
	}

	// Un estado retirado responde invalid_value.
	invalidStatus := map[string]any{
		"occurred_on": "2026-11-20", "submitted_on": "2026-11-21",
		"description": "Daño demo en paragolpes", "status": "submitted",
		"claimed_amount": 120000, "currency_id": f.currencyID,
	}
	rr = f.call(t, f.claims.UpdateClaim, http.MethodPut, base+"/"+claimPath, invalidStatus, values)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("estado inválido: %d %s", rr.Code, rr.Body.String())
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &errResp)
	if errResp.Error != "invalid_value" {
		t.Fatalf("código de estado: %+v", errResp)
	}

	approve["resolved_on"] = "2026-11-30"
	approve["approved_amount"] = 100000
	rr = f.call(t, f.claims.UpdateClaim, http.MethodPut, base+"/"+claimPath, approve, values)
	if rr.Code != http.StatusOK {
		t.Fatalf("aprobar: %d %s", rr.Code, rr.Body.String())
	}

	maintenanceBody := map[string]any{
		"performed_at": "2026-12-01", "mileage": 45000, "institution_id": f.workshopID,
		"description": "Reparación demo", "currency_id": f.currencyID, "claim_id": created.ID,
	}
	maintBase := "/api/autos/" + autoPath + "/maintenances"
	rr = f.call(t, f.maintenances.CreateMaintenance, http.MethodPost, maintBase, maintenanceBody, map[string]string{"id": autoPath})
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear reparación: %d %s", rr.Code, rr.Body.String())
	}
	var maintenance models.AutoMaintenanceDetail
	if err := json.Unmarshal(rr.Body.Bytes(), &maintenance); err != nil {
		t.Fatalf("decodificar reparación: %v", err)
	}
	if maintenance.ClaimID == nil || *maintenance.ClaimID != created.ID {
		t.Fatalf("claim_id de la reparación: %+v", maintenance.ClaimID)
	}
	if _, err := f.maintenances.service.CreateItem(context.Background(), f.autoID, maintenance.ID, models.AutoMaintenanceItemInput{
		ItemType: models.AutoMaintenanceItemLabor, Description: "Mano de obra demo", Amount: 600,
	}); err != nil {
		t.Fatalf("crear mano de obra: %v", err)
	}
	if _, err := f.maintenances.service.CreateItem(context.Background(), f.autoID, maintenance.ID, models.AutoMaintenanceItemInput{
		ItemType: models.AutoMaintenanceItemSupplies, Description: "Insumos demo", Amount: 300,
	}); err != nil {
		t.Fatalf("crear insumos: %v", err)
	}

	rr = f.call(t, f.claims.GetClaim, http.MethodGet, base+"/"+claimPath, nil, values)
	if rr.Code != http.StatusOK {
		t.Fatalf("detalle: %d %s", rr.Code, rr.Body.String())
	}
	var detail models.AutoClaimDetail
	if err := json.Unmarshal(rr.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decodificar detalle: %v", err)
	}
	if len(detail.Repairs) != 1 || detail.Repairs[0].TotalCost != 900 {
		t.Fatalf("reparaciones: %+v", detail.Repairs)
	}
	if len(detail.TotalsByCurrency) != 1 || detail.TotalsByCurrency[0].Total != 900 {
		t.Fatalf("totales: %+v", detail.TotalsByCurrency)
	}

	rr = f.call(t, f.claims.DeleteClaim, http.MethodDelete, base+"/"+claimPath, nil, values)
	if rr.Code != http.StatusConflict {
		t.Fatalf("borrar reclamo con reparaciones: %d %s", rr.Code, rr.Body.String())
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &errResp)
	if errResp.Error != "claim_has_repairs" {
		t.Fatalf("código de conflicto: %+v", errResp)
	}

	rr = f.call(t, f.autoServices.DeleteAutoService, http.MethodDelete, "/api/autos/"+autoPath+"/services/"+strconv.FormatInt(f.serviceID, 10), nil,
		map[string]string{"id": autoPath, "service_id": strconv.FormatInt(f.serviceID, 10)})
	if rr.Code != http.StatusConflict {
		t.Fatalf("desasociar póliza con reclamos: %d %s", rr.Code, rr.Body.String())
	}
	rr = f.call(t, f.services.DeleteService, http.MethodDelete, "/api/services/"+strconv.FormatInt(f.serviceID, 10), nil,
		map[string]string{"id": strconv.FormatInt(f.serviceID, 10)})
	if rr.Code != http.StatusConflict {
		t.Fatalf("borrar servicio con reclamos: %d %s", rr.Code, rr.Body.String())
	}

	// Desasociar la reparación y borrar el reclamo.
	maintenanceUpdate := map[string]any{
		"performed_at": maintenance.PerformedAt, "mileage": maintenance.Mileage,
		"institution_id": maintenance.InstitutionID, "description": maintenance.Description,
		"currency_id": maintenance.CurrencyID, "claim_id": nil,
	}
	rr = f.call(t, f.maintenances.UpdateMaintenance, http.MethodPut, maintBase+"/"+strconv.FormatInt(maintenance.ID, 10), maintenanceUpdate,
		map[string]string{"id": autoPath, "maintenance_id": strconv.FormatInt(maintenance.ID, 10)})
	if rr.Code != http.StatusOK {
		t.Fatalf("desasociar reparación: %d %s", rr.Code, rr.Body.String())
	}
	rr = f.call(t, f.claims.DeleteClaim, http.MethodDelete, base+"/"+claimPath, nil, values)
	if rr.Code != http.StatusOK {
		t.Fatalf("borrar reclamo sin reparaciones: %d %s", rr.Code, rr.Body.String())
	}

	rr = f.call(t, f.claims.GetClaim, http.MethodGet, base+"/"+claimPath, nil, values)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("detalle borrado: %d %s", rr.Code, rr.Body.String())
	}
}

func TestAutoClaimHandlersErrors(t *testing.T) {
	f := newAutoClaimHandlerFixture(t)
	autoPath := strconv.FormatInt(f.autoID, 10)
	base := "/api/autos/" + autoPath + "/claims"

	body := f.claimBody()
	body["service_id"] = 999999
	rr := f.call(t, f.claims.CreateClaim, http.MethodPost, base, body, map[string]string{"id": autoPath})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("póliza no asociada: %d %s", rr.Code, rr.Body.String())
	}
	rr = f.call(t, f.claims.ListClaims, http.MethodGet, "/api/autos/999999/claims", nil, map[string]string{"id": "999999"})
	if rr.Code != http.StatusNotFound {
		t.Fatalf("auto inexistente: %d %s", rr.Code, rr.Body.String())
	}
}
