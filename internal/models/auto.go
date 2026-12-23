package models

import "time"

// Auto representa un vehículo registrado.
type Auto struct {
	ID             int64      `json:"id"`
	Year           int64      `json:"year"`
	Model          string     `json:"model"`
	Brand          string     `json:"brand"`
	Color          string     `json:"color"`
	Icon           string     `json:"icon"`
	Motor          string     `json:"motor"`
	Chasis         string     `json:"chasis"`
	VIN            string     `json:"vin"`
	Placa          string     `json:"placa"`
	FuelType       string     `json:"fuel_type"`
	FuelBars       *int64     `json:"fuel_bars,omitempty"`
	VehicleType    string     `json:"vehicle_type"`
	PhotoUpdatedAt *time.Time `json:"photo_updated_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// Tipos de combustible admitidos para un auto (SPEC-175).
const (
	AutoFuelTypeGasoline = "gasoline"
	AutoFuelTypeDiesel   = "diesel"
	AutoFuelTypeElectric = "electric"
)

// AlertTypeNoInsurance y AlertTypeExpired son los tipos de alerta de autos.
const (
	AlertTypeNoInsurance = "no_insurance"
	AlertTypeExpired     = "expired"
)

// AutoAlert representa un auto que requiere atención en el email de alerta.
type AutoAlert struct {
	AutoID      int64  `json:"id"`
	Year        int64  `json:"year"`
	Model       string `json:"model"`
	Brand       string `json:"brand"`
	Color       string `json:"color"`
	Icon        string `json:"icon"`
	Placa       string `json:"placa"`
	AlertType   string `json:"alert_type"`
	EndDate     string `json:"end_date,omitempty"`
	ServiceName string `json:"service_name,omitempty"`
}
