package autos

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
)

type fakeAPI struct {
	autos  []api.Auto
	get    *api.Auto
	getErr error

	createReq    *api.AutoRequest
	createResult *api.Auto
	createErr    error

	updateReq    *api.AutoRequest
	updateResult *api.Auto
	updateErr    error
	deleteErr    error
	deletedID    *int64

	available    []api.AvailableService
	availableErr error

	maintReq    *api.MaintenanceRequest
	maintResult *api.Maintenance
	maintErr    error

	maintDetail *api.Maintenance
	maintGetErr error

	maintenanceList      *api.MaintenanceList
	maintenanceListErr   error
	maintenanceUpdateReq *api.MaintenanceRequest
	maintenanceUpdated   *api.Maintenance
	maintenanceUpdateErr error
	maintenanceDeleted   *int64

	claims         []api.Claim
	claimsErr      error
	claimDetail    *api.ClaimDetail
	claimGetErr    error
	claimCreateReq *api.ClaimRequest
	claimCreated   *api.ClaimDetail
	claimCreateErr error
	claimUpdateReq *api.ClaimRequest
	claimUpdated   *api.ClaimDetail
	claimUpdateErr error
	claimDeleted   *int64

	claimEvents         []api.ClaimEvent
	claimEventsErr      error
	claimEvent          *api.ClaimEvent
	claimEventGetErr    error
	claimEventReq       *api.ClaimEventRequest
	claimEventCreated   *api.ClaimEvent
	claimEventCreateErr error
	claimEventUpdated   *api.ClaimEvent
	claimEventDeleteID  *int64
	claimEventAtts      []api.ClaimEventAttachment
	claimEventAttsErr   error
	claimEventAtt       *api.ClaimEventAttachment
	claimEventAttErr    error
	claimEventAttDelID  *int64

	itemCalls int
	itemErrAt int
	itemErr   error

	inspectionReq       *api.InspectionRequest
	inspectionIgnoreReq *api.InspectionIgnoreRequest
	inspectionResult    *api.Inspection
	inspectionErr       error
	inspectionList      *api.InspectionList
	inspectionListErr   error
	inspectionUpdated   *api.Inspection
	inspectionUpdateReq *api.InspectionRequest
	inspectionDeleted   *int64

	insurances    []api.InsuranceDetail
	insurancesErr error
	insureReq     *api.InsuranceRequest
	insureResult  *api.Insurance
	insureErr     error

	fuelLogs      []api.AutoFuelLog
	fuelLogsErr   error
	fuelCreateReq *api.AutoFuelLogRequest
	fuelCreated   *api.AutoFuelLog
	fuelCreateErr error
	fuelUpdateReq *api.AutoFuelLogRequest
	fuelUpdated   *api.AutoFuelLog
	fuelUpdateErr error
	fuelDeletedID *int64

	mileageLogs      []api.AutoMileageLog
	mileageLogsErr   error
	mileageCreateReq *api.AutoMileageLogRequest
	mileageCreated   *api.AutoMileageLog
	mileageCreateErr error
	mileageUpdateReq *api.AutoMileageLogRequest
	mileageUpdated   *api.AutoMileageLog
	mileageUpdateErr error
	mileageDeletedID *int64
	mileageDeleteErr error

	rentals       []api.AutoRental
	rentalsErr    error
	rentalReq     *api.AutoRentalRequest
	rentalCreated *api.AutoRental
	rentalUpdated *api.AutoRental
	rentalDeleted *int64
	finance       *api.AutoFinanceSummary
	financeErr    error
}

func (f *fakeAPI) UpdateInspection(_ context.Context, autoID, inspectionID int64, req api.InspectionRequest) (*api.Inspection, error) {
	f.inspectionUpdateReq = &req
	if f.inspectionUpdated != nil {
		return f.inspectionUpdated, nil
	}
	return &api.Inspection{ID: inspectionID, AutoID: autoID, PerformedAt: req.PerformedAt, InspectionYear: req.InspectionYear, InstitutionID: req.InstitutionID, Result: req.Result, Notes: req.Notes, Amount: req.Amount, CurrencyID: req.CurrencyID}, nil
}

func (f *fakeAPI) DeleteInspection(_ context.Context, _, inspectionID int64) error {
	f.inspectionDeleted = &inspectionID
	return nil
}

