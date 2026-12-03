// Package residential implementa las tools MCP de residenciales y gastos
// comunes (SPEC-180).
package residential

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// Toolset agrupa las dependencias de las tools.
type Toolset struct {
	client api.ResidentialAPI
	cfg    config.Config
}

// New crea un Toolset.
func New(client api.ResidentialAPI, cfg config.Config) *Toolset {
	return &Toolset{client: client, cfg: cfg}
}

// Register monta las tools de residenciales en el servidor MCP.
func Register(server *mcp.Server, client api.ResidentialAPI, cfg config.Config) {
	New(client, cfg).Register(server)
}

// Register monta las tools del Toolset.
func (t *Toolset) Register(server *mcp.Server) {
	t.registerResidentials(server)
	t.registerExpenses(server)
}

func (t *Toolset) checkWrites() (*mcp.CallToolResult, any, error) {
	if t.cfg.WritesEnabled() {
		return nil, nil, nil
	}
	hint := "Definí P40LA_MCP_ALLOW_WRITES=true o repetí con dry_run=true para previsualizar."
	if t.cfg.IsHTTP() {
		hint = "Definí P40LA_MCP_ALLOW_WRITES=true y P40LA_MCP_REMOTE_WRITES=true, o repetí con dry_run=true para previsualizar."
	}
	result, output, _ := toolkit.ToolError("writes_disabled",
		"Las escrituras están deshabilitadas en este servidor MCP.", hint)
	return result, output, nil
}

func (t *Toolset) writeMode(requested *bool) (bool, *mcp.CallToolResult, any) {
	dryRun := true
	if requested != nil {
		dryRun = *requested
	}
	if !dryRun && !t.cfg.WritesEnabled() {
		result, output, err := t.checkWrites()
		if result != nil {
			return false, result, output
		}
		return false, nil, err
	}
	return dryRun, nil, nil
}

// resolveResidential busca por ID o por nombre exacto (sin distinguir mayúsculas).
func (t *Toolset) resolveResidential(ctx context.Context, id *int64, name string) (*api.Residential, error) {
	if id != nil && *id > 0 {
		return t.client.GetResidential(ctx, *id)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errInvalid("residential_id o residential es obligatorio")
	}
	items, err := t.client.ListResidentials(ctx, false, name)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if strings.EqualFold(strings.TrimSpace(items[i].Name), name) {
			return &items[i], nil
		}
	}
	return nil, errNotFound("residencial no encontrado")
}

type invalidError struct{ message string }

func (e *invalidError) Error() string { return e.message }

func errInvalid(message string) error { return &invalidError{message: message} }

type notFoundError struct{ message string }

func (e *notFoundError) Error() string { return e.message }

func errNotFound(message string) error { return &notFoundError{message: message} }
