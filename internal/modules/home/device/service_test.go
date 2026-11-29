package device

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/db"
)

func newTestService(t *testing.T) (*Service, *sql.DB, int64, int64) {
	t.Helper()
	database, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "devices.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("abrir db: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	migrationsDir, err := filepath.Abs("../../../../migrations")
	if err != nil {
		t.Fatalf("ruta de migraciones: %v", err)
	}
	if err := db.Migrate(database, migrationsDir); err != nil {
		t.Fatalf("migrar: %v", err)
	}
	res, err := database.Exec(`INSERT INTO homes (name) VALUES ('Casa Demo')`)
	if err != nil {
		t.Fatalf("insertar vivienda: %v", err)
	}
	homeID, _ := res.LastInsertId()
	res, err = database.Exec(`INSERT INTO homes (name) VALUES ('Casa Dos Demo')`)
	if err != nil {
		t.Fatalf("insertar segunda vivienda: %v", err)
	}
	otherHomeID, _ := res.LastInsertId()

	service := NewService(NewStorage(database))
	service.SetClock(func() time.Time { return time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC) })
	return service, database, homeID, otherHomeID
}

func typeID(t *testing.T, database *sql.DB, slug string) int64 {
	t.Helper()
	var id int64
	if err := database.QueryRow(`SELECT id FROM home_device_types WHERE slug = ?`, slug).Scan(&id); err != nil {
		t.Fatalf("tipo %s: %v", slug, err)
	}
	return id
}

func validDevice(t *testing.T, database *sql.DB) Input {
	t.Helper()
	year := 2024
	return Input{
		Name:           "Luz Sala Demo",
		TypeID:         typeID(t, database, "light"),
		Brand:          "Proveedor Demo",
		Model:          "Modelo Demo",
		Year:           &year,
		SerialNumber:   "demo-serial-001",
		Location:       "Sala",
		Notes:          "",
		Protocol:       "ewelink-ihost",
		Host:           "192.0.2.10",
		MAC:            "02:00:00:00:00:01",
		IntegrationRef: "demo-hub-001",
		Attributes: []AttributeInput{
			{Label: "Voltaje", Value: "110", Unit: "V"},
			{Label: "Potencia", Value: "9", Unit: "W"},
		},
		Capabilities: []CapabilityInput{
			{Capability: "power.onoff", Source: "template"},
			{Capability: "brightness", Source: "manual"},
		},
	}
}

func validationCode(t *testing.T, err error) string {
	t.Helper()
	var validation *ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("se esperaba ValidationError, se obtuvo %v", err)
	}
	return validation.Code
}

func TestListTypesReturnsSeeds(t *testing.T) {
	ctx := context.Background()
	service, _, _, _ := newTestService(t)

	items, err := service.ListTypes(ctx)
	if err != nil {
		t.Fatalf("listar tipos: %v", err)
	}
	if len(items) != 16 {
		t.Fatalf("tipos = %d, esperados 16", len(items))
	}
	if items[0].Slug != "light" || !items[0].IsSystem || items[0].SortOrder != 10 {
		t.Fatalf("primer tipo = %+v", items[0])
	}
	if items[len(items)-1].Slug != "other" || items[len(items)-1].SortOrder != 160 {
		t.Fatalf("último tipo = %+v", items[len(items)-1])
	}
}

func TestCreateTypeGeneratesSlugAndRejectsDuplicate(t *testing.T) {
	ctx := context.Background()
	service, _, _, _ := newTestService(t)

	created, err := service.CreateType(ctx, TypeInput{Name: "  Purificador de aire ", Icon: "other"})
	if err != nil {
		t.Fatalf("crear tipo: %v", err)
	}
	if created.Slug != "purificador-de-aire" || created.Name != "Purificador de aire" {
		t.Fatalf("tipo creado = %+v", created)
	}
	if created.IsSystem || created.SortOrder != 0 {
		t.Fatalf("un tipo propio no debería ser del sistema: %+v", created)
	}
	if _, err := service.CreateType(ctx, TypeInput{Name: "Purificador de Aire"}); err == nil {
		t.Fatal("el duplicado normalizado debería fallar")
	} else if code := validationCode(t, err); code != "type_exists" {
		t.Fatalf("código de duplicado = %q", code)
	}
	if _, err := service.CreateType(ctx, TypeInput{Name: "   "}); err == nil {
		t.Fatal("un tipo sin nombre debería fallar")
	}
}

