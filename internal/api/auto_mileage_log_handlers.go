package api

import (
	"encoding/json"
	"net/http"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
)

// AutoMileageLogHandlers agrupa los handlers de registros de kilometraje
// (SPEC-192).
type AutoMileageLogHandlers struct {
	service *services.AutoMileageLogService
}

// NewAutoMileageLogHandlers crea un nuevo AutoMileageLogHandlers.
func NewAutoMileageLogHandlers(service *services.AutoMileageLogService) *AutoMileageLogHandlers {
	return &AutoMileageLogHandlers{service: service}
}

// ListMileageLogs responde con los registros de kilometraje de un auto.
func (h *AutoMileageLogHandlers) ListMileageLogs(w http.ResponseWriter, r *http.Request) {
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

// CreateMileageLog registra un kilometraje con su nivel de combustible.
func (h *AutoMileageLogHandlers) CreateMileageLog(w http.ResponseWriter, r *http.Request) {
	autoID, err := parseAutoPathID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	var input models.AutoMileageLogInput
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

// UpdateMileageLog actualiza un registro con merge parcial.
func (h *AutoMileageLogHandlers) UpdateMileageLog(w http.ResponseWriter, r *http.Request) {
	autoID, err := parseAutoPathID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	logID, err := parsePathID(r, "log_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID de registro inválido")
		return
	}
	var input models.AutoMileageLogUpdateInput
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

// DeleteMileageLog elimina un registro de kilometraje.
func (h *AutoMileageLogHandlers) DeleteMileageLog(w http.ResponseWriter, r *http.Request) {
	autoID, err := parseAutoPathID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	logID, err := parsePathID(r, "log_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID de registro inválido")
		return
	}
	if err := h.service.Delete(r.Context(), autoID, logID); err != nil {
		respondAutoRecordError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Registro de kilometraje eliminado"})
}
