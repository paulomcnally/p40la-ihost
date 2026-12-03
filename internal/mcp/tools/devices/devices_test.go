package devices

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
	types    []api.HomeDeviceType
	typesErr error

	typeCreateResult *api.HomeDeviceType
	typeCreateErr    error

	list       *api.HomeDeviceList
	listErr    error
	lastFilter api.HomeDeviceFilter

	devices  map[int64]*api.HomeDevice
	getErr   error
	getCalls int

	createResult *api.HomeDevice
	createErr    error

	updateResult *api.HomeDevice
	updateErr    error

	deleteErr error

	statusResult *api.HomeDevice
	statusErr    error

	typeCreateCalls int
	listCalls       int
	createCalls     int
	updateCalls     int
	deleteCalls     int
	statusCalls     int

	lastHomeID        int64
	lastDeviceID      int64
	lastCreateRequest api.HomeDeviceRequest
	lastUpdateRequest api.HomeDeviceRequest
	lastStatus        string
	lastTypeRequest   api.HomeDeviceTypeRequest
}

func (f *fakeAPI) ListHomeDeviceTypes(context.Context) ([]api.HomeDeviceType, error) {
	if f.typesErr != nil {
		return nil, f.typesErr
	}
	return f.types, nil
}

func (f *fakeAPI) CreateHomeDeviceType(_ context.Context, req api.HomeDeviceTypeRequest) (*api.HomeDeviceType, error) {
	f.typeCreateCalls++
	f.lastTypeRequest = req
	if f.typeCreateErr != nil {
		return nil, f.typeCreateErr
	}
	if f.typeCreateResult != nil {
		return f.typeCreateResult, nil
	}
	return &api.HomeDeviceType{ID: 17, Slug: "tipo-demo", Name: req.Name, Icon: req.Icon}, nil
}

func (f *fakeAPI) ListHomeDevices(_ context.Context, homeID int64, filter api.HomeDeviceFilter) (*api.HomeDeviceList, error) {
	f.listCalls++
	f.lastHomeID = homeID
	f.lastFilter = filter
	if f.listErr != nil {
		return nil, f.listErr
	}
	if f.list == nil {
		return &api.HomeDeviceList{}, nil
	}
	return f.list, nil
}

func (f *fakeAPI) GetHomeDevice(_ context.Context, homeID, deviceID int64) (*api.HomeDevice, error) {
	f.getCalls++
	f.lastHomeID = homeID
	f.lastDeviceID = deviceID
	if f.getErr != nil {
		return nil, f.getErr
	}
	if item, ok := f.devices[deviceID]; ok {
		return item, nil
	}
	return nil, &api.APIError{Status: 404, Code: "device_not_found", Message: "Dispositivo no encontrado"}
}

func (f *fakeAPI) CreateHomeDevice(_ context.Context, homeID int64, req api.HomeDeviceRequest) (*api.HomeDevice, error) {
	f.createCalls++
	f.lastHomeID = homeID
	f.lastCreateRequest = req
	if f.createErr != nil {
		return nil, f.createErr
	}
	if f.createResult != nil {
		return f.createResult, nil
	}
	return &api.HomeDevice{
		ID: 99, HomeID: homeID, TypeID: req.TypeID, Name: req.Name,
		AttributeCount: len(req.Attributes), CapabilityCount: len(req.Capabilities), Status: "active",
	}, nil
}

func (f *fakeAPI) UpdateHomeDevice(_ context.Context, homeID, deviceID int64, req api.HomeDeviceRequest) (*api.HomeDevice, error) {
	f.updateCalls++
	f.lastHomeID = homeID
	f.lastDeviceID = deviceID
	f.lastUpdateRequest = req
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	if f.updateResult != nil {
		return f.updateResult, nil
	}
	return &api.HomeDevice{
		ID: deviceID, HomeID: homeID, TypeID: req.TypeID, Name: req.Name, Location: req.Location,
		Year: req.Year, Brand: req.Brand, AttributeCount: len(req.Attributes),
		CapabilityCount: len(req.Capabilities), Status: "active",
	}, nil
}

func (f *fakeAPI) DeleteHomeDevice(_ context.Context, homeID, deviceID int64) error {
	f.deleteCalls++
	f.lastHomeID = homeID
	f.lastDeviceID = deviceID
	return f.deleteErr
}

