package residential

import (
	"database/sql"
	"net/http"

	"github.com/paulomcnally/p40la-ihost/internal/modules"
)

// Module es el módulo core home.residential (ARCH-MODULES).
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
		Name:        "Residencial y gastos comunes",
		Description: "Agrupa casas en residenciales y registra gastos de áreas comunes",
		Migrations:  []string{"0072_residentials", "0073_residential_expenses"},
	}
}

// RegisterRoutes monta los endpoints del módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux, auth func(http.Handler) http.Handler) {
	h := &handlers{service: m.service}
	h.register(mux, auth)
}

// Service expone el servicio para las integraciones y tests.
func (m *Module) Service() *Service { return m.service }
