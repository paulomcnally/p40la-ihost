package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// AutoStorage encapsula el acceso a la tabla autos.
type AutoStorage struct {
	db *sql.DB
}

// NewAutoStorage crea un nuevo AutoStorage.
func NewAutoStorage(db *sql.DB) *AutoStorage {
	return &AutoStorage{db: db}
}

// List devuelve todos los autos.
func (s *AutoStorage) List(ctx context.Context) ([]models.Auto, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, year, model, brand, color, icon, motor, chasis, vin, placa, fuel_type, fuel_bars, vehicle_type, created_at, updated_at, photo_updated_at
		FROM autos
		ORDER BY brand, model
	`)
	if err != nil {
		return nil, fmt.Errorf("listar autos: %w", err)
	}
	defer rows.Close()

	return scanAutos(rows)
}

// GetByID busca un auto por su ID.
func (s *AutoStorage) GetByID(ctx context.Context, id int64) (*models.Auto, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, year, model, brand, color, icon, motor, chasis, vin, placa, fuel_type, fuel_bars, vehicle_type, created_at, updated_at, photo_updated_at
		FROM autos
		WHERE id = ?
	`, id)
	return scanAuto(row)
}

// Create inserta un nuevo auto.
func (s *AutoStorage) Create(ctx context.Context, year int64, model, brand, color, icon, motor, chasis, vin, placa, fuelType, vehicleType string) (*models.Auto, error) {
	return s.CreateWithFuelBars(ctx, year, model, brand, color, icon, motor, chasis, vin, placa, fuelType, vehicleType, nil)
}

// CreateWithFuelBars inserta un nuevo auto con la configuración de barras de
// combustible opcional (SPEC-192).
func (s *AutoStorage) CreateWithFuelBars(ctx context.Context, year int64, model, brand, color, icon, motor, chasis, vin, placa, fuelType, vehicleType string, fuelBars *int64) (*models.Auto, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO autos (year, model, brand, color, icon, motor, chasis, vin, placa, fuel_type, fuel_bars, vehicle_type) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, year, model, brand, color, icon, motor, chasis, vin, placa, fuelType, fuelBars, vehicleType)
	if err != nil {
		return nil, fmt.Errorf("insertar auto: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de auto: %w", err)
	}
	return s.GetByID(ctx, id)
}

// Update actualiza un auto existente.
func (s *AutoStorage) Update(ctx context.Context, id int64, year int64, model, brand, color, icon, motor, chasis, vin, placa, fuelType, vehicleType string) (*models.Auto, error) {
	return s.UpdateWithFuelBars(ctx, id, year, model, brand, color, icon, motor, chasis, vin, placa, fuelType, vehicleType, nil)
}

// UpdateWithFuelBars actualiza un auto existente con su configuración de
// barras de combustible (SPEC-192).
func (s *AutoStorage) UpdateWithFuelBars(ctx context.Context, id int64, year int64, model, brand, color, icon, motor, chasis, vin, placa, fuelType, vehicleType string, fuelBars *int64) (*models.Auto, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE autos
		SET year = ?, model = ?, brand = ?, color = ?, icon = ?, motor = ?, chasis = ?, vin = ?, placa = ?, fuel_type = ?, fuel_bars = ?, vehicle_type = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, year, model, brand, color, icon, motor, chasis, vin, placa, fuelType, fuelBars, vehicleType, id)
	if err != nil {
		return nil, fmt.Errorf("actualizar auto: %w", err)
	}
	return s.GetByID(ctx, id)
}

// MaxMileageFuelLevel devuelve el máximo fuel_level registrado para un auto.
// Devuelve nil si no hay registros con nivel (SPEC-192).
func (s *AutoStorage) MaxMileageFuelLevel(ctx context.Context, autoID int64) (*float64, error) {
	var max sql.NullFloat64
	if err := s.db.QueryRowContext(ctx, `
		SELECT MAX(fuel_level) FROM auto_mileage_logs WHERE auto_id = ?
	`, autoID).Scan(&max); err != nil {
		return nil, fmt.Errorf("obtener máximo nivel de combustible: %w", err)
	}
	if !max.Valid {
		return nil, nil
	}
	value := max.Float64
	return &value, nil
}

// Delete elimina un auto. Devuelve false si el ID ya no existe (SPEC-191).
func (s *AutoStorage) Delete(ctx context.Context, id int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM autos WHERE id = ?
	`, id)
	if err != nil {
		return false, fmt.Errorf("eliminar auto: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar borrado de auto: %w", err)
	}
	return affected > 0, nil
}

// HasDependencies indica si el auto tiene pólizas, alquileres o es destino de
// un servicio scope=auto (SPEC-191 REQ-012). El borrado nunca debe fallar por
// una FK sin cascada.
func (s *AutoStorage) HasDependencies(ctx context.Context, id int64) (bool, error) {
	var exists int
	err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM auto_services WHERE auto_id = ?)
		    OR EXISTS(SELECT 1 FROM auto_rentals WHERE auto_id = ?)
		    OR EXISTS(SELECT 1 FROM services WHERE auto_id = ? AND scope = 'auto')
	`, id, id, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("verificar dependencias del auto: %w", err)
	}
	return exists == 1, nil
}

