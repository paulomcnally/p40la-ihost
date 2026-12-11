package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// AutoClaimEventStorage encapsula el acceso a los eventos de reclamo y su
// evidencia (SPEC-189).
type AutoClaimEventStorage struct {
	db *sql.DB
}

// NewAutoClaimEventStorage crea un nuevo AutoClaimEventStorage.
func NewAutoClaimEventStorage(db *sql.DB) *AutoClaimEventStorage {
	return &AutoClaimEventStorage{db: db}
}

const autoClaimEventColumns = `
	id, claim_id, event_on, title, description, created_at, updated_at
`

const autoClaimEventAttachmentColumns = `
	id, event_id, media_type, file_name, mime_type, size_bytes, sha256, created_at
`

// ListByClaim devuelve los eventos de un reclamo ordenados por fecha
// descendente y, para el mismo día, por id descendente. Resuelve los adjuntos
// en una sola consulta batch para evitar N+1.
func (s *AutoClaimEventStorage) ListByClaim(ctx context.Context, claimID int64) ([]models.AutoClaimEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+autoClaimEventColumns+`
		FROM auto_claim_events
		WHERE claim_id = ?
		ORDER BY event_on DESC, id DESC
	`, claimID)
	if err != nil {
		return nil, fmt.Errorf("listar eventos del reclamo: %w", err)
	}
	defer rows.Close()

	events := make([]models.AutoClaimEvent, 0)
	ids := make([]int64, 0)
	for rows.Next() {
		var event models.AutoClaimEvent
		if err := rows.Scan(
			&event.ID, &event.ClaimID, &event.EventOn, &event.Title,
			&event.Description, &event.CreatedAt, &event.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("escanear evento del reclamo: %w", err)
		}
		event.Attachments = make([]models.AutoClaimEventAttachment, 0)
		events = append(events, event)
		ids = append(ids, event.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	attachments, err := s.ListAttachmentsByEventIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for index := range events {
		if items, ok := attachments[events[index].ID]; ok {
			events[index].Attachments = items
		}
	}
	return events, nil
}

// GetByID busca un evento verificando que pertenezca al reclamo.
func (s *AutoClaimEventStorage) GetByID(ctx context.Context, claimID, id int64) (*models.AutoClaimEvent, error) {
	var event models.AutoClaimEvent
	err := s.db.QueryRowContext(ctx, `
		SELECT `+autoClaimEventColumns+`
		FROM auto_claim_events
		WHERE claim_id = ? AND id = ?
	`, claimID, id).Scan(
		&event.ID, &event.ClaimID, &event.EventOn, &event.Title,
		&event.Description, &event.CreatedAt, &event.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("obtener evento del reclamo: %w", err)
	}
	attachments, err := s.ListAttachmentsByEvent(ctx, event.ID)
	if err != nil {
		return nil, err
	}
	event.Attachments = attachments
	return &event, nil
}

// Create inserta un evento dentro de un reclamo.
func (s *AutoClaimEventStorage) Create(ctx context.Context, claimID int64, input models.AutoClaimEventInput) (*models.AutoClaimEvent, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO auto_claim_events (claim_id, event_on, title, description)
		VALUES (?, ?, ?, ?)
	`, claimID, input.EventOn, input.Title, input.Description)
	if err != nil {
		return nil, fmt.Errorf("crear evento del reclamo: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id del evento: %w", err)
	}
	return s.GetByID(ctx, claimID, id)
}

// Update reemplaza fecha, título y descripción de un evento.
func (s *AutoClaimEventStorage) Update(ctx context.Context, claimID, id int64, input models.AutoClaimEventInput) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE auto_claim_events
		SET event_on = ?, title = ?, description = ?, updated_at = CURRENT_TIMESTAMP
		WHERE claim_id = ? AND id = ?
	`, input.EventOn, input.Title, input.Description, claimID, id)
	if err != nil {
		return false, fmt.Errorf("actualizar evento del reclamo: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar actualización del evento: %w", err)
	}
	return affected > 0, nil
}