func (f *fakeAPI) ListAutoRentals(context.Context, int64) ([]api.AutoRental, error) {
	return f.rentals, f.rentalsErr
}

func (f *fakeAPI) CreateAutoRental(_ context.Context, autoID int64, req api.AutoRentalRequest) (*api.AutoRental, error) {
	f.rentalReq = &req
	if f.rentalCreated != nil {
		return f.rentalCreated, nil
	}
	return &api.AutoRental{ID: 1, AutoID: autoID, StartDate: req.StartDate, EndDate: req.EndDate, DailyAmount: req.DailyAmount, CurrencyID: req.CurrencyID, Status: req.Status}, nil
}

func (f *fakeAPI) UpdateAutoRental(_ context.Context, autoID, rentalID int64, req api.AutoRentalRequest) (*api.AutoRental, error) {
	f.rentalReq = &req
	if f.rentalUpdated != nil {
		return f.rentalUpdated, nil
	}
	return &api.AutoRental{ID: rentalID, AutoID: autoID, StartDate: req.StartDate, EndDate: req.EndDate, DailyAmount: req.DailyAmount, CurrencyID: req.CurrencyID, Status: req.Status}, nil
}

func (f *fakeAPI) DeleteAutoRental(_ context.Context, _, rentalID int64) error {
	f.rentalDeleted = &rentalID
	return nil
}

func (f *fakeAPI) GetAutoFinanceSummary(context.Context, int, int) (*api.AutoFinanceSummary, error) {
	return f.finance, f.financeErr
}

func (f *fakeAPI) ListAutos(context.Context) ([]api.Auto, error) { return f.autos, nil }

func (f *fakeAPI) GetAuto(_ context.Context, id int64) (*api.Auto, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.get != nil {
		return f.get, nil
	}
	return &api.Auto{ID: id, Brand: "Marca Demo", Model: "Modelo Demo"}, nil
}

func (f *fakeAPI) CreateAuto(_ context.Context, req api.AutoRequest) (*api.Auto, error) {
	f.createReq = &req
	if f.createErr != nil {
		return nil, f.createErr
	}
	if f.createResult != nil {
		return f.createResult, nil
	}
	return &api.Auto{ID: 5, Year: req.Year, Brand: req.Brand, Model: req.Model, Color: req.Color, Icon: req.Icon, Placa: req.Placa, FuelType: req.FuelType, FuelBars: req.FuelBars}, nil
}

func (f *fakeAPI) DeleteAuto(_ context.Context, id int64) error {
	f.deletedID = &id
	return f.deleteErr
}

func (f *fakeAPI) UpdateAuto(_ context.Context, _ int64, req api.AutoRequest) (*api.Auto, error) {
	f.updateReq = &req
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	if f.updateResult != nil {
		return f.updateResult, nil
	}
	return &api.Auto{ID: 1, Year: req.Year, Brand: req.Brand, Model: req.Model, Color: req.Color, FuelBars: req.FuelBars}, nil
}

func (f *fakeAPI) ListAvailableServices(context.Context, int64) ([]api.AvailableService, error) {
	return f.available, f.availableErr
}

func (f *fakeAPI) CreateMaintenance(_ context.Context, _ int64, req api.MaintenanceRequest) (*api.Maintenance, error) {
	f.maintReq = &req
	if f.maintErr != nil {
		return nil, f.maintErr
	}
	if f.maintResult != nil {
		return f.maintResult, nil
	}
	return &api.Maintenance{ID: 7, AutoID: 1, PerformedAt: req.PerformedAt, Mileage: req.Mileage, Description: req.Description}, nil
}

func (f *fakeAPI) GetMaintenance(context.Context, int64, int64) (*api.Maintenance, error) {
	if f.maintGetErr != nil {
		return nil, f.maintGetErr
	}
	if f.maintDetail != nil {
		return f.maintDetail, nil
	}
	return &api.Maintenance{ID: 7, AutoID: 1, TotalCost: 0, Items: []api.MaintenanceItem{}}, nil
}

