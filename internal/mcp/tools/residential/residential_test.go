package residential

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkitest"
)

type fakeAPI struct {
	residentials []api.Residential
	expenses     *api.ResidentialExpenseList
	lastFilter   api.ResidentialExpenseFilter
	lastExpense  api.ResidentialExpenseRequest
	created      *api.ResidentialExpense
	deleted      int
}

func (f *fakeAPI) ListResidentials(context.Context, bool, string) ([]api.Residential, error) {
	return f.residentials, nil
}

func (f *fakeAPI) GetResidential(_ context.Context, id int64) (*api.Residential, error) {
	for i := range f.residentials {
		if f.residentials[i].ID == id {
			return &f.residentials[i], nil
		}
	}
	return &api.Residential{ID: id, Name: "Residencial Demo"}, nil
}

func (f *fakeAPI) CreateResidential(_ context.Context, req api.ResidentialRequest) (*api.Residential, error) {
	name := ""
	if req.Name != nil {
		name = *req.Name
	}
	return &api.Residential{ID: 10, Name: name, Active: true}, nil
}

func (f *fakeAPI) UpdateResidential(_ context.Context, id int64, req api.ResidentialRequest) (*api.Residential, error) {
	name := "Residencial Demo"
	if req.Name != nil {
		name = *req.Name
	}
	return &api.Residential{ID: id, Name: name, Active: true}, nil
}

func (f *fakeAPI) DeleteResidential(context.Context, int64) error {
	f.deleted++
	return nil
}

func (f *fakeAPI) ListResidentialExpenses(_ context.Context, filter api.ResidentialExpenseFilter) (*api.ResidentialExpenseList, error) {
	f.lastFilter = filter
	if f.expenses != nil {
		return f.expenses, nil
	}
	return &api.ResidentialExpenseList{}, nil
}

func (f *fakeAPI) GetResidentialExpense(_ context.Context, id int64) (*api.ResidentialExpense, error) {
	return &api.ResidentialExpense{ID: id, Concept: "Gasto demo", Kind: "other", Amount: 100}, nil
}

func (f *fakeAPI) CreateResidentialExpense(_ context.Context, req api.ResidentialExpenseRequest) (*api.ResidentialExpense, error) {
	f.lastExpense = req
	if f.created != nil {
		return f.created, nil
	}
	return &api.ResidentialExpense{ID: 1, Concept: "Gasto demo", Kind: "other", Amount: 100}, nil
}

func (f *fakeAPI) UpdateResidentialExpense(_ context.Context, id int64, req api.ResidentialExpenseRequest) (*api.ResidentialExpense, error) {
	f.lastExpense = req
	return &api.ResidentialExpense{ID: id, Concept: "Gasto demo", Kind: "other", Amount: 100}, nil
}

func (f *fakeAPI) DeleteResidentialExpense(context.Context, int64) error {
	f.deleted++
	return nil
}

func newServer(t *testing.T, fake *fakeAPI, cfg config.Config) *mcp.ClientSession {
	t.Helper()
	if cfg.Location == nil {
		cfg.Location = time.UTC
	}
	return toolkitest.NewServer(t, func(server *mcp.Server) {
		Register(server, fake, cfg)
	})
}

func callJSON(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) map[string]any {
	t.Helper()
	text := toolkitest.Call(t, session, name, args)
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("%s devolvió JSON inválido: %v (%s)", name, err, text)
	}
	return out
}

func TestRegistersResidentialTools(t *testing.T) {
	session := newServer(t, &fakeAPI{}, config.Config{})
	names := toolkitest.ToolNames(t, session)
	for _, name := range []string{
		"residentials_create",
		"residentials_get",
		"residentials_list",
		"residentials_update",
		"residentials_delete",
		"residential_expenses_create",
		"residential_expenses_get",
		"residential_expenses_list",
		"residential_expenses_update",
		"residential_expenses_delete",
	} {
		if !names[name] {
			t.Fatalf("falta la tool %s", name)
		}
	}
}

