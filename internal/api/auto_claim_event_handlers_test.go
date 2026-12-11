package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

func jpegBytes(suffix string) []byte {
	data := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}
	return append(data, []byte(suffix)...)
}

func pdfBytes(suffix string) []byte {
	return append([]byte("%PDF-1.4\n"), []byte(suffix)...)
}

func mp4Bytes(suffix string) []byte {
	data := make([]byte, 12)
	copy(data[4:8], []byte("ftyp"))
	copy(data[8:12], []byte("isom"))
	return append(data, []byte(suffix)...)
}

func (f *autoClaimHandlerFixture) callMultipart(t *testing.T, handler http.HandlerFunc, target, fileName string, data []byte, pathValues map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		t.Fatalf("multipart: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("escribir archivo: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("cerrar multipart: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, target, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.AddCookie(f.cookie)
	for key, value := range pathValues {
		req.SetPathValue(key, value)
	}
	rr := httptest.NewRecorder()
	AuthMiddleware(f.auth)(handler).ServeHTTP(rr, req)
	return rr
}

func TestAutoClaimEventHandlerEventsAndEvidence(t *testing.T) {
	f := newAutoClaimHandlerFixture(t)
	autoPath := strconv.FormatInt(f.autoID, 10)
	base := "/api/autos/" + autoPath + "/claims"

	rr := f.call(t, f.claims.CreateClaim, http.MethodPost, base, f.claimBody(), map[string]string{"id": autoPath})
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear reclamo: %d %s", rr.Code, rr.Body.String())
	}
	var claim models.AutoClaimDetail
	if err := json.Unmarshal(rr.Body.Bytes(), &claim); err != nil {
		t.Fatalf("decodificar reclamo: %v", err)
	}
	claimPath := strconv.FormatInt(claim.ID, 10)
	eventsBase := base + "/" + claimPath + "/events"
	values := map[string]string{"id": autoPath, "claim_id": claimPath}

	rr = f.call(t, f.events.CreateEvent, http.MethodPost, eventsBase, map[string]any{
		"event_on": "2026-11-25", "title": "Visita al taller A", "description": "Cotización demo",
	}, values)
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear evento: %d %s", rr.Code, rr.Body.String())
	}
	var event models.AutoClaimEvent
	if err := json.Unmarshal(rr.Body.Bytes(), &event); err != nil || event.Title != "Visita al taller A" {
		t.Fatalf("evento: %v, %+v", err, event)
	}
	eventPath := strconv.FormatInt(event.ID, 10)
	eventValues := map[string]string{"id": autoPath, "claim_id": claimPath, "event_id": eventPath}

	rr = f.call(t, f.events.ListEvents, http.MethodGet, eventsBase, nil, values)
	if rr.Code != http.StatusOK {
		t.Fatalf("listar eventos: %d %s", rr.Code, rr.Body.String())
	}
	var list []models.AutoClaimEvent
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil || len(list) != 1 {
		t.Fatalf("lista de eventos: %v, items=%d", err, len(list))
	}

	rr = f.call(t, f.events.CreateEvent, http.MethodPost, eventsBase, map[string]any{
		"event_on": "2026-11-25", "title": "   ", "description": "",
	}, values)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("título vacío: %d %s", rr.Code, rr.Body.String())
	}
	var errResp errorResponse
	_ = json.Unmarshal(rr.Body.Bytes(), &errResp)
	if errResp.Error != "invalid_request" {
		t.Fatalf("código de título: %+v", errResp)
	}

	rr = f.call(t, f.events.CreateEvent, http.MethodPost, eventsBase, map[string]any{
		"event_on": "2026-10-01", "title": "Evento Demo", "description": "",
	}, values)
	_ = json.Unmarshal(rr.Body.Bytes(), &errResp)
	if rr.Code != http.StatusBadRequest || errResp.Error != "invalid_date" {
		t.Fatalf("fecha anterior: %d %+v", rr.Code, errResp)
	}

	rr = f.call(t, f.events.GetEvent, http.MethodGet, eventsBase+"/999", nil, map[string]string{
		"id": autoPath, "claim_id": claimPath, "event_id": "999",
	})
	if rr.Code != http.StatusNotFound {
		t.Fatalf("evento inexistente: %d %s", rr.Code, rr.Body.String())
	}

	attachmentsBase := eventsBase + "/" + eventPath + "/attachments"
	cases := []struct {
		name      string
		fileName  string
		data      []byte
		mediaType string
		mimeType  string
	}{
		{"imagen", "foto-demo-01.jpg", jpegBytes("01"), "image", "image/jpeg"},
		{"documento", "presupuesto-demo.pdf", pdfBytes("demo"), "document", "application/pdf"},
		{"video", "video-demo.mp4", mp4Bytes("demo"), "video", "video/mp4"},
	}
	for _, testCase := range cases {
		rr = f.callMultipart(t, f.events.UploadAttachment, attachmentsBase, testCase.fileName, testCase.data, eventValues)
		if rr.Code != http.StatusCreated {
			t.Fatalf("subir %s: %d %s", testCase.name, rr.Code, rr.Body.String())
		}
		var attachment models.AutoClaimEventAttachment
		if err := json.Unmarshal(rr.Body.Bytes(), &attachment); err != nil {
			t.Fatalf("adjunto %s: %v", testCase.name, err)
		}
		if attachment.MediaType != testCase.mediaType || attachment.MimeType != testCase.mimeType {
			t.Fatalf("tipo %s: %+v", testCase.name, attachment)
		}
	}

	var attachments []models.AutoClaimEventAttachment
	rr = f.call(t, f.events.ListAttachments, http.MethodGet, attachmentsBase, nil, eventValues)
	if err := json.Unmarshal(rr.Body.Bytes(), &attachments); err != nil || len(attachments) != 3 {
		t.Fatalf("listar evidencia: %v, items=%d", err, len(attachments))
	}

	rr = f.callMultipart(t, f.events.UploadAttachment, attachmentsBase, "foto-falsa.jpg", []byte("texto demo"), eventValues)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("firma inválida: %d %s", rr.Code, rr.Body.String())
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &errResp)
	if errResp.Error != "attachment_invalid" {
		t.Fatalf("código de firma: %+v", errResp)
	}

	image := attachments[0]
	downloadValues := map[string]string{
		"id": autoPath, "claim_id": claimPath, "event_id": eventPath,
		"attachment_id": strconv.FormatInt(image.ID, 10),
	}
	rr = f.call(t, f.events.DownloadAttachment, http.MethodGet, attachmentsBase+"/"+strconv.FormatInt(image.ID, 10), nil, downloadValues)
	if rr.Code != http.StatusOK {
		t.Fatalf("descargar imagen: %d %s", rr.Code, rr.Body.String())
	}
	if got := rr.Header().Get("Content-Type"); got != "image/jpeg" {
		t.Fatalf("content-type: %q", got)
	}
	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("nosniff: %q", got)
	}
	if got := rr.Header().Get("Cache-Control"); got == "" {
		t.Fatal("falta Cache-Control")
	}
	if got := rr.Header().Get("Content-Disposition"); got != `inline; filename="foto-demo-01.jpg"` {
		t.Fatalf("disposition inline: %q", got)
	}

	// Range sobre el video.
	video := attachments[2]
	videoID := strconv.FormatInt(video.ID, 10)
	req := httptest.NewRequest(http.MethodGet, attachmentsBase+"/"+videoID, nil)
	req.Header.Set("Range", "bytes=0-3")
	req.AddCookie(f.cookie)
	req.SetPathValue("id", autoPath)
	req.SetPathValue("claim_id", claimPath)
	req.SetPathValue("event_id", eventPath)
	req.SetPathValue("attachment_id", videoID)
	rangeRecorder := httptest.NewRecorder()
	AuthMiddleware(f.auth)(http.HandlerFunc(f.events.DownloadAttachment)).ServeHTTP(rangeRecorder, req)
	if rangeRecorder.Code != http.StatusPartialContent || rangeRecorder.Header().Get("Content-Range") == "" {
		t.Fatalf("range: %d %q", rangeRecorder.Code, rangeRecorder.Header().Get("Content-Range"))
	}

	req = httptest.NewRequest(http.MethodGet, attachmentsBase+"/"+videoID+"?download=1", nil)
	req.AddCookie(f.cookie)
	req.SetPathValue("id", autoPath)
	req.SetPathValue("claim_id", claimPath)
	req.SetPathValue("event_id", eventPath)
	req.SetPathValue("attachment_id", videoID)
	downloadRecorder := httptest.NewRecorder()
	AuthMiddleware(f.auth)(http.HandlerFunc(f.events.DownloadAttachment)).ServeHTTP(downloadRecorder, req)
	if got := downloadRecorder.Header().Get("Content-Disposition"); got != `attachment; filename="video-demo.mp4"` {
		t.Fatalf("disposition attachment: %q", got)
	}

	rr = f.call(t, f.events.DeleteAttachment, http.MethodDelete, attachmentsBase+"/"+videoID, nil, downloadValues)
	if rr.Code != http.StatusOK {
		t.Fatalf("borrar adjunto: %d %s", rr.Code, rr.Body.String())
	}
	rr = f.call(t, f.events.DeleteAttachment, http.MethodDelete, attachmentsBase+"/"+videoID, nil, downloadValues)
	_ = json.Unmarshal(rr.Body.Bytes(), &errResp)
	if rr.Code != http.StatusNotFound || errResp.Error != "attachment_not_found" {
		t.Fatalf("adjunto inexistente: %d %+v", rr.Code, errResp)
	}

	rr = f.call(t, f.events.UpdateEvent, http.MethodPut, eventsBase+"/"+eventPath, map[string]any{
		"event_on": "2026-11-26", "title": "Visita al taller B", "description": "Segunda cotización",
	}, eventValues)
	if rr.Code != http.StatusOK {
		t.Fatalf("editar evento: %d %s", rr.Code, rr.Body.String())
	}
	var updated models.AutoClaimEvent
	_ = json.Unmarshal(rr.Body.Bytes(), &updated)
	if updated.Title != "Visita al taller B" || updated.EventOn != "2026-11-26" {
		t.Fatalf("evento actualizado: %+v", updated)
	}

	rr = f.call(t, f.events.DeleteEvent, http.MethodDelete, eventsBase+"/"+eventPath, nil, eventValues)
	if rr.Code != http.StatusOK {
		t.Fatalf("borrar evento: %d %s", rr.Code, rr.Body.String())
	}

	otherValues := map[string]string{"id": autoPath, "claim_id": "999"}
	rr = f.call(t, f.events.ListEvents, http.MethodGet, base+"/999/events", nil, otherValues)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("reclamo ajeno: %d %s", rr.Code, rr.Body.String())
	}
}

