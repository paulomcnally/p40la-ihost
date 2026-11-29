package device

import (
	"database/sql"
	"net/http"

	"github.com/paulomcnally/p40la-ihost/internal/modules"
)

// Module es el módulo core home.device (ARCH-MODULES).
type Module struct {
	service *Service
}

// New construye el módulo con la DB.
func New(db *sql.DB) *Module {
	return &Module{service: NewService(NewStorage(db))}
}

// Info devuelve los metadatos canónicos del módulo.
func (m *Module) Info() modules.Info {
	return modules.Info{
		ID:          ModuleID,
		Version:     ModuleVersion,
		Kind:        "core",
		Name:        "Dispositivos de viviendas",
		Description: "Inventario de dispositivos por vivienda con catálogo abierto de tipos",
		Migrations:  []string{"0069_home_devices"},
	}
}

// RegisterRoutes monta los endpoints del módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux, auth func(http.Handler) http.Handler) {
	h := &handlers{service: m.service}
	h.register(mux, auth)
}

// Service expone el servicio para tests de integración.
func (m *Module) Service() *Service { return m.service }
