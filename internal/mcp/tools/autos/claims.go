package autos

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

// AutoClaimsListInput es la entrada de auto_claims_list.
type AutoClaimsListInput struct {
	AutoID int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
}

// AutoClaimsGetInput es la entrada de auto_claims_get.
type AutoClaimsGetInput struct {
	AutoID  int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID int64 `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
}

// AutoClaimsCreateInput es la entrada de auto_claims_create.
type AutoClaimsCreateInput struct {
	AutoID        int64    `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ServiceID     int64    `json:"service_id" jsonschema:"ID del servicio de seguro (póliza) asociado al auto (obligatorio)"`
	OccurredOn    string   `json:"occurred_on" jsonschema:"Fecha del hecho YYYY-MM-DD, no futura (obligatorio)"`
	SubmittedOn   string   `json:"submitted_on" jsonschema:"Fecha de presentación YYYY-MM-DD, no futura y no anterior al hecho (obligatorio)"`
	Description   string   `json:"description" jsonschema:"Descripción del hecho (obligatorio)"`
	ClaimNumber   *string  `json:"claim_number,omitempty" jsonschema:"Número de siniestro o reclamo (opcional)"`
	ClaimedAmount *float64 `json:"claimed_amount,omitempty" jsonschema:"Monto reclamado (opcional, >= 0)"`
	CurrencyID    *int64   `json:"currency_id,omitempty" jsonschema:"ID de la moneda; por defecto la de la póliza"`
	Notes         *string  `json:"notes,omitempty" jsonschema:"Notas (opcional)"`
	DryRun        *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoClaimsUpdateInput es la entrada de auto_claims_update (merge parcial).
type AutoClaimsUpdateInput struct {
	AutoID         int64    `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID        int64    `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
	ClaimNumber    *string  `json:"claim_number,omitempty" jsonschema:"Número de siniestro o reclamo"`
	OccurredOn     *string  `json:"occurred_on,omitempty" jsonschema:"Fecha del hecho YYYY-MM-DD"`
	SubmittedOn    *string  `json:"submitted_on,omitempty" jsonschema:"Fecha de presentación YYYY-MM-DD"`
	Description    *string  `json:"description,omitempty" jsonschema:"Descripción del hecho"`
	Status         *string  `json:"status,omitempty" jsonschema:"in_progress, cancelled o approved"`
	ClaimedAmount  *float64 `json:"claimed_amount,omitempty" jsonschema:"Monto reclamado"`
	ApprovedAmount *float64 `json:"approved_amount,omitempty" jsonschema:"Monto aprobado (solo con status approved)"`
	CurrencyID     *int64   `json:"currency_id,omitempty" jsonschema:"ID de la moneda"`
	ResolvedOn     *string  `json:"resolved_on,omitempty" jsonschema:"Fecha de resolución YYYY-MM-DD (obligatoria al aprobar o cancelar)"`
	Notes          *string  `json:"notes,omitempty" jsonschema:"Notas"`
	DryRun         *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoClaimsDeleteInput es la entrada de auto_claims_delete.
type AutoClaimsDeleteInput struct {
	AutoID  int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID int64 `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
	DryRun  *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) autoClaimsList(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimsListInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero", "")
	}
	items, err := t.client.ListClaims(ctx, in.AutoID)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"auto_id": in.AutoID,
		"count":   len(items),
		"items":   items,
	})
}

func (t *Toolset) autoClaimsGet(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimsGetInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 {
		return toolError("invalid_request", "auto_id y claim_id deben ser mayores que cero", "")
	}
	detail, err := t.client.GetClaim(ctx, in.AutoID, in.ClaimID)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{"auto_id": in.AutoID, "claim": detail})
}

func (t *Toolset) autoClaimsCreate(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimsCreateInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero", "")
	}
	if in.ServiceID <= 0 {
		return toolError("invalid_request", "service_id es obligatorio", "Usá el ID de una póliza asociada al auto.")
	}
	occurredOn, err := t.validateDate(in.OccurredOn, "hecho")
	if err != nil {
		return toolError("invalid_date", err.Error(), "Usá una fecha YYYY-MM-DD que no sea futura.")
	}
	submittedOn, err := t.validateDate(in.SubmittedOn, "presentación")
	if err != nil {
		return toolError("invalid_date", err.Error(), "Usá una fecha YYYY-MM-DD que no sea futura.")
	}
	description := strings.TrimSpace(in.Description)
	if description == "" {
		return toolError("invalid_request", "la descripción es requerida", "")
	}
	if in.ClaimedAmount != nil && *in.ClaimedAmount < 0 {
		return toolError("invalid_value", "claimed_amount no puede ser negativo", "")
	}

	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	if _, err := t.client.GetAuto(ctx, in.AutoID); err != nil {
		return apiError(err)
	}
	insurances, err := t.client.ListInsurances(ctx, in.AutoID)
	if err != nil {
		return apiError(err)
	}
	var coverage string
	found := false
	for _, insurance := range insurances {
		if insurance.ServiceID == in.ServiceID {
			coverage = insurance.CoverageType
			found = true
			break
		}
	}
	if !found {
		return toolError("prerequisite_missing",
			"la póliza no está asociada al auto",
			"Usá autos_insurance_register o consultá las pólizas del auto antes de presentar el reclamo.")
	}

	req := api.ClaimRequest{
		ServiceID:   in.ServiceID,
		OccurredOn:  occurredOn,
		SubmittedOn: submittedOn,
		Description: description,
		Notes:       strings.TrimSpace(stringValue(in.Notes, "")),
	}
	if in.ClaimNumber != nil {
		req.ClaimNumber = strings.TrimSpace(*in.ClaimNumber)
	}
	if in.ClaimedAmount != nil {
		req.ClaimedAmount = *in.ClaimedAmount
	}
	if in.CurrencyID != nil {
		req.CurrencyID = *in.CurrencyID
	}

	if dryRun {
		return jsonResult(WriteOutput{
			Status: "planned",
			DryRun: true,
			Planned: map[string]any{
				"auto_id":  in.AutoID,
				"claim":    req,
				"coverage": coverage,
			},
		})
	}
	claim, err := t.client.CreateClaim(ctx, in.AutoID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{Status: "created", DryRun: false, Claim: claim})
}

func (t *Toolset) autoClaimsUpdate(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimsUpdateInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 {
		return toolError("invalid_request", "auto_id y claim_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	current, err := t.client.GetClaim(ctx, in.AutoID, in.ClaimID)
	if err != nil {
		return apiError(err)
	}
	req := api.ClaimRequest{
		ServiceID:      current.ServiceID,
		CoverageType:   current.CoverageType,
		ClaimNumber:    current.ClaimNumber,
		OccurredOn:     current.OccurredOn,
		SubmittedOn:    current.SubmittedOn,
		Description:    current.Description,
		Status:         current.Status,
		ClaimedAmount:  current.ClaimedAmount,
		ApprovedAmount: current.ApprovedAmount,
		CurrencyID:     current.CurrencyID,
		ResolvedOn:     current.ResolvedOn,
		Notes:          current.Notes,
	}
	if in.ClaimNumber != nil {
		req.ClaimNumber = strings.TrimSpace(*in.ClaimNumber)
	}
	if in.OccurredOn != nil {
		value, err := t.validateDate(*in.OccurredOn, "hecho")
		if err != nil {
			return toolError("invalid_date", err.Error(), "Usá una fecha YYYY-MM-DD que no sea futura.")
		}
		req.OccurredOn = value
	}
	if in.SubmittedOn != nil {
		value, err := t.validateDate(*in.SubmittedOn, "presentación")
		if err != nil {
			return toolError("invalid_date", err.Error(), "Usá una fecha YYYY-MM-DD que no sea futura.")
		}
		req.SubmittedOn = value
	}
	if in.Description != nil {
		req.Description = strings.TrimSpace(*in.Description)
		if req.Description == "" {
			return toolError("invalid_request", "la descripción es requerida", "")
		}
	}
	if in.Status != nil {
		status := strings.ToLower(strings.TrimSpace(*in.Status))
		if status != "in_progress" && status != "cancelled" && status != "approved" {
			return toolError("invalid_value", "status debe ser in_progress, cancelled o approved", "")
		}
		req.Status = status
	}
	if in.ClaimedAmount != nil {
		if *in.ClaimedAmount < 0 {
			return toolError("invalid_value", "claimed_amount no puede ser negativo", "")
		}
		req.ClaimedAmount = *in.ClaimedAmount
	}
	if in.ApprovedAmount != nil {
		if *in.ApprovedAmount < 0 {
			return toolError("invalid_value", "approved_amount no puede ser negativo", "")
		}
		req.ApprovedAmount = *in.ApprovedAmount
	}
	if in.CurrencyID != nil {
		req.CurrencyID = *in.CurrencyID
	}
	if in.ResolvedOn != nil {
		value, err := t.validateDate(*in.ResolvedOn, "resolución")
		if err != nil {
			return toolError("invalid_date", err.Error(), "Usá una fecha YYYY-MM-DD que no sea futura.")
		}
		req.ResolvedOn = &value
	}
	if in.Notes != nil {
		req.Notes = strings.TrimSpace(*in.Notes)
	}
	if req.Status == "in_progress" {
		req.ResolvedOn = nil
		req.ApprovedAmount = 0
	} else if req.ResolvedOn == nil {
		return toolError("invalid_request", "la fecha de resolución es requerida al aprobar o cancelar", "Enviá resolved_on con una fecha YYYY-MM-DD que no sea futura.")
	}
	if req.Status != "approved" {
		req.ApprovedAmount = 0
	}

	if dryRun {
		return jsonResult(WriteOutput{
			Status: "planned",
			DryRun: true,
			Planned: map[string]any{
				"auto_id":  in.AutoID,
				"claim_id": in.ClaimID,
				"claim":    req,
			},
		})
	}
	claim, err := t.client.UpdateClaim(ctx, in.AutoID, in.ClaimID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{Status: "updated", DryRun: false, Claim: claim})
}

func (t *Toolset) autoClaimsDelete(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimsDeleteInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 {
		return toolError("invalid_request", "auto_id y claim_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	if _, err := t.client.GetClaim(ctx, in.AutoID, in.ClaimID); err != nil {
		return apiError(err)
	}
	if dryRun {
		return jsonResult(WriteOutput{
			Status: "planned",
			DryRun: true,
			Planned: map[string]any{
				"auto_id":  in.AutoID,
				"claim_id": in.ClaimID,
			},
		})
	}
	if err := t.client.DeleteClaim(ctx, in.AutoID, in.ClaimID); err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{
		Status: "deleted",
		DryRun: false,
		Planned: map[string]any{
			"auto_id":  in.AutoID,
			"claim_id": in.ClaimID,
		},
	})
}