func (f *fakeAPI) CreateMaintenanceItem(_ context.Context, _, maintenanceID int64, req api.MaintenanceItemRequest) (*api.MaintenanceItem, error) {
	f.itemCalls++
	if f.itemErr != nil && f.itemCalls == f.itemErrAt {
		return nil, f.itemErr
	}
	return &api.MaintenanceItem{ID: int64(100 + f.itemCalls), MaintenanceID: maintenanceID, ItemType: req.ItemType, Description: req.Description, Amount: req.Amount}, nil
}

func (f *fakeAPI) ListMaintenances(context.Context, int64) (*api.MaintenanceList, error) {
	return f.maintenanceList, f.maintenanceListErr
}

func (f *fakeAPI) UpdateMaintenance(_ context.Context, autoID, maintenanceID int64, req api.MaintenanceRequest) (*api.Maintenance, error) {
	f.maintenanceUpdateReq = &req
	if f.maintenanceUpdateErr != nil {
		return nil, f.maintenanceUpdateErr
	}
	if f.maintenanceUpdated != nil {
		return f.maintenanceUpdated, nil
	}
	return &api.Maintenance{ID: maintenanceID, AutoID: autoID, PerformedAt: req.PerformedAt, Mileage: req.Mileage, InstitutionID: req.InstitutionID, Description: req.Description, CurrencyID: req.CurrencyID, ClaimID: req.ClaimID}, nil
}

func (f *fakeAPI) DeleteMaintenance(_ context.Context, _, maintenanceID int64) error {
	f.maintenanceDeleted = &maintenanceID
	return nil
}

func (f *fakeAPI) ListClaims(context.Context, int64) ([]api.Claim, error) {
	return f.claims, f.claimsErr
}

func (f *fakeAPI) GetClaim(context.Context, int64, int64) (*api.ClaimDetail, error) {
	if f.claimGetErr != nil {
		return nil, f.claimGetErr
	}
	if f.claimDetail != nil {
		return f.claimDetail, nil
	}
	return &api.ClaimDetail{Claim: api.Claim{ID: 3, AutoID: 1, ServiceID: 9, Status: "submitted", OccurredOn: "2026-12-01", SubmittedOn: "2026-12-02", Description: "Demo"}}, nil
}

func (f *fakeAPI) CreateClaim(_ context.Context, autoID int64, req api.ClaimRequest) (*api.ClaimDetail, error) {
	f.claimCreateReq = &req
	if f.claimCreateErr != nil {
		return nil, f.claimCreateErr
	}
	if f.claimCreated != nil {
		return f.claimCreated, nil
	}
	return &api.ClaimDetail{Claim: api.Claim{ID: 3, AutoID: autoID, ServiceID: req.ServiceID, OccurredOn: req.OccurredOn, SubmittedOn: req.SubmittedOn, Description: req.Description, Status: "in_progress"}}, nil
}

func (f *fakeAPI) UpdateClaim(_ context.Context, autoID, claimID int64, req api.ClaimRequest) (*api.ClaimDetail, error) {
	f.claimUpdateReq = &req
	if f.claimUpdateErr != nil {
		return nil, f.claimUpdateErr
	}
	if f.claimUpdated != nil {
		return f.claimUpdated, nil
	}
	return &api.ClaimDetail{Claim: api.Claim{ID: claimID, AutoID: autoID, ServiceID: req.ServiceID, Status: req.Status, OccurredOn: req.OccurredOn, SubmittedOn: req.SubmittedOn, Description: req.Description}}, nil
}

func (f *fakeAPI) DeleteClaim(_ context.Context, _, claimID int64) error {
	f.claimDeleted = &claimID
	return nil
}

func (f *fakeAPI) ListClaimEvents(context.Context, int64, int64) ([]api.ClaimEvent, error) {
	return f.claimEvents, f.claimEventsErr
}

func (f *fakeAPI) GetClaimEvent(_ context.Context, _, _, eventID int64) (*api.ClaimEvent, error) {
	if f.claimEventGetErr != nil {
		return nil, f.claimEventGetErr
	}
	if f.claimEvent != nil {
		return f.claimEvent, nil
	}
	return &api.ClaimEvent{ID: eventID, ClaimID: 3, EventOn: "2026-12-03", Title: "Evento Demo", Attachments: f.claimEventAtts}, nil
}

