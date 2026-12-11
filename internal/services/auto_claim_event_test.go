package services

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// demoJPEG arma bytes con firma JPEG real y un sufijo distinto por caso.
func demoJPEG(suffix string) []byte {
	data := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}
	return append(data, []byte(suffix)...)
}

func demoPDF(suffix string) []byte {
	return append([]byte("%PDF-1.4\n"), []byte(suffix)...)
}

func demoMP4(suffix string) []byte {
	data := make([]byte, 12)
	copy(data[4:8], []byte("ftyp"))
	copy(data[8:12], []byte("isom"))
	return append(data, []byte(suffix)...)
}

func (f *autoClaimServiceFixture) createClaim(t *testing.T) int64 {
	t.Helper()
	claim, err := f.claims.Create(context.Background(), f.autoID, f.input())
	if err != nil {
		t.Fatalf("crear reclamo: %v", err)
	}
	return claim.ID
}

func TestAutoClaimEventServiceValidations(t *testing.T) {
	f := newAutoClaimServiceFixture(t)
	ctx := context.Background()
	claimID := f.createClaim(t)

	valid := func() (string, string, string) {
		return "2026-11-25", "Visita al taller A", "Cotización demo"
	}

	eventOn, title, description := valid()
	event, err := f.events.Create(ctx, f.autoID, claimID, modelsEventInput(eventOn, title, description))
	if err != nil {
		t.Fatalf("crear evento: %v", err)
	}
	if event.Title != title || event.EventOn != eventOn || len(event.Attachments) != 0 {
		t.Fatalf("evento creado: %+v", event)
	}

	cases := []struct {
		name    string
		input   func() (string, string, string)
		wantErr error
		code    string
	}{
		{"título vacío", func() (string, string, string) { return "2026-11-25", "   ", "" }, nil, "invalid_request"},
		{"título largo", func() (string, string, string) {
			return "2026-11-25", strings.Repeat("a", MaxClaimEventTitleLen+1), ""
		}, nil, "invalid_request"},
		{"descripción larga", func() (string, string, string) {
			return "2026-11-25", "Evento Demo", strings.Repeat("b", MaxClaimEventDescriptionLen+1)
		}, nil, "invalid_request"},
		{"fecha inválida", func() (string, string, string) { return "25/11/2026", "Evento Demo", "" }, nil, "invalid_date"},
		{"fecha futura", func() (string, string, string) { return "2026-12-31", "Evento Demo", "" }, nil, "invalid_date"},
		{"fecha anterior al hecho", func() (string, string, string) { return "2026-11-01", "Evento Demo", "" }, nil, "invalid_date"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			eventOn, title, description := testCase.input()
			_, err := f.events.Create(ctx, f.autoID, claimID, modelsEventInput(eventOn, title, description))
			var validation *AutoClaimValidationError
			if !errors.As(err, &validation) || validation.Code != testCase.code {
				t.Fatalf("error inesperado: %v", err)
			}
		})
	}

	if _, err := f.events.Create(ctx, f.autoID, claimID+99, modelsEventInput("2026-11-25", "Evento Demo", "")); !errors.Is(err, ErrClaimNotFound) {
		t.Fatalf("reclamo ajeno: %v", err)
	}
	if _, err := f.events.Get(ctx, f.autoID, claimID, event.ID+99); !errors.Is(err, ErrClaimEventNotFound) {
		t.Fatalf("evento ajeno: %v", err)
	}
}

