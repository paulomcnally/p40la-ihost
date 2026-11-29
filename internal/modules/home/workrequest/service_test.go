package workrequest

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	homemaintenance "github.com/paulomcnally/p40la-ihost/internal/modules/home/maintenance"
)

type fakeMaintenance struct {
	db     *sql.DB
	inputs []homemaintenance.Input
	nextID int64
}

func (f *fakeMaintenance) Create(_ context.Context, homeID int64, input homemaintenance.Input) (*homemaintenance.Maintenance, error) {
	f.inputs = append(f.inputs, input)
	res, err := f.db.Exec(`
		INSERT INTO home_maintenances (home_id, performed_at, kind, area, description)
		VALUES (?, '2026-11-27', ?, ?, ?)
	`, homeID, input.Kind, input.Area, input.Description)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	f.nextID = id
	return &homemaintenance.Maintenance{ID: id, HomeID: homeID, Kind: input.Kind, Area: input.Area, Description: input.Description}, nil
}

func (f *fakeMaintenance) Delete(context.Context, int64, int64) error { return nil }

func newTestService(t *testing.T) (*Service, *sql.DB, int64, *fakeMaintenance) {
	t.Helper()
	dir := t.TempDir()
	database, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "workrequests.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("abrir db: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	migrationsDir, err := filepath.Abs("../../../../migrations")
	if err != nil {
		t.Fatalf("ruta de migraciones: %v", err)
	}
	if err := db.Migrate(database, migrationsDir); err != nil {
		t.Fatalf("migrar: %v", err)
	}
	res, err := database.Exec(`INSERT INTO homes (name) VALUES ('Casa Demo')`)
	if err != nil {
		t.Fatalf("insertar vivienda: %v", err)
	}
	homeID, _ := res.LastInsertId()

	fake := &fakeMaintenance{db: database}
	service := NewService(NewStorage(database), fake, dir)
	service.SetClock(func() time.Time { return time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC) })
	return service, database, homeID, fake
}

func validInput() Input {
	return Input{
		Title:       "Filtración de agua en el techo",
		Description: "Gotea cuando llueve, sobre el cuarto principal.",
		Category:    CategoryRepair,
		Priority:    PriorityHigh,
		ReportedAt:  "2026-11-26",
	}
}

func jpegData() []byte {
	return append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte("demo"), 16)...)
}

func pngData() []byte {
	return append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte("demo"), 16)...)
}

func mp4Data() []byte {
	return append([]byte("\x00\x00\x00\x18ftypmp42"), bytes.Repeat([]byte("demo"), 16)...)
}

func webmData() []byte {
	return append([]byte{0x1A, 0x45, 0xDF, 0xA3}, []byte("webmdemo")...)
}

func TestCreateReportStartsReportedWithoutCosts(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	created, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear reporte: %v", err)
	}
	if created.Status != StatusReported {
		t.Fatalf("estado inicial = %q", created.Status)
	}
	if created.Category != CategoryRepair || created.Priority != PriorityHigh {
		t.Fatalf("categoría/prioridad = %q/%q", created.Category, created.Priority)
	}
	if created.ReportedAt != "2026-11-26" {
		t.Fatalf("fecha = %q", created.ReportedAt)
	}
	if created.MaintenanceID != nil || created.ConvertedAt != nil {
		t.Fatalf("reporte nuevo no debería estar convertido: %+v", created)
	}
	if created.AttachmentCount != 0 || len(created.Attachments) != 0 {
		t.Fatalf("adjuntos iniciales = %d/%d", created.AttachmentCount, len(created.Attachments))
	}

	list, err := service.List(ctx, homeID, Filter{})
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(list.Items) != 1 || list.PendingCount != 1 || list.Truncated {
		t.Fatalf("listado = %+v", list)
	}
}

