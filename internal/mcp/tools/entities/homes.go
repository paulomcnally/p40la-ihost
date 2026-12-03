package entities

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// HomesCreateInput es la entrada de homes_create.
type HomesCreateInput struct {
	Name          string `json:"name" jsonschema:"Nombre del hogar (obligatorio)"`
	Address       string `json:"address,omitempty" jsonschema:"Dirección (opcional)"`
	Usage         string `json:"usage,omitempty" jsonschema:"Uso: rental (default), inhabited o unused"`
	Residential   string `json:"residential,omitempty" jsonschema:"Nombre del residencial (opcional; usá residential o residential_id)"`
	ResidentialID *int64 `json:"residential_id,omitempty" jsonschema:"ID del residencial (opcional; gana sobre residential)"`
}

var homeUsages = map[string]bool{"rental": true, "inhabited": true, "unused": true}

// HomesUpdateInput es la entrada de homes_update. Todos los campos editables
// son opcionales: lo que se omite conserva el valor actual del hogar.
type HomesUpdateInput struct {
	HomeID           *int64  `json:"home_id,omitempty" jsonschema:"ID del hogar a editar; usá home_id o home"`
	Home             string  `json:"home,omitempty" jsonschema:"Nombre del hogar a editar; usá home_id o home"`
	Name             *string `json:"name,omitempty" jsonschema:"Nombre nuevo; si se omite se conserva el actual"`
	Address          *string `json:"address,omitempty" jsonschema:"Dirección nueva; si se omite se conserva y con cadena vacía se limpia"`
	Usage            string  `json:"usage,omitempty" jsonschema:"Uso nuevo: rental, inhabited o unused; si se omite se conserva"`
	Residential      string  `json:"residential,omitempty" jsonschema:"Nombre del residencial nuevo; si se omite se conserva"`
	ResidentialID    *int64  `json:"residential_id,omitempty" jsonschema:"ID del residencial nuevo; si se omite se conserva"`
	ClearResidential bool    `json:"clear_residential,omitempty" jsonschema:"Si es true desasocia el residencial"`
}

// HomesGetInput es la entrada de homes_get.
type HomesGetInput struct {
	HomeID *int64 `json:"home_id,omitempty" jsonschema:"ID del hogar; usá home_id o home"`
	Home   string `json:"home,omitempty" jsonschema:"Nombre del hogar; usá home_id o home"`
}