func TestAutoClaimEventHandlerAttachmentTooLarge(t *testing.T) {
	f := newAutoClaimHandlerFixture(t)
	autoPath := strconv.FormatInt(f.autoID, 10)
	base := "/api/autos/" + autoPath + "/claims"

	rr := f.call(t, f.claims.CreateClaim, http.MethodPost, base, f.claimBody(), map[string]string{"id": autoPath})
	var claim models.AutoClaimDetail
	_ = json.Unmarshal(rr.Body.Bytes(), &claim)
	claimPath := strconv.FormatInt(claim.ID, 10)
	values := map[string]string{"id": autoPath, "claim_id": claimPath}

	rr = f.call(t, f.events.CreateEvent, http.MethodPost, base+"/"+claimPath+"/events", map[string]any{
		"event_on": "2026-11-25", "title": "Evento Demo", "description": "",
	}, values)
	var event models.AutoClaimEvent
	_ = json.Unmarshal(rr.Body.Bytes(), &event)
	eventPath := strconv.FormatInt(event.ID, 10)
	eventValues := map[string]string{"id": autoPath, "claim_id": claimPath, "event_id": eventPath}

	// 26 MB superan el máximo de 25 MB.
	large := make([]byte, (25<<20)+1024)
	copy(large, jpegBytes("grande"))
	rr = f.callMultipart(t, f.events.UploadAttachment, base+"/"+claimPath+"/events/"+eventPath+"/attachments", "foto-grande.jpg", large, eventValues)
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("archivo grande: %d %s", rr.Code, rr.Body.String()[:min(200, len(rr.Body.String()))])
	}
	var errResp errorResponse
	_ = json.Unmarshal(rr.Body.Bytes(), &errResp)
	if errResp.Error != "attachment_too_large" {
		t.Fatalf("código de tamaño: %+v", errResp)
	}
}

