package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

func newPhotoTestHandlers(t *testing.T) (*PhotoHandlers, *services.AutoService, *services.HomeService) {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	photos := services.NewEntityPhotoService(t.TempDir())
	autoService := services.NewAutoService(storage.NewAutoStorage(database))
	autoService.SetPhotoService(photos)
	homeService := services.NewHomeService(storage.NewHomeStorage(database))
	homeService.SetPhotoService(photos)
	return NewPhotoHandlers(autoService, homeService), autoService, homeService
}

func photoPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 200, G: 30, B: 40, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func photoUploadRequest(t *testing.T, method, target, id string, data []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "photo.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, target, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.SetPathValue("id", id)
	return req
}

func TestAutoPhotoHandlerRoundTrip(t *testing.T) {
	handlers, autos, _ := newPhotoTestHandlers(t)
	ctx := context.Background()
	auto, err := autos.Create(ctx, 2024, "Corolla", "Toyota", "blue", "vehicle", "", "", "", "P123", "", "car", nil)
	if err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(auto.ID, 10)

	rr := httptest.NewRecorder()
	handlers.UploadAutoPhoto(rr, photoUploadRequest(t, http.MethodPost, "/api/autos/"+id+"/photo", id, photoPNG(t, 60, 40)))
	if rr.Code != http.StatusOK {
		t.Fatalf("subir foto: status=%d body=%s", rr.Code, rr.Body.String())
	}
	var uploaded models.Auto
	if err := json.Unmarshal(rr.Body.Bytes(), &uploaded); err != nil {
		t.Fatal(err)
	}
	if uploaded.PhotoUpdatedAt == nil {
		t.Fatal("la respuesta debería incluir photo_updated_at")
	}

	download := httptest.NewRequest(http.MethodGet, "/api/autos/"+id+"/photo", nil)
	download.SetPathValue("id", id)
	dl := httptest.NewRecorder()
	handlers.DownloadAutoPhoto(dl, download)
	if dl.Code != http.StatusOK {
		t.Fatalf("descargar foto: status=%d body=%s", dl.Code, dl.Body.String())
	}
	if got := dl.Header().Get("Content-Type"); got != "image/jpeg" {
		t.Fatalf("content-type = %q, quiero image/jpeg", got)
	}
	if dl.Body.Len() == 0 {
		t.Fatal("la foto descargada está vacía")
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/api/autos/"+id+"/photo", nil)
	deleteReq.SetPathValue("id", id)
	dr := httptest.NewRecorder()
	handlers.DeleteAutoPhoto(dr, deleteReq)
	if dr.Code != http.StatusOK {
		t.Fatalf("borrar foto: status=%d body=%s", dr.Code, dr.Body.String())
	}
	var deleted models.Auto
	if err := json.Unmarshal(dr.Body.Bytes(), &deleted); err != nil {
		t.Fatal(err)
	}
	if deleted.PhotoUpdatedAt != nil {
		t.Fatal("photo_updated_at debería quedar vacío")
	}

	missing := httptest.NewRequest(http.MethodGet, "/api/autos/"+id+"/photo", nil)
	missing.SetPathValue("id", id)
	mr := httptest.NewRecorder()
	handlers.DownloadAutoPhoto(mr, missing)
	if mr.Code != http.StatusNotFound {
		t.Fatalf("foto eliminada: status=%d, quiero 404", mr.Code)
	}
}

func TestHomePhotoHandlerRoundTrip(t *testing.T) {
	handlers, _, homes := newPhotoTestHandlers(t)
	ctx := context.Background()
	home, err := homes.Create(ctx, "Casa Foto", "Dirección 1", "inhabited")
	if err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(home.ID, 10)

	rr := httptest.NewRecorder()
	handlers.UploadHomePhoto(rr, photoUploadRequest(t, http.MethodPost, "/api/homes/"+id+"/photo", id, photoPNG(t, 60, 40)))
	if rr.Code != http.StatusOK {
		t.Fatalf("subir foto: status=%d body=%s", rr.Code, rr.Body.String())
	}

	download := httptest.NewRequest(http.MethodGet, "/api/homes/"+id+"/photo", nil)
	download.SetPathValue("id", id)
	dl := httptest.NewRecorder()
	handlers.DownloadHomePhoto(dl, download)
	if dl.Code != http.StatusOK || dl.Body.Len() == 0 {
		t.Fatalf("descargar foto: status=%d body=%s", dl.Code, dl.Body.String())
	}
}

func TestPhotoHandlerRejectsInvalidImage(t *testing.T) {
	handlers, autos, _ := newPhotoTestHandlers(t)
	auto, err := autos.Create(context.Background(), 2024, "Corolla", "Toyota", "blue", "vehicle", "", "", "", "", "", "car", nil)
	if err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(auto.ID, 10)
	rr := httptest.NewRecorder()
	handlers.UploadAutoPhoto(rr, photoUploadRequest(t, http.MethodPost, "/api/autos/"+id+"/photo", id, []byte("no es imagen")))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, quiero 400: %s", rr.Code, rr.Body.String())
	}
}
