package main

import (
	"os"
	"strings"
	"testing"
)

func TestParseTablesNormalizesRebuild(t *testing.T) {
	sql := `
		CREATE TABLE services_new (id INTEGER PRIMARY KEY);
		DROP TABLE services;
		ALTER TABLE services_new RENAME TO services;
		CREATE TABLE IF NOT EXISTS "auto_rentals" (id INTEGER PRIMARY KEY);
		ALTER TABLE institutions ADD COLUMN scope TEXT;
		DROP TABLE IF EXISTS auto_rentals;
	`
	got := strings.Join(parseTables(sql), ",")
	want := "auto_rentals,institutions,services"
	if got != want {
		t.Fatalf("tablas = %q, quiero %q", got, want)
	}
}

func TestValidateManifestRejectsMissingTool(t *testing.T) {
	root := repoRoot(t)
	m := &manifest{
		Version: 1,
		Entities: []entity{{
			Entity:     "services",
			Kind:       "crud",
			Specs:      []string{"SPEC-167"},
			Migrations: []string{"0064_services_scope_institutions_scope.up.sql"},
			Operations: map[string]string{
				"create": "services_create",
				"read":   "services_get",
				"update": "services_missing",
				"delete": "services_delete",
			},
		}},
	}
	contracts := map[string]contractTool{
		"services_create": {Name: "services_create"},
		"services_get":    {Name: "services_get", Annotations: readOnlyAnnotations(true)},
		"services_delete": {Name: "services_delete"},
	}
	_ = root
	if err := validateManifest(m, contracts); err == nil || !strings.Contains(err.Error(), "no existe") {
		t.Fatalf("error = %v, quiero tool inexistente", err)
	}
}

func TestValidateManifestRejectsWrongAnnotations(t *testing.T) {
	_ = repoRoot(t)
	m := &manifest{
		Version: 1,
		Entities: []entity{{
			Entity:     "services",
			Kind:       "crud",
			Specs:      []string{"SPEC-167"},
			Migrations: []string{"0064_services_scope_institutions_scope.up.sql"},
			Operations: map[string]string{
				"create": "services_create",
				"read":   "services_get",
				"update": "services_update",
				"delete": "services_delete",
			},
		}},
	}
	contracts := map[string]contractTool{
		"services_create": {Name: "services_create"},
		"services_get":    {Name: "services_get", Annotations: readOnlyAnnotations(false)},
		"services_update": {Name: "services_update"},
		"services_delete": {Name: "services_delete"},
	}
	if err := validateManifest(m, contracts); err == nil || !strings.Contains(err.Error(), "lectura") {
		t.Fatalf("error = %v, quiero anotación de lectura", err)
	}
}

func TestValidateStagedRequiresMigrationCoverage(t *testing.T) {
	_ = repoRoot(t)
	m := &manifest{
		Version: 1,
		Entities: []entity{{
			Entity:     "services",
			Kind:       "crud",
			Specs:      []string{"SPEC-167"},
			Migrations: []string{"0064_services_scope_institutions_scope.up.sql"},
			Operations: map[string]string{
				"create": "services_create",
				"read":   "services_get",
				"update": "services_update",
				"delete": "services_delete",
			},
		}},
	}
	files := []string{"migrations/0065_auto_rentals.up.sql"}
	read := func(string) ([]byte, error) { return []byte("CREATE TABLE auto_rentals (id INTEGER);"), nil }
	if err := validateStaged(m, files, read); err == nil || !strings.Contains(err.Error(), "no está declarada") {
		t.Fatalf("error = %v, quiero migración sin declarar", err)
	}
}

func TestValidateStagedRequiresTableEntity(t *testing.T) {
	_ = repoRoot(t)
	m := &manifest{
		Version: 1,
		Entities: []entity{{
			Entity:     "services",
			Kind:       "crud",
			Specs:      []string{"SPEC-167"},
			Migrations: []string{"0064_services_scope_institutions_scope.up.sql"},
			Operations: map[string]string{
				"create": "services_create",
				"read":   "services_get",
				"update": "services_update",
				"delete": "services_delete",
			},
		}},
	}
	files := []string{"migrations/0064_services_scope_institutions_scope.up.sql"}
	read := func(string) ([]byte, error) { return []byte("CREATE TABLE otra_tabla (id INTEGER);"), nil }
	if err := validateStaged(m, files, read); err == nil || !strings.Contains(err.Error(), "no tiene entrada CRUD") {
		t.Fatalf("error = %v, quiero tabla sin entrada", err)
	}
}

func readOnlyAnnotations(value bool) struct {
	ReadOnlyHint bool `json:"readOnlyHint"`
} {
	var a struct {
		ReadOnlyHint bool `json:"readOnlyHint"`
	}
	a.ReadOnlyHint = value
	return a
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(wd, "/scripts/mcp-crud") {
		if err := os.Chdir("../.."); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chdir(wd) })
	}
	return wd
}
