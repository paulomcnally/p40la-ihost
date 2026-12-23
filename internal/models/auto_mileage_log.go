package models

// Límites de las barras del indicador de combustible (SPEC-192).
const (
	AutoFuelBarsMin = 2
	AutoFuelBarsMax = 20
)

// MaxAutoMileageNoteLength es el máximo de caracteres del comentario de un
// registro de kilometraje (SPEC-193).
const MaxAutoMileageNoteLength = 1000

// AutoMileageLog representa un registro de kilometraje de un vehículo con su
// nivel de combustible opcional en barras (SPEC-192) y su comentario y foto
// opcionales (SPEC-193).
type AutoMileageLog struct {
	ID             int64    `json:"id"`
	AutoID         int64    `json:"auto_id"`
	Mileage        int64    `json:"mileage"`
	RecordedAt     string   `json:"recorded_at"`
	FuelLevel      *float64 `json:"fuel_level"`
	FuelPercent    *float64 `json:"fuel_percent"`
	Note           *string  `json:"note"`
	PhotoUpdatedAt *string  `json:"photo_updated_at"`
	CreatedAt      string   `json:"created_at"`
	UpdatedAt      string   `json:"updated_at"`
}

// AutoMileageLogInput es el payload de POST /api/autos/{id}/mileage-logs.
type AutoMileageLogInput struct {
	Mileage    int64    `json:"mileage"`
	RecordedAt string   `json:"recorded_at"`
	FuelLevel  *float64 `json:"fuel_level,omitempty"`
	Note       *string  `json:"note,omitempty"`
}

// AutoMileageLogUpdateInput es el payload de PUT con merge parcial. Los campos
// omitidos conservan su valor actual; Note "" limpia el comentario.
type AutoMileageLogUpdateInput struct {
	Mileage    *int64   `json:"mileage,omitempty"`
	RecordedAt *string  `json:"recorded_at,omitempty"`
	FuelLevel  *float64 `json:"fuel_level,omitempty"`
	Note       *string  `json:"note,omitempty"`
}