func TestCreateReportValidation(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	cases := []struct {
		name string
		edit func(*Input)
		code string
	}{
		{"título vacío", func(in *Input) { in.Title = "   " }, "title_required"},
		{"categoría inválida", func(in *Input) { in.Category = "broken" }, "invalid_category"},
		{"prioridad inválida", func(in *Input) { in.Priority = "urgent" }, "invalid_priority"},
		{"fecha inválida", func(in *Input) { in.ReportedAt = "26/11/2026" }, "invalid_date"},
		{"fecha futura", func(in *Input) { in.ReportedAt = "2026-11-28" }, "future_date"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := validInput()
			tc.edit(&input)
			_, err := service.Create(ctx, homeID, CreateInput{Input: input})
			var validation *ValidationError
			if !errors.As(err, &validation) || validation.Code != tc.code {
				t.Fatalf("error = %v, want code %s", err, tc.code)
			}
		})
	}
}

func TestUpdateKeepsStatusAndListFilters(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	first, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	secondInput := validInput()
	secondInput.Title = "Agregar canaleta para lluvia"
	secondInput.Category = CategoryImprovement
	secondInput.Priority = PriorityNormal
	secondInput.ReportedAt = "2026-11-27"
	second, err := service.Create(ctx, homeID, CreateInput{Input: secondInput})
	if err != nil {
		t.Fatalf("crear segunda: %v", err)
	}

	update := validInput()
	update.Title = "Filtración corregida en revisión"
	update.Category = CategoryMaintenance
	update.Priority = PriorityLow
	updated, err := service.Update(ctx, homeID, first.ID, update)
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if updated.Status != StatusReported {
		t.Fatalf("editar cambió el estado: %q", updated.Status)
	}
	if updated.Title != update.Title || updated.Category != CategoryMaintenance || updated.Priority != PriorityLow {
		t.Fatalf("edición no aplicada: %+v", updated)
	}

	byCategory, err := service.List(ctx, homeID, Filter{Category: CategoryImprovement})
	if err != nil {
		t.Fatalf("listar por categoría: %v", err)
	}
	if len(byCategory.Items) != 1 || byCategory.Items[0].ID != second.ID {
		t.Fatalf("filtro por categoría = %+v", byCategory.Items)
	}
	byStatus, err := service.List(ctx, homeID, Filter{Status: StatusConverted})
	if err != nil {
		t.Fatalf("listar por estado: %v", err)
	}
	if len(byStatus.Items) != 0 || byStatus.PendingCount != 2 {
		t.Fatalf("filtro por estado = %+v", byStatus)
	}
}

func TestDismissAndReactivate(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	dismissed, err := service.SetStatus(ctx, homeID, item.ID, StatusInput{Status: StatusDismissed})
	if err != nil {
		t.Fatalf("descartar: %v", err)
	}
	if dismissed.Status != StatusDismissed {
		t.Fatalf("estado = %q", dismissed.Status)
	}
	reactivated, err := service.SetStatus(ctx, homeID, item.ID, StatusInput{Status: StatusReported})
	if err != nil {
		t.Fatalf("reactivar: %v", err)
	}
	if reactivated.Status != StatusReported {
		t.Fatalf("estado = %q", reactivated.Status)
	}
	if _, err := service.SetStatus(ctx, homeID, item.ID, StatusInput{Status: StatusConverted}); err == nil {
		t.Fatal("estado convertido no debería aceptarse desde status")
	}
}

func TestConvertCreatesMaintenanceAndLinks(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, fake := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	result, err := service.Convert(ctx, homeID, item.ID, ConvertInput{})
	if err != nil {
		t.Fatalf("convertir: %v", err)
	}
	if len(fake.inputs) != 1 {
		t.Fatalf("llamadas a maintenance = %d", len(fake.inputs))
	}
	input := fake.inputs[0]
	if input.Kind != homemaintenance.KindCorrective || input.Area != homemaintenance.AreaOther {
		t.Fatalf("kind/area por defecto = %q/%q", input.Kind, input.Area)
	}
	if input.PerformedAt != "2026-11-27" {
		t.Fatalf("performed_at = %q", input.PerformedAt)
	}
	if !strings.Contains(input.Description, item.Title) || !strings.Contains(input.Description, item.Description) {
		t.Fatalf("descripción convertida = %q", input.Description)
	}
	if result.MaintenanceID == 0 || result.WorkRequest.Status != StatusConverted {
		t.Fatalf("resultado = %+v", result)
	}
	if result.WorkRequest.MaintenanceID == nil || *result.WorkRequest.MaintenanceID != result.MaintenanceID {
		t.Fatalf("maintenance_id no enlazado: %+v", result.WorkRequest)
	}
	if result.WorkRequest.ConvertedAt == nil {
		t.Fatal("converted_at vacío")
	}

	if _, err := service.Convert(ctx, homeID, item.ID, ConvertInput{}); !errors.Is(err, ErrAlreadyConverted) {
		t.Fatalf("segunda conversión = %v, want ErrAlreadyConverted", err)
	}
}

