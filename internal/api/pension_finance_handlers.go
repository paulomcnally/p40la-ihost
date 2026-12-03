package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/paulomcnally/p40la-ihost/internal/services"
)

// PensionFinanceHandlers expone el resumen agregado de finanzas de pensión
// (SPEC-182). Solo lectura.
type PensionFinanceHandlers struct {
	service *services.PensionFinanceService
}

// NewPensionFinanceHandlers crea un nuevo PensionFinanceHandlers.
func NewPensionFinanceHandlers(service *services.PensionFinanceService) *PensionFinanceHandlers {
	return &PensionFinanceHandlers{service: service}
}

// Summary responde GET /api/pension/finance/summary.
func (h *PensionFinanceHandlers) Summary(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	childID, err := parseOptionalInt64(query.Get("child_id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_filter", "child_id debe ser un entero mayor o igual que cero")
		return
	}
	categoryID, err := parseOptionalInt64(query.Get("category_id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_filter", "category_id debe ser un entero mayor o igual que cero")
		return
	}

	includeSeries := true
	if raw := strings.TrimSpace(query.Get("include_series")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid_filter", "include_series debe ser true o false")
			return
		}
		includeSeries = parsed
	}

	summary, err := h.service.Summary(r.Context(), services.PensionFinanceInput{
		From:          query.Get("from"),
		To:            query.Get("to"),
		ChildID:       childID,
		CategoryID:    categoryID,
		Status:        query.Get("status"),
		IncludeSeries: includeSeries,
	})
	if err != nil {
		switch {
		case errors.Is(err, services.ErrPensionFinancePeriod):
			respondError(w, http.StatusBadRequest, "invalid_period", err.Error())
		case errors.Is(err, services.ErrPensionFinanceFilter):
			respondError(w, http.StatusBadRequest, "invalid_filter", err.Error())
		default:
			respondError(w, http.StatusInternalServerError, "internal_error", "No se pudo calcular el resumen financiero")
		}
		return
	}

	respondJSON(w, http.StatusOK, summary)
}

func parseOptionalInt64(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 {
		return 0, errors.New("valor inválido")
	}
	return value, nil
}
