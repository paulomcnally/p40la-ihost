package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
)

func newDeviceClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := New(config.Config{BaseURL: server.URL, APIKey: "demo-token", Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("cliente: %v", err)
	}
	return client
}

func TestHomeDeviceClientReads(t *testing.T) {
	var listQuery, detailPath string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/device-types", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []HomeDeviceType{
				{ID: 1, Slug: "light", Name: "Luz", Icon: "bolt", IsSystem: true, SortOrder: 10},
			},
		})
	})
	mux.HandleFunc("GET /api/homes/3/devices", func(w http.ResponseWriter, r *http.Request) {
		listQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(HomeDeviceList{
			Items: []HomeDevice{{
				ID: 10, HomeID: 3, TypeID: 1, Name: "Luz Sala Demo",
				Type: &HomeDeviceType{ID: 1, Slug: "light", Name: "Luz", IsSystem: true},
			}},
			Total: 2, ActiveCount: 1, ArchivedCount: 1,
		})
	})
	mux.HandleFunc("GET /api/homes/3/devices/10", func(w http.ResponseWriter, r *http.Request) {
		detailPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(HomeDevice{
			ID: 10, HomeID: 3, TypeID: 1, Name: "Luz Sala Demo", Status: "active",
			Host: "192.0.2.10", MAC: "02:00:00:00:00:01",
			Attributes:   []HomeDeviceAttribute{{ID: 5, DeviceID: 10, Label: "Voltaje", Value: "110", Unit: "V"}},
			Capabilities: []HomeDeviceCapability{{Capability: "power.onoff", Source: "template"}},
		})
	})
	client := newDeviceClient(t, mux)

	types, err := client.ListHomeDeviceTypes(context.Background())
	if err != nil {
		t.Fatalf("listar tipos: %v", err)
	}
	if len(types) != 1 || types[0].Slug != "light" || !types[0].IsSystem {
		t.Fatalf("tipos inesperados: %+v", types)
	}

	list, err := client.ListHomeDevices(context.Background(), 3, HomeDeviceFilter{
		Status: "active", TypeID: 4, Query: "sala", Limit: 50,
	})
	if err != nil {
		t.Fatalf("listar dispositivos: %v", err)
	}
	if len(list.Items) != 1 || list.Total != 2 || list.Items[0].Name != "Luz Sala Demo" || list.Items[0].Type == nil {
		t.Fatalf("listado inesperado: %+v", list)
	}
	for _, fragment := range []string{"status=active", "type_id=4", "q=sala", "limit=50"} {
		if !strings.Contains(listQuery, fragment) {
			t.Fatalf("query %q no contiene %q", listQuery, fragment)
		}
	}

	detail, err := client.GetHomeDevice(context.Background(), 3, 10)
	if err != nil {
		t.Fatalf("detalle: %v", err)
	}
	if detailPath != "/api/homes/3/devices/10" || detail.Host != "192.0.2.10" ||
		len(detail.Attributes) != 1 || len(detail.Capabilities) != 1 {
		t.Fatalf("detalle inesperado: path=%q %+v", detailPath, detail)
	}
}

