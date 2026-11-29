// Command mcp-crud valida la cobertura CRUD de las tools MCP (regla
// DELIV-MCP-CRUD). Es un guardrail de desarrollo: no se ejecuta en el iHost.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

const (
	manifestPath  = "docs/mcp/tools/crud-coverage.json"
	contractsPath = "docs/mcp/tools/contracts.json"
)

type manifest struct {
	Version     int      `json:"version"`
	Description string   `json:"description"`
	Entities    []entity `json:"entities"`
}

type entity struct {
	Entity     string            `json:"entity"`
	Kind       string            `json:"kind"`
	Specs      []string          `json:"specs"`
	Migrations []string          `json:"migrations"`
	Operations map[string]string `json:"operations"`
}

type contractFile struct {
	Tools []contractTool `json:"tools"`
}

type contractTool struct {
	Name        string `json:"name"`
	Annotations struct {
		ReadOnlyHint bool `json:"readOnlyHint"`
	} `json:"annotations"`
}

func main() {
	staged := false
	checkMap := false
	for _, arg := range os.Args[1:] {
		switch arg {
		case "--staged":
			staged = true
		case "--check-map":
			checkMap = true
		default:
			fail("argumento desconocido: %s", arg)
		}
	}
	if !staged && !checkMap {
		checkMap = true
	}

	m, err := loadManifest(manifestPath)
	if err != nil {
		fail("%v", err)
	}
	contracts, err := loadContracts(contractsPath)
	if err != nil {
		fail("%v", err)
	}
	if err := validateManifest(m, contracts); err != nil {
		fail("%v", err)
	}

	if staged {
		files, err := stagedFiles()
		if err != nil {
			fail("leer archivos staged: %v", err)
		}
		if err := validateStaged(m, files, readStaged); err != nil {
			fail("%v", err)
		}
	}

	fmt.Printf("[mcp-crud] ✓ %d entidades CRUD cubiertas y tools con anotaciones correctas\n", len(m.Entities))
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[mcp-crud] ⛔ "+format+"\n", args...)
	os.Exit(1)
}

func loadManifest(path string) (*manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("leer manifiesto CRUD: %w", err)
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("decodificar %s: %w", path, err)
	}
	if m.Version != 1 {
		return nil, fmt.Errorf("versión de manifiesto CRUD no soportada: %d", m.Version)
	}
	if len(m.Entities) == 0 {
		return nil, fmt.Errorf("el manifiesto CRUD no tiene entidades")
	}
	return &m, nil
}

func loadContracts(path string) (map[string]contractTool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("leer contratos: %w", err)
	}
	var file contractFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("decodificar %s: %w", path, err)
	}
	out := make(map[string]contractTool, len(file.Tools))
	for _, tool := range file.Tools {
		out[tool.Name] = tool
	}
	return out, nil
}

func validateManifest(m *manifest, contracts map[string]contractTool) error {
	seen := map[string]bool{}
	for _, entity := range m.Entities {
		if entity.Entity == "" {
			return fmt.Errorf("entidad sin nombre")
		}
		if seen[entity.Entity] {
			return fmt.Errorf("entidad duplicada: %s", entity.Entity)
		}
		seen[entity.Entity] = true
		if entity.Kind != "crud" && entity.Kind != "support" {
			return fmt.Errorf("%s: kind debe ser crud o support", entity.Entity)
		}
		if len(entity.Specs) == 0 {
			return fmt.Errorf("%s: declarar al menos una spec", entity.Entity)
		}
		if len(entity.Migrations) == 0 {
			return fmt.Errorf("%s: declarar las migraciones que tocan la entidad", entity.Entity)
		}
		for _, migration := range entity.Migrations {
			if _, err := os.Stat("migrations/" + migration); err != nil {
				return fmt.Errorf("%s: migración inexistente %s", entity.Entity, migration)
			}
		}
		if entity.Kind == "support" {
			continue
		}
		for _, op := range []string{"create", "update", "delete"} {
			if entity.Operations[op] == "" {
				return fmt.Errorf("%s: falta la operación CRUD %q", entity.Entity, op)
			}
		}
		if entity.Operations["read"] == "" && entity.Operations["list"] == "" {
			return fmt.Errorf("%s: falta read o list", entity.Entity)
		}
		names := make([]string, 0, len(entity.Operations))
		for op, toolName := range entity.Operations {
			names = append(names, op+"="+toolName)
			tool, ok := contracts[toolName]
			if !ok {
				return fmt.Errorf("%s: la tool %q de %s no existe en contracts.json", entity.Entity, toolName, op)
			}
			read := op == "read" || op == "list"
			if read && !tool.Annotations.ReadOnlyHint {
				return fmt.Errorf("%s: %s debe ser una tool de lectura (readOnlyHint=true)", entity.Entity, toolName)
			}
			if !read && tool.Annotations.ReadOnlyHint {
				return fmt.Errorf("%s: %s debe ser una tool de escritura (readOnlyHint=false)", entity.Entity, toolName)
			}
		}
		sort.Strings(names)
	}
	return nil
}