func (f *fakeAPI) CreateClaimEvent(_ context.Context, _, claimID int64, req api.ClaimEventRequest) (*api.ClaimEvent, error) {
	f.claimEventReq = &req
	if f.claimEventCreateErr != nil {
		return nil, f.claimEventCreateErr
	}
	if f.claimEventCreated != nil {
		return f.claimEventCreated, nil
	}
	return &api.ClaimEvent{ID: 5, ClaimID: claimID, EventOn: req.EventOn, Title: req.Title, Description: req.Description}, nil
}

func (f *fakeAPI) UpdateClaimEvent(_ context.Context, _, claimID, eventID int64, req api.ClaimEventRequest) (*api.ClaimEvent, error) {
	f.claimEventReq = &req
	if f.claimEventUpdated != nil {
		return f.claimEventUpdated, nil
	}
	return &api.ClaimEvent{ID: eventID, ClaimID: claimID, EventOn: req.EventOn, Title: req.Title, Description: req.Description}, nil
}

func (f *fakeAPI) DeleteClaimEvent(_ context.Context, _, _, eventID int64) error {
	f.claimEventDeleteID = &eventID
	return nil
}

func (f *fakeAPI) ListClaimEventAttachments(context.Context, int64, int64, int64) ([]api.ClaimEventAttachment, error) {
	return f.claimEventAtts, f.claimEventAttsErr
}

func (f *fakeAPI) AddClaimEventAttachment(_ context.Context, _, _, eventID int64, fileName string, data []byte) (*api.ClaimEventAttachment, error) {
	if f.claimEventAttErr != nil {
		return nil, f.claimEventAttErr
	}
	if f.claimEventAtt != nil {
		return f.claimEventAtt, nil
	}
	return &api.ClaimEventAttachment{ID: 9, EventID: eventID, MediaType: "image", FileName: fileName, MimeType: "image/jpeg", SizeBytes: int64(len(data))}, nil
}

func (f *fakeAPI) DeleteClaimEventAttachment(_ context.Context, _, _, _, attachmentID int64) error {
	f.claimEventAttDelID = &attachmentID
	return nil
}

func (f *fakeAPI) CreateInspection(_ context.Context, _ int64, req api.InspectionRequest) (*api.Inspection, error) {
	f.inspectionReq = &req
	if f.inspectionErr != nil {
		return nil, f.inspectionErr
	}
	if f.inspectionResult != nil {
		return f.inspectionResult, nil
	}
	return &api.Inspection{ID: 11, AutoID: 1, PerformedAt: req.PerformedAt, InspectionYear: req.InspectionYear, Result: req.Result}, nil
}

func (f *fakeAPI) IgnoreInspection(_ context.Context, autoID int64, req api.InspectionIgnoreRequest) (*api.Inspection, error) {
	f.inspectionIgnoreReq = &req
	if f.inspectionErr != nil {
		return nil, f.inspectionErr
	}
	if f.inspectionResult != nil {
		return f.inspectionResult, nil
	}
	return &api.Inspection{ID: 12, AutoID: autoID, InspectionYear: req.InspectionYear, Result: "ignored", Notes: req.Reason}, nil
}

func (f *fakeAPI) ListInspections(context.Context, int64) (*api.InspectionList, error) {
	return f.inspectionList, f.inspectionListErr
}

func (f *fakeAPI) ListInsurances(context.Context, int64) ([]api.InsuranceDetail, error) {
	return f.insurances, f.insurancesErr
}

func (f *fakeAPI) CreateInsurance(_ context.Context, _ int64, req api.InsuranceRequest) (*api.Insurance, error) {
	f.insureReq = &req
	if f.insureErr != nil {
		return nil, f.insureErr
	}
	if f.insureResult != nil {
		return f.insureResult, nil
	}
	return &api.Insurance{ID: 21, AutoID: 1, ServiceID: req.ServiceID, CoverageType: req.CoverageType, PolicyNumber: req.PolicyNumber}, nil
}

func (f *fakeAPI) ListFuelLogs(context.Context, int64) ([]api.AutoFuelLog, error) {
	return f.fuelLogs, f.fuelLogsErr
}