func TestHomeDeviceClientWrites(t *testing.T) {
	var sources, paths []string
	var createBody, updateBody HomeDeviceRequest
	var statusBody struct {
		Status string `json:"status"`
	}
	var typeBody HomeDeviceTypeRequest

	writeJSON := func(w http.ResponseWriter, status int, value any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(value)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/device-types", func(w http.ResponseWriter, r *http.Request) {
		sources = append(sources, r.Header.Get("X-P40LA-Source"))
		paths = append(paths, r.URL.Path)
		if err := json.NewDecoder(r.Body).Decode(&typeBody); err != nil {
			t.Errorf("body tipo: %v", err)
		}
		writeJSON(w, http.StatusCreated, HomeDeviceType{ID: 17, Slug: "purificador-demo", Name: typeBody.Name, Icon: "other"})
	})
	mux.HandleFunc("POST /api/homes/3/devices", func(w http.ResponseWriter, r *http.Request) {
		sources = append(sources, r.Header.Get("X-P40LA-Source"))
		paths = append(paths, r.URL.Path)
		if err := json.NewDecoder(r.Body).Decode(&createBody); err != nil {
			t.Errorf("body create: %v", err)
		}
		writeJSON(w, http.StatusCreated, HomeDevice{ID: 10, HomeID: 3, TypeID: createBody.TypeID, Name: createBody.Name, Status: "active"})
	})
	mux.HandleFunc("PUT /api/homes/3/devices/10", func(w http.ResponseWriter, r *http.Request) {
		sources = append(sources, r.Header.Get("X-P40LA-Source"))
		paths = append(paths, r.URL.Path)
		if err := json.NewDecoder(r.Body).Decode(&updateBody); err != nil {
			t.Errorf("body update: %v", err)
		}
		writeJSON(w, http.StatusOK, HomeDevice{ID: 10, HomeID: 3, Name: updateBody.Name, Status: "active"})
	})
	mux.HandleFunc("POST /api/homes/3/devices/10/status", func(w http.ResponseWriter, r *http.Request) {
		sources = append(sources, r.Header.Get("X-P40LA-Source"))
		paths = append(paths, r.URL.Path)
		if err := json.NewDecoder(r.Body).Decode(&statusBody); err != nil {
			t.Errorf("body status: %v", err)
		}
		writeJSON(w, http.StatusOK, HomeDevice{ID: 10, HomeID: 3, Name: "Luz Sala Demo", Status: statusBody.Status})
	})
	mux.HandleFunc("DELETE /api/homes/3/devices/10", func(w http.ResponseWriter, r *http.Request) {
		sources = append(sources, r.Header.Get("X-P40LA-Source"))
		paths = append(paths, r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	})
	client := newDeviceClient(t, mux)

	createdType, err := client.CreateHomeDeviceType(context.Background(), HomeDeviceTypeRequest{Name: "Purificador Demo", Icon: "other"})
	if err != nil || createdType.Slug != "purificador-demo" || typeBody.Name != "Purificador Demo" {
		t.Fatalf("tipo creado inesperado: %v %+v", err, createdType)
	}

	year := 2024
	created, err := client.CreateHomeDevice(context.Background(), 3, HomeDeviceRequest{
		Name: "Luz Sala Demo", TypeID: 1, Year: &year,
		MAC: "02:00:00:00:00:01",
		Attributes: []HomeDeviceAttributeRequest{
			{Label: "Voltaje", Value: "110", Unit: "V"},
		},
		Capabilities: []HomeDeviceCapabilityRequest{
			{Capability: "power.onoff", Source: "template"},
		},
	})
	if err != nil || created.ID != 10 {
		t.Fatalf("alta inesperada: %v %+v", err, created)
	}
	if createBody.Year == nil || *createBody.Year != 2024 || createBody.MAC != "02:00:00:00:00:01" ||
		len(createBody.Attributes) != 1 || len(createBody.Capabilities) != 1 {
		t.Fatalf("body de alta inesperado: %+v", createBody)
	}

	updated, err := client.UpdateHomeDevice(context.Background(), 3, 10, HomeDeviceRequest{Name: "Luz Sala Demo", TypeID: 1, Location: "Comedor"})
	if err != nil || updated.Name != "Luz Sala Demo" || updateBody.Location != "Comedor" {
		t.Fatalf("edición inesperada: %v %+v", err, updated)
	}

	status, err := client.SetHomeDeviceStatus(context.Background(), 3, 10, "archived")
	if err != nil || status.Status != "archived" || statusBody.Status != "archived" {
		t.Fatalf("estado inesperado: %v %+v", err, status)
	}

	if err := client.DeleteHomeDevice(context.Background(), 3, 10); err != nil {
		t.Fatalf("borrado: %v", err)
	}

	for _, source := range sources {
		if source != "mcp" {
			t.Fatalf("X-P40LA-Source = %q, quiero mcp", source)
		}
	}
	if len(paths) != 5 {
		t.Fatalf("llamadas de escritura = %d, quiero 5: %+v", len(paths), paths)
	}
}

func TestHomeDeviceClientMapsErrors(t *testing.T) {
	cases := []struct {
		status int
		code   string
	}{
		{http.StatusNotFound, "device_not_found"},
		{http.StatusConflict, "device_name_taken"},
		{http.StatusBadRequest, "invalid_year"},
	}
	for _, testCase := range cases {
		mux := http.NewServeMux()
		mux.HandleFunc("GET /api/homes/3/devices/10", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(testCase.status)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": testCase.code, "message": "demo"})
		})
		client := newDeviceClient(t, mux)
		_, err := client.GetHomeDevice(context.Background(), 3, 10)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Status != testCase.status || apiErr.Code != testCase.code {
			t.Fatalf("error %d = %v, quiero %s", testCase.status, err, testCase.code)
		}
	}
}
