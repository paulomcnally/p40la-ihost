package entities

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
)

func i64(v int64) *int64 { return &v }

type fakeAPI struct {
	homes        []api.Home
	institutions []api.Institution
	banks        []api.Bank
	currencies   []api.Currency
	categories   []api.InstitutionCategory
	services     []api.Service
	autos        []api.Auto
	nextID       int64
	createdHome  *api.HomeCreateRequest
	createdSvc   *api.ServiceCreateRequest
	updatedSvc   *api.ServiceCreateRequest
	deletedSvc   *int64
	updatedInst  *api.InstitutionCreateRequest
	deletedInst  *int64
	updateSvcErr error
	posts        int
	updates      int
	updatedID    int64
	updatedHome  *api.HomeUpdateRequest
	updateErr    error
}

func (f *fakeAPI) GetService(_ context.Context, id int64) (*api.Service, error) {
	for i := range f.services {
		if f.services[i].ID == id {
			item := f.services[i]
			return &item, nil
		}
	}
	return nil, nil
}
func (f *fakeAPI) ListBills(context.Context, int64) ([]api.Bill, error) { return nil, nil }
func (f *fakeAPI) GenerateBills(context.Context, int64, api.GenerateRequest) (*api.GenerateResult, error) {
	return nil, nil
}
func (f *fakeAPI) PayBills(context.Context, int64, api.PayRequest) (*api.PayResult, error) {
	return nil, nil
}

func (f *fakeAPI) ListHomes(context.Context) ([]api.Home, error) { return f.homes, nil }
func (f *fakeAPI) CreateHome(_ context.Context, req api.HomeCreateRequest) (*api.Home, error) {
	f.posts++
	f.createdHome = &req
	f.nextID++
	home := api.Home{ID: f.nextID, Name: req.Name, Address: req.Address, Usage: req.Usage}
	f.homes = append(f.homes, home)
	return &home, nil
}

func (f *fakeAPI) UpdateHome(_ context.Context, id int64, req api.HomeUpdateRequest) (*api.Home, error) {
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	f.updates++
	f.updatedID = id
	f.updatedHome = &req
	for i := range f.homes {
		if f.homes[i].ID == id {
			f.homes[i].Name = req.Name
			f.homes[i].Address = req.Address
			f.homes[i].Usage = req.Usage
			home := f.homes[i]
			return &home, nil
		}
	}
	return nil, &api.APIError{Status: 404, Code: "not_found", Message: "Hogar no encontrado"}
}

func (f *fakeAPI) ListInstitutions(context.Context) ([]api.Institution, error) {
	return f.institutions, nil
}
func (f *fakeAPI) CreateInstitution(_ context.Context, req api.InstitutionCreateRequest) (*api.Institution, error) {
	f.posts++
	f.nextID++
	item := api.Institution{ID: f.nextID, Name: req.Name, CategoryID: req.CategoryID, Scope: req.Scope}
	f.institutions = append(f.institutions, item)
	return &item, nil
}

func (f *fakeAPI) ListBanks(context.Context) ([]api.Bank, error) { return f.banks, nil }
func (f *fakeAPI) CreateBank(_ context.Context, req api.BankCreateRequest) (*api.Bank, error) {
	f.posts++
	f.nextID++
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	item := api.Bank{ID: f.nextID, Name: req.Name, ShortCode: req.ShortCode, Country: req.Country, Notes: req.Notes, Active: active}
	f.banks = append(f.banks, item)
	return &item, nil
}

func (f *fakeAPI) UpdateService(_ context.Context, id int64, req api.ServiceCreateRequest) (*api.Service, error) {
	if f.updateSvcErr != nil {
		return nil, f.updateSvcErr
	}
	f.updatedSvc = &req
	for i := range f.services {
		if f.services[i].ID == id {
			f.services[i].Scope = req.Scope
			f.services[i].HomeID = req.HomeID
			f.services[i].AutoID = req.AutoID
			f.services[i].Name = req.Name
			f.services[i].SuggestedAmount = req.SuggestedAmount
			f.services[i].Active = req.Active
			f.services[i].CurrencyID = req.CurrencyID
			f.services[i].Frequency = req.Frequency
			f.services[i].IconKey = req.IconKey
			f.services[i].BillingType = req.BillingType
			item := f.services[i]
			return &item, nil
		}
	}
	return nil, &api.APIError{Status: 404, Code: "not_found", Message: "Servicio no encontrado"}
}