func (f *fakeAPI) SetHomeDeviceStatus(_ context.Context, homeID, deviceID int64, status string) (*api.HomeDevice, error) {
	f.statusCalls++
	f.lastHomeID = homeID
	f.lastDeviceID = deviceID
	f.lastStatus = status
	if f.statusErr != nil {
		return nil, f.statusErr
	}
	if f.statusResult != nil {
		return f.statusResult, nil
	}
	return &api.HomeDevice{ID: deviceID, HomeID: homeID, Name: "Luz Sala Demo", Status: status}, nil
}

func newServer(t *testing.T, fake *fakeAPI, cfg config.Config) *mcp.ClientSession {
	t.Helper()
	if cfg.Location == nil {
		cfg.Location = time.UTC
	}
	toolset := New(fake, cfg)
	toolset.SetClock(func() time.Time { return time.Date(2026, time.December, 3, 0, 0, 0, 0, time.UTC) })
	return toolkitest.NewServer(t, toolset.Register)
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

func demoTypes() []api.HomeDeviceType {
	return []api.HomeDeviceType{
		{ID: 1, Slug: "light", Name: "Luz", Icon: "bolt", IsSystem: true, SortOrder: 10},
		{ID: 6, Slug: "coffee_maker", Name: "Cafetera", Icon: "coffee", IsSystem: true, SortOrder: 60},
		{ID: 12, Slug: "camera", Name: "Cámara", Icon: "camera", IsSystem: true, SortOrder: 120},
	}
}

func demoDevice() *api.HomeDevice {
	year := 2024
	return &api.HomeDevice{
		ID: 10, HomeID: 3, TypeID: 1,
		Type: &api.HomeDeviceType{ID: 1, Slug: "light", Name: "Luz", Icon: "bolt", IsSystem: true, SortOrder: 10},
		Name: "Luz Sala Demo", Brand: "Proveedor Demo", Model: "Modelo Demo", Year: &year,
		SerialNumber: "demo-serial-001", Location: "Sala", Notes: "nota privada demo",
		Protocol: "ewelink-ihost", Host: "192.0.2.10", MAC: "02:00:00:00:00:01",
		IntegrationRef: "demo-hub-001", Status: "active",
		AttributeCount: 1, CapabilityCount: 1,
		Attributes:   []api.HomeDeviceAttribute{{ID: 5, DeviceID: 10, Label: "Voltaje", Value: "110", Unit: "V"}},
		Capabilities: []api.HomeDeviceCapability{{Capability: "power.onoff", Source: "template"}},
		CreatedAt:    "2026-12-03T00:00:00Z", UpdatedAt: "2026-12-03T00:00:00Z",
	}
}

func TestDevicesToolsRegistered(t *testing.T) {
	session := newServer(t, &fakeAPI{}, config.Config{})
	names := toolkitest.ToolNames(t, session)
	for _, name := range []string{
		"home_device_type_list",
		"home_device_list",
		"home_device_get",
		"home_device_create",
		"home_device_update",
		"home_device_delete",
		"home_device_status",
		"home_device_type_create",
	} {
		if !names[name] {
			t.Fatalf("falta la tool %s", name)
		}
	}
}

func TestDeviceTypeListFiltersByAccentInsensitiveQuery(t *testing.T) {
	fake := &fakeAPI{types: demoTypes()}
	session := newServer(t, fake, config.Config{})

	out := callJSON(t, session, "home_device_type_list", map[string]any{"query": "CAF"})
	if out["count"] != float64(1) || out["total"] != float64(3) {
		t.Fatalf("conteos inesperados: %+v", out)
	}
	types := out["types"].([]any)
	if types[0].(map[string]any)["slug"] != "coffee_maker" {
		t.Fatalf("tipo inesperado: %+v", types[0])
	}

	out = callJSON(t, session, "home_device_type_list", map[string]any{"query": "camara"})
	if out["count"] != float64(1) || out["types"].([]any)[0].(map[string]any)["slug"] != "camera" {
		t.Fatalf("filtro sin acentos inesperado: %+v", out)
	}

	out = callJSON(t, session, "home_device_type_list", map[string]any{"query": "zzz"})
	if out["count"] != float64(0) {
		t.Fatalf("filtro sin coincidencias inesperado: %+v", out)
	}
}

func TestDeviceListProjectsAllowlistAndPassesFilters(t *testing.T) {
	fake := &fakeAPI{list: &api.HomeDeviceList{
		Items: []api.HomeDevice{*demoDevice()}, Total: 2, ActiveCount: 1, ArchivedCount: 1,
	}}
	session := newServer(t, fake, config.Config{})
	out := callJSON(t, session, "home_device_list", map[string]any{
		"home_id": 3, "status": "active", "type_id": 1, "query": "sala", "limit": 1,
	})
	if fake.lastFilter.Status != "active" || fake.lastFilter.TypeID != 1 || fake.lastFilter.Query != "sala" || fake.lastFilter.Limit != 1 {
		t.Fatalf("filtros inesperados: %+v", fake.lastFilter)
	}
	if out["count"] != float64(1) || out["home_total"] != float64(2) || out["active_count"] != float64(1) ||
		out["archived_count"] != float64(1) || out["truncated"] != true {
		t.Fatalf("conteos del listado inesperados: %+v", out)
	}
	row := out["devices"].([]any)[0].(map[string]any)
	for _, blocked := range []string{"notes", "host", "integration_ref"} {
		if _, exists := row[blocked]; exists {
			t.Fatalf("el listado filtró %s: %+v", blocked, row)
		}
	}
	if row["name"] != "Luz Sala Demo" || row["mac"] != "02:00:00:00:00:01" {
		t.Fatalf("proyección inesperada: %+v", row)
	}
}

func TestDeviceListRejectsBadShape(t *testing.T) {
	fake := &fakeAPI{}
	session := newServer(t, fake, config.Config{})
	cases := []struct {
		name string
		args map[string]any
		code string
	}{
		{"limit cero", map[string]any{"home_id": 3, "limit": 0}, "invalid_request"},
		{"limit alto", map[string]any{"home_id": 3, "limit": 501}, "invalid_request"},
		{"status inválido", map[string]any{"home_id": 3, "status": "otro"}, "invalid_status"},
		{"type_id inválido", map[string]any{"home_id": 3, "type_id": 0}, "invalid_request"},
		{"home_id inválido", map[string]any{"home_id": 0}, "invalid_request"},
	}
	for _, testCase := range cases {
		out := callJSON(t, session, "home_device_list", testCase.args)
		if out["error"] != testCase.code {
			t.Fatalf("%s = %+v, quiero %s", testCase.name, out, testCase.code)
		}
	}
	if fake.listCalls != 0 {
		t.Fatalf("el listado llamó al backend en validaciones de forma: %d", fake.listCalls)
	}
}

func TestDeviceGetValidatesIDsAndReturnsDetail(t *testing.T) {
	fake := &fakeAPI{devices: map[int64]*api.HomeDevice{10: demoDevice()}}
	session := newServer(t, fake, config.Config{})

	out := callJSON(t, session, "home_device_get", map[string]any{"home_id": 3, "device_id": 10})
	device := out["device"].(map[string]any)
	if device["notes"] != "nota privada demo" || device["host"] != "192.0.2.10" || device["integration_ref"] != "demo-hub-001" {
		t.Fatalf("detalle inesperado: %+v", device)
	}

	fetch := callJSON(t, session, "home_device_get", map[string]any{"home_id": 3, "device_id": 0})
	if fetch["error"] != "invalid_request" {
		t.Fatalf("device_id inválido = %+v", fetch)
	}
}

func TestDeviceCreateDryRunDoesNotWrite(t *testing.T) {
	fake := &fakeAPI{}
	session := newServer(t, fake, config.Config{})
	out := callJSON(t, session, "home_device_create", map[string]any{
		"home_id": 3, "name": "Luz Sala Demo", "type_id": 1,
		"attributes": []any{map[string]any{"label": "Voltaje", "value": "110", "unit": "V"}},
	})
	if out["status"] != "planned" || out["dry_run"] != true {
		t.Fatalf("vista previa inesperada: %+v", out)
	}
	planned := out["planned"].(map[string]any)
	if planned["protocol"] != "manual" || planned["attribute_count"] != float64(1) {
		t.Fatalf("plan inesperado: %+v", planned)
	}
	if fake.createCalls != 0 {
		t.Fatalf("dry_run creó %d dispositivos", fake.createCalls)
	}
}

func TestDeviceCreateWritesAndReturnsDevice(t *testing.T) {
	fake := &fakeAPI{}
	session := newServer(t, fake, config.Config{AllowWrites: true})
	out := callJSON(t, session, "home_device_create", map[string]any{
		"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "mac": "02:00:00:00:00:01",
		"capabilities": []any{map[string]any{"capability": "power.onoff"}},
		"dry_run":      false,
	})
	if out["status"] != "created" || out["dry_run"] != false {
		t.Fatalf("alta inesperada: %+v", out)
	}
	if fake.createCalls != 1 {
		t.Fatalf("altas = %d, quiero 1", fake.createCalls)
	}
	if fake.lastCreateRequest.Protocol != "manual" || fake.lastCreateRequest.MAC != "02:00:00:00:00:01" ||
		len(fake.lastCreateRequest.Capabilities) != 1 || fake.lastCreateRequest.Capabilities[0].Source != "template" {
		t.Fatalf("request inesperado: %+v", fake.lastCreateRequest)
	}
}

func TestDeviceWritesDisabled(t *testing.T) {
	fake := &fakeAPI{}
	session := newServer(t, fake, config.Config{})
	out := callJSON(t, session, "home_device_create", map[string]any{
		"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "dry_run": false,
	})
	if out["error"] != "writes_disabled" {
		t.Fatalf("compuerta = %+v", out)
	}
	if fake.createCalls != 0 {
		t.Fatalf("la compuerta permitió escribir: %d", fake.createCalls)
	}
}

func TestDeviceCreateValidatesShape(t *testing.T) {
	fake := &fakeAPI{}
	session := newServer(t, fake, config.Config{})
	thirtyOne := make([]any, 0, 31)
	for index := 0; index < 31; index++ {
		thirtyOne = append(thirtyOne, map[string]any{"label": "Dato", "value": "1"})
	}
	cases := []struct {
		name string
		args map[string]any
		code string
	}{
		{"name vacío", map[string]any{"home_id": 3, "name": "  ", "type_id": 1}, "invalid_request"},
		{"tipo inválido", map[string]any{"home_id": 3, "name": "Luz Sala Demo", "type_id": 0}, "invalid_type"},
		{"año fuera de rango", map[string]any{"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "year": 1800}, "invalid_year"},
		{"año futuro", map[string]any{"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "year": 2028}, "invalid_year"},
		{"mac inválida", map[string]any{"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "mac": "02-00-00"}, "invalid_mac"},
		{"host inválido", map[string]any{"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "host": "no vale!"}, "invalid_host"},
		{"protocolo inválido", map[string]any{"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "protocol": "zigbee"}, "invalid_request"},
		{"demasiados atributos", map[string]any{"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "attributes": thirtyOne}, "too_many_attributes"},
		{"capability fuera de vocabulario", map[string]any{"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "capabilities": []any{map[string]any{"capability": "power.unknown"}}}, "invalid_capability"},
		{"source observed", map[string]any{"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "capabilities": []any{map[string]any{"capability": "power.onoff", "source": "observed"}}}, "invalid_capability"},
	}
	for _, testCase := range cases {
		out := callJSON(t, session, "home_device_create", testCase.args)
		if out["error"] != testCase.code {
			t.Fatalf("%s = %+v, quiero %s", testCase.name, out, testCase.code)
		}
	}
	if fake.createCalls != 0 {
		t.Fatalf("las validaciones escribieron: %d", fake.createCalls)
	}
}

func TestDeviceUpdateMergesOnlySentFields(t *testing.T) {
	current := demoDevice()
	fake := &fakeAPI{devices: map[int64]*api.HomeDevice{10: current}}
	session := newServer(t, fake, config.Config{AllowWrites: true})

	out := callJSON(t, session, "home_device_update", map[string]any{
		"home_id": 3, "device_id": 10, "location": "Comedor", "dry_run": false,
	})
	if out["status"] != "updated" {
		t.Fatalf("edición inesperada: %+v", out)
	}
	changed := out["changed_fields"].([]any)
	if len(changed) != 1 || changed[0] != "location" {
		t.Fatalf("changed_fields inesperado: %+v", changed)
	}
	request := fake.lastUpdateRequest
	if request.Location != "Comedor" || request.Brand != "Proveedor Demo" || request.Model != "Modelo Demo" ||
		request.Year == nil || *request.Year != 2024 || len(request.Attributes) != 1 || len(request.Capabilities) != 1 ||
		request.SerialNumber != "demo-serial-001" || request.Notes != "nota privada demo" {
		t.Fatalf("merge perdió datos: %+v", request)
	}
}

func TestDeviceUpdateClearsYearAndLists(t *testing.T) {
	fake := &fakeAPI{devices: map[int64]*api.HomeDevice{10: demoDevice()}}
	session := newServer(t, fake, config.Config{AllowWrites: true})

	out := callJSON(t, session, "home_device_update", map[string]any{
		"home_id": 3, "device_id": 10, "year": 0, "attributes": []any{}, "capabilities": []any{}, "dry_run": false,
	})
	changed := out["changed_fields"].([]any)
	if len(changed) != 3 {
		t.Fatalf("changed_fields inesperado: %+v", changed)
	}
	request := fake.lastUpdateRequest
	if request.Year != nil || len(request.Attributes) != 0 || len(request.Capabilities) != 0 {
		t.Fatalf("no se limpiaron los campos: %+v", request)
	}
}

func TestDeviceUpdateUnchangedDoesNotWrite(t *testing.T) {
	fake := &fakeAPI{devices: map[int64]*api.HomeDevice{10: demoDevice()}}
	session := newServer(t, fake, config.Config{AllowWrites: true})

	out := callJSON(t, session, "home_device_update", map[string]any{
		"home_id": 3, "device_id": 10, "location": "Sala", "dry_run": false,
	})
	if out["status"] != "unchanged" || out["dry_run"] != false {
		t.Fatalf("sin cambios inesperado: %+v", out)
	}
	if fake.updateCalls != 0 {
		t.Fatalf("unchanged hizo PUT: %d", fake.updateCalls)
	}
}

func TestDeviceUpdateRequiresEditableField(t *testing.T) {
	fake := &fakeAPI{devices: map[int64]*api.HomeDevice{10: demoDevice()}}
	session := newServer(t, fake, config.Config{AllowWrites: true})
	out := callJSON(t, session, "home_device_update", map[string]any{"home_id": 3, "device_id": 10})
	if out["error"] != "invalid_request" {
		t.Fatalf("edición vacía = %+v", out)
	}
	if fake.getCalls != 0 {
		t.Fatalf("la validación leyó el dispositivo: %d", fake.getCalls)
	}
}

func TestDeviceUpdateDryRunReturnsCurrentAndProposed(t *testing.T) {
	fake := &fakeAPI{devices: map[int64]*api.HomeDevice{10: demoDevice()}}
	session := newServer(t, fake, config.Config{AllowWrites: true})
	out := callJSON(t, session, "home_device_update", map[string]any{
		"home_id": 3, "device_id": 10, "location": "Comedor",
	})
	if out["status"] != "planned" || out["dry_run"] != true {
		t.Fatalf("vista previa inesperada: %+v", out)
	}
	if out["current"].(map[string]any)["location"] != "Sala" || out["proposed"].(map[string]any)["location"] != "Comedor" {
		t.Fatalf("current/proposed inesperados: %+v", out)
	}
	if fake.updateCalls != 0 {
		t.Fatalf("dry_run hizo PUT: %d", fake.updateCalls)
	}
}

func TestDeviceDeleteDryRunAndWrite(t *testing.T) {
	fake := &fakeAPI{devices: map[int64]*api.HomeDevice{10: demoDevice()}}
	session := newServer(t, fake, config.Config{AllowWrites: true})

	out := callJSON(t, session, "home_device_delete", map[string]any{"home_id": 3, "device_id": 10})
	if out["status"] != "planned" || out["dry_run"] != true {
		t.Fatalf("vista previa de borrado inesperada: %+v", out)
	}
	device := out["device"].(map[string]any)
	if device["attribute_count"] != float64(1) || device["capability_count"] != float64(1) {
		t.Fatalf("conteos de borrado inesperados: %+v", device)
	}
	if fake.deleteCalls != 0 {
		t.Fatalf("dry_run borró: %d", fake.deleteCalls)
	}

	out = callJSON(t, session, "home_device_delete", map[string]any{"home_id": 3, "device_id": 10, "dry_run": false})
	if out["status"] != "deleted" || out["device_id"] != float64(10) {
		t.Fatalf("borrado inesperado: %+v", out)
	}
	if fake.deleteCalls != 1 {
		t.Fatalf("borrados = %d, quiero 1", fake.deleteCalls)
	}
}

func TestDeviceDeleteWritesDisabledDoesNotRead(t *testing.T) {
	fake := &fakeAPI{devices: map[int64]*api.HomeDevice{10: demoDevice()}}
	session := newServer(t, fake, config.Config{})
	out := callJSON(t, session, "home_device_delete", map[string]any{"home_id": 3, "device_id": 10, "dry_run": false})
	if out["error"] != "writes_disabled" {
		t.Fatalf("compuerta = %+v", out)
	}
	if fake.getCalls != 0 || fake.deleteCalls != 0 {
		t.Fatalf("la compuerta tocó el backend: get=%d delete=%d", fake.getCalls, fake.deleteCalls)
	}
}

func TestDeviceStatusArchivesRestoresAndDetectsUnchanged(t *testing.T) {
	fake := &fakeAPI{devices: map[int64]*api.HomeDevice{10: demoDevice()}}
	session := newServer(t, fake, config.Config{AllowWrites: true})

	out := callJSON(t, session, "home_device_status", map[string]any{"home_id": 3, "device_id": 10, "status": "archived"})
	if out["status"] != "planned" || out["target_status"] != "archived" || fake.statusCalls != 0 {
		t.Fatalf("vista previa de estado inesperada: %+v", out)
	}

	fake.statusResult = &api.HomeDevice{ID: 10, HomeID: 3, Name: "Luz Sala Demo", Status: "archived"}
	out = callJSON(t, session, "home_device_status", map[string]any{
		"home_id": 3, "device_id": 10, "status": "archived", "dry_run": false,
	})
	if out["status"] != "archived" || fake.lastStatus != "archived" {
		t.Fatalf("archivado inesperado: %+v", out)
	}

	fake.devices[10].Status = "archived"
	fake.statusResult = &api.HomeDevice{ID: 10, HomeID: 3, Name: "Luz Sala Demo", Status: "active"}
	out = callJSON(t, session, "home_device_status", map[string]any{
		"home_id": 3, "device_id": 10, "status": "active", "dry_run": false,
	})
	if out["status"] != "restored" || fake.lastStatus != "active" {
		t.Fatalf("restauración inesperada: %+v", out)
	}

	fake.devices[10].Status = "active"
	out = callJSON(t, session, "home_device_status", map[string]any{
		"home_id": 3, "device_id": 10, "status": "active", "dry_run": false,
	})
	if out["status"] != "unchanged" {
		t.Fatalf("estado sin cambios inesperado: %+v", out)
	}

	out = callJSON(t, session, "home_device_status", map[string]any{"home_id": 3, "device_id": 10, "status": "otro"})
	if out["error"] != "invalid_status" {
		t.Fatalf("estado inválido = %+v", out)
	}
}

func TestDeviceTypeCreateDryRunAndConflict(t *testing.T) {
	fake := &fakeAPI{}
	session := newServer(t, fake, config.Config{AllowWrites: true})

	out := callJSON(t, session, "home_device_type_create", map[string]any{"name": "Purificador de aire"})
	if out["status"] != "planned" || fake.typeCreateCalls != 0 {
		t.Fatalf("vista previa de tipo inesperada: %+v", out)
	}

	fake.typeCreateResult = &api.HomeDeviceType{ID: 17, Slug: "purificador-de-aire", Name: "Purificador de aire", Icon: "other"}
	out = callJSON(t, session, "home_device_type_create", map[string]any{
		"name": "Purificador de aire", "dry_run": false,
	})
	if out["status"] != "created" || out["type"].(map[string]any)["slug"] != "purificador-de-aire" {
		t.Fatalf("alta de tipo inesperada: %+v", out)
	}
	if fake.lastTypeRequest.Icon != "other" {
		t.Fatalf("ícono por defecto inesperado: %+v", fake.lastTypeRequest)
	}

	fake.typeCreateErr = &api.APIError{Status: 409, Code: "type_exists", Message: "Ya existe"}
	out = callJSON(t, session, "home_device_type_create", map[string]any{
		"name": "Purificador de aire", "dry_run": false,
	})
	if out["error"] != "type_exists" || out["hint"] == "" {
		t.Fatalf("conflicto de tipo inesperado: %+v", out)
	}
}

func TestDeviceAPIErrorCarriesHint(t *testing.T) {
	fake := &fakeAPI{createErr: &api.APIError{Status: 409, Code: "serial_taken", Message: "Serial repetido"}}
	session := newServer(t, fake, config.Config{AllowWrites: true})
	out := callJSON(t, session, "home_device_create", map[string]any{
		"home_id": 3, "name": "Luz Sala Demo", "type_id": 1, "dry_run": false,
	})
	if out["error"] != "serial_taken" {
		t.Fatalf("error inesperado: %+v", out)
	}
	if hint, _ := out["hint"].(string); hint == "" {
		t.Fatalf("falta el hint para serial_taken: %+v", out)
	}
}