func (f *fakeAPI) CreateFuelLog(_ context.Context, autoID int64, req api.AutoFuelLogRequest) (*api.AutoFuelLog, error) {
	f.fuelCreateReq = &req
	if f.fuelCreateErr != nil {
		return nil, f.fuelCreateErr
	}
	if f.fuelCreated != nil {
		return f.fuelCreated, nil
	}
	return &api.AutoFuelLog{ID: 31, AutoID: autoID, FilledOn: req.FilledOn, FuelType: req.FuelType, Quantity: req.Quantity, Unit: req.Unit, Amount: req.Amount, CurrencyID: req.CurrencyID, InstitutionID: req.InstitutionID, InstitutionName: "Estación Demo"}, nil
}

func (f *fakeAPI) UpdateFuelLog(_ context.Context, autoID, logID int64, req api.AutoFuelLogRequest) (*api.AutoFuelLog, error) {
	f.fuelUpdateReq = &req
	if f.fuelUpdateErr != nil {
		return nil, f.fuelUpdateErr
	}
	if f.fuelUpdated != nil {
		return f.fuelUpdated, nil
	}
	return &api.AutoFuelLog{ID: logID, AutoID: autoID, FilledOn: req.FilledOn, FuelType: req.FuelType, Quantity: req.Quantity, Unit: req.Unit, Amount: req.Amount, CurrencyID: req.CurrencyID, InstitutionID: req.InstitutionID, InstitutionName: "Estación Demo"}, nil
}

func (f *fakeAPI) DeleteFuelLog(_ context.Context, _, logID int64) error {
	f.fuelDeletedID = &logID
	return nil
}

func (f *fakeAPI) ListMileageLogs(context.Context, int64) ([]api.AutoMileageLog, error) {
	return f.mileageLogs, f.mileageLogsErr
}

func (f *fakeAPI) CreateMileageLog(_ context.Context, autoID int64, req api.AutoMileageLogRequest) (*api.AutoMileageLog, error) {
	f.mileageCreateReq = &req
	if f.mileageCreateErr != nil {
		return nil, f.mileageCreateErr
	}
	if f.mileageCreated != nil {
		return f.mileageCreated, nil
	}
	return &api.AutoMileageLog{ID: 41, AutoID: autoID, Mileage: req.Mileage, RecordedAt: req.RecordedAt, FuelLevel: req.FuelLevel}, nil
}

func (f *fakeAPI) UpdateMileageLog(_ context.Context, autoID, logID int64, req api.AutoMileageLogRequest) (*api.AutoMileageLog, error) {
	f.mileageUpdateReq = &req
	if f.mileageUpdateErr != nil {
		return nil, f.mileageUpdateErr
	}
	if f.mileageUpdated != nil {
		return f.mileageUpdated, nil
	}
	return &api.AutoMileageLog{ID: logID, AutoID: autoID, Mileage: req.Mileage, RecordedAt: req.RecordedAt, FuelLevel: req.FuelLevel}, nil
}

func (f *fakeAPI) DeleteMileageLog(_ context.Context, _, logID int64) error {
	f.mileageDeletedID = &logID
	return f.mileageDeleteErr
}

func fixedNow() time.Time {
	return time.Date(2026, time.November, 24, 15, 0, 0, 0, time.UTC)
}

func newToolset(fake *fakeAPI, allowWrites bool) *Toolset {
	toolset := New(fake, config.Config{AllowWrites: allowWrites, Timezone: "UTC", Location: time.UTC})
	toolset.now = fixedNow
	return toolset
}

func boolPtr(value bool) *bool    { return &value }
func strPtr(value string) *string { return &value }