func (f *fakeAPI) DeleteService(_ context.Context, id int64) error {
	f.deletedSvc = &id
	return nil
}

func (f *fakeAPI) UpdateInstitution(_ context.Context, id int64, req api.InstitutionCreateRequest) (*api.Institution, error) {
	f.updatedInst = &req
	for i := range f.institutions {
		if f.institutions[i].ID == id {
			f.institutions[i].Name = req.Name
			f.institutions[i].CategoryID = req.CategoryID
			f.institutions[i].Scope = req.Scope
			item := f.institutions[i]
			return &item, nil
		}
	}
	return nil, &api.APIError{Status: 404, Code: "not_found", Message: "Institución no encontrada"}
}

func (f *fakeAPI) DeleteInstitution(_ context.Context, id int64) error {
	f.deletedInst = &id
	return nil
}

func (f *fakeAPI) ListAutos(context.Context) ([]api.Auto, error) { return f.autos, nil }

func (f *fakeAPI) ListCurrencies(context.Context) ([]api.Currency, error) { return f.currencies, nil }
func (f *fakeAPI) ListInstitutionCategories(context.Context) ([]api.InstitutionCategory, error) {
	return f.categories, nil
}
func (f *fakeAPI) ListServices(_ context.Context, homeID *int64) ([]api.Service, error) {
	if homeID == nil {
		return f.services, nil
	}
	var out []api.Service
	for _, item := range f.services {
		if item.HomeID != nil && *item.HomeID == *homeID {
			out = append(out, item)
		}
	}
	return out, nil
}
func (f *fakeAPI) CreateService(_ context.Context, req api.ServiceCreateRequest) (*api.Service, error) {
	f.posts++
	f.createdSvc = &req
	f.nextID++
	item := api.Service{
		ID: f.nextID, Scope: req.Scope, HomeID: req.HomeID, AutoID: req.AutoID, Name: req.Name, Institution: req.Institution,
		CurrencyID: req.CurrencyID, Frequency: req.Frequency, SuggestedAmount: req.SuggestedAmount,
		Active: req.Active, IconKey: req.IconKey, BillingType: req.BillingType,
		BillingDay: req.BillingDay, AutoGenerate: req.AutoGenerate, IsRecurring: req.IsRecurring,
	}
	f.services = append(f.services, item)
	return &item, nil
}

func (f *fakeAPI) ListBankRefs(context.Context) ([]api.BankRef, error)         { return nil, nil }
func (f *fakeAPI) ListCurrencyRefs(context.Context) ([]api.CurrencyRef, error) { return nil, nil }
func (f *fakeAPI) ListBankAccounts(context.Context, int64) ([]api.BankAccount, error) {
	return nil, nil
}
func (f *fakeAPI) GetBankAccount(context.Context, int64) (*api.BankAccount, error) {
	return nil, nil
}
func (f *fakeAPI) CreateBankAccount(context.Context, int64, api.BankAccountInput) (*api.BankAccount, error) {
	return nil, nil
}
func (f *fakeAPI) UpdateBankAccount(context.Context, int64, api.BankAccountInput) (*api.BankAccount, error) {
	return nil, nil
}
func (f *fakeAPI) ListCreditCards(context.Context, int64) ([]api.CreditCard, error) { return nil, nil }
func (f *fakeAPI) GetCreditCard(context.Context, int64) (*api.CreditCard, error) {
	return nil, nil
}
func (f *fakeAPI) CreateCreditCard(context.Context, int64, api.CreditCardInput) (*api.CreditCard, error) {
	return nil, nil
}
func (f *fakeAPI) UpdateCreditCard(context.Context, int64, api.CreditCardInput) (*api.CreditCard, error) {
	return nil, nil
}

func testConfig(writes bool) config.Config {
	return config.Config{Transport: config.TransportStdio, AllowWrites: writes, Location: time.UTC}
}