func TestCreateDevicePersistsDetailAndDefaults(t *testing.T) {
	ctx := context.Background()
	service, database, homeID, _ := newTestService(t)

	created, err := service.Create(ctx, homeID, validDevice(t, database))
	if err != nil {
		t.Fatalf("crear dispositivo: %v", err)
	}
	if created.Status != StatusActive {
		t.Fatalf("estado inicial = %q", created.Status)
	}
	if created.NameNormalized != "luz sala demo" {
		t.Fatalf("nombre normalizado = %q", created.NameNormalized)
	}
	if created.MAC != "02:00:00:00:00:01" {
		t.Fatalf("MAC = %q", created.MAC)
	}
	if created.Type == nil || created.Type.Slug != "light" {
		t.Fatalf("tipo embebido = %+v", created.Type)
	}
	if created.AttributeCount != 2 || created.CapabilityCount != 2 {
		t.Fatalf("contadores = %d/%d", created.AttributeCount, created.CapabilityCount)
	}
	if len(created.Attributes) != 2 || created.Attributes[0].Label != "Voltaje" || created.Attributes[1].Label != "Potencia" {
		t.Fatalf("atributos = %+v", created.Attributes)
	}
	if len(created.Capabilities) != 2 || created.Capabilities[0].Capability != "brightness" {
		t.Fatalf("capabilities = %+v", created.Capabilities)
	}
	if created.Year == nil || *created.Year != 2024 {
		t.Fatalf("año = %v", created.Year)
	}

	got, err := service.Get(ctx, homeID, created.ID)
	if err != nil {
		t.Fatalf("obtener dispositivo: %v", err)
	}
	if got.Protocol != "ewelink-ihost" || got.Host != "192.0.2.10" || got.IntegrationRef != "demo-hub-001" {
		t.Fatalf("binding = %+v", got)
	}
}

func TestDeviceNameSerialAndMACAreUniqueAmongActive(t *testing.T) {
	ctx := context.Background()
	service, database, homeID, _ := newTestService(t)

	first, err := service.Create(ctx, homeID, validDevice(t, database))
	if err != nil {
		t.Fatalf("crear primer dispositivo: %v", err)
	}

	duplicateName := validDevice(t, database)
	duplicateName.Name = "luz sala demo"
	duplicateName.SerialNumber = ""
	duplicateName.MAC = ""
	if _, err := service.Create(ctx, homeID, duplicateName); err == nil {
		t.Fatal("el nombre duplicado debería fallar")
	} else if code := validationCode(t, err); code != "device_name_taken" {
		t.Fatalf("código de nombre = %q", code)
	}

	duplicateSerial := validDevice(t, database)
	duplicateSerial.Name = "Luz Comedor Demo"
	duplicateSerial.MAC = ""
	if _, err := service.Create(ctx, homeID, duplicateSerial); err == nil {
		t.Fatal("el serial duplicado debería fallar")
	} else if code := validationCode(t, err); code != "serial_taken" {
		t.Fatalf("código de serial = %q", code)
	}

	duplicateMAC := validDevice(t, database)
	duplicateMAC.Name = "Luz Patio Demo"
	duplicateMAC.SerialNumber = ""
	if _, err := service.Create(ctx, homeID, duplicateMAC); err == nil {
		t.Fatal("la MAC duplicada debería fallar")
	} else if code := validationCode(t, err); code != "mac_taken" {
		t.Fatalf("código de MAC = %q", code)
	}

	if _, err := service.SetStatus(ctx, homeID, first.ID, StatusInput{Status: StatusArchived}); err != nil {
		t.Fatalf("archivar: %v", err)
	}
	replacement, err := service.Create(ctx, homeID, validDevice(t, database))
	if err != nil {
		t.Fatalf("crear reemplazo con el archivado fuera de juego: %v", err)
	}
	if _, err := service.SetStatus(ctx, homeID, first.ID, StatusInput{Status: StatusActive}); err == nil {
		t.Fatal("restaurar con nombre/serial/MAC tomados debería fallar")
	} else if code := validationCode(t, err); code != "device_name_taken" {
		t.Fatalf("código al restaurar = %q", code)
	}

	// Un dispositivo archivado puede editarse sin bloquear por unicidad.
	archivedUpdate := validDevice(t, database)
	archivedUpdate.Name = "Luz Sala Demo"
	archivedUpdate.SerialNumber = "demo-serial-001"
	archivedUpdate.MAC = "02:00:00:00:00:01"
	archived, err := service.Update(ctx, homeID, first.ID, archivedUpdate)
	if err != nil {
		t.Fatalf("editar archivado: %v", err)
	}
	if archived.Status != StatusArchived {
		t.Fatalf("el update no debe cambiar el estado: %q", archived.Status)
	}
	if replacement.ID == archived.ID {
		t.Fatal("ids inesperados")
	}
}