func TestConvertRejectsInvalidKindAndDismissed(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	if _, err := service.Convert(ctx, homeID, item.ID, ConvertInput{Kind: "unknown"}); err == nil {
		t.Fatal("kind inválido debería fallar")
	}
	if _, err := service.Convert(ctx, homeID, item.ID, ConvertInput{Area: "unknown"}); err == nil {
		t.Fatal("area inválida debería fallar")
	}
	if _, err := service.SetStatus(ctx, homeID, item.ID, StatusInput{Status: StatusDismissed}); err != nil {
		t.Fatalf("descartar: %v", err)
	}
	if _, err := service.Convert(ctx, homeID, item.ID, ConvertInput{}); err == nil {
		t.Fatal("un reporte descartado no debería convertirse")
	}
}

func TestAttachmentsLifecycle(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	photo, err := service.AddAttachment(ctx, homeID, item.ID, MediaImage, "foto-demo.jpg", bytes.NewReader(jpegData()), nil)
	if err != nil {
		t.Fatalf("subir foto: %v", err)
	}
	if photo.MimeType != "image/jpeg" || photo.SizeBytes == 0 || photo.FileName != "foto-demo.jpg" {
		t.Fatalf("adjunto = %+v", photo)
	}
	if _, err := os.Stat(service.attachmentFilePath(item.ID, photo.ID, photo.FileName)); err != nil {
		t.Fatalf("archivo no guardado: %v", err)
	}

	video, err := service.AddAttachment(ctx, homeID, item.ID, MediaVideo, "video-demo.mp4", bytes.NewReader(mp4Data()), nil)
	if err != nil {
		t.Fatalf("subir video: %v", err)
	}
	if video.MimeType != "video/mp4" {
		t.Fatalf("mime de video = %q", video.MimeType)
	}

	detail, err := service.Get(ctx, homeID, item.ID)
	if err != nil {
		t.Fatalf("detalle: %v", err)
	}
	if detail.AttachmentCount != 2 || len(detail.Attachments) != 2 {
		t.Fatalf("evidencia en detalle = %d/%d", detail.AttachmentCount, len(detail.Attachments))
	}

	attachment, path, err := service.AttachmentPath(ctx, homeID, item.ID, photo.ID)
	if err != nil || attachment.ID != photo.ID || path == "" {
		t.Fatalf("ruta de adjunto: %+v %q %v", attachment, path, err)
	}
	if err := service.DeleteAttachment(ctx, homeID, item.ID, video.ID); err != nil {
		t.Fatalf("borrar adjunto: %v", err)
	}
	if _, err := os.Stat(service.attachmentFilePath(item.ID, video.ID, video.FileName)); !os.IsNotExist(err) {
		t.Fatalf("archivo del video sigue en disco: %v", err)
	}
}

