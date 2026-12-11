package models

import "time"

// Tipos de evidencia de un evento de reclamo (SPEC-189).
const (
	AutoClaimMediaImage    = "image"
	AutoClaimMediaDocument = "document"
	AutoClaimMediaVideo    = "video"
)

// AutoClaimMediaTypes enumera los tipos de evidencia admitidos.
var AutoClaimMediaTypes = []string{AutoClaimMediaImage, AutoClaimMediaDocument, AutoClaimMediaVideo}

// AutoClaimEvent es un hecho cronológico dentro de un reclamo de seguro. El
// formato es abierto: el título describe el hecho y no hay categorías.
type AutoClaimEvent struct {
	ID          int64                      `json:"id"`
	ClaimID     int64                      `json:"claim_id"`
	EventOn     string                     `json:"event_on"`
	Title       string                     `json:"title"`
	Description string                     `json:"description"`
	CreatedAt   time.Time                  `json:"created_at"`
	UpdatedAt   time.Time                  `json:"updated_at"`
	Attachments []AutoClaimEventAttachment `json:"attachments"`
}

// AutoClaimEventInput es el payload de creación y edición de un evento.
type AutoClaimEventInput struct {
	EventOn     string `json:"event_on"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// AutoClaimEventAttachment es la evidencia adjunta a un evento. El binario
// vive en el volumen de datos; acá solo se guardan los metadatos.
type AutoClaimEventAttachment struct {
	ID        int64     `json:"id"`
	EventID   int64     `json:"event_id"`
	MediaType string    `json:"media_type"`
	FileName  string    `json:"file_name"`
	MimeType  string    `json:"mime_type"`
	SizeBytes int64     `json:"size_bytes"`
	SHA256    string    `json:"sha256"`
	CreatedAt time.Time `json:"created_at"`
}
