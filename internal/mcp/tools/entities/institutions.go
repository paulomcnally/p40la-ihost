package entities

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// InstitutionsCreateInput es la entrada de institutions_create.
type InstitutionsCreateInput struct {
	Name       string `json:"name" jsonschema:"Nombre de la institución (obligatorio)"`
	CategoryID *int64 `json:"category_id,omitempty" jsonschema:"ID de la categoría (opcional; gana sobre category)"`
	Category   string `json:"category,omitempty" jsonschema:"Clave o nombre de la categoría (opcional)"`
	Scope      string `json:"scope,omitempty" jsonschema:"Visibilidad: home, auto o both (default both)"`
}

// InstitutionsUpdateInput es la entrada de institutions_update.
type InstitutionsUpdateInput struct {
	InstitutionID int64   `json:"institution_id" jsonschema:"ID de la institución (obligatorio)"`
	Name          *string `json:"name,omitempty" jsonschema:"Nombre de la institución"`
	CategoryID    *int64  `json:"category_id,omitempty" jsonschema:"ID de la categoría"`
	Category      *string `json:"category,omitempty" jsonschema:"Clave o nombre de la categoría"`
	Scope         *string `json:"scope,omitempty" jsonschema:"Visibilidad: home, auto o both"`
}

// InstitutionsDeleteInput es la entrada de institutions_delete.
type InstitutionsDeleteInput struct {
	InstitutionID int64 `json:"institution_id" jsonschema:"ID de la institución (obligatorio)"`
	DryRun        *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) institutionsUpdate(ctx context.Context, _ *mcp.CallToolRequest, in InstitutionsUpdateInput) (*mcp.CallToolResult, any, error) {
	if result, output, err := t.checkWrites(); result != nil {
		return result, output, err
	}
	if in.InstitutionID <= 0 {
		return toolkit.ToolError("invalid_request", "institution_id es obligatorio.", "")
	}
	current, err := t.findInstitution(ctx, in.InstitutionID)
	if err != nil {
		return toResult(err)
	}

	name := current.Name
	if in.Name != nil {
		name = strings.TrimSpace(*in.Name)
		if name == "" {
			return toolkit.ToolError("invalid_request", "name no puede quedar vacío.", "")
		}
	}
	categoryID := current.CategoryID
	if in.CategoryID != nil {
		category, err := t.resolveCategory(ctx, in.CategoryID, "")
		if err != nil {
			return toResult(err)
		}
		categoryID = &category.ID
	} else if in.Category != nil {
		category, err := t.resolveCategory(ctx, nil, *in.Category)
		if err != nil {
			return toResult(err)
		}
		categoryID = &category.ID
	}
	scope := current.Scope
	if in.Scope != nil {
		scope = strings.ToLower(strings.TrimSpace(*in.Scope))
		if scope != "home" && scope != "auto" && scope != "both" {
			return toolkit.ToolError("invalid_value", "scope debe ser home, auto o both.", "Valores válidos: home, auto, both.")
		}
	}

	updater, ok := t.client.(interface {
		UpdateInstitution(context.Context, int64, api.InstitutionCreateRequest) (*api.Institution, error)
	})
	if !ok {
		return toolkit.ToolError("unsupported", "El cliente MCP no soporta editar instituciones.", "")
	}
	updated, err := updater.UpdateInstitution(ctx, in.InstitutionID, api.InstitutionCreateRequest{
		Name:       name,
		CategoryID: categoryID,
		Scope:      scope,
	})
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(updated)
}

func (t *Toolset) institutionsDelete(ctx context.Context, _ *mcp.CallToolRequest, in InstitutionsDeleteInput) (*mcp.CallToolResult, any, error) {
	if in.InstitutionID <= 0 {
		return toolkit.ToolError("invalid_request", "institution_id es obligatorio.", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	current, err := t.findInstitution(ctx, in.InstitutionID)
	if err != nil {
		return toResult(err)
	}
	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":      "planned",
			"dry_run":     true,
			"institution": current,
		})
	}
	deleter, ok := t.client.(interface {
		DeleteInstitution(context.Context, int64) error
	})
	if !ok {
		return toolkit.ToolError("unsupported", "El cliente MCP no soporta eliminar instituciones.", "")
	}
	if err := deleter.DeleteInstitution(ctx, in.InstitutionID); err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{
		"status":         "deleted",
		"dry_run":        false,
		"institution_id": in.InstitutionID,
	})
}

func (t *Toolset) findInstitution(ctx context.Context, id int64) (*api.Institution, error) {
	items, err := t.client.ListInstitutions(ctx)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].ID == id {
			return &items[i], nil
		}
	}
	return nil, &refError{
		Code:    "not_found",
		Message: fmt.Sprintf("No existe una institución con id=%d.", id),
		Hint:    hintOptions(items, func(i api.Institution) int64 { return i.ID }, func(i api.Institution) string { return i.Name }),
	}
}

func (t *Toolset) institutionsCreate(ctx context.Context, _ *mcp.CallToolRequest, in InstitutionsCreateInput) (*mcp.CallToolResult, any, error) {
	if result, output, err := t.checkWrites(); result != nil {
		return result, output, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return toolkit.ToolError("invalid_request", "name es obligatorio.", "")
	}
	scope := strings.ToLower(strings.TrimSpace(in.Scope))
	if scope == "" {
		scope = "both"
	}
	if scope != "home" && scope != "auto" && scope != "both" {
		return toolkit.ToolError("invalid_value", "scope debe ser home, auto o both.", "Valores válidos: home, auto, both.")
	}

	var categoryID *int64
	if in.CategoryID != nil {
		category, err := t.resolveCategory(ctx, in.CategoryID, "")
		if err != nil {
			return toResult(err)
		}
		categoryID = &category.ID
	} else if strings.TrimSpace(in.Category) != "" {
		category, err := t.resolveCategory(ctx, nil, in.Category)
		if err != nil {
			return toResult(err)
		}
		categoryID = &category.ID
	}

	institutions, err := t.client.ListInstitutions(ctx)
	if err != nil {
		return toolkit.APIError(err)
	}
	if matches := findByName(institutions, func(i api.Institution) string { return i.Name }, name); len(matches) > 0 {
		existing := matches[0]
		return toolkit.ToolError("already_exists", "Ya existe una institución con ese nombre.",
			fmt.Sprintf("Usá la existente: id=%d, name=%q", existing.ID, existing.Name))
	}

	created, err := t.client.CreateInstitution(ctx, api.InstitutionCreateRequest{
		Name:       name,
		CategoryID: categoryID,
		Scope:      scope,
	})
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(created)
}
