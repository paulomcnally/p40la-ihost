package storage

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

type InstitutionStorage struct {
	db *sql.DB
}

func NewInstitutionStorage(db *sql.DB) *InstitutionStorage {
	return &InstitutionStorage{db: db}
}

// List devuelve las instituciones, opcionalmente filtradas por ámbito
// (home|auto): incluye las del ámbito pedido y las visibles para ambos.
func (s *InstitutionStorage) List(ctx context.Context, scope *string) ([]models.Institution, error) {
	query := "SELECT id, name, category_id, scope, created_at, updated_at FROM institutions"
	var args []any
	if scope != nil && *scope != "" {
		query += " WHERE scope IN (?, 'both')"
		args = append(args, *scope)
	}
	query += " ORDER BY name"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listar instituciones: %w", err)
	}
	defer rows.Close()

	var institutions []models.Institution
	for rows.Next() {
		var inst models.Institution
		var categoryID sql.NullInt64
		if err := rows.Scan(&inst.ID, &inst.Name, &categoryID, &inst.Scope, &inst.CreatedAt, &inst.UpdatedAt); err != nil {
			return nil, fmt.Errorf("escanear institución: %w", err)
		}
		if categoryID.Valid {
			inst.CategoryID = &categoryID.Int64
		}
		institutions = append(institutions, inst)
	}
	return institutions, rows.Err()
}

func (s *InstitutionStorage) GetByID(ctx context.Context, id int64) (*models.Institution, error) {
	var inst models.Institution
	var categoryID sql.NullInt64
	if err := s.db.QueryRowContext(ctx,
		"SELECT id, name, category_id, scope, created_at, updated_at FROM institutions WHERE id = ?", id,
	).Scan(&inst.ID, &inst.Name, &categoryID, &inst.Scope, &inst.CreatedAt, &inst.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("obtener institución: %w", err)
	}
	if categoryID.Valid {
		inst.CategoryID = &categoryID.Int64
	}
	return &inst, nil
}

func (s *InstitutionStorage) Create(ctx context.Context, inst *models.Institution) (*models.Institution, error) {
	if inst.Scope == "" {
		inst.Scope = models.InstitutionScopeBoth
	}
	result, err := s.db.ExecContext(ctx,
		"INSERT INTO institutions (name, category_id, scope) VALUES (?, ?, ?)", inst.Name, inst.CategoryID, inst.Scope,
	)
	if err != nil {
		return nil, fmt.Errorf("crear institución: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener ID: %w", err)
	}
	return s.GetByID(ctx, id)
}

func (s *InstitutionStorage) Update(ctx context.Context, inst *models.Institution) (*models.Institution, error) {
	if inst.Scope == "" {
		inst.Scope = models.InstitutionScopeBoth
	}
	_, err := s.db.ExecContext(ctx,
		"UPDATE institutions SET name = ?, category_id = ?, scope = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		inst.Name, inst.CategoryID, inst.Scope, inst.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("actualizar institución: %w", err)
	}
	return s.GetByID(ctx, inst.ID)
}

func (s *InstitutionStorage) Delete(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM institutions WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("eliminar institución: %w", err)
	}
	return nil
}

func (s *InstitutionStorage) SetAnalyzers(ctx context.Context, institutionID int64, analyzerIDs []string) error {
	current, err := s.GetAnalyzers(ctx, institutionID)
	if err != nil {
		return fmt.Errorf("obtener analyzers actuales: %w", err)
	}

	currentMap := make(map[string]int64, len(current))
	for _, a := range current {
		currentMap[a.AnalyzerID] = a.ID
	}
	wantedMap := make(map[string]bool, len(analyzerIDs))
	for _, aid := range analyzerIDs {
		wantedMap[aid] = true
	}

	var toRemove []int64
	for aid, id := range currentMap {
		if !wantedMap[aid] {
			toRemove = append(toRemove, id)
		}
	}
	var toAdd []string
	for _, aid := range analyzerIDs {
		if _, exists := currentMap[aid]; !exists {
			toAdd = append(toAdd, aid)
		}
	}

	if len(toRemove) > 0 {
		for _, id := range toRemove {
			_, err := s.db.ExecContext(ctx,
				"UPDATE services SET institution_analyzer_id = NULL WHERE institution_analyzer_id = ?", id,
			)
			if err != nil {
				return fmt.Errorf("limpiar servicios vinculados a analyzer %d: %w", id, err)
			}
			_, err = s.db.ExecContext(ctx,
				"DELETE FROM institution_analyzers WHERE id = ?", id,
			)
			if err != nil {
				return fmt.Errorf("eliminar analyzer %d: %w", id, err)
			}
		}
	}

	for _, aid := range toAdd {
		_, err := s.db.ExecContext(ctx,
			"INSERT INTO institution_analyzers (institution_id, analyzer_id) VALUES (?, ?)", institutionID, aid,
		)
		if err != nil {
			return fmt.Errorf("insertar analyzer %s: %w", aid, err)
		}
	}
	return nil
}

func (s *InstitutionStorage) GetAnalyzers(ctx context.Context, institutionID int64) ([]models.InstitutionAnalyzer, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, institution_id, analyzer_id, created_at FROM institution_analyzers WHERE institution_id = ?", institutionID,
	)
	if err != nil {
		return nil, fmt.Errorf("obtener analyzers: %w", err)
	}
	defer rows.Close()

	var analyzers []models.InstitutionAnalyzer
	for rows.Next() {
		var a models.InstitutionAnalyzer
		if err := rows.Scan(&a.ID, &a.InstitutionID, &a.AnalyzerID, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("escanear analyzer: %w", err)
		}
		analyzers = append(analyzers, a)
	}
	return analyzers, rows.Err()
}

func (s *InstitutionStorage) GetAnalyzerOptions(ctx context.Context, institutionID int64) ([]models.InstitutionAnalyzer, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, institution_id, analyzer_id, created_at FROM institution_analyzers WHERE institution_id = ?", institutionID,
	)
	if err != nil {
		return nil, fmt.Errorf("obtener analyzer options: %w", err)
	}
	defer rows.Close()

	var options []models.InstitutionAnalyzer
	for rows.Next() {
		var a models.InstitutionAnalyzer
		if err := rows.Scan(&a.ID, &a.InstitutionID, &a.AnalyzerID, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("escanear analyzer: %w", err)
		}
		options = append(options, a)
	}
	return options, rows.Err()
}

// GetCategoryKey devuelve la clave de la categoría de una institución. El
// segundo valor indica si la institución existe (SPEC-124).
func (s *InstitutionStorage) GetCategoryKey(ctx context.Context, id int64) (string, bool, error) {
	var key string
	err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(ic.key, '')
		FROM institutions i
		LEFT JOIN institution_categories ic ON ic.id = i.category_id
		WHERE i.id = ?
	`, id).Scan(&key)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", false, nil
		}
		return "", false, fmt.Errorf("obtener categoría de institución: %w", err)
	}
	return key, true, nil
}

func (s *InstitutionStorage) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM institutions").Scan(&count); err != nil {
		return 0, fmt.Errorf("contar instituciones: %w", err)
	}
	return count, nil
}
