package storage

import (
	"context"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
)

func TestAutoMileageLogNoteAndPhotoStorage(t *testing.T) {
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	ctx := context.Background()

	autos := NewAutoStorage(database)
	store := NewAutoMileageLogStorage(database)
	auto, err := autos.CreateWithFuelBars(ctx, 2024, "Hilux Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-001", models.AutoFuelTypeDiesel, models.VehicleTypeCar, nil)
	if err != nil {
		t.Fatalf("crear auto: %v", err)
	}
	note := "Demo: cambio de aceite"
	created, err := store.Create(ctx, auto.ID, models.AutoMileageLogInput{
		Mileage: 15200, RecordedAt: "2026-12-20T09:30", Note: &note,
	})
	if err != nil || created.Note == nil || *created.Note != note || created.PhotoUpdatedAt != nil {
		t.Fatalf("crear con note: %v %+v", err, created)
	}
	legacy, err := store.Create(ctx, auto.ID, models.AutoMileageLogInput{Mileage: 15300, RecordedAt: "2026-12-21T09:30"})
	if err != nil || legacy.Note != nil {
		t.Fatalf("crear sin note: %v %+v", err, legacy)
	}
	updated, err := store.Update(ctx, auto.ID, legacy.ID, models.AutoMileageLogInput{
		Mileage: legacy.Mileage, RecordedAt: legacy.RecordedAt, Note: nil,
	})
	if err != nil || updated == nil || updated.Note != nil {
		t.Fatalf("guardar note nil como NULL: %v %+v", err, updated)
	}
	updated, err = store.Update(ctx, auto.ID, legacy.ID, models.AutoMileageLogInput{
		Mileage: legacy.Mileage, RecordedAt: legacy.RecordedAt, Note: &note,
	})
	if err != nil || updated == nil || updated.Note == nil || *updated.Note != note {
		t.Fatalf("actualizar note: %v %+v", err, updated)
	}

	version := time.Date(2026, time.December, 20, 10, 0, 0, 0, time.UTC)
	withPhoto, err := store.UpdatePhoto(ctx, auto.ID, created.ID, &version)
	if err != nil || withPhoto == nil || withPhoto.PhotoUpdatedAt == nil {
		t.Fatalf("marcar foto: %v %+v", err, withPhoto)
	}
	if *withPhoto.PhotoUpdatedAt != "2026-12-20T10:00:00Z" {
		t.Fatalf("photo_updated_at inesperado: %s", *withPhoto.PhotoUpdatedAt)
	}
	cleared, err := store.UpdatePhoto(ctx, auto.ID, created.ID, nil)
	if err != nil || cleared == nil || cleared.PhotoUpdatedAt != nil {
		t.Fatalf("limpiar foto: %v %+v", err, cleared)
	}
	missing, err := store.UpdatePhoto(ctx, auto.ID, 99999, &version)
	if err != nil || missing != nil {
		t.Fatalf("foto de registro inexistente: %v %+v", err, missing)
	}
}
