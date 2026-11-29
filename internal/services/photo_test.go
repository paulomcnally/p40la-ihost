package services

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"testing"
)

func makeTestPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("codificar PNG de prueba: %v", err)
	}
	return buf.Bytes()
}

func TestEntityPhotoServiceSaveReencodesJPEG(t *testing.T) {
	service := NewEntityPhotoService(t.TempDir())
	updatedAt, err := service.Save(EntityPhotoAuto, 7, bytes.NewReader(makeTestPNG(t, 120, 80)))
	if err != nil {
		t.Fatalf("guardar foto: %v", err)
	}
	if updatedAt.IsZero() {
		t.Fatal("la versión de la foto no debería ser cero")
	}
	data, err := os.ReadFile(service.Path(EntityPhotoAuto, 7))
	if err != nil {
		t.Fatalf("leer foto guardada: %v", err)
	}
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decodificar foto guardada: %v", err)
	}
	if format != "jpeg" {
		t.Fatalf("formato guardado = %q, quiero jpeg", format)
	}
	if img.Bounds().Dx() != 120 || img.Bounds().Dy() != 80 {
		t.Fatalf("dimensiones guardadas = %dx%d, quiero 120x80", img.Bounds().Dx(), img.Bounds().Dy())
	}
}

func TestEntityPhotoServiceRejectsInvalidAndOversized(t *testing.T) {
	service := NewEntityPhotoService(t.TempDir())
	cases := []struct {
		name string
		data []byte
		want error
	}{
		{"vacía", nil, ErrEntityPhotoInvalid},
		{"no imagen", []byte("esto no es una foto"), ErrEntityPhotoInvalid},
		{"dimensiones enormes", makeTestPNG(t, 2500, 10), ErrEntityPhotoInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.Save(EntityPhotoHome, 1, bytes.NewReader(tc.data))
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, quiero %v", err, tc.want)
			}
		})
	}

	oversized := bytes.NewReader(bytes.Repeat([]byte{0}, MaxEntityPhotoBytes+1))
	if _, err := service.Save(EntityPhotoHome, 1, oversized); !errors.Is(err, ErrEntityPhotoTooLarge) {
		t.Fatalf("error = %v, quiero %v", err, ErrEntityPhotoTooLarge)
	}
}

func TestEntityPhotoServiceDeleteIsIdempotent(t *testing.T) {
	service := NewEntityPhotoService(t.TempDir())
	if _, err := service.Save(EntityPhotoHome, 3, bytes.NewReader(makeTestPNG(t, 40, 30))); err != nil {
		t.Fatalf("guardar foto: %v", err)
	}
	if err := service.Delete(EntityPhotoHome, 3); err != nil {
		t.Fatalf("eliminar foto: %v", err)
	}
	if _, err := os.Stat(service.Path(EntityPhotoHome, 3)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("la foto debería estar eliminada: %v", err)
	}
	if err := service.Delete(EntityPhotoHome, 3); err != nil {
		t.Fatalf("eliminar dos veces: %v", err)
	}
}

func TestEntityPhotoServiceRejectsUnknownKind(t *testing.T) {
	service := NewEntityPhotoService(t.TempDir())
	_, err := service.Save(EntityPhotoKind(strings.Repeat("x", 3)), 1, bytes.NewReader(makeTestPNG(t, 10, 10)))
	if !errors.Is(err, ErrEntityPhotoInvalid) {
		t.Fatalf("error = %v, quiero %v", err, ErrEntityPhotoInvalid)
	}
}

func TestEntityPhotoServiceAcceptsJPEG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 32, 24))
	var input bytes.Buffer
	if err := jpeg.Encode(&input, img, nil); err != nil {
		t.Fatal(err)
	}
	service := NewEntityPhotoService(t.TempDir())
	if _, err := service.Save(EntityPhotoAuto, 9, bytes.NewReader(input.Bytes())); err != nil {
		t.Fatalf("guardar JPEG: %v", err)
	}
}