// Delete elimina un evento; sus adjuntos se borran por cascade.
func (s *AutoClaimEventStorage) Delete(ctx context.Context, claimID, id int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM auto_claim_events WHERE claim_id = ? AND id = ?
	`, claimID, id)
	if err != nil {
		return false, fmt.Errorf("eliminar evento del reclamo: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar eliminación del evento: %w", err)
	}
	return affected > 0, nil
}

// ListAttachmentsByEventIDs devuelve los adjuntos agrupados por evento en una
// sola consulta.
func (s *AutoClaimEventStorage) ListAttachmentsByEventIDs(ctx context.Context, eventIDs []int64) (map[int64][]models.AutoClaimEventAttachment, error) {
	grouped := make(map[int64][]models.AutoClaimEventAttachment, len(eventIDs))
	if len(eventIDs) == 0 {
		return grouped, nil
	}

	placeholders := make([]string, len(eventIDs))
	args := make([]any, len(eventIDs))
	for index, id := range eventIDs {
		placeholders[index] = "?"
		args[index] = id
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT `+autoClaimEventAttachmentColumns+`
		FROM auto_claim_event_attachments
		WHERE event_id IN (`+strings.Join(placeholders, ", ")+`)
		ORDER BY event_id, id
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("listar evidencia de los eventos: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item models.AutoClaimEventAttachment
		if err := rows.Scan(
			&item.ID, &item.EventID, &item.MediaType, &item.FileName,
			&item.MimeType, &item.SizeBytes, &item.SHA256, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("escanear evidencia del evento: %w", err)
		}
		grouped[item.EventID] = append(grouped[item.EventID], item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, id := range eventIDs {
		if _, ok := grouped[id]; !ok {
			grouped[id] = make([]models.AutoClaimEventAttachment, 0)
		}
	}
	return grouped, nil
}

// ListAttachmentsByEvent devuelve la evidencia de un evento.
func (s *AutoClaimEventStorage) ListAttachmentsByEvent(ctx context.Context, eventID int64) ([]models.AutoClaimEventAttachment, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+autoClaimEventAttachmentColumns+`
		FROM auto_claim_event_attachments
		WHERE event_id = ?
		ORDER BY id
	`, eventID)
	if err != nil {
		return nil, fmt.Errorf("listar evidencia del evento: %w", err)
	}
	defer rows.Close()

	items := make([]models.AutoClaimEventAttachment, 0)
	for rows.Next() {
		var item models.AutoClaimEventAttachment
		if err := rows.Scan(
			&item.ID, &item.EventID, &item.MediaType, &item.FileName,
			&item.MimeType, &item.SizeBytes, &item.SHA256, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("escanear evidencia del evento: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// GetAttachment busca un adjunto dentro de un evento.
func (s *AutoClaimEventStorage) GetAttachment(ctx context.Context, eventID, id int64) (*models.AutoClaimEventAttachment, error) {
	var item models.AutoClaimEventAttachment
	err := s.db.QueryRowContext(ctx, `
		SELECT `+autoClaimEventAttachmentColumns+`
		FROM auto_claim_event_attachments
		WHERE event_id = ? AND id = ?
	`, eventID, id).Scan(
		&item.ID, &item.EventID, &item.MediaType, &item.FileName,
		&item.MimeType, &item.SizeBytes, &item.SHA256, &item.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("obtener evidencia del evento: %w", err)
	}
	return &item, nil
}

// GetAttachmentBySHA busca un adjunto por su hash dentro del evento para
// deduplicar reintentos.
func (s *AutoClaimEventStorage) GetAttachmentBySHA(ctx context.Context, eventID int64, sha256 string) (*models.AutoClaimEventAttachment, error) {
	if sha256 == "" {
		return nil, nil
	}
	var item models.AutoClaimEventAttachment
	err := s.db.QueryRowContext(ctx, `
		SELECT `+autoClaimEventAttachmentColumns+`
		FROM auto_claim_event_attachments
		WHERE event_id = ? AND sha256 = ?
	`, eventID, sha256).Scan(
		&item.ID, &item.EventID, &item.MediaType, &item.FileName,
		&item.MimeType, &item.SizeBytes, &item.SHA256, &item.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("buscar evidencia por hash: %w", err)
	}
	return &item, nil
}

// CreateAttachment inserta los metadatos de la evidencia.
func (s *AutoClaimEventStorage) CreateAttachment(ctx context.Context, item models.AutoClaimEventAttachment) (*models.AutoClaimEventAttachment, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO auto_claim_event_attachments
			(event_id, media_type, file_name, mime_type, size_bytes, sha256)
		VALUES (?, ?, ?, ?, ?, ?)
	`, item.EventID, item.MediaType, item.FileName, item.MimeType, item.SizeBytes, item.SHA256)
	if err != nil {
		return nil, fmt.Errorf("crear evidencia del evento: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de la evidencia: %w", err)
	}
	return s.GetAttachment(ctx, item.EventID, id)
}

// DeleteAttachment elimina un adjunto del evento.
func (s *AutoClaimEventStorage) DeleteAttachment(ctx context.Context, eventID, id int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM auto_claim_event_attachments WHERE event_id = ? AND id = ?
	`, eventID, id)
	if err != nil {
		return false, fmt.Errorf("eliminar evidencia del evento: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar eliminación de la evidencia: %w", err)
	}
	return affected > 0, nil
}

// CountAttachments cuenta la evidencia de un evento.
func (s *AutoClaimEventStorage) CountAttachments(ctx context.Context, eventID int64) (int64, error) {
	var count int64
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM auto_claim_event_attachments WHERE event_id = ?
	`, eventID).Scan(&count); err != nil {
		return 0, fmt.Errorf("contar evidencia del evento: %w", err)
	}
	return count, nil
}

// DeleteAttachmentsByEvent elimina las filas de evidencia de un evento.
func (s *AutoClaimEventStorage) DeleteAttachmentsByEvent(ctx context.Context, eventID int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM auto_claim_event_attachments WHERE event_id = ?
	`, eventID)
	if err != nil {
		return false, fmt.Errorf("eliminar evidencia del evento: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar eliminación de la evidencia: %w", err)
	}
	return affected > 0, nil
}

// DeleteByClaim elimina todos los eventos del reclamo; la evidencia se borra
// por cascade.
func (s *AutoClaimEventStorage) DeleteByClaim(ctx context.Context, claimID int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM auto_claim_events WHERE claim_id = ?
	`, claimID)
	if err != nil {
		return false, fmt.Errorf("eliminar eventos del reclamo: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar eliminación de eventos del reclamo: %w", err)
	}
	return affected > 0, nil
}