func stagedFiles() ([]string, error) {
	cmd := exec.Command("git", "diff", "--cached", "--name-only", "--diff-filter=ACMR")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var files []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			files = append(files, line)
		}
	}
	return files, nil
}

func readStaged(path string) ([]byte, error) {
	return exec.Command("git", "show", ":"+path).Output()
}

var tablePattern = regexp.MustCompile(`(?im)^\s*(CREATE\s+TABLE(?:\s+IF\s+NOT\s+EXISTS)?|ALTER\s+TABLE|DROP\s+TABLE(?:\s+IF\s+EXISTS)?)\s+["` + "`" + `]?([A-Za-z0-9_]+)`)

func parseTables(sql string) []string {
	set := map[string]bool{}
	for _, match := range tablePattern.FindAllStringSubmatch(sql, -1) {
		name := normalizeTable(match[2])
		if name != "" {
			set[name] = true
		}
	}
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func normalizeTable(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.TrimSuffix(name, "_new")
	return name
}

func validateStaged(m *manifest, files []string, read func(string) ([]byte, error)) error {
	byEntity := map[string]entity{}
	for _, entity := range m.Entities {
		byEntity[entity.Entity] = entity
	}
	for _, path := range files {
		switch {
		case strings.HasPrefix(path, "migrations/") && strings.HasSuffix(path, ".sql"):
			data, err := read(path)
			if err != nil {
				return fmt.Errorf("leer migración staged %s: %w", path, err)
			}
			migration := strings.TrimPrefix(path, "migrations/")
			if _, ok := entityByMigration(m, migration); !ok {
				return fmt.Errorf("la migración %s no está declarada en %s", migration, manifestPath)
			}
			for _, table := range parseTables(string(data)) {
				entity, ok := byEntity[table]
				if !ok {
					return fmt.Errorf("la tabla %s (en %s) no tiene entrada CRUD en %s", table, migration, manifestPath)
				}
				if !contains(entity.Migrations, migration) {
					return fmt.Errorf("%s: la migración %s no está declarada en la entidad", entity.Entity, migration)
				}
			}
		case strings.HasPrefix(path, "docs/specs/SPEC-") && strings.HasSuffix(path, ".md"):
			data, err := read(path)
			if err != nil {
				return fmt.Errorf("leer spec staged %s: %w", path, err)
			}
			text := string(data)
			if strings.Contains(text, "## Impacto en tools MCP") && !strings.Contains(strings.ToLower(text), "cobertura crud") {
				return fmt.Errorf("%s: falta la sección «Cobertura CRUD» con las tools que cubren las entidades tocadas", path)
			}
		}
	}
	return nil
}

func entityByMigration(m *manifest, migration string) (entity, bool) {
	for _, entity := range m.Entities {
		if contains(entity.Migrations, migration) {
			return entity, true
		}
	}
	return entity{}, false
}

func contains(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}