func TestUpdateReplacesAttributesAndCapabilities(t *testing.T) {
	ctx := context.Background()
	service, database, homeID, _ := newTestService(t)

	created, err := service.Create(ctx, homeID, validDevice(t, database))
	if err != nil {
		t.Fatalf("crear dispositivo: %v", err)
	}

	updatedInput := validDevice(t, database)
	updatedInput.Name = "Luz Sala Renombrada"
	updatedInput.Brand = "Marca Demo"
	updatedInput.Attributes = []AttributeInput{{Label: "Capacidad", Value: "1.5", Unit: "L"}}
	updatedInput.Capabilities = []CapabilityInput{{Capability: "power.toggle", Source: "manual"}}
	updated, err := service.Update(ctx, homeID, created.ID, updatedInput)
	if err != nil {
		t.Fatalf("editar dispositivo: %v", err)
	}
	if updated.Name != "Luz Sala Renombrada" || updated.Brand != "Marca Demo" {
		t.Fatalf("dispositivo editado = %+v", updated)
	}
	if updated.AttributeCount != 1 || updated.Attributes[0].Label != "Capacidad" {
		t.Fatalf("atributos tras editar = %+v", updated.Attributes)
	}
	if updated.CapabilityCount != 1 || updated.Capabilities[0].Capability != "power.toggle" {
		t.Fatalf("capabilities tras editar = %+v", updated.Capabilities)
	}
}

func TestValidationRejectsInvalidValues(t *testing.T) {
	ctx := context.Background()
	service, database, homeID, _ := newTestService(t)

	cases := []struct {
		name   string
		mutate func(*Input)
		code   string
	}{
		{"sin nombre", func(input *Input) { input.Name = "  " }, "invalid_request"},
		{"año antiguo", func(input *Input) { year := 1800; input.Year = &year }, "invalid_year"},
		{"año futuro", func(input *Input) { year := 2100; input.Year = &year }, "invalid_year"},
		{"mac inválida", func(input *Input) { input.MAC = "02:00:00:00:00" }, "invalid_mac"},
		{"host inválido", func(input *Input) { input.Host = "-host" }, "invalid_host"},
		{"protocolo inválido", func(input *Input) { input.Protocol = "telnet" }, "invalid_request"},
		{"capability inválida", func(input *Input) {
			input.Capabilities = []CapabilityInput{{Capability: "power.explode"}}
		}, "invalid_capability"},
		{"capability duplicada", func(input *Input) {
			input.Capabilities = []CapabilityInput{
				{Capability: "power.onoff"},
				{Capability: "power.onoff", Source: "manual"},
			}
		}, "invalid_capability"},
		{"origen observed", func(input *Input) {
			input.Capabilities = []CapabilityInput{{Capability: "power.onoff", Source: "observed"}}
		}, "invalid_capability"},
		{"atributo sin etiqueta", func(input *Input) {
			input.Attributes = []AttributeInput{{Value: "110"}}
		}, "invalid_request"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := validDevice(t, database)
			testCase.mutate(&input)
			_, err := service.Create(ctx, homeID, input)
			if err == nil {
				t.Fatal("se esperaba error de validación")
			}
			if code := validationCode(t, err); code != testCase.code {
				t.Fatalf("código = %q, esperado %q", code, testCase.code)
			}
		})
	}

	tooMany := validDevice(t, database)
	tooMany.Name = "Dispositivo con muchos datos"
	tooMany.Attributes = make([]AttributeInput, 0, MaxAttributes+1)
	for i := 0; i <= MaxAttributes; i++ {
		tooMany.Attributes = append(tooMany.Attributes, AttributeInput{
			Label: "Dato", Value: "valor", Unit: "u",
		})
	}
	if _, err := service.Create(ctx, homeID, tooMany); err == nil {
		t.Fatal("31 atributos deberían fallar")
	} else if code := validationCode(t, err); code != "too_many_attributes" {
		t.Fatalf("código = %q", code)
	}

	noType := validDevice(t, database)
	noType.TypeID = 9999
	if _, err := service.Create(ctx, homeID, noType); err == nil {
		t.Fatal("un tipo inexistente debería fallar")
	} else if code := validationCode(t, err); code != "invalid_type" {
		t.Fatalf("código = %q", code)
	}
}