func TestAttachmentValidationAndLimits(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}

	cases := []struct {
		name      string
		mediaType string
		fileName  string
		data      []byte
		code      string
	}{
		{"texto no permitido", MediaImage, "nota.txt", []byte("hola"), "invalid_file"},
		{"tipo declarado no coincide", MediaVideo, "foto-demo.jpg", jpegData(), "invalid_file"},
		{"archivo vacío", MediaImage, "vacio.jpg", nil, "invalid_file"},
		{"demasiado grande", MediaImage, "grande.jpg", append(jpegData(), bytes.Repeat([]byte("x"), MaxAttachmentBytes)...), "request_too_large"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.AddAttachment(ctx, homeID, item.ID, tc.mediaType, tc.fileName, bytes.NewReader(tc.data), nil)
			var validation *ValidationError
			if !errors.As(err, &validation) || validation.Code != tc.code {
				t.Fatalf("error = %v, want code %s", err, tc.code)
			}
		})
	}

	for index := 0; index < MaxAttachmentsPerRequest; index++ {
		_, err := service.AddAttachment(ctx, homeID, item.ID, MediaImage, "foto-demo.jpg", bytes.NewReader(jpegData()), nil)
		if err != nil {
			t.Fatalf("adjunto %d: %v", index, err)
		}
	}
	_, err = service.AddAttachment(ctx, homeID, item.ID, MediaImage, "foto-demo.jpg", bytes.NewReader(jpegData()), nil)
	var validation *ValidationError
	if !errors.As(err, &validation) || validation.Code != "attachment_limit" {
		t.Fatalf("límite de adjuntos = %v", err)
	}
}

func TestDifferentHomesCannotAccessEvidence(t *testing.T) {
	ctx := context.Background()
	service, database, homeID, _ := newTestService(t)

	res, err := database.Exec(`INSERT INTO homes (name) VALUES ('Casa Demo Dos')`)
	if err != nil {
		t.Fatalf("insertar segunda vivienda: %v", err)
	}
	otherHomeID, _ := res.LastInsertId()

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	attachment, err := service.AddAttachment(ctx, homeID, item.ID, MediaImage, "foto-demo.jpg", bytes.NewReader(jpegData()), nil)
	if err != nil {
		t.Fatalf("subir: %v", err)
	}
	if _, err := service.Get(ctx, otherHomeID, item.ID); !errors.Is(err, ErrWorkRequestNotFound) {
		t.Fatalf("detalle de otra vivienda = %v", err)
	}
	if _, _, err := service.AttachmentPath(ctx, otherHomeID, item.ID, attachment.ID); !errors.Is(err, ErrWorkRequestNotFound) {
		t.Fatalf("adjunto de otra vivienda = %v", err)
	}
}

