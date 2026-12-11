package autos

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

const (
	maxClaimEventInlineBytes = 512 << 10
	maxClaimEventTitleLen    = 120
	maxClaimEventDescLen     = 2000
	maxClaimEventAttachments = 20
)

// AutoClaimEventsListInput es la entrada de auto_claim_events_list.
type AutoClaimEventsListInput struct {
	AutoID  int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID int64 `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
}

// AutoClaimEventsGetInput es la entrada de auto_claim_events_get.
type AutoClaimEventsGetInput struct {
	AutoID  int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID int64 `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
	EventID int64 `json:"event_id" jsonschema:"ID del evento (obligatorio)"`
}

// AutoClaimEventsCreateInput es la entrada de auto_claim_events_create.
type AutoClaimEventsCreateInput struct {
	AutoID      int64  `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID     int64  `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
	EventOn     string `json:"event_on" jsonschema:"Fecha del hecho YYYY-MM-DD, no futura y no anterior al reclamo (obligatorio)"`
	Title       string `json:"title" jsonschema:"Título del hecho (obligatorio, máximo 120 caracteres)"`
	Description string `json:"description,omitempty" jsonschema:"Descripción opcional (máximo 2000 caracteres)"`
	DryRun      *bool  `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoClaimEventsUpdateInput es la entrada de auto_claim_events_update
// (merge parcial).
type AutoClaimEventsUpdateInput struct {
	AutoID      int64   `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID     int64   `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
	EventID     int64   `json:"event_id" jsonschema:"ID del evento (obligatorio)"`
	EventOn     *string `json:"event_on,omitempty" jsonschema:"Fecha del hecho YYYY-MM-DD"`
	Title       *string `json:"title,omitempty" jsonschema:"Título del hecho"`
	Description *string `json:"description,omitempty" jsonschema:"Descripción"`
	DryRun      *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoClaimEventsDeleteInput es la entrada de auto_claim_events_delete.
type AutoClaimEventsDeleteInput struct {
	AutoID  int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID int64 `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
	EventID int64 `json:"event_id" jsonschema:"ID del evento (obligatorio)"`
	DryRun  *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoClaimEventAttachmentListInput es la entrada de
// auto_claim_event_attachment_list.
type AutoClaimEventAttachmentListInput struct {
	AutoID  int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID int64 `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
	EventID int64 `json:"event_id" jsonschema:"ID del evento (obligatorio)"`
}

// AutoClaimEventAttachmentAddInput es la entrada de
// auto_claim_event_attachment_add.
type AutoClaimEventAttachmentAddInput struct {
	AutoID     int64   `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID    int64   `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
	EventID    int64   `json:"event_id" jsonschema:"ID del evento (obligatorio)"`
	FileName   string  `json:"file_name" jsonschema:"Nombre del archivo con extensión, por ejemplo foto-demo-01.jpg"`
	MimeType   *string `json:"mime_type,omitempty" jsonschema:"MIME declarado; el backend valida la firma real"`
	DataBase64 string  `json:"data_base64" jsonschema:"Contenido real del archivo en base64; máximo 512 KiB decodificados"`
	DryRun     *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoClaimEventAttachmentDeleteInput es la entrada de
// auto_claim_event_attachment_delete.
type AutoClaimEventAttachmentDeleteInput struct {
	AutoID       int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	ClaimID      int64 `json:"claim_id" jsonschema:"ID del reclamo (obligatorio)"`
	EventID      int64 `json:"event_id" jsonschema:"ID del evento (obligatorio)"`
	AttachmentID int64 `json:"attachment_id" jsonschema:"ID del adjunto (obligatorio)"`
	DryRun       *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) registerClaimEvents(server *mcp.Server) {
	destructive := false
	openWorld := false
	idempotent := true
	notIdempotent := false

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claim_events_list",
		Description: "Lista el historial cronológico de un reclamo de seguro, del hecho más reciente al más antiguo, " +
			"con la evidencia (metadatos) de cada evento. Requiere auto_id y claim_id. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.autoClaimEventsList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claim_events_get",
		Description: "Devuelve un evento del historial de un reclamo con su evidencia. Requiere auto_id, claim_id " +
			"y event_id. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.autoClaimEventsGet)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claim_events_create",
		Description: "Registra un hecho en el historial de un reclamo: event_on (YYYY-MM-DD, no futura y no anterior " +
			"al hecho del reclamo), title obligatorio y description opcional. dry_run viene activado por defecto; " +
			"con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.autoClaimEventsCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claim_events_update",
		Description: "Edita un evento del historial con merge parcial de event_on, title y description. Requiere " +
			"auto_id, claim_id y event_id. dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.autoClaimEventsUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claim_events_delete",
		Description: "Elimina un evento del historial, su evidencia y sus archivos. Requiere auto_id, claim_id y " +
			"event_id. dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.autoClaimEventsDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claim_event_attachment_list",
		Description: "Lista la evidencia de un evento del historial: tipo (image, document, video), nombre, MIME, " +
			"tamaño y sha256. Requiere auto_id, claim_id y event_id. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.autoClaimEventAttachmentList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claim_event_attachment_add",
		Description: "Adjunta una foto, PDF o video pequeño a un evento del historial. El contenido viaja en base64 " +
			"con un máximo de 512 KiB decodificados; el backend valida la firma real y deduplica por sha256. " +
			"Los videos y archivos grandes se suben desde la UI. dry_run viene activado por defecto; con false " +
			"exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.autoClaimEventAttachmentAdd)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claim_event_attachment_delete",
		Description: "Elimina una evidencia de un evento del historial y su archivo. Requiere auto_id, claim_id, " +
			"event_id y attachment_id. dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.autoClaimEventAttachmentDelete)
}

func (t *Toolset) autoClaimEventsList(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimEventsListInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 {
		return toolError("invalid_request", "auto_id y claim_id deben ser mayores que cero", "")
	}
	items, err := t.client.ListClaimEvents(ctx, in.AutoID, in.ClaimID)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"auto_id":  in.AutoID,
		"claim_id": in.ClaimID,
		"count":    len(items),
		"items":    items,
	})
}

func (t *Toolset) autoClaimEventsGet(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimEventsGetInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 || in.EventID <= 0 {
		return toolError("invalid_request", "auto_id, claim_id y event_id deben ser mayores que cero", "")
	}
	event, err := t.client.GetClaimEvent(ctx, in.AutoID, in.ClaimID, in.EventID)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"auto_id":  in.AutoID,
		"claim_id": in.ClaimID,
		"event":    event,
	})
}

func (t *Toolset) autoClaimEventsCreate(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimEventsCreateInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 {
		return toolError("invalid_request", "auto_id y claim_id deben ser mayores que cero", "")
	}
	eventOn, issue, issueOutput := t.validateEventDate(in.EventOn)
	if issue != nil {
		return issue, issueOutput, nil
	}
	title, issue, issueOutput := validateClaimEventFields(in.Title, in.Description)
	if issue != nil {
		return issue, issueOutput, nil
	}

	req := api.ClaimEventRequest{EventOn: eventOn, Title: title, Description: strings.TrimSpace(in.Description)}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	if _, err := t.client.GetClaim(ctx, in.AutoID, in.ClaimID); err != nil {
		return apiError(err)
	}
	if dryRun {
		return jsonResult(map[string]any{
			"status":   "planned",
			"dry_run":  true,
			"auto_id":  in.AutoID,
			"claim_id": in.ClaimID,
			"event":    req,
		})
	}
	event, err := t.client.CreateClaimEvent(ctx, in.AutoID, in.ClaimID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{"status": "created", "dry_run": false, "event": event})
}

func (t *Toolset) autoClaimEventsUpdate(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimEventsUpdateInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 || in.EventID <= 0 {
		return toolError("invalid_request", "auto_id, claim_id y event_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	current, err := t.client.GetClaimEvent(ctx, in.AutoID, in.ClaimID, in.EventID)
	if err != nil {
		return apiError(err)
	}
	req := api.ClaimEventRequest{
		EventOn:     current.EventOn,
		Title:       current.Title,
		Description: current.Description,
	}
	if in.EventOn != nil {
		value, issue, issueOutput := t.validateEventDate(*in.EventOn)
		if issue != nil {
			return issue, issueOutput, nil
		}
		req.EventOn = value
	}
	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" {
			return toolError("invalid_request", "el título del evento es requerido", "")
		}
		if utf8.RuneCountInString(title) > maxClaimEventTitleLen {
			return toolError("invalid_request", "el título del evento supera los 120 caracteres", "")
		}
		req.Title = title
	}
	if in.Description != nil {
		description := strings.TrimSpace(*in.Description)
		if utf8.RuneCountInString(description) > maxClaimEventDescLen {
			return toolError("invalid_request", "la descripción del evento supera los 2000 caracteres", "")
		}
		req.Description = description
	}

	if dryRun {
		return jsonResult(map[string]any{
			"status":   "planned",
			"dry_run":  true,
			"auto_id":  in.AutoID,
			"claim_id": in.ClaimID,
			"event_id": in.EventID,
			"event":    req,
		})
	}
	event, err := t.client.UpdateClaimEvent(ctx, in.AutoID, in.ClaimID, in.EventID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{"status": "updated", "dry_run": false, "event": event})
}

func (t *Toolset) autoClaimEventsDelete(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimEventsDeleteInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 || in.EventID <= 0 {
		return toolError("invalid_request", "auto_id, claim_id y event_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	if _, err := t.client.GetClaimEvent(ctx, in.AutoID, in.ClaimID, in.EventID); err != nil {
		return apiError(err)
	}
	if dryRun {
		return jsonResult(map[string]any{
			"status":   "planned",
			"dry_run":  true,
			"auto_id":  in.AutoID,
			"claim_id": in.ClaimID,
			"event_id": in.EventID,
		})
	}
	if err := t.client.DeleteClaimEvent(ctx, in.AutoID, in.ClaimID, in.EventID); err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"status":   "deleted",
		"dry_run":  false,
		"auto_id":  in.AutoID,
		"claim_id": in.ClaimID,
		"event_id": in.EventID,
	})
}

func (t *Toolset) autoClaimEventAttachmentList(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimEventAttachmentListInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 || in.EventID <= 0 {
		return toolError("invalid_request", "auto_id, claim_id y event_id deben ser mayores que cero", "")
	}
	items, err := t.client.ListClaimEventAttachments(ctx, in.AutoID, in.ClaimID, in.EventID)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"auto_id":  in.AutoID,
		"claim_id": in.ClaimID,
		"event_id": in.EventID,
		"count":    len(items),
		"items":    items,
	})
}

func (t *Toolset) autoClaimEventAttachmentAdd(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimEventAttachmentAddInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 || in.EventID <= 0 {
		return toolError("invalid_request", "auto_id, claim_id y event_id deben ser mayores que cero", "")
	}
	fileName := strings.TrimSpace(in.FileName)
	if fileName == "" {
		return toolError("invalid_request", "file_name es obligatorio", "")
	}
	encoded := strings.TrimSpace(in.DataBase64)
	if encoded == "" {
		return toolError("invalid_request", "data_base64 es obligatorio", "")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return toolError("invalid_request", "data_base64 no es base64 válido", "")
	}
	if len(data) > maxClaimEventInlineBytes {
		return toolError("invalid_request",
			"El contenido supera los 512 KiB de la vía inline.",
			"Subí la evidencia desde la UI para archivos o videos más grandes.")
	}
	mediaType, mimeType := detectClaimEvidenceType(data)
	if mediaType == "" {
		return toolError("attachment_invalid",
			"El contenido no es JPEG, PNG, WebP, HEIC, PDF, MP4, QuickTime ni WebM.",
			"Verificá que el archivo sea una imagen, un PDF o un video válido.")
	}
	if in.MimeType != nil {
		declared := strings.ToLower(strings.TrimSpace(*in.MimeType))
		if declared != "" && declared != mimeType {
			return toolError("attachment_invalid",
				"mime_type no coincide con la firma real del archivo.",
				"Omití mime_type para que se detecte por firma.")
		}
	}

	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	current, err := t.client.GetClaimEvent(ctx, in.AutoID, in.ClaimID, in.EventID)
	if err != nil {
		return apiError(err)
	}
	if current.Attachments == nil {
		current.Attachments = []api.ClaimEventAttachment{}
	}
	if len(current.Attachments) >= maxClaimEventAttachments {
		return toolError("attachment_limit",
			"El evento alcanzó el máximo de 20 adjuntos.",
			"Borrar una evidencia con auto_claim_event_attachment_delete antes de agregar otra.")
	}
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	for _, item := range current.Attachments {
		if item.SHA256 == sha {
			return jsonResult(map[string]any{
				"status":           "duplicate",
				"dry_run":          dryRun,
				"attachment":       item,
				"attachment_count": len(current.Attachments),
			})
		}
	}

	if dryRun {
		return jsonResult(map[string]any{
			"status":           "planned",
			"dry_run":          true,
			"auto_id":          in.AutoID,
			"claim_id":         in.ClaimID,
			"event_id":         in.EventID,
			"file_name":        fileName,
			"media_type":       mediaType,
			"mime_type":        mimeType,
			"size_bytes":       len(data),
			"sha256":           sha,
			"attachment_count": len(current.Attachments),
		})
	}
	item, err := t.client.AddClaimEventAttachment(ctx, in.AutoID, in.ClaimID, in.EventID, fileName, data)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"status":           "added",
		"dry_run":          false,
		"attachment":       item,
		"attachment_count": len(current.Attachments) + 1,
	})
}

func (t *Toolset) autoClaimEventAttachmentDelete(ctx context.Context, _ *mcp.CallToolRequest, in AutoClaimEventAttachmentDeleteInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.ClaimID <= 0 || in.EventID <= 0 || in.AttachmentID <= 0 {
		return toolError("invalid_request", "auto_id, claim_id, event_id y attachment_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	items, err := t.client.ListClaimEventAttachments(ctx, in.AutoID, in.ClaimID, in.EventID)
	if err != nil {
		return apiError(err)
	}
	found := false
	for _, item := range items {
		if item.ID == in.AttachmentID {
			found = true
			break
		}
	}
	if !found {
		return toolError("attachment_not_found", "La evidencia no existe en el evento", "")
	}
	if dryRun {
		return jsonResult(map[string]any{
			"status":        "planned",
			"dry_run":       true,
			"auto_id":       in.AutoID,
			"claim_id":      in.ClaimID,
			"event_id":      in.EventID,
			"attachment_id": in.AttachmentID,
		})
	}
	if err := t.client.DeleteClaimEventAttachment(ctx, in.AutoID, in.ClaimID, in.EventID, in.AttachmentID); err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"status":        "deleted",
		"dry_run":       false,
		"auto_id":       in.AutoID,
		"claim_id":      in.ClaimID,
		"event_id":      in.EventID,
		"attachment_id": in.AttachmentID,
	})
}

func (t *Toolset) validateEventDate(value string) (string, *mcp.CallToolResult, any) {
	date, err := t.validateDate(value, "evento")
	if err != nil {
		result, output, _ := toolError("invalid_date", err.Error(), "Usá una fecha YYYY-MM-DD que no sea futura.")
		return "", result, output
	}
	return date, nil, nil
}

func validateClaimEventFields(title, description string) (string, *mcp.CallToolResult, any) {
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		result, output, _ := toolError("invalid_request", "el título del evento es requerido", "")
		return "", result, output
	}
	if utf8.RuneCountInString(cleanTitle) > maxClaimEventTitleLen {
		result, output, _ := toolError("invalid_request", "el título del evento supera los 120 caracteres", "")
		return "", result, output
	}
	if utf8.RuneCountInString(strings.TrimSpace(description)) > maxClaimEventDescLen {
		result, output, _ := toolError("invalid_request", "la descripción del evento supera los 2000 caracteres", "")
		return "", result, output
	}
	return cleanTitle, nil, nil
}

// detectClaimEvidenceType replica la allowlist de firmas del backend para
// rechazar archivos inválidos antes de llamar a la API.
func detectClaimEvidenceType(data []byte) (string, string) {
	switch {
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image", "image/jpeg"
	case len(data) >= 8 && bytes.Equal(data[:8], []byte("\x89PNG\r\n\x1a\n")):
		return "image", "image/png"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image", "image/webp"
	case len(data) >= 5 && string(data[:5]) == "%PDF-":
		return "document", "application/pdf"
	case len(data) >= 4 && bytes.Equal(data[:4], []byte{0x1A, 0x45, 0xDF, 0xA3}):
		head := data
		if len(head) > 128 {
			head = head[:128]
		}
		if bytes.Contains(head, []byte("webm")) {
			return "video", "video/webm"
		}
		return "", ""
	case len(data) >= 12 && string(data[4:8]) == "ftyp":
		switch string(data[8:12]) {
		case "heic", "heix", "hevc", "hevx", "heim", "heis", "hevm", "hevs", "mif1", "msf1":
			return "image", "image/heic"
		case "qt  ":
			return "video", "video/quicktime"
		case "isom", "iso2", "iso4", "iso5", "iso6", "mp41", "mp42", "avc1", "dash", "M4V ", "mmp4":
			return "video", "video/mp4"
		}
	}
	return "", ""
}
