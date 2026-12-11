package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
)

// AutoClaimEventHandlers agrupa los handlers de eventos y evidencia de
// reclamos de seguros (SPEC-189).
type AutoClaimEventHandlers struct {
	service *services.AutoClaimEventService
}

// NewAutoClaimEventHandlers crea un nuevo AutoClaimEventHandlers.
func NewAutoClaimEventHandlers(service *services.AutoClaimEventService) *AutoClaimEventHandlers {
	return &AutoClaimEventHandlers{service: service}
}

type claimEventRequest struct {
	EventOn     string `json:"event_on"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (req claimEventRequest) toInput() models.AutoClaimEventInput {
	return models.AutoClaimEventInput{
		EventOn:     req.EventOn,
		Title:       req.Title,
		Description: req.Description,
	}
}

// ListEvents responde con los eventos del reclamo.
func (h *AutoClaimEventHandlers) ListEvents(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, ok := parseClaimPathIDs(w, r)
	if !ok {
		return
	}
	items, err := h.service.List(r.Context(), autoID, claimID)
	if err != nil {
		respondClaimEventError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, items)
}

// GetEvent responde con un evento y su evidencia.
func (h *AutoClaimEventHandlers) GetEvent(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, eventID, ok := parseClaimEventPathIDs(w, r)
	if !ok {
		return
	}
	item, err := h.service.Get(r.Context(), autoID, claimID, eventID)
	if err != nil {
		respondClaimEventError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

// CreateEvent registra un evento en el reclamo.
func (h *AutoClaimEventHandlers) CreateEvent(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, ok := parseClaimPathIDs(w, r)
	if !ok {
		return
	}
	var req claimEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.Create(r.Context(), autoID, claimID, req.toInput())
	if err != nil {
		respondClaimEventError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

// UpdateEvent actualiza un evento del reclamo.
func (h *AutoClaimEventHandlers) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, eventID, ok := parseClaimEventPathIDs(w, r)
	if !ok {
		return
	}
	var req claimEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}
	item, err := h.service.Update(r.Context(), autoID, claimID, eventID, req.toInput())
	if err != nil {
		respondClaimEventError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

// DeleteEvent elimina un evento, sus adjuntos y sus archivos.
func (h *AutoClaimEventHandlers) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, eventID, ok := parseClaimEventPathIDs(w, r)
	if !ok {
		return
	}
	if err := h.service.Delete(r.Context(), autoID, claimID, eventID); err != nil {
		respondClaimEventError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Evento eliminado"})
}

// ListAttachments responde con la evidencia de un evento.
func (h *AutoClaimEventHandlers) ListAttachments(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, eventID, ok := parseClaimEventPathIDs(w, r)
	if !ok {
		return
	}
	items, err := h.service.ListAttachments(r.Context(), autoID, claimID, eventID)
	if err != nil {
		respondClaimEventError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, items)
}

// UploadAttachment recibe un archivo multipart y lo guarda como evidencia.
func (h *AutoClaimEventHandlers) UploadAttachment(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, eventID, ok := parseClaimEventPathIDs(w, r)
	if !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, services.MaxClaimEvidenceBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			respondError(w, http.StatusRequestEntityTooLarge, "attachment_too_large", "El archivo supera el máximo de 25 MB")
			return
		}
		respondError(w, http.StatusBadRequest, "attachment_invalid", "No se pudo leer el archivo")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "attachment_invalid", "No se encontró el archivo")
		return
	}
	defer file.Close()

	item, err := h.service.AddAttachment(r.Context(), autoID, claimID, eventID, services.ClaimEvidenceUpload{
		FileName: header.Filename,
		Reader:   file,
	})
	if err != nil {
		respondClaimEventError(w, err)
		return
	}
	respondJSON(w, http.StatusCreated, item)
}

// DownloadAttachment sirve el binario con su tipo real y soporte de Range.
func (h *AutoClaimEventHandlers) DownloadAttachment(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, eventID, ok := parseClaimEventPathIDs(w, r)
	if !ok {
		return
	}
	attachmentID, err := parsePathID(r, "attachment_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID de adjunto inválido")
		return
	}

	item, path, err := h.service.GetAttachment(r.Context(), autoID, claimID, eventID, attachmentID)
	if err != nil {
		respondClaimEventError(w, err)
		return
	}

	disposition := "inline"
	if r.URL.Query().Get("download") == "1" {
		disposition = "attachment"
	}
	safeName := strings.ReplaceAll(strings.ReplaceAll(item.FileName, `"`, ""), "\n", "")
	w.Header().Set("Content-Type", item.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disposition, safeName))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	http.ServeFile(w, r, path)
}

// DeleteAttachment elimina la evidencia y su archivo.
func (h *AutoClaimEventHandlers) DeleteAttachment(w http.ResponseWriter, r *http.Request) {
	autoID, claimID, eventID, ok := parseClaimEventPathIDs(w, r)
	if !ok {
		return
	}
	attachmentID, err := parsePathID(r, "attachment_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID de adjunto inválido")
		return
	}
	if err := h.service.DeleteAttachment(r.Context(), autoID, claimID, eventID, attachmentID); err != nil {
		respondClaimEventError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Adjunto eliminado"})
}

func parseClaimEventPathIDs(w http.ResponseWriter, r *http.Request) (int64, int64, int64, bool) {
	autoID, claimID, ok := parseClaimPathIDs(w, r)
	if !ok {
		return 0, 0, 0, false
	}
	eventID, err := parsePathID(r, "event_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID del evento inválido")
		return 0, 0, 0, false
	}
	return autoID, claimID, eventID, true
}

func respondClaimEventError(w http.ResponseWriter, err error) {
	var validation *services.AutoClaimValidationError
	if errors.As(err, &validation) {
		respondError(w, validation.Status, validation.Code, validation.Message)
		return
	}
	switch {
	case errors.Is(err, services.ErrAutoNotFound),
		errors.Is(err, services.ErrClaimNotFound),
		errors.Is(err, services.ErrClaimEventNotFound):
		respondError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, services.ErrClaimEvidenceNotFound):
		respondError(w, http.StatusNotFound, "attachment_not_found", err.Error())
	case errors.Is(err, services.ErrClaimEvidenceInvalid):
		respondError(w, http.StatusBadRequest, "attachment_invalid", err.Error())
	case errors.Is(err, services.ErrClaimEvidenceTooLarge):
		respondError(w, http.StatusRequestEntityTooLarge, "attachment_too_large", err.Error())
	case errors.Is(err, services.ErrClaimEvidenceLimit):
		respondError(w, http.StatusConflict, "attachment_limit", err.Error())
	default:
		respondError(w, http.StatusBadRequest, "invalid_request", err.Error())
	}
}
