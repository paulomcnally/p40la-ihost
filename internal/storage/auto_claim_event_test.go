package storage

import (
	"context"
	"database/sql"
	"strconv"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
)

func newClaimEventStorageFixture(t *testing.T) (*AutoClaimEventStorage, *sql.DB, int64) {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	var currencyID int64
	if err := database.QueryRow(`SELECT id FROM currencies LIMIT 1`).Scan(&currencyID); err != nil {
		t.Fatalf("moneda demo: %v", err)
	}
	seed := []string{
		`INSERT INTO autos (year, model, brand, color, placa) VALUES (2026, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')`,
		`INSERT INTO services (scope, auto_id, name, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring)
			VALUES ('auto', 1, 'Seguro Demo', ` + itoa(currencyID) + `, 'yearly', 100, 1, 'insurance', 'fixed', 1)`,
		`INSERT INTO auto_claims (auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on, description, status, claimed_amount, approved_amount, currency_id, resolved_on, notes)
			VALUES (1, 1, 'full_cover', 'SIN-DEMO-001', '2026-11-20', '2026-11-21', 'Daño demo', 'in_progress', 0, 0, ` + itoa(currencyID) + `, NULL, '')`,
	}
	for _, statement := range seed {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("sembrar: %v", err)
		}
	}
	return NewAutoClaimEventStorage(database), database, 1
}

func TestAutoClaimEventStorageCRUDAndOrder(t *testing.T) {
	store, database, claimID := newClaimEventStorageFixture(t)
	ctx := context.Background()

	first, err := store.Create(ctx, claimID, models.AutoClaimEventInput{EventOn: "2026-11-25", Title: "Taller A", Description: "Demo"})
	if err != nil {
		t.Fatalf("crear primero: %v", err)
	}
	second, err := store.Create(ctx, claimID, models.AutoClaimEventInput{EventOn: "2026-11-28", Title: "Taller B"})
	if err != nil {
		t.Fatalf("crear segundo: %v", err)
	}
	third, err := store.Create(ctx, claimID, models.AutoClaimEventInput{EventOn: "2026-11-25", Title: "Taller C"})
	if err != nil {
		t.Fatalf("crear tercero: %v", err)
	}

	items, err := store.ListByClaim(ctx, claimID)
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(items) != 3 || items[0].ID != second.ID || items[1].ID != third.ID || items[2].ID != first.ID {
		t.Fatalf("orden inesperado: %+v", items)
	}

	updated, err := store.Update(ctx, claimID, first.ID, models.AutoClaimEventInput{EventOn: "2026-11-26", Title: "Taller A2", Description: "Editado"})
	if err != nil || !updated {
		t.Fatalf("actualizar: %v, %v", updated, err)
	}

	firstAttachment, err := store.CreateAttachment(ctx, models.AutoClaimEventAttachment{
		EventID: first.ID, MediaType: models.AutoClaimMediaImage, FileName: "foto-demo.jpg",
		MimeType: "image/jpeg", SizeBytes: 12, SHA256: "aaaa",
	})
	if err != nil {
		t.Fatalf("crear adjunto: %v", err)
	}
	if _, err := store.CreateAttachment(ctx, models.AutoClaimEventAttachment{
		EventID: first.ID, MediaType: models.AutoClaimMediaDocument, FileName: "presupuesto-demo.pdf",
		MimeType: "application/pdf", SizeBytes: 15, SHA256: "bbbb",
	}); err != nil {
		t.Fatalf("crear segundo adjunto: %v", err)
	}
	if _, err := store.CreateAttachment(ctx, models.AutoClaimEventAttachment{
		EventID: second.ID, MediaType: models.AutoClaimMediaVideo, FileName: "video-demo.mp4",
		MimeType: "video/mp4", SizeBytes: 20, SHA256: "cccc",
	}); err != nil {
		t.Fatalf("crear adjunto de otro evento: %v", err)
	}

	grouped, err := store.ListAttachmentsByEventIDs(ctx, []int64{first.ID, second.ID})
	if err != nil || len(grouped[first.ID]) != 2 || len(grouped[second.ID]) != 1 {
		t.Fatalf("batch de adjuntos: %v, %+v", err, grouped)
	}

	bySHA, err := store.GetAttachmentBySHA(ctx, first.ID, "aaaa")
	if err != nil || bySHA == nil || bySHA.ID != firstAttachment.ID {
		t.Fatalf("buscar por sha: %v, %+v", err, bySHA)
	}
	if duplicate, err := store.GetAttachmentBySHA(ctx, first.ID, "zzzz"); err != nil || duplicate != nil {
		t.Fatalf("sha inexistente: %v, %+v", err, duplicate)
	}

	count, err := store.CountAttachments(ctx, first.ID)
	if err != nil || count != 2 {
		t.Fatalf("conteo: %v, %d", err, count)
	}

	deleted, err := store.DeleteAttachment(ctx, first.ID, firstAttachment.ID)
	if err != nil || !deleted {
		t.Fatalf("borrar adjunto: %v, %v", deleted, err)
	}

	// Borrar el evento elimina sus adjuntos por cascade.
	if _, err := database.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("foreign keys: %v", err)
	}
	deletedEvent, err := store.Delete(ctx, claimID, first.ID)
	if err != nil || !deletedEvent {
		t.Fatalf("borrar evento: %v, %v", deletedEvent, err)
	}
	remaining, err := store.ListAttachmentsByEvent(ctx, first.ID)
	if err != nil || len(remaining) != 0 {
		t.Fatalf("cascade de adjuntos: %v, items=%d", err, len(remaining))
	}
	missing, err := store.GetByID(ctx, claimID, first.ID)
	if err != nil || missing != nil {
		t.Fatalf("evento borrado: %v, %+v", err, missing)
	}
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}
