package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// HomeStorage encapsula el acceso a la tabla homes.
type HomeStorage struct {
	db *sql.DB
}

// NewHomeStorage crea un nuevo HomeStorage.
func NewHomeStorage(db *sql.DB) *HomeStorage {
	return &HomeStorage{db: db}
}

// List devuelve todos los hogares no eliminados en el orden definido por el usuario.
func (s *HomeStorage) List(ctx context.Context) ([]models.Home, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT h.id, h.name, h.address, h.sort_order, h.usage, h.deleted_at, h.created_at,
			h.updated_at, h.photo_updated_at, h.residential_id, COALESCE(r.name, '')
		FROM homes h
		LEFT JOIN residentials r ON r.id = h.residential_id AND r.deleted_at IS NULL
		WHERE h.deleted_at IS NULL
		ORDER BY h.sort_order ASC, h.name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listar hogares: %w", err)
	}
	defer rows.Close()

	return scanHomes(rows)
}

// GetByID busca un hogar por su ID.
func (s *HomeStorage) GetByID(ctx context.Context, id int64) (*models.Home, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT h.id, h.name, h.address, h.sort_order, h.usage, h.deleted_at, h.created_at,
			h.updated_at, h.photo_updated_at, h.residential_id, COALESCE(r.name, '')
		FROM homes h
		LEFT JOIN residentials r ON r.id = h.residential_id AND r.deleted_at IS NULL
		WHERE h.id = ? AND h.deleted_at IS NULL
	`, id)
	return scanHome(row)
}

// Count devuelve la cantidad de hogares no eliminados.
func (s *HomeStorage) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM homes WHERE deleted_at IS NULL
	`).Scan(&count); err != nil {
		return 0, fmt.Errorf("contar hogares: %w", err)
	}
	return count, nil
}

// Create inserta un nuevo hogar al final del orden actual.
func (s *HomeStorage) Create(ctx context.Context, name, address string, usage ...string) (*models.Home, error) {
	normalized := models.HomeUsageRental
	if len(usage) > 0 && usage[0] != "" {
		normalized = usage[0]
	}
	return s.CreateWithResidential(ctx, name, address, normalized, nil)
}

// CreateWithResidential inserta un hogar con su residencial opcional (SPEC-180).
func (s *HomeStorage) CreateWithResidential(ctx context.Context, name, address, usage string, residentialID *int64) (*models.Home, error) {
	homeUsage := models.HomeUsageRental
	if usage != "" {
		homeUsage = usage
	}
	var nextOrder int64
	if err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(sort_order), -1) + 1
		FROM homes
		WHERE deleted_at IS NULL
	`).Scan(&nextOrder); err != nil {
		return nil, fmt.Errorf("calcular siguiente orden de hogar: %w", err)
	}

	result, err := s.db.ExecContext(ctx, `
		INSERT INTO homes (name, address, sort_order, usage, residential_id) VALUES (?, ?, ?, ?, ?)
	`, name, address, nextOrder, homeUsage, residentialID)
	if err != nil {
		return nil, fmt.Errorf("insertar hogar: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de hogar: %w", err)
	}
	return s.GetByID(ctx, id)
}

// Update actualiza un hogar existente conservando su residencial.
func (s *HomeStorage) Update(ctx context.Context, id int64, name, address, usage string) (*models.Home, error) {
	current, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, nil
	}
	return s.UpdateWithResidential(ctx, id, name, address, usage, current.ResidentialID)
}

// UpdateWithResidential actualiza un hogar y su residencial (SPEC-180).
func (s *HomeStorage) UpdateWithResidential(ctx context.Context, id int64, name, address, usage string, residentialID *int64) (*models.Home, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE homes
		SET name = ?, address = ?, usage = ?, residential_id = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, name, address, usage, residentialID, id)
	if err != nil {
		return nil, fmt.Errorf("actualizar hogar: %w", err)
	}
	return s.GetByID(ctx, id)
}

// SoftDelete marca un hogar como eliminado.
func (s *HomeStorage) SoftDelete(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE homes
		SET deleted_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, id)
	if err != nil {
		return fmt.Errorf("eliminar hogar: %w", err)
	}
	return nil
}

// Reorder persiste el orden de los hogares según el array de IDs recibido.
// El índice de cada ID en el array define su sort_order. Es atómico: si algún
// ID no existe o está eliminado, la transacción se revierte.
func (s *HomeStorage) Reorder(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return fmt.Errorf("lista de IDs vacía")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transacción de reordenamiento: %w", err)
	}
	defer tx.Rollback()

	for idx, id := range ids {
		result, err := tx.ExecContext(ctx, `
			UPDATE homes
			SET sort_order = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ? AND deleted_at IS NULL
		`, idx, id)
		if err != nil {
			return fmt.Errorf("reordenar hogar %d: %w", id, err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("obtener filas afectadas del hogar %d: %w", id, err)
		}
		if affected == 0 {
			return fmt.Errorf("hogar %d no existe o está eliminado", id)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar reordenamiento: %w", err)
	}
	return nil
}

// UpdatePhoto marca la versión de la foto o la limpia con nil.
func (s *HomeStorage) UpdatePhoto(ctx context.Context, id int64, updatedAt *time.Time) (*models.Home, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE homes SET photo_updated_at = ? WHERE id = ? AND deleted_at IS NULL
	`, updatedAt, id)
	if err != nil {
		return nil, fmt.Errorf("actualizar foto del hogar: %w", err)
	}
	return s.GetByID(ctx, id)
}

// scanHomeRecord centraliza el escaneo de las columnas de hogares.
func scanHomeRecord(scan func(...any) error, h *models.Home) error {
	var deletedAt sql.NullTime
	var address sql.NullString
	var photoUpdatedAt sql.NullTime
	var residentialID sql.NullInt64
	var residentialName sql.NullString
	if err := scan(
		&h.ID, &h.Name, &address, &h.SortOrder, &h.Usage, &deletedAt, &h.CreatedAt,
		&h.UpdatedAt, &photoUpdatedAt, &residentialID, &residentialName,
	); err != nil {
		return err
	}
	if deletedAt.Valid {
		h.DeletedAt = &deletedAt.Time
	}
	h.Address = address.String
	if photoUpdatedAt.Valid {
		h.PhotoUpdatedAt = &photoUpdatedAt.Time
	}
	if residentialID.Valid {
		value := residentialID.Int64
		h.ResidentialID = &value
	}
	h.ResidentialName = residentialName.String
	return nil
}

// ResidentialExists indica si el residencial existe y no está eliminado.
func (s *HomeStorage) ResidentialExists(ctx context.Context, id int64) (bool, error) {
	var count int64
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM residentials WHERE id = ? AND deleted_at IS NULL
	`, id).Scan(&count); err != nil {
		return false, fmt.Errorf("verificar residencial: %w", err)
	}
	return count > 0, nil
}

func scanHome(row *sql.Row) (*models.Home, error) {
	var h models.Home
	if err := scanHomeRecord(row.Scan, &h); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("escanear hogar: %w", err)
	}
	return &h, nil
}

func scanHomes(rows *sql.Rows) ([]models.Home, error) {
	var homes []models.Home
	for rows.Next() {
		var h models.Home
		if err := scanHomeRecord(rows.Scan, &h); err != nil {
			return nil, fmt.Errorf("escanear hogar: %w", err)
		}
		homes = append(homes, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return homes, nil
}