func newTestToolset(f *fakeAPI, writes bool) *Toolset {
	return New(f, testConfig(writes))
}

func TestHomesCreateAndDuplicate(t *testing.T) {
	f := &fakeAPI{}
	tool := newTestToolset(f, true)

	result, output, err := tool.homesCreate(context.Background(), nil, HomesCreateInput{Name: "Hogar Demo", Address: "Calle Demo 123"})
	if err != nil || result.IsError {
		t.Fatalf("create: err=%v result=%#v", err, result)
	}
	home, ok := output.(*api.Home)
	if !ok || home.ID == 0 || home.Usage != "rental" {
		t.Fatalf("home=%#v", output)
	}

	result, output, _ = tool.homesCreate(context.Background(), nil, HomesCreateInput{Name: "  hogar demo "})
	if !result.IsError {
		t.Fatal("quiero already_exists")
	}
	payload := output.(map[string]any)
	if payload["error"] != "already_exists" {
		t.Fatalf("payload=%v", payload)
	}
	if f.posts != 1 {
		t.Fatalf("posts=%d, quiero 1", f.posts)
	}
}

func TestHomesInvalidUsage(t *testing.T) {
	f := &fakeAPI{}
	tool := newTestToolset(f, true)
	result, output, _ := tool.homesCreate(context.Background(), nil, HomesCreateInput{Name: "Hogar Demo", Usage: "otro"})
	if !result.IsError || output.(map[string]any)["error"] != "invalid_value" {
		t.Fatalf("result=%#v output=%v", result, output)
	}
	if f.posts != 0 {
		t.Fatalf("posts=%d, quiero 0", f.posts)
	}
}

func TestHomesUpdatePartialKeepsCurrentFields(t *testing.T) {
	f := &fakeAPI{homes: []api.Home{{ID: 7, Name: "Hogar Demo", Address: "Calle Demo 123", Usage: "rental"}}}
	tool := newTestToolset(f, true)
	id := int64(7)

	result, output, err := tool.homesUpdate(context.Background(), nil, HomesUpdateInput{
		HomeID: &id,
		Usage:  "inhabited",
	})
	if err != nil || result.IsError {
		t.Fatalf("update: err=%v result=%#v", err, result)
	}
	home, ok := output.(*api.Home)
	if !ok || home.Usage != "inhabited" || home.Name != "Hogar Demo" || home.Address != "Calle Demo 123" {
		t.Fatalf("home=%#v", output)
	}
	if f.updatedHome == nil || f.updatedHome.Name != "Hogar Demo" ||
		f.updatedHome.Address != "Calle Demo 123" || f.updatedHome.Usage != "inhabited" {
		t.Fatalf("request=%#v", f.updatedHome)
	}
}

func TestHomesUpdateClearsAddress(t *testing.T) {
	f := &fakeAPI{homes: []api.Home{{ID: 7, Name: "Hogar Demo", Address: "Calle Demo 123", Usage: "rental"}}}
	tool := newTestToolset(f, true)
	id := int64(7)
	empty := ""

	result, output, err := tool.homesUpdate(context.Background(), nil, HomesUpdateInput{
		HomeID:  &id,
		Address: &empty,
	})
	if err != nil || result.IsError {
		t.Fatalf("update: err=%v result=%#v", err, result)
	}
	home, ok := output.(*api.Home)
	if !ok || home.Address != "" || home.Name != "Hogar Demo" || home.Usage != "rental" {
		t.Fatalf("home=%#v", output)
	}
}

func TestHomesUpdateDuplicateName(t *testing.T) {
	f := &fakeAPI{homes: []api.Home{
		{ID: 7, Name: "Hogar Demo", Usage: "rental"},
		{ID: 8, Name: "Casa Demo", Usage: "rental"},
	}}
	tool := newTestToolset(f, true)
	id := int64(7)
	name := "Casa Demo"

	result, output, _ := tool.homesUpdate(context.Background(), nil, HomesUpdateInput{HomeID: &id, Name: &name})
	if !result.IsError || output.(map[string]any)["error"] != "already_exists" {
		t.Fatalf("result=%#v output=%v", result, output)
	}
	if f.updates != 0 {
		t.Fatalf("updates=%d, quiero 0", f.updates)
	}
}

