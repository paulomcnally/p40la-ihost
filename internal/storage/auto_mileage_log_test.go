package storage

import (
	"context"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
)

func TestAutoMileageLogStorageCRUDAndCascade(t *testing.T) {
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	ctx := context.Background()

	autos := NewAutoStorage(database)
	store := NewAutoMileageLogStorage(database)
	eight := int64(8)
	auto, err := autos.CreateWithFuelBars(ctx, 2024, "Hilux Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-001", models.AutoFuelTypeDiesel, models.VehicleTypeCar, &eight)
	if err != nil {
		t.Fatalf("crear auto: %v", err)
	}

	firstLevel := 4.5
	first, err := store.Create(ctx, auto.ID, models.AutoMileageLogInput{Mileage: 15000, RecordedAt: "2026-12-20T09:30", FuelLevel: &firstLevel})
	if err != nil || first.ID == 0 || first.FuelLevel == nil || *first.FuelLevel != 4.5 {
		t.Fatalf("crear primero: %v %+v", err, first)
	}
	second, err := store.Create(ctx, auto.ID, models.AutoMileageLogInput{Mileage: 15200, RecordedAt: "2026-12-21T09:30"})
	if err != nil || second.FuelLevel != nil {
		t.Fatalf("crear segundo sin nivel: %v %+v", err, second)
	}

	list, err := store.ListByAuto(ctx, auto.ID)
	if err != nil || len(list) != 2 || list[0].ID != second.ID {
		t.Fatalf("listar orden: %v %+v", err, list)
	}
	prev, err := store.GetPrevious(ctx, auto.ID, "2026-12-21T09:30", 0)
	if err != nil || prev == nil || prev.ID != first.ID {
		t.Fatalf("previous: %v %+v", err, prev)
	}
	next, err := store.GetNext(ctx, auto.ID, "2026-12-20T09:30", first.ID)
	if err != nil || next == nil || next.ID != second.ID {
		t.Fatalf("next: %v %+v", err, next)
	}

	newMileage := int64(14900)
	updated, err := store.Update(ctx, auto.ID, first.ID, models.AutoMileageLogInput{Mileage: newMileage, RecordedAt: first.RecordedAt, FuelLevel: first.FuelLevel})
	if err != nil || updated == nil || updated.Mileage != 14900 {
		t.Fatalf("actualizar: %v %+v", err, updated)
	}
	if ok, err := store.Delete(ctx, auto.ID, first.ID); err != nil || !ok {
		t.Fatalf("eliminar: %v %v", err, ok)
	}
	if ok, err := store.Delete(ctx, auto.ID, first.ID); err != nil || ok {
		t.Fatalf("eliminar repetido: %v %v", err, ok)
	}

	maxLevel, err := autos.MaxMileageFuelLevel(ctx, auto.ID)
	if err != nil {
		t.Fatalf("max fuel level: %v", err)
	}
	if maxLevel != nil {
		t.Fatalf("sin registros con nivel debería ser nil, got %v", *maxLevel)
	}

	withLevel, err := store.Create(ctx, auto.ID, models.AutoMileageLogInput{Mileage: 16000, RecordedAt: "2026-12-22T09:30", FuelLevel: &firstLevel})
	if err != nil || withLevel == nil {
		t.Fatalf("crear con nivel: %v", err)
	}
	if maxLevel, err := autos.MaxMileageFuelLevel(ctx, auto.ID); err != nil || maxLevel == nil || *maxLevel != 4.5 {
		t.Fatalf("max fuel level: %v %v", err, maxLevel)
	}

	if ok, err := autos.Delete(ctx, auto.ID); err != nil || !ok {
		t.Fatalf("eliminar auto: %v %v", err, ok)
	}
	remaining, err := store.ListByAuto(ctx, auto.ID)
	if err != nil || len(remaining) != 0 {
		t.Fatalf("cascada debería eliminar los registros: %v %+v", err, remaining)
	}
}