func TestAutoClaimEventServiceAttachmentKindsAndDedupe(t *testing.T) {
	f := newAutoClaimServiceFixture(t)
	ctx := context.Background()
	claimID := f.createClaim(t)
	event, err := f.events.Create(ctx, f.autoID, claimID, modelsEventInput("2026-11-25", "Daño demo", ""))
	if err != nil {
		t.Fatalf("crear evento: %v", err)
	}

	image, err := f.events.AddAttachment(ctx, f.autoID, claimID, event.ID, ClaimEvidenceUpload{
		FileName: "../foto-demo-01.jpg",
		Reader:   bytes.NewReader(demoJPEG("01")),
	})
	if err != nil {
		t.Fatalf("subir imagen: %v", err)
	}
	if image.MediaType != "image" || image.MimeType != "image/jpeg" || image.FileName != "foto-demo-01.jpg" || image.SHA256 == "" {
		t.Fatalf("imagen: %+v", image)
	}

	duplicate, err := f.events.AddAttachment(ctx, f.autoID, claimID, event.ID, ClaimEvidenceUpload{
		FileName: "foto-demo-01-copia.jpg",
		Reader:   bytes.NewReader(demoJPEG("01")),
	})
	if err != nil {
		t.Fatalf("duplicar imagen: %v", err)
	}
	if duplicate.ID != image.ID {
		t.Fatalf("la deduplicación debía devolver el mismo adjunto: %+v", duplicate)
	}

	document, err := f.events.AddAttachment(ctx, f.autoID, claimID, event.ID, ClaimEvidenceUpload{
		FileName: "presupuesto-demo.pdf",
		Reader:   bytes.NewReader(demoPDF("demo")),
	})
	if err != nil || document.MediaType != "document" || document.MimeType != "application/pdf" {
		t.Fatalf("PDF: %+v, err=%v", document, err)
	}
	video, err := f.events.AddAttachment(ctx, f.autoID, claimID, event.ID, ClaimEvidenceUpload{
		FileName: "video-demo.mp4",
		Reader:   bytes.NewReader(demoMP4("demo")),
	})
	if err != nil || video.MediaType != "video" || video.MimeType != "video/mp4" {
		t.Fatalf("video: %+v, err=%v", video, err)
	}

	if _, err := f.events.AddAttachment(ctx, f.autoID, claimID, event.ID, ClaimEvidenceUpload{
		FileName: "foto-falsa.jpg",
		Reader:   bytes.NewReader([]byte("no es una imagen")),
	}); !errors.Is(err, ErrClaimEvidenceInvalid) {
		t.Fatalf("firma inválida: %v", err)
	}

	items, err := f.events.ListAttachments(ctx, f.autoID, claimID, event.ID)
	if err != nil || len(items) != 3 {
		t.Fatalf("listar evidencia: %v, items=%d", err, len(items))
	}

	dir := filepath.Join(f.dataDir, "autos", "1", "claims", itoa(claimID), "events", itoa(event.ID))
	if _, err := os.Stat(filepath.Join(dir, itoa(image.ID)+"-foto-demo-01.jpg")); err != nil {
		t.Fatalf("archivo de evidencia ausente: %v", err)
	}

	if _, path, err := f.events.GetAttachment(ctx, f.autoID, claimID, event.ID, image.ID); err != nil || path == "" {
		t.Fatalf("obtener evidencia: %v", err)
	}
	if err := f.events.DeleteAttachment(ctx, f.autoID, claimID, event.ID, video.ID); err != nil {
		t.Fatalf("borrar evidencia: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, itoa(video.ID)+"-video-demo.mp4")); !os.IsNotExist(err) {
		t.Fatalf("el archivo de evidencia debía desaparecer: %v", err)
	}
	if err := f.events.DeleteAttachment(ctx, f.autoID, claimID, event.ID, video.ID); !errors.Is(err, ErrClaimEvidenceNotFound) {
		t.Fatalf("evidencia inexistente: %v", err)
	}
}

func TestAutoClaimEventServiceLimitAndCleanup(t *testing.T) {
	f := newAutoClaimServiceFixture(t)
	ctx := context.Background()
	claimID := f.createClaim(t)
	event, err := f.events.Create(ctx, f.autoID, claimID, modelsEventInput("2026-11-25", "Daño demo", ""))
	if err != nil {
		t.Fatalf("crear evento: %v", err)
	}

	for index := 0; index < MaxClaimEvidencePerEvent; index++ {
		_, err := f.events.AddAttachment(ctx, f.autoID, claimID, event.ID, ClaimEvidenceUpload{
			FileName: "foto-demo.jpg",
			Reader:   bytes.NewReader(demoJPEG(string(rune('a' + index)))),
		})
		if err != nil {
			t.Fatalf("adjunto %d: %v", index+1, err)
		}
	}
	if _, err := f.events.AddAttachment(ctx, f.autoID, claimID, event.ID, ClaimEvidenceUpload{
		FileName: "foto-demo.jpg",
		Reader:   bytes.NewReader(demoJPEG("limite")),
	}); !errors.Is(err, ErrClaimEvidenceLimit) {
		t.Fatalf("límite de adjuntos: %v", err)
	}

	dir := filepath.Join(f.dataDir, "autos", "1", "claims", itoa(claimID), "events", itoa(event.ID))
	if err := f.events.Delete(ctx, f.autoID, claimID, event.ID); err != nil {
		t.Fatalf("borrar evento: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("el directorio del evento debía desaparecer: %v", err)
	}
	if _, err := f.events.Get(ctx, f.autoID, claimID, event.ID); !errors.Is(err, ErrClaimEventNotFound) {
		t.Fatalf("evento borrado: %v", err)
	}

	// Borrar el reclamo limpia todo el directorio de evidencia.
	second, err := f.events.Create(ctx, f.autoID, claimID, modelsEventInput("2026-11-26", "Entrega demo", ""))
	if err != nil {
		t.Fatalf("crear segundo evento: %v", err)
	}
	if _, err := f.events.AddAttachment(ctx, f.autoID, claimID, second.ID, ClaimEvidenceUpload{
		FileName: "foto-demo.jpg",
		Reader:   bytes.NewReader(demoJPEG("claim")),
	}); err != nil {
		t.Fatalf("adjuntar evidencia: %v", err)
	}
	claimDir := filepath.Join(f.dataDir, "autos", "1", "claims", itoa(claimID))
	if err := f.claims.Delete(ctx, f.autoID, claimID); err != nil {
		t.Fatalf("borrar reclamo: %v", err)
	}
	if _, err := os.Stat(claimDir); !os.IsNotExist(err) {
		t.Fatalf("el directorio del reclamo debía desaparecer: %v", err)
	}
	if _, err := f.events.List(ctx, f.autoID, claimID); !errors.Is(err, ErrClaimNotFound) {
		t.Fatalf("el reclamo borrado no debe listar eventos: %v", err)
	}
}

func modelsEventInput(eventOn, title, description string) models.AutoClaimEventInput {
	return models.AutoClaimEventInput{EventOn: eventOn, Title: title, Description: description}
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}