func TestHomesUpdateInvalidUsage(t *testing.T) {
	f := &fakeAPI{homes: []api.Home{{ID: 7, Name: "Hogar Demo", Usage: "rental"}}}
	tool := newTestToolset(f, true)
	id := int64(7)

	result, output, _ := tool.homesUpdate(context.Background(), nil, HomesUpdateInput{
		HomeID: &id,
		Usage:  "otro",
	})
	if !result.IsError || output.(map[string]any)["error"] != "invalid_value" {
		t.Fatalf("result=%#v output=%v", result, output)
	}
	if f.updates != 0 {
		t.Fatalf("updates=%d, quiero 0", f.updates)
	}
}

func TestHomesUpdateNotFound(t *testing.T) {
	f := &fakeAPI{homes: []api.Home{{ID: 7, Name: "Hogar Demo", Usage: "rental"}}}
	tool := newTestToolset(f, true)
	id := int64(99)

	result, output, _ := tool.homesUpdate(context.Background(), nil, HomesUpdateInput{HomeID: &id, Usage: "unused"})
	if !result.IsError || output.(map[string]any)["error"] != "not_found" {
		t.Fatalf("result=%#v output=%v", result, output)
	}
	if f.updates != 0 {
		t.Fatalf("updates=%d, quiero 0", f.updates)
	}
}

func TestHomesUpdateAmbiguousName(t *testing.T) {
	f := &fakeAPI{homes: []api.Home{
		{ID: 7, Name: "Hogar Demo", Usage: "rental"},
		{ID: 8, Name: "hogar demo", Usage: "rental"},
	}}
	tool := newTestToolset(f, true)

	result, output, _ := tool.homesUpdate(context.Background(), nil, HomesUpdateInput{Home: "Hogar Demo", Usage: "unused"})
	if !result.IsError || output.(map[string]any)["error"] != "ambiguous_reference" {
		t.Fatalf("result=%#v output=%v", result, output)
	}
	if f.updates != 0 {
		t.Fatalf("updates=%d, quiero 0", f.updates)
	}
}

func TestHomesUpdateActiveRentalConflict(t *testing.T) {
	f := &fakeAPI{
		homes: []api.Home{{ID: 7, Name: "Hogar Demo", Usage: "rental"}},
		updateErr: &api.APIError{
			Status:  409,
			Code:    "home_has_active_rental",
			Message: "la vivienda tiene un alquiler o reserva activa",
		},
	}
	tool := newTestToolset(f, true)
	id := int64(7)

	result, output, _ := tool.homesUpdate(context.Background(), nil, HomesUpdateInput{HomeID: &id, Usage: "unused"})
	if !result.IsError {
		t.Fatal("quiero home_has_active_rental")
	}
	payload := output.(map[string]any)
	if payload["error"] != "home_has_active_rental" {
		t.Fatalf("payload=%v", payload)
	}
	if hint, _ := payload["hint"].(string); !strings.Contains(hint, "Cerrá el contrato") {
		t.Fatalf("hint=%q", hint)
	}
}

func TestWritesDisabled(t *testing.T) {
	f := &fakeAPI{}
	tool := newTestToolset(f, false)
	_, output, _ := tool.homesCreate(context.Background(), nil, HomesCreateInput{Name: "Hogar Demo"})
	if output.(map[string]any)["error"] != "writes_disabled" {
		t.Fatalf("output=%v", output)
	}
	id := int64(7)
	_, output, _ = tool.homesUpdate(context.Background(), nil, HomesUpdateInput{HomeID: &id, Usage: "unused"})
	if output.(map[string]any)["error"] != "writes_disabled" {
		t.Fatalf("output=%v", output)
	}
	if f.posts != 0 || f.updates != 0 {
		t.Fatalf("posts=%d updates=%d", f.posts, f.updates)
	}
}

