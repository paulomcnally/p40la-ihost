package residential

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

type residentialListInput struct {
	Active *bool  `json:"active,omitempty" jsonschema:"Si es true (default) solo devuelve residenciales activos"`
	Query  string `json:"query,omitempty" jsonschema:"Búsqueda por nombre, sin distinguir mayúsculas"`
}

type residentialGetInput struct {
	ResidentialID int64 `json:"residential_id" jsonschema:"ID del residencial (obligatorio)"`
}

type residentialCreateInput struct {
	Name    string  `json:"name" jsonschema:"Nombre del residencial (obligatorio)"`
	Address *string `json:"address,omitempty" jsonschema:"Dirección (opcional)"`
	Notes   *string `json:"notes,omitempty" jsonschema:"Notas (opcional)"`
}

type residentialUpdateInput struct {
	ResidentialID *int64  `json:"residential_id,omitempty" jsonschema:"ID del residencial a editar; usá residential_id o residential"`
	Residential   string  `json:"residential,omitempty" jsonschema:"Nombre del residencial a editar; usá residential_id o residential"`
	Name          *string `json:"name,omitempty" jsonschema:"Nombre nuevo; si se omite se conserva"`
	Address       *string `json:"address,omitempty" jsonschema:"Dirección nueva; cadena vacía la limpia"`
	Notes         *string `json:"notes,omitempty" jsonschema:"Notas nuevas; cadena vacía las limpia"`
	Active        *bool   `json:"active,omitempty" jsonschema:"Si está activo; si se omite se conserva"`
}

type residentialDeleteInput struct {
	ResidentialID *int64 `json:"residential_id,omitempty" jsonschema:"ID del residencial; usá residential_id o residential"`
	Residential   string `json:"residential,omitempty" jsonschema:"Nombre del residencial; usá residential_id o residential"`
	DryRun        *bool  `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) registerResidentials(server *mcp.Server) {
	destructive := true
	openWorld := false

	mcp.AddTool(server, &mcp.Tool{
		Name: "residentials_create",
		Description: "Crea un residencial. Requiere name; address y notes son opcionales. " +
			"Si ya existe un residencial activo con el mismo nombre devuelve already_exists. " +
			"Requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.residentialsCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "residentials_get",
		Description: "Devuelve un residencial por residential_id, con la cantidad de casas y de gastos asociados. " +
			"Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.residentialsGet)

	mcp.AddTool(server, &mcp.Tool{
		Name: "residentials_list",
		Description: "Lista residenciales. active=true (default) filtra los activos; query busca por nombre " +
			"sin distinguir mayúsculas. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.residentialsList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "residentials_update",
		Description: "Edita un residencial. Identificalo con residential_id o residential (nombre). " +
			"name, address, notes y active son opcionales: lo omitido conserva su valor. " +
			"Desactivar un residencial con casas o gastos devuelve residential_in_use. " +
			"Requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: true, OpenWorldHint: &openWorld},
	}, t.residentialsUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "residentials_delete",
		Description: "Elimina lógicamente un residencial. dry_run viene activado por defecto; con false exige " +
			"P40LA_MCP_ALLOW_WRITES. Si tiene casas o gastos asociados la API responde residential_in_use.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.residentialsDelete)
}

func (t *Toolset) residentialsList(ctx context.Context, _ *mcp.CallToolRequest, in residentialListInput) (*mcp.CallToolResult, any, error) {
	activeOnly := true
	if in.Active != nil {
		activeOnly = *in.Active
	}
	items, err := t.client.ListResidentials(ctx, activeOnly, in.Query)
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{"items": items, "count": len(items)})
}

func (t *Toolset) residentialsGet(ctx context.Context, _ *mcp.CallToolRequest, in residentialGetInput) (*mcp.CallToolResult, any, error) {
	if in.ResidentialID <= 0 {
		return toolkit.ToolError("invalid_request", "residential_id debe ser mayor que cero", "")
	}
	item, err := t.client.GetResidential(ctx, in.ResidentialID)
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(item)
}

func (t *Toolset) residentialsCreate(ctx context.Context, _ *mcp.CallToolRequest, in residentialCreateInput) (*mcp.CallToolResult, any, error) {
	if result, output, err := t.checkWrites(); result != nil {
		return result, output, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return toolkit.ToolError("invalid_request", "name es obligatorio", "")
	}
	items, err := t.client.ListResidentials(ctx, false, name)
	if err != nil {
		return toolkit.APIError(err)
	}
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(item.Name), name) {
			return toolkit.ToolError("already_exists", "Ya existe un residencial con ese nombre.",
				"Usá el existente o elegí otro nombre.")
		}
	}
	created, err := t.client.CreateResidential(ctx, api.ResidentialRequest{
		Name:    &name,
		Address: in.Address,
		Notes:   in.Notes,
	})
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{"status": "created", "residential": created})
}

func (t *Toolset) residentialsUpdate(ctx context.Context, _ *mcp.CallToolRequest, in residentialUpdateInput) (*mcp.CallToolResult, any, error) {
	if result, output, err := t.checkWrites(); result != nil {
		return result, output, err
	}
	current, err := t.resolveResidential(ctx, in.ResidentialID, in.Residential)
	if err != nil {
		return residentialError(err)
	}
	updated, err := t.client.UpdateResidential(ctx, current.ID, api.ResidentialRequest{
		Name:    in.Name,
		Address: in.Address,
		Notes:   in.Notes,
		Active:  in.Active,
	})
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{"status": "updated", "residential": updated})
}

func (t *Toolset) residentialsDelete(ctx context.Context, _ *mcp.CallToolRequest, in residentialDeleteInput) (*mcp.CallToolResult, any, error) {
	dryRun, result, output := t.writeMode(in.DryRun)
	if result != nil {
		return result, output, nil
	}
	current, err := t.resolveResidential(ctx, in.ResidentialID, in.Residential)
	if err != nil {
		return residentialError(err)
	}
	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":      "planned",
			"dry_run":     true,
			"residential": current,
			"hint":        "Repetí con dry_run=false para eliminar. La API rechaza si tiene casas o gastos.",
		})
	}
	if err := t.client.DeleteResidential(ctx, current.ID); err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{
		"status":         "deleted",
		"dry_run":        false,
		"residential_id": current.ID,
	})
}

func residentialError(err error) (*mcp.CallToolResult, any, error) {
	var invalid *invalidError
	if errors.As(err, &invalid) {
		return toolkit.ToolError("invalid_request", invalid.Error(), "")
	}
	var notFound *notFoundError
	if errors.As(err, &notFound) {
		return toolkit.ToolError("not_found", notFound.Error(),
			"Verificá el ID o usá residentials_list para obtener los residenciales disponibles.")
	}
	return toolkit.APIError(err)
}