// HomesDeleteInput es la entrada de homes_delete.
type HomesDeleteInput struct {
	HomeID *int64 `json:"home_id,omitempty" jsonschema:"ID del hogar; usá home_id o home"`
	Home   string `json:"home,omitempty" jsonschema:"Nombre del hogar; usá home_id o home"`
	DryRun *bool  `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) homesCreate(ctx context.Context, _ *mcp.CallToolRequest, in HomesCreateInput) (*mcp.CallToolResult, any, error) {
	if result, output, err := t.checkWrites(); result != nil {
		return result, output, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return toolkit.ToolError("invalid_request", "name es obligatorio.", "")
	}
	usage := strings.ToLower(strings.TrimSpace(in.Usage))
	if usage == "" {
		usage = "rental"
	}
	if !homeUsages[usage] {
		return toolkit.ToolError("invalid_value", "usage debe ser rental, inhabited o unused.",
			"Valores válidos: rental, inhabited, unused.")
	}

	homes, err := t.client.ListHomes(ctx)
	if err != nil {
		return toolkit.APIError(err)
	}
	if matches := findByName(homes, func(h api.Home) string { return h.Name }, name); len(matches) > 0 {
		existing := matches[0]
		return toolkit.ToolError("already_exists", "Ya existe un hogar con ese nombre.",
			fmt.Sprintf("Usá el existente: id=%d, name=%q", existing.ID, existing.Name))
	}

	var residentialID *int64
	if in.ResidentialID != nil || strings.TrimSpace(in.Residential) != "" {
		residential, err := t.resolveResidential(ctx, in.ResidentialID, in.Residential)
		if err != nil {
			return toResult(err)
		}
		residentialID = &residential.ID
	}

	created, err := t.client.CreateHome(ctx, api.HomeCreateRequest{
		Name:          name,
		Address:       strings.TrimSpace(in.Address),
		Usage:         usage,
		ResidentialID: residentialID,
	})
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(created)
}

func (t *Toolset) homesUpdate(ctx context.Context, _ *mcp.CallToolRequest, in HomesUpdateInput) (*mcp.CallToolResult, any, error) {
	if result, output, err := t.checkWrites(); result != nil {
		return result, output, err
	}

	current, err := t.resolveHome(ctx, in.HomeID, in.Home)
	if err != nil {
		return toResult(err)
	}

	name := current.Name
	if in.Name != nil {
		name = strings.TrimSpace(*in.Name)
		if name == "" {
			return toolkit.ToolError("invalid_request", "name no puede estar vacío.",
				"Omití name para conservar el actual.")
		}
		if !sameName(name, current.Name) {
			homes, err := t.client.ListHomes(ctx)
			if err != nil {
				return toolkit.APIError(err)
			}
			if matches := findByName(homes, func(h api.Home) string { return h.Name }, name); len(matches) > 0 {
				existing := matches[0]
				return toolkit.ToolError("already_exists", "Ya existe un hogar con ese nombre.",
					fmt.Sprintf("Usá otro nombre o editá el existente: id=%d, name=%q", existing.ID, existing.Name))
			}
		}
	}

	address := current.Address
	if in.Address != nil {
		address = strings.TrimSpace(*in.Address)
	}

	usage := strings.ToLower(strings.TrimSpace(current.Usage))
	if usage == "" {
		usage = "rental"
	}
	if strings.TrimSpace(in.Usage) != "" {
		usage = strings.ToLower(strings.TrimSpace(in.Usage))
		if !homeUsages[usage] {
			return toolkit.ToolError("invalid_value", "usage debe ser rental, inhabited o unused.",
				"Valores válidos: rental, inhabited, unused.")
		}
	}

	residentialID := current.ResidentialID
	if in.ClearResidential {
		residentialID = nil
	} else if in.ResidentialID != nil || strings.TrimSpace(in.Residential) != "" {
		residential, err := t.resolveResidential(ctx, in.ResidentialID, in.Residential)
		if err != nil {
			return toResult(err)
		}
		residentialID = &residential.ID
	}

	updated, err := t.client.UpdateHome(ctx, current.ID, api.HomeUpdateRequest{
		Name:          name,
		Address:       address,
		Usage:         usage,
		ResidentialID: residentialID,
	})
	if err != nil {
		var apiErr *api.APIError
		if errors.As(err, &apiErr) && apiErr.Code == "home_has_active_rental" {
			return toolkit.ToolError(apiErr.Code, apiErr.Message,
				"Cerrá el contrato o la reserva activa antes de cambiar el uso. "+
					"Podés editar name/address sin cambiar usage.")
		}
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(updated)
}

// homesGet devuelve un hogar con su residencial.
func (t *Toolset) homesGet(ctx context.Context, _ *mcp.CallToolRequest, in HomesGetInput) (*mcp.CallToolResult, any, error) {
	home, err := t.resolveHome(ctx, in.HomeID, in.Home)
	if err != nil {
		return toResult(err)
	}
	return toolkit.JSONResult(home)
}

// homesDelete elimina lógicamente un hogar previa previsualización.
func (t *Toolset) homesDelete(ctx context.Context, _ *mcp.CallToolRequest, in HomesDeleteInput) (*mcp.CallToolResult, any, error) {
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	home, err := t.resolveHome(ctx, in.HomeID, in.Home)
	if err != nil {
		return toResult(err)
	}
	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"home":    home,
			"hint":    "Repetí con dry_run=false para eliminar el hogar.",
		})
	}
	deleter, ok := t.client.(interface {
		DeleteHome(context.Context, int64) error
	})
	if !ok {
		return toolkit.ToolError("unsupported", "El cliente MCP no soporta eliminar hogares.", "")
	}
	if err := deleter.DeleteHome(ctx, home.ID); err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{
		"status":  "deleted",
		"dry_run": false,
		"home_id": home.ID,
	})
}