func TestInstitutionCategoryNotFound(t *testing.T) {
	f := &fakeAPI{categories: []api.InstitutionCategory{{ID: 3, Key: "servicios", Name: "Servicios"}}}
	tool := newTestToolset(f, true)
	result, output, _ := tool.institutionsCreate(context.Background(), nil, InstitutionsCreateInput{
		Name: "Proveedor Demo", Category: "no-existe",
	})
	if !result.IsError {
		t.Fatal("quiero not_found")
	}
	payload := output.(map[string]any)
	if payload["error"] != "not_found" {
		t.Fatalf("payload=%v", payload)
	}
	if hint, _ := payload["hint"].(string); !strings.Contains(hint, "3=servicios") {
		t.Fatalf("hint=%q", hint)
	}
}

func TestBanksCountryInvalid(t *testing.T) {
	f := &fakeAPI{}
	tool := newTestToolset(f, true)
	result, output, _ := tool.banksCreate(context.Background(), nil, BanksCreateInput{Name: "Banco Demo", Country: "NIC"})
	if !result.IsError || output.(map[string]any)["error"] != "invalid_value" {
		t.Fatalf("result=%#v output=%v", result, output)
	}
}

func TestServicesCreateResolvesReferences(t *testing.T) {
	f := &fakeAPI{
		homes:      []api.Home{{ID: 7, Name: "Hogar Demo"}},
		currencies: []api.Currency{{ID: 1, Code: "NIO", Name: "Córdoba"}},
		institutions: []api.Institution{
			{ID: 9, Name: "Proveedor Demo"},
		},
	}
	tool := newTestToolset(f, true)
	result, output, err := tool.servicesCreate(context.Background(), nil, ServicesCreateInput{
		Name: "Internet Demo", Home: "hogar demo", Currency: "nio", Institution: "Proveedor Demo",
	})
	if err != nil || result.IsError {
		t.Fatalf("create: err=%v result=%#v", err, result)
	}
	out, ok := output.(ServicesCreateOutput)
	if !ok || out.ID == 0 || !out.CurrentBillGenerated {
		t.Fatalf("output=%#v", output)
	}
	if f.createdSvc == nil || f.createdSvc.HomeID == nil || *f.createdSvc.HomeID != 7 || f.createdSvc.CurrencyID != 1 || f.createdSvc.InstitutionID == nil || *f.createdSvc.InstitutionID != 9 {
		t.Fatalf("req=%#v", f.createdSvc)
	}
}

func TestServicesCreateAutoResolvesReferences(t *testing.T) {
	f := &fakeAPI{
		currencies: []api.Currency{{ID: 1, Code: "NIO", Name: "Córdoba"}},
		autos:      []api.Auto{{ID: 5, Brand: "Toyota Demo", Model: "Hilux Demo", Placa: "DEMO-001"}},
		institutions: []api.Institution{
			{ID: 9, Name: "Aseguradora Demo", Scope: "auto"},
		},
	}
	tool := newTestToolset(f, true)
	result, output, err := tool.servicesCreate(context.Background(), nil, ServicesCreateInput{
		Name: "Seguro Demo", Scope: "auto", Auto: "DEMO-001", Currency: "nio",
		Institution: "Aseguradora Demo",
		Policy:      &api.ServicePolicy{PolicyNumber: "POL-DEMO-001", InsurerNumber: "ASE-DEMO-001"},
	})
	if err != nil || result.IsError {
		t.Fatalf("create auto: err=%v result=%#v", err, result)
	}
	out, ok := output.(ServicesCreateOutput)
	if !ok || out.Scope != "auto" || out.HomeID != nil || out.AutoID == nil || *out.AutoID != 5 {
		t.Fatalf("output=%#v", output)
	}
	if f.createdSvc == nil || f.createdSvc.Scope != "auto" || f.createdSvc.HomeID != nil ||
		f.createdSvc.AutoID == nil || *f.createdSvc.AutoID != 5 || f.createdSvc.Policy == nil ||
		f.createdSvc.Policy.CoverageType != "daños_a_terceros" {
		t.Fatalf("req=%#v", f.createdSvc)
	}
}

func TestServicesCreateAutoRequiresDestination(t *testing.T) {
	f := &fakeAPI{currencies: []api.Currency{{ID: 1, Code: "NIO"}}}
	tool := newTestToolset(f, true)
	_, output, _ := tool.servicesCreate(context.Background(), nil, ServicesCreateInput{
		Name: "Seguro Demo", Scope: "auto", Currency: "NIO",
	})
	if output.(map[string]any)["error"] != "invalid_request" {
		t.Fatalf("output=%v", output)
	}
}

