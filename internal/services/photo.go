package services

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	// MaxEntityPhotoBytes es el máximo que acepta el servidor por foto.
	MaxEntityPhotoBytes = 8 * 1024 * 1024
	// maxEntityPhotoDimension evita descompresiones gigantes; el cliente
	// recorta a 1200 px de ancho, así que este límite es holgado.
	maxEntityPhotoDimension = 2400
)

// EntityPhotoKind identifica la entidad dueña de una foto.
type EntityPhotoKind string

const (
	// EntityPhotoAuto es la foto de un vehículo.
	EntityPhotoAuto EntityPhotoKind = "autos"
	// EntityPhotoHome es la foto de una casa.
	EntityPhotoHome EntityPhotoKind = "homes"
	// EntityPhotoMileageLog es la foto opcional de un registro de kilometraje (SPEC-193).
	EntityPhotoMileageLog EntityPhotoKind = "auto_mileage_logs"
)

var (
	// ErrEntityPhotoInvalid indica un archivo vacío, ilegible o fuera de rango.
	ErrEntityPhotoInvalid = errors.New("la foto no es válida")
	// ErrEntityPhotoTooLarge indica que el archivo supera el máximo permitido.
	ErrEntityPhotoTooLarge = errors.New("la foto supera el tamaño máximo de 8 MB")
	// ErrEntityPhotoNotFound indica que la entidad no tiene foto guardada.
	ErrEntityPhotoNotFound = errors.New("foto no encontrada")
)

// EntityPhotoService guarda la foto recortada de autos, casas y registros de kilometraje.
//
// El cliente hace el recorte y envía solo la imagen final; acá se valida que
// sea una imagen real, se re-codifica a JPEG y se guarda con un nombre
// determinístico. No se conserva el archivo original.
type EntityPhotoService struct {
	dataDir string
}

// NewEntityPhotoService crea un nuevo EntityPhotoService.
func NewEntityPhotoService(dataDir string) *EntityPhotoService {
	return &EntityPhotoService{dataDir: dataDir}
}

func validEntityPhotoKind(kind EntityPhotoKind) bool {
	return kind == EntityPhotoAuto || kind == EntityPhotoHome || kind == EntityPhotoMileageLog
}

// Save valida, re-codifica y guarda la foto. Devuelve la versión para cache.
func (s *EntityPhotoService) Save(kind EntityPhotoKind, id int64, reader io.Reader) (time.Time, error) {
	if !validEntityPhotoKind(kind) || id <= 0 {
		return time.Time{}, ErrEntityPhotoInvalid
	}
	data, err := io.ReadAll(io.LimitReader(reader, MaxEntityPhotoBytes+1))
	if err != nil {
		return time.Time{}, fmt.Errorf("leer foto: %w", err)
	}
	if len(data) == 0 {
		return time.Time{}, fmt.Errorf("%w: el archivo está vacío", ErrEntityPhotoInvalid)
	}
	if len(data) > MaxEntityPhotoBytes {
		return time.Time{}, ErrEntityPhotoTooLarge
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: no es una imagen JPG o PNG", ErrEntityPhotoInvalid)
	}
	if config.Width <= 0 || config.Height <= 0 ||
		config.Width > maxEntityPhotoDimension || config.Height > maxEntityPhotoDimension {
		return time.Time{}, fmt.Errorf("%w: dimensiones fuera de rango (máximo %d px)", ErrEntityPhotoInvalid, maxEntityPhotoDimension)
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: no se pudo decodificar la imagen", ErrEntityPhotoInvalid)
	}

	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, img, &jpeg.Options{Quality: 88}); err != nil {
		return time.Time{}, fmt.Errorf("codificar foto: %w", err)
	}

	path := s.Path(kind, id)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return time.Time{}, fmt.Errorf("crear directorio de fotos: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".upload-*.tmp")
	if err != nil {
		return time.Time{}, fmt.Errorf("crear archivo temporal de foto: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(encoded.Bytes()); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return time.Time{}, fmt.Errorf("guardar foto: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return time.Time{}, fmt.Errorf("cerrar foto: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o644); err != nil {
		_ = os.Remove(tmpPath)
		return time.Time{}, fmt.Errorf("ajustar permisos de la foto: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return time.Time{}, fmt.Errorf("mover foto a su ubicación final: %w", err)
	}
	return time.Now().UTC(), nil
}

// Path devuelve la ruta de disco de la foto de una entidad.
func (s *EntityPhotoService) Path(kind EntityPhotoKind, id int64) string {
	return filepath.Join(s.dataDir, "photos", string(kind), strconv.FormatInt(id, 10)+".jpg")
}

// Delete elimina la foto si existe.
func (s *EntityPhotoService) Delete(kind EntityPhotoKind, id int64) error {
	if !validEntityPhotoKind(kind) || id <= 0 {
		return nil
	}
	if err := os.Remove(s.Path(kind, id)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("eliminar foto: %w", err)
	}
	return nil
}
