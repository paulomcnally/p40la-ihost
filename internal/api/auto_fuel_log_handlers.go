package api

import (
	"encoding/json"
	"net/http"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
)

// AutoFuelLogHandlers agrupa los handlers de cargas de combustible (SPEC-175).
type AutoFuelLogHandlers struct {
	service *services.AutoFuelLogService
}

// NewAutoFuelLogHandlers crea un nuevo AutoFuelLogHandlers.
func NewAutoFuelLogHandlers(service *services.AutoFuelLogService) *AutoFuelLogHandlers {
	return &AutoFuelLogHandlers{service: service}
}

// ListFuelLogs responde con las cargas de un auto.
func (h *AutoFuelLogHandlers) ListFuelLogs(w http.ResponseWriter, r *http.Request) {
	autoID, err := parseAutoPathID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	items, err := h.service.List(r.Context(), autoID)
	if err != nil {
		respondAutoRecordError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, items)
}

// CreateFuelLog registra una carga de combustible.
func (h *AutoFuelLogHandlers) CreateFuelLog(w http.ResponseWriter, r *http.Request) {
	autoID, err := parseAutoPathID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	var input models.AutoFuelLogInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.Create(r.Context(), autoID, input)
	if err != nil {
		respondAutoRecordError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

// UpdateFuelLog actualiza una carga con merge parcial.
func (h *AutoFuelLogHandlers) UpdateFuelLog(w http.ResponseWriter, r *http.Request) {
	autoID, err := parseAutoPathID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	logID, err := parsePathID(r, "log_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID de carga inválido")
		return
	}
	var input models.AutoFuelLogUpdateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.Update(r.Context(), autoID, logID, input)
	if err != nil {
		respondAutoRecordError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

// DeleteFuelLog elimina una carga.
func (h *AutoFuelLogHandlers) DeleteFuelLog(w http.ResponseWriter, r *http.Request) {
	autoID, err := parseAutoPathID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	logID, err := parsePathID(r, "log_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID de carga inválido")
		return
	}
	if err := h.service.Delete(r.Context(), autoID, logID); err != nil {
		respondAutoRecordError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Carga eliminada"})
}