func TestServicesUpdateMergesCurrentValues(t *testing.T) {
	homeID := int64(7)
	f := &fakeAPI{services: []api.Service{{
		ID: 1, Scope: "home", HomeID: &homeID, Name: "Internet Demo", CurrencyID: 1,
		Frequency: "monthly", SuggestedAmount: 50, Active: true, IconKey: "internet", BillingType: "fixed",
	}}}
	tool := newTestToolset(f, true)
	name := "Internet Demo Plus"
	amount := 75.0
	active := false
	result, output, err := tool.servicesUpdate(context.Background(), nil, ServicesUpdateInput{
		ServiceID: 1, Name: &name, SuggestedAmount: &amount, Active: &active,
	})
	if err != nil || result.IsError {
		t.Fatalf("update: err=%v result=%#v", err, result)
	}
	item := output.(*api.Service)
	if item.Name != name || item.SuggestedAmount != amount || item.Active {
		t.Fatalf("servicio = %#v", item)
	}
	if f.updatedSvc == nil || f.updatedSvc.Scope != "home" || f.updatedSvc.HomeID == nil || *f.updatedSvc.HomeID != homeID {
		t.Fatalf("req = %#v", f.updatedSvc)
	}
}

func TestServicesUpdateChangesScopeToAuto(t *testing.T) {
	homeID := int64(7)
	f := &fakeAPI{
		services: []api.Service{{
			ID: 1, Scope: "home", HomeID: &homeID, Name: "Seguro Demo", CurrencyID: 1,
			Frequency: "yearly", SuggestedAmount: 300, Active: true, IconKey: "insurance", BillingType: "fixed",
		}},
		autos: []api.Auto{{ID: 5, Brand: "Toyota Demo", Model: "Hilux Demo", Placa: "DEMO-001"}},
	}
	tool := newTestToolset(f, true)
	scope := "auto"
	autoID := int64(5)
	result, output, err := tool.servicesUpdate(context.Background(), nil, ServicesUpdateInput{
		ServiceID: 1, Scope: &scope, AutoID: &autoID, ConfirmScopeChange: true,
	})
	if err != nil || result.IsError {
		t.Fatalf("update: err=%v result=%#v", err, result)
	}
	item := output.(*api.Service)
	if item.Scope != "auto" || item.HomeID != nil || item.AutoID == nil || *item.AutoID != 5 {
		t.Fatalf("servicio = %#v", item)
	}
	if f.updatedSvc == nil || !f.updatedSvc.ConfirmScopeChange {
		t.Fatalf("req = %#v", f.updatedSvc)
	}
}

func TestServicesDeleteDryRunAndConfirm(t *testing.T) {
	homeID := int64(7)
	f := &fakeAPI{services: []api.Service{{ID: 1, Scope: "home", HomeID: &homeID, Name: "Internet Demo"}}}
	tool := newTestToolset(f, true)

	result, output, err := tool.servicesDelete(context.Background(), nil, ServicesDeleteInput{ServiceID: 1})
	if err != nil || result.IsError {
		t.Fatalf("dry-run: err=%v result=%#v", err, result)
	}
	if output.(map[string]any)["status"] != "planned" || f.deletedSvc != nil {
		t.Fatalf("dry-run output=%v deleted=%v", output, f.deletedSvc)
	}

	dryRun := false
	result, output, err = tool.servicesDelete(context.Background(), nil, ServicesDeleteInput{ServiceID: 1, DryRun: &dryRun})
	if err != nil || result.IsError {
		t.Fatalf("delete: err=%v result=%#v", err, result)
	}
	if output.(map[string]any)["status"] != "deleted" || f.deletedSvc == nil || *f.deletedSvc != 1 {
		t.Fatalf("delete output=%v deleted=%v", output, f.deletedSvc)
	}
}

