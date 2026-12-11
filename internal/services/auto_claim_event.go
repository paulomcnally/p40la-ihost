package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

const (
	// MaxClaimEvidenceBytes es el tamaño máximo por archivo de evidencia.
	MaxClaimEvidenceBytes = 25 << 20
	// MaxClaimEvidencePerEvent es la cantidad máxima de adjuntos por evento.
	MaxClaimEvidencePerEvent = 20
	// MaxClaimEventTitleLen es el largo máximo del título del evento.
	MaxClaimEventTitleLen = 120
	// MaxClaimEventDescriptionLen es el largo máximo de la descripción.
	MaxClaimEventDescriptionLen = 2000
	maxClaimEvidenceNameLen     = 200
)

// Errores de evidencia de eventos de reclamo (SPEC-189).
var (
	ErrClaimEvidenceNotFound = errors.New("la evidencia no existe")
	ErrClaimEvidenceInvalid  = errors.New("el archivo de evidencia no es válido")
	ErrClaimEvidenceTooLarge = errors.New("el archivo supera el máximo de 25 MB")
	ErrClaimEvidenceLimit    = errors.New("se alcanzó el máximo de 20 adjuntos por evento")
)

// ClaimEvidenceUpload representa un archivo recibido por multipart.
type ClaimEvidenceUpload struct {
	FileName string
	Reader   io.Reader
}

// ClaimEventFilesCleaner limpia los archivos de evidencia de un reclamo.
type ClaimEventFilesCleaner interface {
	DeleteClaimFiles(autoID, claimID int64) error
}

// AutoClaimEventService concentra la lógica de negocio de los eventos de un
// reclamo y su evidencia (SPEC-189).
type AutoClaimEventService struct {
	storage *storage.AutoClaimEventStorage
	claims  *storage.AutoClaimStorage
	autos   *storage.AutoStorage
	dataDir string
	now     func() time.Time
}

// NewAutoClaimEventService crea un nuevo AutoClaimEventService.
func NewAutoClaimEventService(
	eventStorage *storage.AutoClaimEventStorage,
	claims *storage.AutoClaimStorage,
	autos *storage.AutoStorage,
	dataDir string,
) *AutoClaimEventService {
	return &AutoClaimEventService{
		storage: eventStorage,
		claims:  claims,
		autos:   autos,
		dataDir: dataDir,
		now:     time.Now,
	}
}

// List devuelve los eventos de un reclamo ordenados del más reciente al más
// antiguo, con su evidencia.
func (s *AutoClaimEventService) List(ctx context.Context, autoID, claimID int64) ([]models.AutoClaimEvent, error) {
	if _, err := s.requireClaim(ctx, autoID, claimID); err != nil {
		return nil, err
	}
	return s.storage.ListByClaim(ctx, claimID)
}

// Get devuelve un evento con su evidencia.
func (s *AutoClaimEventService) Get(ctx context.Context, autoID, claimID, eventID int64) (*models.AutoClaimEvent, error) {
	if _, err := s.requireClaim(ctx, autoID, claimID); err != nil {
		return nil, err
	}
	event, err := s.requireEvent(ctx, claimID, eventID)
	if err != nil {
		return nil, err
	}
	return event, nil
}

// Create registra un evento en el reclamo.
func (s *AutoClaimEventService) Create(ctx context.Context, autoID, claimID int64, input models.AutoClaimEventInput) (*models.AutoClaimEvent, error) {
	claim, err := s.requireClaim(ctx, autoID, claimID)
	if err != nil {
		return nil, err
	}
	normalized, err := s.validateEvent(input, claim.OccurredOn)
	if err != nil {
		return nil, err
	}
	return s.storage.Create(ctx, claimID, normalized)
}

// Update reemplaza fecha, título y descripción de un evento.
func (s *AutoClaimEventService) Update(ctx context.Context, autoID, claimID, eventID int64, input models.AutoClaimEventInput) (*models.AutoClaimEvent, error) {
	claim, err := s.requireClaim(ctx, autoID, claimID)
	if err != nil {
		return nil, err
	}
	if _, err := s.requireEvent(ctx, claimID, eventID); err != nil {
		return nil, err
	}
	normalized, err := s.validateEvent(input, claim.OccurredOn)
	if err != nil {
		return nil, err
	}
	updated, err := s.storage.Update(ctx, claimID, eventID, normalized)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ErrClaimEventNotFound
	}
	return s.Get(ctx, autoID, claimID, eventID)
}

