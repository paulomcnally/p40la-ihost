package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
)

// AutoRentalHandlers agrupa los handlers de alquileres y finanzas de autos.
type AutoRentalHandlers struct {
	service *services.AutoRentalService
}

func NewAutoRentalHandlers(service *services.AutoRentalService) *AutoRentalHandlers {
	return &AutoRentalHandlers{service: service}
}

type autoRentalRequest struct {
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	DailyAmount float64 `json:"daily_amount"`
	CurrencyID  int64   `json:"currency_id"`
	Status      string  `json:"status"`
	Tenant      string  `json:"tenant"`
	Notes       string  `json:"notes"`
}

func (r autoRentalRequest) toModel(autoID int64) *models.AutoRental {
	return &models.AutoRental{
		AutoID:      autoID,
		StartDate:   r.StartDate,
		EndDate:     r.EndDate,
		DailyAmount: r.DailyAmount,
		CurrencyID:  r.CurrencyID,
		Status:      r.Status,
		Tenant:      r.Tenant,
		Notes:       r.Notes,
	}
}

// ListAutoRentals responde con los alquileres de un auto.
func (h *AutoRentalHandlers) ListAutoRentals(w http.ResponseWriter, r *http.Request) {
	autoID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	list, err := h.service.ListByAuto(r.Context(), autoID)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	respondJSON(w, http.StatusOK, list)
}

// CreateAutoRental crea un alquiler por días.
func (h *AutoRentalHandlers) CreateAutoRental(w http.ResponseWriter, r *http.Request) {
	autoID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	var req autoRentalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	created, err := h.service.Create(r.Context(), req.toModel(autoID))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, created)
}

// UpdateAutoRental actualiza un alquiler existente.
func (h *AutoRentalHandlers) UpdateAutoRental(w http.ResponseWriter, r *http.Request) {
	autoID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	rentalID, err := strconv.ParseInt(r.PathValue("rental_id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "rental_id inválido")
		return
	}
	var req autoRentalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	model := req.toModel(autoID)
	model.ID = rentalID
	updated, err := h.service.Update(r.Context(), model)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if updated == nil {
		respondError(w, http.StatusNotFound, "not_found", "Alquiler no encontrado")
		return
	}
	respondJSON(w, http.StatusOK, updated)
}

// DeleteAutoRental elimina un alquiler.
func (h *AutoRentalHandlers) DeleteAutoRental(w http.ResponseWriter, r *http.Request) {
	autoID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	rentalID, err := strconv.ParseInt(r.PathValue("rental_id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "rental_id inválido")
		return
	}
	if err := h.service.Delete(r.Context(), autoID, rentalID); err != nil {
		respondError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Alquiler eliminado"})
}

// AutoFinanceDetail responde con la serie de 12 meses y el mes elegido de un
// vehículo (SPEC-167 ampliación).
func (h *AutoRentalHandlers) AutoFinanceDetail(w http.ResponseWriter, r *http.Request) {
	autoID, err := parsePathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	now := time.Now()
	year := now.Year()
	month := int(now.Month())
	if raw := r.URL.Query().Get("year"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid_year", "year inválido")
			return
		}
		year = parsed
	}
	if raw := r.URL.Query().Get("month"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 12 {
			respondError(w, http.StatusBadRequest, "invalid_month", "month inválido")
			return
		}
		month = parsed
	}
	detail, err := h.service.Detail(r.Context(), autoID, year, month)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	respondJSON(w, http.StatusOK, detail)
}

// AutoFinanceSummary responde con ingresos, gastos y pendientes del mes por
// vehículo (SPEC-167 ampliación).
func (h *AutoRentalHandlers) AutoFinanceSummary(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	year := now.Year()
	month := int(now.Month())
	if raw := r.URL.Query().Get("year"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid_year", "year inválido")
			return
		}
		year = parsed
	}
	if raw := r.URL.Query().Get("month"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 12 {
			respondError(w, http.StatusBadRequest, "invalid_month", "month inválido")
			return
		}
		month = parsed
	}
	summary, err := h.service.Summary(r.Context(), year, month)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_period", err.Error())
		return
	}
	respondJSON(w, http.StatusOK, summary)
}
