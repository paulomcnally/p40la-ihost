package autos

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

func claimEventJPEG(suffix string) []byte {
	data := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}
	return append(data, []byte(suffix)...)
}

func TestClaimEventsCreateUpdateAndDelete(t *testing.T) {
	fake := &fakeAPI{}
	toolset := newToolset(fake, true)

	input := AutoClaimEventsCreateInput{
		AutoID: 1, ClaimID: 3, EventOn: "2026-11-20", Title: " Visita al taller A ", Description: "Cotización demo",
	}
	_, output, err := toolset.autoClaimEventsCreate(context.Background(), nil, input)
	if err != nil {
		t.Fatalf("create dry_run: %v", err)
	}
	planned := output.(map[string]any)
	if planned["status"] != "planned" || planned["dry_run"] != true {
		t.Fatalf("esperaba planned: %+v", planned)
	}
	if fake.claimEventReq != nil {
		t.Fatal("dry_run no debe crear el evento")
	}

	input.DryRun = boolPtr(false)
	_, output, err = toolset.autoClaimEventsCreate(context.Background(), nil, input)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if output.(map[string]any)["status"] != "created" {
		t.Fatalf("alta inesperada: %+v", output)
	}
	if fake.claimEventReq == nil || fake.claimEventReq.Title != "Visita al taller A" {
		t.Fatalf("request inesperado: %+v", fake.claimEventReq)
	}

	fake.claimEvent = &api.ClaimEvent{
		ID: 5, ClaimID: 3, EventOn: "2026-11-20", Title: "Visita al taller A", Description: "Cotización demo",
	}
	title := "Visita al taller B"
	_, output, err = toolset.autoClaimEventsUpdate(context.Background(), nil, AutoClaimEventsUpdateInput{
		AutoID: 1, ClaimID: 3, EventID: 5, Title: &title, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if output.(map[string]any)["status"] != "updated" {
		t.Fatalf("edición inesperada: %+v", output)
	}
	if fake.claimEventReq == nil || fake.claimEventReq.Title != title || fake.claimEventReq.EventOn != "2026-11-20" {
		t.Fatalf("merge parcial inesperado: %+v", fake.claimEventReq)
	}

	_, output, err = toolset.autoClaimEventsDelete(context.Background(), nil, AutoClaimEventsDeleteInput{
		AutoID: 1, ClaimID: 3, EventID: 5, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if output.(map[string]any)["status"] != "deleted" || fake.claimEventDeleteID == nil || *fake.claimEventDeleteID != 5 {
		t.Fatalf("borrado inesperado: %+v", output)
	}
}

func TestClaimEventsValidation(t *testing.T) {
	toolset := newToolset(&fakeAPI{}, true)
	cases := []struct {
		name  string
		input AutoClaimEventsCreateInput
		code  string
	}{
		{"sin auto", AutoClaimEventsCreateInput{ClaimID: 3, EventOn: "2026-11-20", Title: "Demo"}, "invalid_request"},
		{"fecha futura", AutoClaimEventsCreateInput{AutoID: 1, ClaimID: 3, EventOn: "2026-12-31", Title: "Demo"}, "invalid_date"},
		{"fecha inválida", AutoClaimEventsCreateInput{AutoID: 1, ClaimID: 3, EventOn: "20/11/2026", Title: "Demo"}, "invalid_date"},
		{"título vacío", AutoClaimEventsCreateInput{AutoID: 1, ClaimID: 3, EventOn: "2026-11-20", Title: "  "}, "invalid_request"},
		{"título largo", AutoClaimEventsCreateInput{AutoID: 1, ClaimID: 3, EventOn: "2026-11-20", Title: strings.Repeat("a", 121)}, "invalid_request"},
		{"descripción larga", AutoClaimEventsCreateInput{AutoID: 1, ClaimID: 3, EventOn: "2026-11-20", Title: "Demo", Description: strings.Repeat("b", 2001)}, "invalid_request"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			result, output, err := toolset.autoClaimEventsCreate(context.Background(), nil, testCase.input)
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			if result == nil || !result.IsError || output.(map[string]any)["error"] != testCase.code {
				t.Fatalf("esperaba %s: %+v", testCase.code, output)
			}
		})
	}
}

func TestClaimEventAttachmentListAddDelete(t *testing.T) {
	data := claimEventJPEG("demo")
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	fake := &fakeAPI{
		claimEvent: &api.ClaimEvent{ID: 5, ClaimID: 3, Attachments: []api.ClaimEventAttachment{
			{ID: 9, EventID: 5, MediaType: "image", FileName: "foto-demo.jpg", SHA256: "otro"},
		}},
	}
	fake.claimEventAtts = fake.claimEvent.Attachments
	toolset := newToolset(fake, true)

	_, output, err := toolset.autoClaimEventAttachmentList(context.Background(), nil, AutoClaimEventAttachmentListInput{
		AutoID: 1, ClaimID: 3, EventID: 5,
	})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if output.(map[string]any)["count"] != 1 {
		t.Fatalf("conteo inesperado: %+v", output)
	}

	encoded := base64.StdEncoding.EncodeToString(data)
	input := AutoClaimEventAttachmentAddInput{
		AutoID: 1, ClaimID: 3, EventID: 5, FileName: "foto-demo-01.jpg", DataBase64: encoded,
	}
	_, output, err = toolset.autoClaimEventAttachmentAdd(context.Background(), nil, input)
	if err != nil {
		t.Fatalf("add dry_run: %v", err)
	}
	if output.(map[string]any)["status"] != "planned" {
		t.Fatalf("esperaba planned: %+v", output)
	}

	input.DryRun = boolPtr(false)
	_, output, err = toolset.autoClaimEventAttachmentAdd(context.Background(), nil, input)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if output.(map[string]any)["status"] != "added" {
		t.Fatalf("alta inesperada: %+v", output)
	}

	invalid := input
	invalid.DataBase64 = base64.StdEncoding.EncodeToString([]byte("texto demo"))
	result, output, err := toolset.autoClaimEventAttachmentAdd(context.Background(), nil, invalid)
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("firma inválida: %v %+v", err, output)
	}
	if output.(map[string]any)["error"] != "attachment_invalid" {
		t.Fatalf("código de firma: %+v", output)
	}

	big := input
	big.DataBase64 = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("x"), maxClaimEventInlineBytes+1))
	result, output, err = toolset.autoClaimEventAttachmentAdd(context.Background(), nil, big)
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("tamaño excedido: %v %+v", err, output)
	}
	if output.(map[string]any)["error"] != "invalid_request" {
		t.Fatalf("código de tamaño: %+v", output)
	}

	// Reintento del mismo contenido: el hash coincide y no se duplica.
	fake.claimEvent.Attachments = append(fake.claimEvent.Attachments, api.ClaimEventAttachment{
		ID: 12, EventID: 5, MediaType: "image", FileName: "foto-demo-01.jpg", SHA256: sha,
	})
	_, output, err = toolset.autoClaimEventAttachmentAdd(context.Background(), nil, input)
	if err != nil {
		t.Fatalf("duplicado: %v", err)
	}
	if output.(map[string]any)["status"] != "duplicate" {
		t.Fatalf("esperaba duplicate: %+v", output)
	}

	_, output, err = toolset.autoClaimEventAttachmentDelete(context.Background(), nil, AutoClaimEventAttachmentDeleteInput{
		AutoID: 1, ClaimID: 3, EventID: 5, AttachmentID: 9, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if output.(map[string]any)["status"] != "deleted" || fake.claimEventAttDelID == nil || *fake.claimEventAttDelID != 9 {
		t.Fatalf("borrado inesperado: %+v", output)
	}

	result, output, err = toolset.autoClaimEventAttachmentDelete(context.Background(), nil, AutoClaimEventAttachmentDeleteInput{
		AutoID: 1, ClaimID: 3, EventID: 5, AttachmentID: 99,
	})
	if err != nil || result == nil || !result.IsError || output.(map[string]any)["error"] != "attachment_not_found" {
		t.Fatalf("adjunto inexistente: %v %+v", err, output)
	}
}