// Delete elimina un evento, sus adjuntos por cascade y su directorio.
func (s *AutoClaimEventService) Delete(ctx context.Context, autoID, claimID, eventID int64) error {
	if _, err := s.requireClaim(ctx, autoID, claimID); err != nil {
		return err
	}
	if _, err := s.requireEvent(ctx, claimID, eventID); err != nil {
		return err
	}
	deleted, err := s.storage.Delete(ctx, claimID, eventID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrClaimEventNotFound
	}
	dir := s.eventDir(autoID, claimID, eventID)
	if err := os.RemoveAll(dir); err != nil {
		slog.Warn("no se pudo eliminar la evidencia del evento", "event_id", eventID, "error", err)
	}
	return nil
}

// ListAttachments devuelve la evidencia de un evento.
func (s *AutoClaimEventService) ListAttachments(ctx context.Context, autoID, claimID, eventID int64) ([]models.AutoClaimEventAttachment, error) {
	if _, err := s.requireClaim(ctx, autoID, claimID); err != nil {
		return nil, err
	}
	if _, err := s.requireEvent(ctx, claimID, eventID); err != nil {
		return nil, err
	}
	return s.storage.ListAttachmentsByEvent(ctx, eventID)
}

// AddAttachment valida la firma real, guarda el archivo y registra la
// evidencia. Es idempotente por sha256 dentro del evento.
func (s *AutoClaimEventService) AddAttachment(ctx context.Context, autoID, claimID, eventID int64, upload ClaimEvidenceUpload) (*models.AutoClaimEventAttachment, error) {
	if _, err := s.requireClaim(ctx, autoID, claimID); err != nil {
		return nil, err
	}
	if _, err := s.requireEvent(ctx, claimID, eventID); err != nil {
		return nil, err
	}

	fileName := sanitizeClaimEvidenceName(upload.FileName)
	dir := s.eventDir(autoID, claimID, eventID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("crear directorio de evidencia: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".upload-*.tmp")
	if err != nil {
		return nil, fmt.Errorf("crear archivo temporal de evidencia: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	hasher := sha256.New()
	size, err := io.Copy(io.MultiWriter(tmp, hasher), io.LimitReader(upload.Reader, MaxClaimEvidenceBytes+1))
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("guardar evidencia: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return nil, fmt.Errorf("cerrar evidencia: %w", err)
	}
	if size == 0 {
		_ = os.Remove(tmpPath)
		return nil, fmt.Errorf("%w: el archivo está vacío", ErrClaimEvidenceInvalid)
	}
	if size > MaxClaimEvidenceBytes {
		_ = os.Remove(tmpPath)
		return nil, ErrClaimEvidenceTooLarge
	}

	kind, err := detectClaimEvidenceKind(tmpPath)
	if err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}
	sum := hex.EncodeToString(hasher.Sum(nil))

	existing, err := s.storage.GetAttachmentBySHA(ctx, eventID, sum)
	if err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}
	if existing != nil {
		_ = os.Remove(tmpPath)
		return existing, nil
	}

	count, err := s.storage.CountAttachments(ctx, eventID)
	if err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}
	if count >= MaxClaimEvidencePerEvent {
		_ = os.Remove(tmpPath)
		return nil, ErrClaimEvidenceLimit
	}

	if err := os.Chmod(tmpPath, 0o644); err != nil {
		_ = os.Remove(tmpPath)
		return nil, fmt.Errorf("ajustar permisos de la evidencia: %w", err)
	}

	item, err := s.storage.CreateAttachment(ctx, models.AutoClaimEventAttachment{
		EventID:   eventID,
		MediaType: kind.mediaType,
		FileName:  fileName,
		MimeType:  kind.mimeType,
		SizeBytes: size,
		SHA256:    sum,
	})
	if err != nil {
		// Una carrera con el índice único deja el archivo existente como
		// respuesta idempotente.
		if duplicate, findErr := s.storage.GetAttachmentBySHA(ctx, eventID, sum); findErr == nil && duplicate != nil {
			_ = os.Remove(tmpPath)
			return duplicate, nil
		}
		_ = os.Remove(tmpPath)
		return nil, err
	}

	finalPath := s.attachmentPath(autoID, claimID, eventID, item.ID, fileName)
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_, _ = s.storage.DeleteAttachment(ctx, eventID, item.ID)
		_ = os.Remove(tmpPath)
		return nil, fmt.Errorf("mover evidencia a su ubicación final: %w", err)
	}
	return item, nil
}