func TestResidentialsListAndGet(t *testing.T) {
	fake := &fakeAPI{residentials: []api.Residential{{ID: 1, Name: "Residencial Demo", Active: true}}}
	session := newServer(t, fake, config.Config{})
	out := callJSON(t, session, "residentials_list", map[string]any{})
	if out["count"] != float64(1) {
		t.Fatalf("count inesperado: %v", out["count"])
	}
	got := callJSON(t, session, "residentials_get", map[string]any{"residential_id": 1})
	if got["name"] != "Residencial Demo" {
		t.Fatalf("residencial inesperado: %v", got)
	}
}

func TestResidentialsCreateDuplicate(t *testing.T) {
	fake := &fakeAPI{residentials: []api.Residential{{ID: 1, Name: "Residencial Demo", Active: true}}}
	session := newServer(t, fake, config.Config{AllowWrites: true})
	text := toolkitest.Call(t, session, "residentials_create", map[string]any{"name": "residencial demo"})
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if out["error"] != "already_exists" {
		t.Fatalf("error inesperado: %v", out)
	}
}

func TestResidentialsCreateRequiresWrites(t *testing.T) {
	session := newServer(t, &fakeAPI{}, config.Config{})
	text := toolkitest.Call(t, session, "residentials_create", map[string]any{"name": "Residencial Demo"})
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if out["error"] != "writes_disabled" {
		t.Fatalf("error inesperado: %v", out)
	}
}

func TestResidentialExpenseCreateDryRunAndWrite(t *testing.T) {
	fake := &fakeAPI{}
	session := newServer(t, fake, config.Config{AllowWrites: true})
	planned := callJSON(t, session, "residential_expenses_create", map[string]any{
		"residential_id": 1,
		"concept":        "Reparación de portón demo",
		"kind":           "maintenance",
		"amount":         1000,
		"currency_id":    1,
		"expense_date":   "2026-11-15",
	})
	if planned["status"] != "planned" || planned["dry_run"] != true {
		t.Fatalf("previsualización inesperada: %v", planned)
	}
	if fake.lastExpense.Concept != nil {
		t.Fatal("dry_run no debe escribir en la API")
	}
	written := callJSON(t, session, "residential_expenses_create", map[string]any{
		"residential_id": 1,
		"concept":        "Reparación de portón demo",
		"kind":           "maintenance",
		"amount":         1000,
		"currency_id":    1,
		"expense_date":   "2026-11-15",
		"dry_run":        false,
	})
	if written["status"] != "created" {
		t.Fatalf("alta inesperada: %v", written)
	}
	if fake.lastExpense.Concept == nil || *fake.lastExpense.Concept != "Reparación de portón demo" {
		t.Fatalf("request inesperado: %+v", fake.lastExpense)
	}
}

func TestResidentialExpenseListFilters(t *testing.T) {
	fake := &fakeAPI{expenses: &api.ResidentialExpenseList{
		Items: []api.ResidentialExpense{{ID: 1, Concept: "Gasto demo", Amount: 100, CurrencyCode: "NIO"}},
		Totals: api.ResidentialTotals{
			Paid:    []api.ResidentialMoney{{Currency: "NIO", Amount: 100}},
			Pending: []api.ResidentialMoney{},
		},
	}}
	session := newServer(t, fake, config.Config{})
	out := callJSON(t, session, "residential_expenses_list", map[string]any{
		"residential_id": 1,
		"year":           2026,
		"kind":           "maintenance",
		"paid":           true,
	})
	if fake.lastFilter.Year != 2026 || fake.lastFilter.Kind != "maintenance" || fake.lastFilter.Paid == nil || !*fake.lastFilter.Paid {
		t.Fatalf("filtros inesperados: %+v", fake.lastFilter)
	}
	items, ok := out["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("items inesperados: %v", out["items"])
	}
}

func TestResidentialExpenseInvalidDate(t *testing.T) {
	session := newServer(t, &fakeAPI{}, config.Config{AllowWrites: true})
	text := toolkitest.Call(t, session, "residential_expenses_create", map[string]any{
		"residential_id": 1,
		"concept":        "Gasto demo",
		"amount":         100,
		"currency_id":    1,
		"expense_date":   "15/11/2026",
	})
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("json inválido: %v", err)
	}
	if out["error"] != "invalid_request" {
		t.Fatalf("error inesperado: %v", out)
	}
}