func TestAutoClaimEventHandlerClaimNumberOptional(t *testing.T) {
	f := newAutoClaimHandlerFixture(t)
	autoPath := strconv.FormatInt(f.autoID, 10)
	base := "/api/autos/" + autoPath + "/claims"

	body := f.claimBody()
	delete(body, "claim_number")
	rr := f.call(t, f.claims.CreateClaim, http.MethodPost, base, body, map[string]string{"id": autoPath})
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear sin número: %d %s", rr.Code, rr.Body.String())
	}
	var claim models.AutoClaimDetail
	if err := json.Unmarshal(rr.Body.Bytes(), &claim); err != nil {
		t.Fatalf("reclamo: %v", err)
	}
	if claim.ClaimNumber != "" {
		t.Fatalf("número inesperado: %q", claim.ClaimNumber)
	}

	claimPath := strconv.FormatInt(claim.ID, 10)
	update := f.claimBody()
	update["claim_number"] = "SIN-DEMO-001"
	rr = f.call(t, f.claims.UpdateClaim, http.MethodPut, base+"/"+claimPath, update, map[string]string{"id": autoPath, "claim_id": claimPath})
	if rr.Code != http.StatusOK {
		t.Fatalf("actualizar número: %d %s", rr.Code, rr.Body.String())
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &claim)
	if claim.ClaimNumber != "SIN-DEMO-001" {
		t.Fatalf("número actualizado: %q", claim.ClaimNumber)
	}

	update["claim_number"] = ""
	rr = f.call(t, f.claims.UpdateClaim, http.MethodPut, base+"/"+claimPath, update, map[string]string{"id": autoPath, "claim_id": claimPath})
	if rr.Code != http.StatusOK {
		t.Fatalf("limpiar número: %d %s", rr.Code, rr.Body.String())
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &claim)
	if claim.ClaimNumber != "" {
		t.Fatalf("número limpiado: %q", claim.ClaimNumber)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