// GetAttachment devuelve la evidencia con auto, reclamo, evento y archivo
// verificados.
func (s *AutoClaimEventService) GetAttachment(ctx context.Context, autoID, claimID, eventID, attachmentID int64) (*models.AutoClaimEventAttachment, string, error) {
	if _, err := s.requireClaim(ctx, autoID, claimID); err != nil {
		return nil, "", err
	}
	if _, err := s.requireEvent(ctx, claimID, eventID); err != nil {
		return nil, "", err
	}
	item, err := s.storage.GetAttachment(ctx, eventID, attachmentID)
	if err != nil {
		return nil, "", err
	}
	if item == nil {
		return nil, "", ErrClaimEvidenceNotFound
	}
	path := s.attachmentPath(autoID, claimID, eventID, item.ID, item.FileName)
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil, "", ErrClaimEvidenceNotFound
		}
		return nil, "", fmt.Errorf("verificar evidencia: %w", err)
	}
	return item, path, nil
}

// DeleteAttachment elimina la fila y el archivo de la evidencia.
func (s *AutoClaimEventService) DeleteAttachment(ctx context.Context, autoID, claimID, eventID, attachmentID int64) error {
	if _, err := s.requireClaim(ctx, autoID, claimID); err != nil {
		return err
	}
	if _, err := s.requireEvent(ctx, claimID, eventID); err != nil {
		return err
	}
	item, err := s.storage.GetAttachment(ctx, eventID, attachmentID)
	if err != nil {
		return err
	}
	if item == nil {
		return ErrClaimEvidenceNotFound
	}
	deleted, err := s.storage.DeleteAttachment(ctx, eventID, attachmentID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrClaimEvidenceNotFound
	}
	path := s.attachmentPath(autoID, claimID, eventID, item.ID, item.FileName)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		slog.Warn("no se pudo eliminar la evidencia del evento", "attachment_id", attachmentID, "error", err)
	}
	_ = os.Remove(filepath.Dir(path))
	return nil
}

// DeleteEventFiles elimina el directorio de evidencia de un evento.
func (s *AutoClaimEventService) DeleteEventFiles(autoID, claimID, eventID int64) error {
	return os.RemoveAll(s.eventDir(autoID, claimID, eventID))
}

// DeleteClaimFiles elimina todo el directorio de evidencia de un reclamo. Se
// invoca después de borrar los datos; un fallo solo registra un warning.
func (s *AutoClaimEventService) DeleteClaimFiles(autoID, claimID int64) error {
	if err := os.RemoveAll(s.claimDir(autoID, claimID)); err != nil {
		slog.Warn("no se pudo eliminar la evidencia del reclamo", "claim_id", claimID, "error", err)
		return err
	}
	return nil
}

func (s *AutoClaimEventService) requireClaim(ctx context.Context, autoID, claimID int64) (*models.AutoClaim, error) {
	auto, err := s.autos.GetByID(ctx, autoID)
	if err != nil {
		return nil, err
	}
	if auto == nil {
		return nil, ErrAutoNotFound
	}
	claim, err := s.claims.GetByID(ctx, autoID, claimID)
	if err != nil {
		return nil, err
	}
	if claim == nil {
		return nil, ErrClaimNotFound
	}
	return claim, nil
}

func (s *AutoClaimEventService) requireEvent(ctx context.Context, claimID, eventID int64) (*models.AutoClaimEvent, error) {
	event, err := s.storage.GetByID(ctx, claimID, eventID)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, ErrClaimEventNotFound
	}
	return event, nil
}

func (s *AutoClaimEventService) validateEvent(input models.AutoClaimEventInput, claimOccurredOn string) (models.AutoClaimEventInput, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return input, claimInvalidRequest("el título del evento es requerido")
	}
	if utf8.RuneCountInString(title) > MaxClaimEventTitleLen {
		return input, claimInvalidRequest("el título del evento supera los 120 caracteres")
	}
	description := strings.TrimSpace(input.Description)
	if utf8.RuneCountInString(description) > MaxClaimEventDescriptionLen {
		return input, claimInvalidRequest("la descripción del evento supera los 2000 caracteres")
	}

	eventOn, err := parseDateOnly(strings.TrimSpace(input.EventOn))
	if err != nil {
		return input, claimInvalidDate("la fecha del evento debe tener formato YYYY-MM-DD")
	}
	if isFutureDate(eventOn, s.now()) {
		return input, claimInvalidDate("la fecha del evento no puede ser futura")
	}
	occurred, err := parseDateOnly(claimOccurredOn)
	if err == nil && eventOn.Before(occurred) {
		return input, claimInvalidDate("la fecha del evento no puede ser anterior a la del hecho")
	}

	return models.AutoClaimEventInput{
		EventOn:     eventOn.Format("2006-01-02"),
		Title:       title,
		Description: description,
	}, nil
}