// ListWithoutInsurance devuelve los autos que no tienen ningún seguro asociado.
func (s *AutoStorage) ListWithoutInsurance(ctx context.Context) ([]models.AutoAlert, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT a.id, a.year, a.model, a.brand, a.color, a.icon, a.placa
		FROM autos a
		WHERE NOT EXISTS (
			SELECT 1 FROM auto_services asv WHERE asv.auto_id = a.id
		)
		  AND a.vehicle_type IN ('car', 'motorcycle')
		ORDER BY a.brand, a.model
	`)
	if err != nil {
		return nil, fmt.Errorf("listar autos sin seguro: %w", err)
	}
	defer rows.Close()

	var alerts []models.AutoAlert
	for rows.Next() {
		var a models.AutoAlert
		if err := rows.Scan(&a.AutoID, &a.Year, &a.Model, &a.Brand, &a.Color, &a.Icon, &a.Placa); err != nil {
			return nil, fmt.Errorf("escanear auto sin seguro: %w", err)
		}
		a.AlertType = models.AlertTypeNoInsurance
		alerts = append(alerts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return alerts, nil
}

// ListWithExpiredInsurance devuelve los autos cuyo seguro venció (end_date < hoy)
// y NO tienen otro seguro activo (end_date NULL o >= hoy).
func (s *AutoStorage) ListWithExpiredInsurance(ctx context.Context) ([]models.AutoAlert, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT a.id, a.year, a.model, a.brand, a.color, a.icon, a.placa,
		       s.name, s.end_date
		FROM autos a
		JOIN auto_services asv ON asv.auto_id = a.id
		JOIN services s ON s.id = asv.service_id
		WHERE s.end_date IS NOT NULL
		  AND s.end_date < date('now')
		  AND a.vehicle_type IN ('car', 'motorcycle')
		  AND NOT EXISTS (
		      SELECT 1 FROM auto_services asv2
		      JOIN services s2 ON s2.id = asv2.service_id
		      WHERE asv2.auto_id = a.id
		        AND (s2.end_date IS NULL OR s2.end_date >= date('now'))
		  )
		ORDER BY a.brand, a.model
	`)
	if err != nil {
		return nil, fmt.Errorf("listar autos con seguro vencido: %w", err)
	}
	defer rows.Close()

	var alerts []models.AutoAlert
	for rows.Next() {
		var a models.AutoAlert
		if err := rows.Scan(&a.AutoID, &a.Year, &a.Model, &a.Brand, &a.Color, &a.Icon, &a.Placa, &a.ServiceName, &a.EndDate); err != nil {
			return nil, fmt.Errorf("escanear auto con seguro vencido: %w", err)
		}
		a.AlertType = models.AlertTypeExpired
		alerts = append(alerts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return alerts, nil
}

// UpdatePhoto marca la versión de la foto o la limpia con nil.
func (s *AutoStorage) UpdatePhoto(ctx context.Context, id int64, updatedAt *time.Time) (*models.Auto, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE autos SET photo_updated_at = ? WHERE id = ?
	`, updatedAt, id)
	if err != nil {
		return nil, fmt.Errorf("actualizar foto del auto: %w", err)
	}
	return s.GetByID(ctx, id)
}

// scanAutoRecord centraliza el escaneo de las columnas de autos.
func scanAutoRecord(scan func(...any) error, a *models.Auto) error {
	var photoUpdatedAt sql.NullTime
	var fuelBars sql.NullInt64
	if err := scan(
		&a.ID, &a.Year, &a.Model, &a.Brand, &a.Color, &a.Icon, &a.Motor, &a.Chasis,
		&a.VIN, &a.Placa, &a.FuelType, &fuelBars, &a.VehicleType, &a.CreatedAt, &a.UpdatedAt, &photoUpdatedAt,
	); err != nil {
		return err
	}
	if fuelBars.Valid {
		value := fuelBars.Int64
		a.FuelBars = &value
	}
	if photoUpdatedAt.Valid {
		a.PhotoUpdatedAt = &photoUpdatedAt.Time
	}
	return nil
}

func scanAuto(row *sql.Row) (*models.Auto, error) {
	var a models.Auto
	if err := scanAutoRecord(row.Scan, &a); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("escanear auto: %w", err)
	}
	return &a, nil
}

func scanAutos(rows *sql.Rows) ([]models.Auto, error) {
	var autos []models.Auto
	for rows.Next() {
		var a models.Auto
		if err := scanAutoRecord(rows.Scan, &a); err != nil {
			return nil, fmt.Errorf("escanear auto: %w", err)
		}
		autos = append(autos, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return autos, nil
}
