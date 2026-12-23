package api

import (
	"bytes"
	"errors"
	"io"
	"net/http"

	"github.com/paulomcnally/p40la-ihost/internal/services"
)

// PhotoHandlers agrupa la subida y descarga de fotos de autos y casas.
type PhotoHandlers struct {
	autos   *services.AutoService
	homes   *services.HomeService
	mileage *services.AutoMileageLogService
}

// NewPhotoHandlers crea un nuevo PhotoHandlers.
func NewPhotoHandlers(autos *services.AutoService, homes *services.HomeService) *PhotoHandlers {
	return &PhotoHandlers{autos: autos, homes: homes}
}

// SetMileageLogService conecta el servicio de registros de kilometraje para
// sus fotos opcionales (SPEC-193).
func (h *PhotoHandlers) SetMileageLogService(mileage *services.AutoMileageLogService) {
	h.mileage = mileage
}

// UploadAutoPhoto reemplaza la foto recortada de un auto.
func (h *PhotoHandlers) UploadAutoPhoto(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	file, ok := readEntityPhotoUpload(w, r)
	if !ok {
		return
	}
	defer file.Close()

	auto, err := h.autos.SavePhoto(r.Context(), id, file)
	if err != nil {
		respondEntityPhotoError(w, err)
		return
	}
	if auto == nil {
		respondError(w, http.StatusNotFound, "not_found", "Auto no encontrado")
		return
	}
	respondJSON(w, http.StatusOK, auto)
}

// DownloadAutoPhoto sirve la foto del auto.
func (h *PhotoHandlers) DownloadAutoPhoto(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	path, err := h.autos.PhotoPath(r.Context(), id)
	if err != nil {
		respondEntityPhotoError(w, err)
		return
	}
	serveEntityPhoto(w, r, path)
}

// DeleteAutoPhoto elimina la foto del auto.
func (h *PhotoHandlers) DeleteAutoPhoto(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	auto, err := h.autos.DeletePhoto(r.Context(), id)
	if err != nil {
		respondEntityPhotoError(w, err)
		return
	}
	if auto == nil {
		respondError(w, http.StatusNotFound, "not_found", "Auto no encontrado")
		return
	}
	respondJSON(w, http.StatusOK, auto)
}

// UploadHomePhoto reemplaza la foto recortada de una casa.
func (h *PhotoHandlers) UploadHomePhoto(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	file, ok := readEntityPhotoUpload(w, r)
	if !ok {
		return
	}
	defer file.Close()

	home, err := h.homes.SavePhoto(r.Context(), id, file)
	if err != nil {
		respondEntityPhotoError(w, err)
		return
	}
	if home == nil {
		respondError(w, http.StatusNotFound, "not_found", "Hogar no encontrado")
		return
	}
	respondJSON(w, http.StatusOK, home)
}

// DownloadHomePhoto sirve la foto de la casa.
func (h *PhotoHandlers) DownloadHomePhoto(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	path, err := h.homes.PhotoPath(r.Context(), id)
	if err != nil {
		respondEntityPhotoError(w, err)
		return
	}
	serveEntityPhoto(w, r, path)
}

// DeleteHomePhoto elimina la foto de la casa.
func (h *PhotoHandlers) DeleteHomePhoto(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	home, err := h.homes.DeletePhoto(r.Context(), id)
	if err != nil {
		respondEntityPhotoError(w, err)
		return
	}
	if home == nil {
		respondError(w, http.StatusNotFound, "not_found", "Hogar no encontrado")
		return
	}
	respondJSON(w, http.StatusOK, home)
}

// UploadMileageLogPhoto guarda o reemplaza la foto de un registro de kilometraje.
func (h *PhotoHandlers) UploadMileageLogPhoto(w http.ResponseWriter, r *http.Request) {
	autoID, err := parsePathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	logID, err := parsePathID(r, "log_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID de registro inválido")
		return
	}
	file, ok := readEntityPhotoUpload(w, r)
	if !ok {
		return
	}
	defer file.Close()
	if h.mileage == nil {
		respondError(w, http.StatusNotFound, "not_found", "Servicio de kilometraje no disponible")
		return
	}
	item, err := h.mileage.SavePhoto(r.Context(), autoID, logID, file)
	if err != nil {
		respondEntityPhotoError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

// DownloadMileageLogPhoto sirve la foto de un registro de kilometraje.
func (h *PhotoHandlers) DownloadMileageLogPhoto(w http.ResponseWriter, r *http.Request) {
	autoID, err := parsePathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	logID, err := parsePathID(r, "log_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID de registro inválido")
		return
	}
	if h.mileage == nil {
		respondError(w, http.StatusNotFound, "not_found", "Servicio de kilometraje no disponible")
		return
	}
	path, err := h.mileage.PhotoPath(r.Context(), autoID, logID)
	if err != nil {
		respondEntityPhotoError(w, err)
		return
	}
	serveEntityPhoto(w, r, path)
}

// DeleteMileageLogPhoto elimina la foto de un registro de kilometraje.
func (h *PhotoHandlers) DeleteMileageLogPhoto(w http.ResponseWriter, r *http.Request) {
	autoID, err := parsePathID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID inválido")
		return
	}
	logID, err := parsePathID(r, "log_id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "ID de registro inválido")
		return
	}
	if h.mileage == nil {
		respondError(w, http.StatusNotFound, "not_found", "Servicio de kilometraje no disponible")
		return
	}
	item, err := h.mileage.DeletePhoto(r.Context(), autoID, logID)
	if err != nil {
		respondEntityPhotoError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func readEntityPhotoUpload(w http.ResponseWriter, r *http.Request) (io.ReadCloser, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, services.MaxEntityPhotoBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			respondError(w, http.StatusRequestEntityTooLarge, "request_too_large", "La foto supera el máximo de 8 MB")
			return nil, false
		}
		respondError(w, http.StatusBadRequest, "invalid_file", "No se pudo leer la imagen")
		return nil, false
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_file", "No se encontró la imagen")
		return nil, false
	}
	data, readErr := io.ReadAll(io.LimitReader(file, services.MaxEntityPhotoBytes+1))
	_ = file.Close()
	if readErr != nil {
		respondError(w, http.StatusBadRequest, "invalid_file", "No se pudo leer la imagen")
		return nil, false
	}
	if len(data) == 0 {
		respondError(w, http.StatusBadRequest, "invalid_file", "La imagen está vacía")
		return nil, false
	}
	if len(data) > services.MaxEntityPhotoBytes {
		respondError(w, http.StatusRequestEntityTooLarge, "photo_too_large", "La foto supera el máximo de 8 MB")
		return nil, false
	}
	return io.NopCloser(bytes.NewReader(data)), true
}

func serveEntityPhoto(w http.ResponseWriter, r *http.Request, path string) {
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, path)
}

func respondEntityPhotoError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrEntityPhotoNotFound),
		errors.Is(err, services.ErrMileageLogNotFound),
		errors.Is(err, services.ErrAutoNotFound):
		respondError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, services.ErrEntityPhotoTooLarge):
		respondError(w, http.StatusRequestEntityTooLarge, "photo_too_large", err.Error())
	case errors.Is(err, services.ErrEntityPhotoInvalid):
		respondError(w, http.StatusBadRequest, "invalid_photo", err.Error())
	default:
		respondError(w, http.StatusInternalServerError, "internal_error", err.Error())
	}
}