func (s *AutoClaimEventService) claimDir(autoID, claimID int64) string {
	return filepath.Join(
		s.dataDir,
		"autos",
		strconv.FormatInt(autoID, 10),
		"claims",
		strconv.FormatInt(claimID, 10),
	)
}

func (s *AutoClaimEventService) eventDir(autoID, claimID, eventID int64) string {
	return filepath.Join(s.claimDir(autoID, claimID), "events", strconv.FormatInt(eventID, 10))
}

func (s *AutoClaimEventService) attachmentPath(autoID, claimID, eventID, attachmentID int64, fileName string) string {
	return filepath.Join(
		s.eventDir(autoID, claimID, eventID),
		fmt.Sprintf("%d-%s", attachmentID, fileName),
	)
}

type claimEvidenceKind struct {
	mediaType string
	mimeType  string
}

// detectClaimEvidenceKind lee los primeros bytes del archivo y detecta el tipo
// por firma real. La extensión y el Content-Type declarado no cuentan.
func detectClaimEvidenceKind(path string) (claimEvidenceKind, error) {
	file, err := os.Open(path)
	if err != nil {
		return claimEvidenceKind{}, fmt.Errorf("abrir evidencia: %w", err)
	}
	defer file.Close()

	header := make([]byte, 512)
	n, err := io.ReadFull(file, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return claimEvidenceKind{}, fmt.Errorf("leer evidencia: %w", err)
	}
	data := header[:n]

	switch {
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return claimEvidenceKind{models.AutoClaimMediaImage, "image/jpeg"}, nil
	case len(data) >= 8 && bytes.Equal(data[:8], []byte("\x89PNG\r\n\x1a\n")):
		return claimEvidenceKind{models.AutoClaimMediaImage, "image/png"}, nil
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return claimEvidenceKind{models.AutoClaimMediaImage, "image/webp"}, nil
	case len(data) >= 5 && string(data[:5]) == "%PDF-":
		return claimEvidenceKind{models.AutoClaimMediaDocument, "application/pdf"}, nil
	case len(data) >= 4 && bytes.Equal(data[:4], []byte{0x1A, 0x45, 0xDF, 0xA3}):
		head := data
		if len(head) > 128 {
			head = head[:128]
		}
		if bytes.Contains(head, []byte("webm")) {
			return claimEvidenceKind{models.AutoClaimMediaVideo, "video/webm"}, nil
		}
		return claimEvidenceKind{}, ErrClaimEvidenceInvalid
	case len(data) >= 12 && string(data[4:8]) == "ftyp":
		switch string(data[8:12]) {
		case "heic", "heix", "hevc", "hevx", "heim", "heis", "hevm", "hevs", "mif1", "msf1":
			return claimEvidenceKind{models.AutoClaimMediaImage, "image/heic"}, nil
		case "qt  ":
			return claimEvidenceKind{models.AutoClaimMediaVideo, "video/quicktime"}, nil
		case "isom", "iso2", "iso4", "iso5", "iso6", "mp41", "mp42", "avc1", "dash", "M4V ", "mmp4":
			return claimEvidenceKind{models.AutoClaimMediaVideo, "video/mp4"}, nil
		}
		return claimEvidenceKind{}, ErrClaimEvidenceInvalid
	default:
		return claimEvidenceKind{}, ErrClaimEvidenceInvalid
	}
}

func sanitizeClaimEvidenceName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || r == '/' || r == '\\' || r == '"' {
			return -1
		}
		return r
	}, name)
	if name == "." || name == ".." {
		name = ""
	}
	if utf8.RuneCountInString(name) > maxClaimEvidenceNameLen {
		name = string([]rune(name)[:maxClaimEvidenceNameLen])
	}
	if name == "" {
		name = "evidencia"
	}
	return name
}
