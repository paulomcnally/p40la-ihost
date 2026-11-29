package device

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
)

type handlers struct {
	service *Service
}

// register monta los endpoints del módulo (ARCH-MODULES).
func (h *handlers) register(mux *http.ServeMux, auth func(http.Handler) http.Handler) {
	mux.Handle("GET /api/device-types", auth(http.HandlerFunc(h.listTypes)))
	mux.Handle("POST /api/device-types", auth(http.HandlerFunc(h.createType)))
	mux.Handle("GET /api/homes/{id}/devices", auth(http.HandlerFunc(h.list)))
	mux.Handle("POST /api/homes/{id}/devices", auth(http.HandlerFunc(h.create)))
	mux.Handle("GET /api/homes/{id}/devices/{device_id}", auth(http.HandlerFunc(h.get)))
	mux.Handle("PUT /api/homes/{id}/devices/{device_id}", auth(http.HandlerFunc(h.update)))
	mux.Handle("DELETE /api/homes/{id}/devices/{device_id}", auth(http.HandlerFunc(h.delete)))
	mux.Handle("POST /api/homes/{id}/devices/{device_id}/status", auth(http.HandlerFunc(h.setStatus)))
}

func (h *handlers) listTypes(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListTypes(r.Context())
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *handlers) createType(w http.ResponseWriter, r *http.Request) {
	var req TypeInput
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.CreateType(r.Context(), req)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

func (h *handlers) list(w http.ResponseWriter, r *http.Request) {
	homeID, err := pathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	query := r.URL.Query()
	filter := Filter{
		Status: query.Get("status"),
		Query:  query.Get("q"),
	}
	if raw := query.Get("type_id"); raw != "" {
		typeID, parseErr := strconv.ParseInt(raw, 10, 64)
		if parseErr != nil || typeID < 0 {
			respondError(w, http.StatusBadRequest, "invalid_request", "El tipo de dispositivo no es válido")
			return
		}
		filter.TypeID = typeID
	}
	if raw := query.Get("limit"); raw != "" {
		limit, parseErr := strconv.Atoi(raw)
		if parseErr != nil || limit <= 0 {
			respondError(w, http.StatusBadRequest, "invalid_request", "El límite no es válido")
			return
		}
		filter.Limit = limit
	}
	result, err := h.service.List(r.Context(), homeID, filter)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, result)
}

func (h *handlers) get(w http.ResponseWriter, r *http.Request) {
	homeID, id, ok := h.ids(w, r)
	if !ok {
		return
	}
	item, err := h.service.Get(r.Context(), homeID, id)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *handlers) create(w http.ResponseWriter, r *http.Request) {
	homeID, err := pathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	var req Input
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.Create(r.Context(), homeID, req)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

func (h *handlers) update(w http.ResponseWriter, r *http.Request) {
	homeID, id, ok := h.ids(w, r)
	if !ok {
		return
	}
	var req Input
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.Update(r.Context(), homeID, id, req)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *handlers) setStatus(w http.ResponseWriter, r *http.Request) {
	homeID, id, ok := h.ids(w, r)
	if !ok {
		return
	}
	var req StatusInput
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.SetStatus(r.Context(), homeID, id, req)
	if err != nil {
		respondModuleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (h *handlers) delete(w http.ResponseWriter, r *http.Request) {
	homeID, id, ok := h.ids(w, r)
	if !ok {
		return
	}
	if err := h.service.Delete(r.Context(), homeID, id); err != nil {
		respondModuleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) ids(w http.ResponseWriter, r *http.Request) (int64, int64, bool) {
	homeID, err := pathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return 0, 0, false
	}
	id, err := pathID(r, "device_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return 0, 0, false
	}
	return homeID, id, true
}

func pathID(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(dst)
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

type errorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func respondError(w http.ResponseWriter, status int, code, message string) {
	respondJSON(w, status, errorBody{Error: code, Message: message})
}

func respondModuleError(w http.ResponseWriter, err error) {
	var validation *ValidationError
	if errors.As(err, &validation) {
		status := http.StatusBadRequest
		if validation.Status != 0 {
			status = validation.Status
		}
		respondError(w, status, validation.Code, validation.Message)
		return
	}
	switch {
	case errors.Is(err, ErrHomeNotFound):
		respondError(w, http.StatusNotFound, "home_not_found", "Vivienda no encontrada")
	case errors.Is(err, ErrDeviceNotFound):
		respondError(w, http.StatusNotFound, "device_not_found", "Dispositivo no encontrado")
	case errors.Is(err, ErrTypeNotFound):
		respondError(w, http.StatusBadRequest, "invalid_type", "El tipo de dispositivo no existe")
	default:
		respondError(w, http.StatusInternalServerError, "internal_error", "Error interno")
	}
}
