package services

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

func mileagePhotoPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 24, 18))
	img.Set(0, 0, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestMileageLogNoteCreateUpdateAndClear(t *testing.T) {
	f := newMileageFixture(t)
	ctx := context.Background()
	level := 4.5

	legacy, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{
		Mileage: 15200, RecordedAt: "2026-12-20T09:30", FuelLevel: &level,
	})
	if err != nil || legacy.Note != nil {
		t.Fatalf("crear legado sin note: %v %+v", err, legacy)
	}

	note := "  Demo: cambio de aceite  "
	updated, err := f.service.Update(ctx, f.auto.ID, legacy.ID, models.AutoMileageLogUpdateInput{Note: &note})
	if err != nil || updated.Note == nil || *updated.Note != "Demo: cambio de aceite" {
		t.Fatalf("editar registro legado con note: %v %+v", err, updated)
	}

	newMileage := int64(15400)
	preserved, err := f.service.Update(ctx, f.auto.ID, legacy.ID, models.AutoMileageLogUpdateInput{Mileage: &newMileage})
	if err != nil || preserved.Note == nil || *preserved.Note != "Demo: cambio de aceite" {
		t.Fatalf("note omitido debe conservarse: %v %+v", err, preserved)
	}

	empty := "   "
	cleared, err := f.service.Update(ctx, f.auto.ID, legacy.ID, models.AutoMileageLogUpdateInput{Note: &empty})
	if err != nil || cleared.Note != nil {
		t.Fatalf("note vacío debe limpiar: %v %+v", err, cleared)
	}

	createdNote, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{
		Mileage: 15600, RecordedAt: "2026-12-21T09:30", FuelLevel: &level, Note: &note,
	})
	if err != nil || createdNote.Note == nil || *createdNote.Note != "Demo: cambio de aceite" {
		t.Fatalf("crear con note: %v %+v", err, createdNote)
	}

	tooLong := strings.Repeat("a", models.MaxAutoMileageNoteLength+1)
	if _, err := f.service.Update(ctx, f.auto.ID, legacy.ID, models.AutoMileageLogUpdateInput{Note: &tooLong}); err == nil {
		t.Fatal("note mayor a 1000 debería fallar")
	} else {
		requireServiceCode(t, err, "invalid_request")
	}
}

func TestMileageLogPhotoLifecycle(t *testing.T) {
	f := newMileageFixture(t)
	ctx := context.Background()
	photos := NewEntityPhotoService(t.TempDir())
	f.service.SetPhotoService(photos)
	f.autos.SetMileagePhotoCleaner(f.service)
	level := 4.5
	legacy, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{
		Mileage: 15200, RecordedAt: "2026-12-20T09:30", FuelLevel: &level,
	})
	if err != nil {
		t.Fatalf("crear registro: %v", err)
	}

	withPhoto, err := f.service.SavePhoto(ctx, f.auto.ID, legacy.ID, bytes.NewReader(mileagePhotoPNG(t)))
	if err != nil || withPhoto.PhotoUpdatedAt == nil {
		t.Fatalf("guardar foto: %v %+v", err, withPhoto)
	}
	path, err := f.service.PhotoPath(ctx, f.auto.ID, legacy.ID)
	if err != nil {
		t.Fatalf("ruta de foto: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("la foto debería existir en disco: %v", err)
	}
	if _, err := f.service.PhotoPath(ctx, f.noBars.ID, legacy.ID); !errors.Is(err, ErrMileageLogNotFound) {
		t.Fatalf("foto con auto incorrecto debería devolver ErrMileageLogNotFound: %v", err)
	}
	if _, err := f.service.PhotoPath(ctx, f.auto.ID, 99999); !errors.Is(err, ErrMileageLogNotFound) {
		t.Fatalf("foto de registro inexistente debería devolver ErrMileageLogNotFound: %v", err)
	}

	cleared, err := f.service.DeletePhoto(ctx, f.auto.ID, legacy.ID)
	if err != nil || cleared.PhotoUpdatedAt != nil {
		t.Fatalf("eliminar foto: %v %+v", err, cleared)
	}
	if _, err := f.service.PhotoPath(ctx, f.auto.ID, legacy.ID); !errors.Is(err, ErrEntityPhotoNotFound) {
		t.Fatalf("foto eliminada debería devolver ErrEntityPhotoNotFound: %v", err)
	}

	if _, err := f.service.SavePhoto(ctx, f.auto.ID, legacy.ID, bytes.NewReader(mileagePhotoPNG(t))); err != nil {
		t.Fatalf("guardar foto para borrar registro: %v", err)
	}
	path, _ = f.service.PhotoPath(ctx, f.auto.ID, legacy.ID)
	if err := f.service.Delete(ctx, f.auto.ID, legacy.ID); err != nil {
		t.Fatalf("borrar registro: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("borrar registro debe borrar su foto: %v", err)
	}

	second, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{
		Mileage: 15400, RecordedAt: "2026-12-21T09:30", FuelLevel: &level,
	})
	if err != nil {
		t.Fatalf("crear segundo registro: %v", err)
	}
	if _, err := f.service.SavePhoto(ctx, f.auto.ID, second.ID, bytes.NewReader(mileagePhotoPNG(t))); err != nil {
		t.Fatalf("guardar foto del segundo: %v", err)
	}
	secondPath, _ := f.service.PhotoPath(ctx, f.auto.ID, second.ID)
	if err := f.autos.Delete(ctx, f.auto.ID); err != nil {
		t.Fatalf("borrar auto: %v", err)
	}
	if _, err := os.Stat(secondPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("borrar auto debe limpiar las fotos de kilometraje: %v", err)
	}
}
