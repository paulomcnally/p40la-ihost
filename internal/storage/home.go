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
		SELECT id, name, address, sort_order, usage, deleted_at, created_at, updated_at, photo_updated_at
		FROM homes
		WHERE deleted_at IS NULL
		ORDER BY sort_order ASC, name ASC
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
		SELECT id, name, address, sort_order, usage, deleted_at, created_at, updated_at, photo_updated_at
		FROM homes
		WHERE id = ? AND deleted_at IS NULL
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
	homeUsage := models.HomeUsageRental
	if len(usage) > 0 && usage[0] != "" {
		homeUsage = usage[0]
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
		INSERT INTO homes (name, address, sort_order, usage) VALUES (?, ?, ?, ?)
	`, name, address, nextOrder, homeUsage)
	if err != nil {
		return nil, fmt.Errorf("insertar hogar: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de hogar: %w", err)
	}
	return s.GetByID(ctx, id)
}

// Update actualiza un hogar existente.
func (s *HomeStorage) Update(ctx context.Context, id int64, name, address, usage string) (*models.Home, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE homes
		SET name = ?, address = ?, usage = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, name, address, usage, id)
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
	if err := scan(
		&h.ID, &h.Name, &address, &h.SortOrder, &h.Usage, &deletedAt, &h.CreatedAt,
		&h.UpdatedAt, &photoUpdatedAt,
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
	return nil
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