func TestDeleteReportCascadesEvidenceFiles(t *testing.T) {
	ctx := context.Background()
	service, database, homeID, _ := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	attachment, err := service.AddAttachment(ctx, homeID, item.ID, MediaImage, "foto-demo.jpg", bytes.NewReader(jpegData()), nil)
	if err != nil {
		t.Fatalf("subir: %v", err)
	}
	dir := service.attachmentDir(item.ID)
	if err := service.Delete(ctx, homeID, item.ID); err != nil {
		t.Fatalf("eliminar reporte: %v", err)
	}
	if _, err := service.Get(ctx, homeID, item.ID); !errors.Is(err, ErrWorkRequestNotFound) {
		t.Fatalf("reporte sigue existiendo: %v", err)
	}
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM home_work_request_attachments WHERE work_request_id = ?`, item.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("adjuntos en cascada = %d", count)
	}
	if _, err := os.Stat(service.attachmentFilePath(item.ID, attachment.ID, attachment.FileName)); !os.IsNotExist(err) {
		t.Fatalf("archivo de evidencia sigue en disco: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("directorio de evidencia sigue en disco: %v", err)
	}
}

func TestDetectFileKinds(t *testing.T) {
	cases := []struct {
		data      []byte
		mediaType string
		mimeType  string
	}{
		{jpegData(), MediaImage, "image/jpeg"},
		{pngData(), MediaImage, "image/png"},
		{append([]byte("RIFF\x00\x00\x00\x00WEBP"), []byte("demo")...), MediaImage, "image/webp"},
		{append([]byte("\x00\x00\x00\x18ftypheic"), []byte("demo")...), MediaImage, "image/heic"},
		{append([]byte("\x00\x00\x00\x18ftypqt  "), []byte("demo")...), MediaVideo, "video/quicktime"},
		{mp4Data(), MediaVideo, "video/mp4"},
		{webmData(), MediaVideo, "video/webm"},
	}
	for _, tc := range cases {
		got := detectFileKind(tc.data)
		if got.mediaType != tc.mediaType || got.mimeType != tc.mimeType {
			t.Fatalf("detect(%q) = %+v", tc.mimeType, got)
		}
	}
	if got := detectFileKind([]byte("%PDF-1.7")); got.mimeType != "" {
		t.Fatalf("PDF no debería aceptarse: %+v", got)
	}
}

func realJPEG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := 0; x < width; x += 2 {
		for y := 0; y < height; y += 2 {
			img.Set(x, y, color.RGBA{R: 200, G: 40, B: 160, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 82}); err != nil {
		t.Fatalf("codificar jpeg: %v", err)
	}
	return buf.Bytes()
}

func boolPtr(value bool) *bool { return &value }

func TestListConversionTabsAndCounts(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	reported, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear reportado: %v", err)
	}
	dismissedInput := validInput()
	dismissedInput.Title = "Canaleta descartada"
	dismissed, err := service.Create(ctx, homeID, CreateInput{Input: dismissedInput})
	if err != nil {
		t.Fatalf("crear descartado: %v", err)
	}
	if _, err := service.SetStatus(ctx, homeID, dismissed.ID, StatusInput{Status: StatusDismissed}); err != nil {
		t.Fatalf("descartar: %v", err)
	}
	convertedInput := validInput()
	convertedInput.Title = "Filtración convertida"
	converted, err := service.Create(ctx, homeID, CreateInput{Input: convertedInput})
	if err != nil {
		t.Fatalf("crear convertido: %v", err)
	}
	if _, err := service.Convert(ctx, homeID, converted.ID, ConvertInput{}); err != nil {
		t.Fatalf("convertir: %v", err)
	}

	open, err := service.List(ctx, homeID, Filter{Converted: boolPtr(false)})
	if err != nil {
		t.Fatalf("listar sin convertir: %v", err)
	}
	if len(open.Items) != 2 {
		t.Fatalf("sin convertir = %d items", len(open.Items))
	}
	statuses := map[string]bool{}
	for _, item := range open.Items {
		statuses[item.Status] = true
	}
	if !statuses[StatusReported] || !statuses[StatusDismissed] || statuses[StatusConverted] {
		t.Fatalf("estados sin convertir = %v", statuses)
	}
	if open.PendingCount != 1 || open.OpenCount != 2 || open.ConvertedCount != 1 {
		t.Fatalf("contadores = %+v", open)
	}

	convertedList, err := service.List(ctx, homeID, Filter{Converted: boolPtr(true)})
	if err != nil {
		t.Fatalf("listar convertidas: %v", err)
	}
	if len(convertedList.Items) != 1 || convertedList.Items[0].ID != converted.ID {
		t.Fatalf("convertidas = %+v", convertedList.Items)
	}
	if convertedList.OpenCount != 2 || convertedList.ConvertedCount != 1 {
		t.Fatalf("contadores convertidas = %+v", convertedList)
	}

	// El filtro de categoría se combina con la pestaña.
	byCategory, err := service.List(ctx, homeID, Filter{Converted: boolPtr(false), Category: CategoryImprovement})
	if err != nil {
		t.Fatalf("listar por categoría: %v", err)
	}
	if len(byCategory.Items) != 0 {
		t.Fatalf("categoría sin coincidencias = %d", len(byCategory.Items))
	}

	_, err = service.List(ctx, homeID, Filter{Status: StatusReported, Converted: boolPtr(false)})
	var validation *ValidationError
	if !errors.As(err, &validation) || validation.Code != "invalid_filter" {
		t.Fatalf("status+converted = %v", err)
	}
	_ = reported
}

func TestListIncludeAttachmentsIsBatchedAndOrdered(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	first, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	secondInput := validInput()
	secondInput.Title = "Segundo reporte demo"
	second, err := service.Create(ctx, homeID, CreateInput{Input: secondInput})
	if err != nil {
		t.Fatalf("crear segundo: %v", err)
	}

	one, err := service.AddAttachment(ctx, homeID, first.ID, MediaImage, "uno.jpg", bytes.NewReader(jpegData()), nil)
	if err != nil {
		t.Fatalf("adjunto 1: %v", err)
	}
	two, err := service.AddAttachment(ctx, homeID, first.ID, MediaImage, "dos.jpg", bytes.NewReader(pngData()), nil)
	if err != nil {
		t.Fatalf("adjunto 2: %v", err)
	}
	// El segundo reporte necesita un archivo con firma válida distinta para no
	// compartir deduplicación: la web no deduplica, pero el orden se verifica.
	third, err := service.AddAttachment(ctx, homeID, second.ID, MediaVideo, "tres.mp4", bytes.NewReader(mp4Data()), nil)
	if err != nil {
		t.Fatalf("adjunto 3: %v", err)
	}

	withAttachments, err := service.List(ctx, homeID, Filter{IncludeAttachments: true})
	if err != nil {
		t.Fatalf("listar con adjuntos: %v", err)
	}
	byID := map[int64][]Attachment{}
	for _, item := range withAttachments.Items {
		byID[item.ID] = item.Attachments
	}
	got := byID[first.ID]
	if len(got) != 2 || got[0].ID != one.ID || got[1].ID != two.ID {
		t.Fatalf("adjuntos del primer reporte = %+v", got)
	}
	gotSecond := byID[second.ID]
	if len(gotSecond) != 1 || gotSecond[0].ID != third.ID {
		t.Fatalf("adjuntos del segundo reporte = %+v", gotSecond)
	}

	without, err := service.List(ctx, homeID, Filter{})
	if err != nil {
		t.Fatalf("listar sin adjuntos: %v", err)
	}
	for _, item := range without.Items {
		if item.Attachments != nil {
			t.Fatalf("adjuntos sin include = %+v", item.Attachments)
		}
	}
}

func TestAddAttachmentWithValidCropStoresSidecar(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	original := realJPEG(t, 1200, 900)
	crop := realJPEG(t, CropWidth, CropHeight)
	attachment, err := service.AddAttachment(ctx, homeID, item.ID, MediaImage, "foto-demo.jpg",
		bytes.NewReader(original), bytes.NewReader(crop))
	if err != nil {
		t.Fatalf("subir con crop: %v", err)
	}

	originalPath := service.attachmentFilePath(item.ID, attachment.ID, attachment.FileName)
	stored, err := os.ReadFile(originalPath)
	if err != nil {
		t.Fatalf("leer original: %v", err)
	}
	if !bytes.Equal(stored, original) {
		t.Fatal("el original cambió al subir con crop")
	}
	cropPath := service.cropPath(item.ID, attachment.ID)
	cropStored, err := os.ReadFile(cropPath)
	if err != nil {
		t.Fatalf("leer derivado: %v", err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(cropStored))
	if err != nil {
		t.Fatalf("decodificar derivado: %v", err)
	}
	if cfg.Width != CropWidth || cfg.Height != CropHeight {
		t.Fatalf("dimensiones del derivado = %dx%d", cfg.Width, cfg.Height)
	}

	previewAttachment, previewPath, isCrop, err := service.PreviewPath(ctx, homeID, item.ID, attachment.ID)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if !isCrop || previewPath != cropPath || previewAttachment.ID != attachment.ID {
		t.Fatalf("preview con derivado = %v %q %v", previewAttachment, previewPath, isCrop)
	}
}

func TestAddAttachmentWithoutCropUsesOriginalPreview(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	attachment, err := service.AddAttachment(ctx, homeID, item.ID, MediaImage, "foto-demo.jpg",
		bytes.NewReader(realJPEG(t, 1200, 900)), nil)
	if err != nil {
		t.Fatalf("subir sin crop: %v", err)
	}
	if _, err := os.Stat(service.cropPath(item.ID, attachment.ID)); !os.IsNotExist(err) {
		t.Fatalf("no debería existir derivado: %v", err)
	}
	_, previewPath, isCrop, err := service.PreviewPath(ctx, homeID, item.ID, attachment.ID)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if isCrop || previewPath != service.attachmentFilePath(item.ID, attachment.ID, attachment.FileName) {
		t.Fatalf("preview sin derivado = %q %v", previewPath, isCrop)
	}
}

func TestInvalidCropIsDiscardedWithoutBlockingUpload(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}

	cases := []struct {
		name string
		crop []byte
	}{
		{"texto", []byte("no soy una imagen")},
		{"png", pngData()},
		{"demasiado grande", append(append([]byte{0xFF, 0xD8, 0xFF}, bytes.Repeat([]byte("x"), MaxCropBytes)...), 0x00)},
		{"aspecto incorrecto", realJPEG(t, 960, 600)},
		{"dimensiones chicas", realJPEG(t, 320, 213)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			attachment, err := service.AddAttachment(ctx, homeID, item.ID, MediaImage, "foto-demo.jpg",
				bytes.NewReader(realJPEG(t, 800, 600)), bytes.NewReader(tc.crop))
			if err != nil {
				t.Fatalf("la subida no debería fallar: %v", err)
			}
			if _, err := os.Stat(service.attachmentFilePath(item.ID, attachment.ID, attachment.FileName)); err != nil {
				t.Fatalf("falta el original: %v", err)
			}
			if _, err := os.Stat(service.cropPath(item.ID, attachment.ID)); !os.IsNotExist(err) {
				t.Fatalf("el derivado inválido no debería guardarse: %v", err)
			}
		})
	}
}

func TestCropIgnoredForVideo(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	attachment, err := service.AddAttachment(ctx, homeID, item.ID, MediaVideo, "video-demo.mp4",
		bytes.NewReader(mp4Data()), bytes.NewReader(realJPEG(t, CropWidth, CropHeight)))
	if err != nil {
		t.Fatalf("subir video con crop: %v", err)
	}
	if _, err := os.Stat(service.cropPath(item.ID, attachment.ID)); !os.IsNotExist(err) {
		t.Fatalf("un video no lleva derivado: %v", err)
	}
}

func TestDeleteAttachmentRemovesOriginalAndCrop(t *testing.T) {
	ctx := context.Background()
	service, _, homeID, _ := newTestService(t)

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	attachment, err := service.AddAttachment(ctx, homeID, item.ID, MediaImage, "foto-demo.jpg",
		bytes.NewReader(realJPEG(t, 800, 600)), bytes.NewReader(realJPEG(t, CropWidth, CropHeight)))
	if err != nil {
		t.Fatalf("subir: %v", err)
	}
	cropPath := service.cropPath(item.ID, attachment.ID)
	if err := service.DeleteAttachment(ctx, homeID, item.ID, attachment.ID); err != nil {
		t.Fatalf("borrar adjunto: %v", err)
	}
	if _, err := os.Stat(cropPath); !os.IsNotExist(err) {
		t.Fatalf("el derivado sigue en disco: %v", err)
	}
	if _, err := os.Stat(service.attachmentDir(item.ID)); err != nil {
		t.Fatalf("el directorio del reporte se conserva: %v", err)
	}
}

func TestPreviewPathValidatesOwnership(t *testing.T) {
	ctx := context.Background()
	service, database, homeID, _ := newTestService(t)

	res, err := database.Exec(`INSERT INTO homes (name) VALUES ('Casa Demo Dos')`)
	if err != nil {
		t.Fatalf("insertar vivienda: %v", err)
	}
	otherHomeID, _ := res.LastInsertId()

	item, err := service.Create(ctx, homeID, CreateInput{Input: validInput()})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	attachment, err := service.AddAttachment(ctx, homeID, item.ID, MediaImage, "foto-demo.jpg",
		bytes.NewReader(jpegData()), nil)
	if err != nil {
		t.Fatalf("subir: %v", err)
	}

	if _, _, _, err := service.PreviewPath(ctx, otherHomeID, item.ID, attachment.ID); !errors.Is(err, ErrWorkRequestNotFound) {
		t.Fatalf("preview de otra vivienda = %v", err)
	}
	if _, _, _, err := service.PreviewPath(ctx, homeID, item.ID, attachment.ID+999); !errors.Is(err, ErrAttachmentNotFound) {
		t.Fatalf("preview de adjunto inexistente = %v", err)
	}
}