func TestCreateAutoWithFuelType(t *testing.T) {
	fake := &fakeAPI{}
	tool := newToolset(fake, true)
	fuelType := "diesel"

	_, _, err := tool.create(context.Background(), nil, CreateInput{
		Year: 2024, Brand: "Toyota Demo", Model: "Hilux Demo", Color: "white", FuelType: &fuelType, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if fake.createReq == nil || fake.createReq.FuelType != "diesel" {
		t.Fatalf("fuel_type no enviado: %+v", fake.createReq)
	}
}

func TestListFiltersByQueryAndID(t *testing.T) {
	fake := &fakeAPI{autos: []api.Auto{
		{ID: 1, Brand: "Marca Demo", Model: "Camioneta", Placa: "DEMO-001"},
		{ID: 2, Brand: "Otra Marca", Model: "Sedán", Placa: "DEMO-002"},
	}}
	toolset := newToolset(fake, false)

	_, output, err := toolset.list(context.Background(), nil, ListInput{Query: strPtr("sedan")})
	if err != nil {
		t.Fatalf("list devolvió error: %v", err)
	}
	list := output.(ListOutput)
	if list.Count != 1 || list.Autos[0].ID != 2 {
		t.Fatalf("filtro por texto inesperado: %+v", list)
	}

	_, output, err = toolset.list(context.Background(), nil, ListInput{AutoID: int64Ptr(1)})
	if err != nil {
		t.Fatalf("list por ID devolvió error: %v", err)
	}
	if got := output.(ListOutput); got.Count != 1 || got.Autos[0].ID != 1 {
		t.Fatalf("filtro por ID inesperado: %+v", got)
	}
}

func int64Ptr(value int64) *int64 { return &value }

func TestCreateDryRunDoesNotWrite(t *testing.T) {
	fake := &fakeAPI{}
	toolset := newToolset(fake, true)

	_, output, err := toolset.create(context.Background(), nil, CreateInput{
		Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "white",
	})
	if err != nil {
		t.Fatalf("create devolvió error: %v", err)
	}
	result := output.(WriteOutput)
	if result.Status != "planned" || !result.DryRun {
		t.Fatalf("esperaba planned: %+v", result)
	}
	if fake.createReq != nil {
		t.Fatal("dry_run no debe llamar CreateAuto")
	}
}

func TestCreateRequiresWriteGate(t *testing.T) {
	fake := &fakeAPI{}
	toolset := newToolset(fake, false)

	result, output, err := toolset.create(context.Background(), nil, CreateInput{
		Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "white", DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("create devolvió error: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("esperaba resultado de error")
	}
	payload := output.(map[string]any)
	if payload["error"] != "writes_disabled" {
		t.Fatalf("error inesperado: %+v", payload)
	}
	if fake.createReq != nil {
		t.Fatal("no debe escribir sin compuerta")
	}
}

func TestCreateWrites(t *testing.T) {
	fake := &fakeAPI{}
	toolset := newToolset(fake, true)

	_, output, err := toolset.create(context.Background(), nil, CreateInput{
		Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "white", DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("create devolvió error: %v", err)
	}
	result := output.(WriteOutput)
	if result.Status != "created" || result.Auto == nil || result.Auto.ID != 5 {
		t.Fatalf("alta inesperada: %+v", result)
	}
}

func TestUpdateDryRunChecksAuto(t *testing.T) {
	fake := &fakeAPI{getErr: &api.APIError{Status: 404, Code: "not_found", Message: "Auto no encontrado"}}
	toolset := newToolset(fake, true)

	result, output, err := toolset.update(context.Background(), nil, UpdateInput{
		AutoID: 99, Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "black",
	})
	if err != nil {
		t.Fatalf("update devolvió error: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("esperaba error not_found")
	}
	if output.(map[string]any)["error"] != "not_found" {
		t.Fatalf("error inesperado: %+v", output)
	}
}

func TestMaintenanceDryRunValidatesDate(t *testing.T) {
	toolset := newToolset(&fakeAPI{}, true)

	result, output, err := toolset.maintenanceRegister(context.Background(), nil, MaintenanceInput{
		AutoID: 1, PerformedAt: "2026-12-01", Mileage: 1000, InstitutionID: 2, CurrencyID: 1,
	})
	if err != nil {
		t.Fatalf("maintenance devolvió error: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("esperaba error de fecha futura")
	}
	if output.(map[string]any)["error"] != "invalid_date" {
		t.Fatalf("error inesperado: %+v", output)
	}
}

func TestMaintenanceCreatesItems(t *testing.T) {
	fake := &fakeAPI{
		maintDetail: &api.Maintenance{ID: 7, TotalCost: 1700, Items: []api.MaintenanceItem{{ID: 101}, {ID: 102}}},
	}
	toolset := newToolset(fake, true)

	_, output, err := toolset.maintenanceRegister(context.Background(), nil, MaintenanceInput{
		AutoID: 1, PerformedAt: "2026-11-20", Mileage: 45000, InstitutionID: 7, CurrencyID: 1,
		Items: []MaintenanceItemInput{
			{ItemType: "labor", Description: "Mano de obra demo", Amount: 500},
			{ItemType: "supplies", Description: "Insumos demo", Amount: 1200},
		},
		DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("maintenance devolvió error: %v", err)
	}
	result := output.(WriteOutput)
	if result.Status != "created" || result.Partial {
		t.Fatalf("resultado inesperado: %+v", result)
	}
	if fake.itemCalls != 2 {
		t.Fatalf("esperaba 2 ítems, obtuve %d", fake.itemCalls)
	}
	if result.Maintenance == nil || result.Maintenance.TotalCost != 1700 {
		t.Fatalf("esperaba el detalle recalculado: %+v", result.Maintenance)
	}
}

func TestMaintenancePartialWhenItemFails(t *testing.T) {
	fake := &fakeAPI{itemErrAt: 2, itemErr: errors.New("falló la línea demo")}
	toolset := newToolset(fake, true)

	_, output, err := toolset.maintenanceRegister(context.Background(), nil, MaintenanceInput{
		AutoID: 1, PerformedAt: "2026-11-20", Mileage: 45000, InstitutionID: 7, CurrencyID: 1,
		Items: []MaintenanceItemInput{
			{ItemType: "labor", Description: "Mano de obra demo", Amount: 500},
			{ItemType: "supplies", Description: "Insumos demo", Amount: 1200},
		},
		DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("maintenance devolvió error: %v", err)
	}
	result := output.(WriteOutput)
	if !result.Partial || result.Status != "created_partial" {
		t.Fatalf("esperaba parcial: %+v", result)
	}
	if len(result.Items) != 1 || len(result.Warnings) != 1 {
		t.Fatalf("esperaba un ítem y una advertencia: %+v", result)
	}
}

func TestInspectionReturnsSchedule(t *testing.T) {
	fake := &fakeAPI{
		inspectionList: &api.InspectionList{Schedule: api.InspectionSchedule{NextDueYear: 2028, Status: "ok"}},
	}
	toolset := newToolset(fake, true)

	_, output, err := toolset.inspectionRegister(context.Background(), nil, InspectionInput{
		AutoID: 1, PerformedAt: "2026-11-20", InspectionYear: 2026, InstitutionID: 9, Result: "approved",
		DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("inspection devolvió error: %v", err)
	}
	result := output.(WriteOutput)
	if result.Status != "created" || result.Schedule == nil || result.Schedule.NextDueYear != 2028 {
		t.Fatalf("esperaba cronograma: %+v", result)
	}
}

func TestInspectionIgnoreDryRunNoEscribe(t *testing.T) {
	fake := &fakeAPI{}
	toolset := newToolset(fake, true)

	_, output, err := toolset.inspectionIgnore(context.Background(), nil, InspectionIgnoreInput{
		AutoID: 1, InspectionYear: 2024, Reason: strPtr("demo: sin comprobante"),
	})
	if err != nil {
		t.Fatalf("ignore devolvió error: %v", err)
	}
	result := output.(WriteOutput)
	if result.Status != "planned" || !result.DryRun {
		t.Fatalf("esperaba planned: %+v", result)
	}
	if fake.inspectionIgnoreReq != nil {
		t.Fatal("dry_run no debería escribir")
	}
}

func TestInspectionIgnoreEscribeYDevuelveSchedule(t *testing.T) {
	fake := &fakeAPI{
		inspectionList: &api.InspectionList{Schedule: api.InspectionSchedule{NextDueYear: 2027, IgnoredYears: []int64{2024}}},
	}
	toolset := newToolset(fake, true)

	_, output, err := toolset.inspectionIgnore(context.Background(), nil, InspectionIgnoreInput{
		AutoID: 1, InspectionYear: 2024, Reason: strPtr("  demo: sin comprobante  "), DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("ignore devolvió error: %v", err)
	}
	result := output.(WriteOutput)
	if result.Status != "created" || result.Inspection == nil || result.Schedule == nil {
		t.Fatalf("alta inesperada: %+v", result)
	}
	if fake.inspectionIgnoreReq == nil || fake.inspectionIgnoreReq.Reason != "demo: sin comprobante" {
		t.Fatalf("request inesperado: %+v", fake.inspectionIgnoreReq)
	}
	if len(result.Schedule.IgnoredYears) != 1 || result.Schedule.IgnoredYears[0] != 2024 {
		t.Fatalf("cronograma inesperado: %+v", result.Schedule)
	}
}

func TestAutoInspectionsUpdateRechazaIgnorado(t *testing.T) {
	fake := &fakeAPI{
		inspectionList: &api.InspectionList{Items: []api.Inspection{{
			ID: 3, AutoID: 1, InspectionYear: 2024, Result: "ignored",
		}}},
	}
	toolset := newToolset(fake, true)

	result, output, err := toolset.autoInspectionsUpdate(context.Background(), nil, AutoInspectionsUpdateInput{
		AutoID: 1, InspectionID: 3, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("update devolvió error: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("esperaba error de solo lectura")
	}
	if output.(map[string]any)["error"] != "invalid_request" {
		t.Fatalf("error inesperado: %+v", output)
	}
	if fake.inspectionUpdateReq != nil {
		t.Fatal("no debería intentar actualizar un ignorado")
	}
}

func TestInsurancePrerequisiteMissing(t *testing.T) {
	fake := &fakeAPI{available: []api.AvailableService{{ID: 12, Name: "Seguro Demo"}}}
	toolset := newToolset(fake, true)

	result, output, err := toolset.insuranceRegister(context.Background(), nil, InsuranceInput{
		AutoID: 1, ServiceID: 99, CoverageType: "full_cover", PolicyNumber: "POL-DEMO-1", InsurerNumber: "ASEG-DEMO-1",
	})
	if err != nil {
		t.Fatalf("insurance devolvió error: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("esperaba error de prerrequisito")
	}
	if output.(map[string]any)["error"] != "prerequisite_missing" {
		t.Fatalf("error inesperado: %+v", output)
	}
}

func TestInsuranceAlreadyExists(t *testing.T) {
	fake := &fakeAPI{
		available:  []api.AvailableService{{ID: 12, Name: "Seguro Demo"}},
		insurances: []api.InsuranceDetail{{Insurance: api.Insurance{ID: 3, ServiceID: 12, PolicyNumber: "POL-DEMO-1"}}},
	}
	toolset := newToolset(fake, true)

	result, output, err := toolset.insuranceRegister(context.Background(), nil, InsuranceInput{
		AutoID: 1, ServiceID: 12, CoverageType: "full_cover", PolicyNumber: "POL-DEMO-2", InsurerNumber: "ASEG-DEMO-2",
	})
	if err != nil {
		t.Fatalf("insurance devolvió error: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("esperaba already_exists")
	}
	if output.(map[string]any)["error"] != "already_exists" {
		t.Fatalf("error inesperado: %+v", output)
	}
}

func TestList100AutosUnderOneSecond(t *testing.T) {
	autos := make([]api.Auto, 0, 100)
	for i := 0; i < 100; i++ {
		autos = append(autos, api.Auto{ID: int64(i + 1), Brand: "Marca Demo", Model: "Modelo Demo", Color: "white"})
	}
	toolset := newToolset(&fakeAPI{autos: autos}, false)

	start := time.Now()
	_, output, err := toolset.list(context.Background(), nil, ListInput{})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("list devolvió error: %v", err)
	}
	if got := output.(ListOutput); got.Count != 100 {
		t.Fatalf("esperaba 100 autos, obtuve %d", got.Count)
	}
	if elapsed > time.Second {
		t.Fatalf("el listado de 100 autos tardó %s, máximo 1s", elapsed)
	}
}

func TestInsuranceCreates(t *testing.T) {
	fake := &fakeAPI{available: []api.AvailableService{{ID: 12, Name: "Seguro Demo"}}}
	toolset := newToolset(fake, true)

	_, output, err := toolset.insuranceRegister(context.Background(), nil, InsuranceInput{
		AutoID: 1, ServiceID: 12, CoverageType: "daños_a_terceros", PolicyNumber: "POL-DEMO-1", InsurerNumber: "ASEG-DEMO-1",
		DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("insurance devolvió error: %v", err)
	}
	result := output.(WriteOutput)
	if result.Status != "created" || result.Insurance == nil || fake.insureReq == nil {
		t.Fatalf("alta inesperada: %+v", result)
	}
}