func TestDeleteCascadesAndHomesAreIsolated(t *testing.T) {
	ctx := context.Background()
	service, database, homeID, otherHomeID := newTestService(t)

	created, err := service.Create(ctx, homeID, validDevice(t, database))
	if err != nil {
		t.Fatalf("crear dispositivo: %v", err)
	}
	if _, err := service.Get(ctx, otherHomeID, created.ID); !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("el dispositivo de otra vivienda debería dar 404, se obtuvo %v", err)
	}
	if _, err := service.Get(ctx, 9999, created.ID); !errors.Is(err, ErrHomeNotFound) {
		t.Fatalf("la vivienda inexistente debería dar 404, se obtuvo %v", err)
	}
	if err := service.Delete(ctx, homeID, created.ID); err != nil {
		t.Fatalf("eliminar dispositivo: %v", err)
	}
	if _, err := service.Get(ctx, homeID, created.ID); !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("el dispositivo eliminado debería dar 404, se obtuvo %v", err)
	}
	var children int
	if err := database.QueryRow(`
		SELECT (SELECT COUNT(*) FROM home_device_attributes) + (SELECT COUNT(*) FROM home_device_capabilities)
	`).Scan(&children); err != nil {
		t.Fatal(err)
	}
	if children != 0 {
		t.Fatalf("la cascada dejó %d hijos", children)
	}
}

func TestListFiltersCountsAndSearch(t *testing.T) {
	ctx := context.Background()
	service, database, homeID, _ := newTestService(t)

	light, err := service.Create(ctx, homeID, validDevice(t, database))
	if err != nil {
		t.Fatalf("crear luz: %v", err)
	}
	tv := validDevice(t, database)
	tv.Name = "Televisor Sala Demo"
	tv.TypeID = typeID(t, database, "tv")
	tv.SerialNumber = "demo-serial-002"
	tv.MAC = "02:00:00:00:00:02"
	tv.Brand = "Marca Demo"
	television, err := service.Create(ctx, homeID, tv)
	if err != nil {
		t.Fatalf("crear televisor: %v", err)
	}
	if _, err := service.SetStatus(ctx, homeID, television.ID, StatusInput{Status: StatusArchived}); err != nil {
		t.Fatalf("archivar televisor: %v", err)
	}

	all, err := service.List(ctx, homeID, Filter{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if all.Total != 2 || all.ActiveCount != 1 || all.ArchivedCount != 1 {
		t.Fatalf("contadores = %d/%d/%d", all.Total, all.ActiveCount, all.ArchivedCount)
	}
	if len(all.Items) != 2 || all.Items[0].Status != StatusActive {
		t.Fatalf("el listado debe ordenar activos primero: %+v", all.Items)
	}

	archivedOnly, err := service.List(ctx, homeID, Filter{Status: StatusArchived})
	if err != nil {
		t.Fatalf("filtrar archivados: %v", err)
	}
	if len(archivedOnly.Items) != 1 || archivedOnly.Items[0].ID != television.ID {
		t.Fatalf("archivados = %+v", archivedOnly.Items)
	}

	byType, err := service.List(ctx, homeID, Filter{TypeID: light.TypeID})
	if err != nil {
		t.Fatalf("filtrar por tipo: %v", err)
	}
	if len(byType.Items) != 1 || byType.Items[0].ID != light.ID {
		t.Fatalf("tipo = %+v", byType.Items)
	}

	for _, query := range []string{"televisor", "marca demo", "demo-serial-002"} {
		found, err := service.List(ctx, homeID, Filter{Query: query})
		if err != nil {
			t.Fatalf("buscar %q: %v", query, err)
		}
		if len(found.Items) != 1 || found.Items[0].ID != television.ID {
			t.Fatalf("búsqueda %q = %+v", query, found.Items)
		}
	}

	accented, err := service.List(ctx, homeID, Filter{Query: "TELEVISOR"})
	if err != nil || len(accented.Items) != 1 {
		t.Fatalf("búsqueda normalizada = %+v, %v", accented, err)
	}

	if _, err := service.List(ctx, homeID, Filter{Status: "deleted"}); err == nil {
		t.Fatal("un estado inválido debería fallar")
	} else if code := validationCode(t, err); code != "invalid_status" {
		t.Fatalf("código = %q", code)
	}
}

func TestHostAcceptsHostnameAndRejectsResolution(t *testing.T) {
	ctx := context.Background()
	service, database, homeID, _ := newTestService(t)

	input := validDevice(t, database)
	input.Host = "ihost.local"
	if _, err := service.Create(ctx, homeID, input); err != nil {
		t.Fatalf("hostname válido: %v", err)
	}

	input = validDevice(t, database)
	input.Name = "Dispositivo IPv6"
	input.Host = "2001:db8::1"
	input.SerialNumber = ""
	input.MAC = ""
	if _, err := service.Create(ctx, homeID, input); err == nil {
		t.Fatal("IPv6 no es una IPv4 válida en la etapa 1")
	} else if code := validationCode(t, err); code != "invalid_host" {
		t.Fatalf("código = %q", code)
	}

	if strings.TrimSpace(normalizeName("  Luz  SALA ")) != "luz sala" {
		t.Fatalf("normalización inesperada: %q", normalizeName("  Luz  SALA "))
	}
}