func TestInstitutionsUpdateAndDelete(t *testing.T) {
	categoryID := int64(3)
	scope := "auto"
	f := &fakeAPI{
		categories:   []api.InstitutionCategory{{ID: 3, Key: "insurance", Name: "Seguro"}},
		institutions: []api.Institution{{ID: 9, Name: "Aseguradora Demo", CategoryID: &categoryID, Scope: "both"}},
	}
	tool := newTestToolset(f, true)
	name := "Aseguradora Demo Auto"
	result, output, err := tool.institutionsUpdate(context.Background(), nil, InstitutionsUpdateInput{
		InstitutionID: 9, Name: &name, Scope: &scope,
	})
	if err != nil || result.IsError {
		t.Fatalf("update: err=%v result=%#v", err, result)
	}
	item := output.(*api.Institution)
	if item.Name != name || item.Scope != "auto" || item.CategoryID == nil || *item.CategoryID != 3 {
		t.Fatalf("institución = %#v", item)
	}

	dryRun := false
	result, output, err = tool.institutionsDelete(context.Background(), nil, InstitutionsDeleteInput{InstitutionID: 9, DryRun: &dryRun})
	if err != nil || result.IsError {
		t.Fatalf("delete: err=%v result=%#v", err, result)
	}
	if output.(map[string]any)["status"] != "deleted" || f.deletedInst == nil || *f.deletedInst != 9 {
		t.Fatalf("delete output=%v deleted=%v", output, f.deletedInst)
	}
}

func TestServicesAmbiguousHome(t *testing.T) {
	f := &fakeAPI{
		homes:      []api.Home{{ID: 7, Name: "Hogar Demo"}, {ID: 8, Name: "Hogar Demo"}},
		currencies: []api.Currency{{ID: 1, Code: "NIO", Name: "Córdoba"}},
	}
	tool := newTestToolset(f, true)
	_, output, _ := tool.servicesCreate(context.Background(), nil, ServicesCreateInput{
		Name: "Internet Demo", Home: "Hogar Demo", Currency: "NIO",
	})
	if output.(map[string]any)["error"] != "ambiguous_reference" {
		t.Fatalf("output=%v", output)
	}
}

func TestProtocolToolsList(t *testing.T) {
	server := mcp.NewServer(&mcp.Implementation{Name: "p40la-mcp-test", Version: "0.1.0"}, nil)
	Register(server, &fakeAPI{}, testConfig(true))

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("conectar server: %v", err)
	}
	defer serverSession.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("conectar cliente: %v", err)
	}
	defer session.Close()

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	names := make(map[string]bool, len(tools.Tools))
	for _, tool := range tools.Tools {
		names[tool.Name] = true
	}
	for _, want := range []string{
		"entities_search", "homes_create", "homes_update", "institutions_create", "banks_create", "services_create",
		"institutions_update", "institutions_delete", "services_update", "services_delete",
	} {
		if !names[want] {
			t.Fatalf("falta %q en %v", want, names)
		}
	}
}

func TestInstitutionsCreate(t *testing.T) {
	f := &fakeAPI{categories: []api.InstitutionCategory{{ID: 3, Key: "servicios", Name: "Servicios"}}}
	tool := newTestToolset(f, true)
	result, output, err := tool.institutionsCreate(context.Background(), nil, InstitutionsCreateInput{
		Name: "Proveedor Demo", Category: "servicios", Scope: "auto",
	})
	if err != nil || result.IsError {
		t.Fatalf("create: err=%v result=%#v", err, result)
	}
	item := output.(*api.Institution)
	if item.ID == 0 || item.CategoryID == nil || *item.CategoryID != 3 || item.Scope != "auto" {
		t.Fatalf("item=%#v", item)
	}
}

func TestBanksCreate(t *testing.T) {
	f := &fakeAPI{}
	tool := newTestToolset(f, true)
	result, output, err := tool.banksCreate(context.Background(), nil, BanksCreateInput{
		Name: "Banco Demo", ShortCode: "DEMO", Country: "ni", Notes: "Cuenta sintética",
	})
	if err != nil || result.IsError {
		t.Fatalf("create: err=%v result=%#v", err, result)
	}
	item := output.(*api.Bank)
	if item.ID == 0 || item.Country != "NI" || !item.Active {
		t.Fatalf("item=%#v", item)
	}
}
