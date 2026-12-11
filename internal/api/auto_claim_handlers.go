package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
)

// AutoClaimHandlers agrupa los handlers de reclamos de seguros (SPEC-187).
type AutoClaimHandlers struct {
	service *services.AutoClaimService
}

// NewAutoClaimHandlers crea un nuevo AutoClaimHandlers.
func NewAutoClaimHandlers(service *services.AutoClaimService) *AutoClaimHandlers {
	return &AutoClaimHandlers{service: service}
}

type autoClaimRequest struct {
	ServiceID      int64   `json:"service_id"`
	CoverageType   string  `json:"coverage_type"`
	ClaimNumber    string  `json:"claim_number"`
	OccurredOn     string  `json:"occurred_on"`
	SubmittedOn    string  `json:"submitted_on"`
	Description    string  `json:"description"`
	Status         string  `json:"status"`
	ClaimedAmount  float64 `json:"claimed_amount"`
	ApprovedAmount float64 `json:"approved_amount"`
	CurrencyID     int64   `json:"currency_id"`
	ResolvedOn     *string `json:"resolved_on"`
	Notes          string  `json:"notes"`
}

func (req autoClaimRequest) toInput() models.AutoClaimInput {
	return models.AutoClaimInput{
		ServiceID:      req.ServiceID,
		CoverageType:   req.CoverageType,
		ClaimNumber:    req.ClaimNumber,
		OccurredOn:     req.OccurredOn,
		SubmittedOn:    req.SubmittedOn,
		Description:    req.Description,
		Status:         req.Status,
		ClaimedAmount:  req.ClaimedAmount,
		ApprovedAmount: req.ApprovedAmount,
		CurrencyID:     req.CurrencyID,
		ResolvedOn:     req.ResolvedOn,
		Notes:          req.Notes,
	}
}

// ListClaims responde con los reclamos de un auto.
func (h *AutoClaimHandlers) ListClaims(w http.ResponseWriter, r *http.Request) {
	autoID, err := parseAutoPathID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	items, err := h.service.List(r.Context(), autoID)
	if err != nil {
		respondClaimError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, items)
}

// GetClaim responde con un reclamo y sus reparaciones.
func (h *AutoClaimHandlers) GetClaim(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, ok := parseClaimPathIDs(w, r)
	if !ok {
		return
	}
	item, err := h.service.Get(r.Context(), autoID, claimID)
	if err != nil {
		respondClaimError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

// CreateClaim registra un reclamo.
func (h *AutoClaimHandlers) CreateClaim(w http.ResponseWriter, r *http.Request) {
	autoID, err := parseAutoPathID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	var req autoClaimRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.Create(r.Context(), autoID, req.toInput())
	if err != nil {
		respondClaimError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

// UpdateClaim actualiza un reclamo.
func (h *AutoClaimHandlers) UpdateClaim(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, ok := parseClaimPathIDs(w, r)
	if !ok {
		return
	}
	var req autoClaimRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.Update(r.Context(), autoID, claimID, req.toInput())
	if err != nil {
		respondClaimError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

// DeleteClaim elimina un reclamo sin reparaciones asociadas.
func (h *AutoClaimHandlers) DeleteClaim(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, ok := parseClaimPathIDs(w, r)
	if !ok {
		return
	}
	if err := h.service.Delete(r.Context(), autoID, claimID); err != nil {
		respondClaimError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Reclamo eliminado"})
}

func parseClaimPathIDs(w http.ResponseWriter, r *http.Request) (int64, int64, bool) {
	autoID, err := parseAutoPathID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return 0, 0, false
	}
	claimID, err := parsePathID(r, "claim_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID de reclamo inválido")
		return 0, 0, false
	}
	return autoID, claimID, true
}

func respondClaimError(w http.ResponseWriter, err error) {
	var validation *services.AutoClaimValidationError
	if errors.As(err, &validation) {
		respondError(w, validation.Status, validation.Code, validation.Message)
		return
	}
	var serviceValidation *services.ServiceValidationError
	if errors.As(err, &serviceValidation) {
		respondError(w, serviceValidation.Status, serviceValidation.Code, serviceValidation.Message)
		return
	}
	switch {
	case errors.Is(err, services.ErrAutoNotFound), errors.Is(err, services.ErrClaimNotFound):
		respondError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, services.ErrClaimHasRepairs):
		respondError(w, http.StatusConflict, "claim_has_repairs", err.Error())
	case errors.Is(err, services.ErrServiceHasClaims):
		respondError(w, http.StatusConflict, "service_has_claims", err.Error())
	case errors.Is(err, services.ErrClaimNotApproved):
		respondError(w, http.StatusBadRequest, "claim_not_approved", err.Error())
	case errors.Is(err, services.ErrCurrencyNotFound):
		respondError(w, http.StatusBadRequest, "invalid_value", err.Error())
	default:
		respondError(w, http.StatusBadRequest, "invalid_request", err.Error())
	}
}
