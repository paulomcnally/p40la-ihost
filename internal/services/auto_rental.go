package services

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// AutoRentalService contiene la lógica de negocio de alquileres de vehículos
// por día y del resumen mensual de ingresos/gastos por vehículo (SPEC-167).
type AutoRentalService struct {
	rentals    *storage.AutoRentalStorage
	autos      *storage.AutoStorage
	currencies *storage.CurrencyStorage
	now        func() time.Time
}

func NewAutoRentalService(rentals *storage.AutoRentalStorage, autos *storage.AutoStorage, currencies *storage.CurrencyStorage) *AutoRentalService {
	return &AutoRentalService{rentals: rentals, autos: autos, currencies: currencies, now: time.Now}
}

func (s *AutoRentalService) ListByAuto(ctx context.Context, autoID int64) ([]models.AutoRental, error) {
	if err := s.ensureAuto(ctx, autoID); err != nil {
		return nil, err
	}
	return s.rentals.ListByAuto(ctx, autoID)
}

func (s *AutoRentalService) Create(ctx context.Context, rental *models.AutoRental) (*models.AutoRental, error) {
	if err := s.validate(ctx, rental); err != nil {
		return nil, err
	}
	if rental.Status == models.AutoRentalStatusPaid {
		now := s.now()
		rental.PaidAt = &now
	} else {
		rental.PaidAt = nil
	}
	return s.rentals.Create(ctx, rental)
}

func (s *AutoRentalService) Update(ctx context.Context, rental *models.AutoRental) (*models.AutoRental, error) {
	existing, err := s.rentals.GetByID(ctx, rental.AutoID, rental.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, nil
	}
	if err := s.validate(ctx, rental); err != nil {
		return nil, err
	}
	if rental.Status == models.AutoRentalStatusPaid {
		if existing.Status == models.AutoRentalStatusPaid && existing.PaidAt != nil {
			rental.PaidAt = existing.PaidAt
		} else {
			now := s.now()
			rental.PaidAt = &now
		}
	} else {
		rental.PaidAt = nil
	}
	return s.rentals.Update(ctx, rental)
}

func (s *AutoRentalService) Delete(ctx context.Context, autoID, id int64) error {
	return s.rentals.Delete(ctx, autoID, id)
}

func (s *AutoRentalService) validate(ctx context.Context, rental *models.AutoRental) error {
	if rental.AutoID <= 0 {
		return fmt.Errorf("el auto es requerido")
	}
	if err := s.ensureAuto(ctx, rental.AutoID); err != nil {
		return err
	}
	start, err := time.Parse("2006-01-02", strings.TrimSpace(rental.StartDate))
	if err != nil {
		return fmt.Errorf("la fecha de inicio debe tener formato YYYY-MM-DD")
	}
	end, err := time.Parse("2006-01-02", strings.TrimSpace(rental.EndDate))
	if err != nil {
		return fmt.Errorf("la fecha de fin debe tener formato YYYY-MM-DD")
	}
	if end.Before(start) {
		return fmt.Errorf("la fecha de fin no puede ser anterior a la de inicio")
	}
	if rental.DailyAmount < 0 {
		return fmt.Errorf("el monto diario no puede ser negativo")
	}
	if rental.CurrencyID <= 0 {
		return fmt.Errorf("la moneda es requerida")
	}
	currency, err := s.currencies.GetByID(ctx, rental.CurrencyID)
	if err != nil {
		return fmt.Errorf("validar moneda: %w", err)
	}
	if currency == nil {
		return fmt.Errorf("la moneda seleccionada no existe")
	}
	if rental.Status == "" {
		rental.Status = models.AutoRentalStatusPending
	}
	if rental.Status != models.AutoRentalStatusPending && rental.Status != models.AutoRentalStatusPaid {
		return fmt.Errorf("el estado debe ser pending o paid")
	}
	rental.StartDate = start.Format("2006-01-02")
	rental.EndDate = end.Format("2006-01-02")
	rental.Tenant = strings.TrimSpace(rental.Tenant)
	rental.Notes = strings.TrimSpace(rental.Notes)
	return nil
}

func (s *AutoRentalService) ensureAuto(ctx context.Context, autoID int64) error {
	if autoID <= 0 {
		return fmt.Errorf("el auto es requerido")
	}
	auto, err := s.autos.GetByID(ctx, autoID)
	if err != nil {
		return fmt.Errorf("validar auto: %w", err)
	}
	if auto == nil {
		return fmt.Errorf("el auto seleccionado no existe")
	}
	return nil
}

// Summary calcula ingresos (alquileres prorrateados por día), gastos
// (facturas de servicios auto), neto y pendientes del mes indicado.
func (s *AutoRentalService) Summary(ctx context.Context, year, month int) (*models.AutoFinanceSummary, error) {
	if year < 2000 || year > 2100 || month < 1 || month > 12 {
		return nil, fmt.Errorf("período inválido")
	}
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	startDate := start.Format("2006-01-02")
	endDate := end.Format("2006-01-02")

	income, err := s.rentals.AutoIncomeByAuto(ctx, startDate, endDate, models.AutoRentalStatusPaid)
	if err != nil {
		return nil, err
	}
	pendingIncome, err := s.rentals.AutoIncomeByAuto(ctx, startDate, endDate, models.AutoRentalStatusPending)
	if err != nil {
		return nil, err
	}
	expenses, pendingExpenses, err := s.rentals.AutoExpensesByAuto(ctx, year, month)
	if err != nil {
		return nil, err
	}
	autos, err := s.autos.List(ctx)
	if err != nil {
		return nil, err
	}

	summary := &models.AutoFinanceSummary{
		Year:  year,
		Month: month,
		Autos: make([]models.AutoFinanceRow, 0, len(autos)),
	}
	totals := struct {
		income, expenses, net, pendingIncome, pendingExpenses map[string]float64
	}{
		income:          make(map[string]float64),
		expenses:        make(map[string]float64),
		net:             make(map[string]float64),
		pendingIncome:   make(map[string]float64),
		pendingExpenses: make(map[string]float64),
	}

	for _, auto := range autos {
		net := make(map[string]float64)
		for currency, amount := range income[auto.ID] {
			net[currency] += amount
		}
		for currency, amount := range expenses[auto.ID] {
			net[currency] -= amount
		}
		name := strings.TrimSpace(auto.Brand + " " + auto.Model)
		if auto.Placa != "" {
			name += " (" + auto.Placa + ")"
		}
		summary.Autos = append(summary.Autos, models.AutoFinanceRow{
			AutoID:          auto.ID,
			Name:            name,
			Income:          autoMoney(income[auto.ID]),
			Expenses:        autoMoney(expenses[auto.ID]),
			Net:             autoMoney(net),
			PendingIncome:   autoMoney(pendingIncome[auto.ID]),
			PendingExpenses: autoMoney(pendingExpenses[auto.ID]),
		})
		autoMergeMoney(totals.income, income[auto.ID])
		autoMergeMoney(totals.expenses, expenses[auto.ID])
		autoMergeMoney(totals.net, net)
		autoMergeMoney(totals.pendingIncome, pendingIncome[auto.ID])
		autoMergeMoney(totals.pendingExpenses, pendingExpenses[auto.ID])
	}

	summary.Totals = models.AutoFinanceTotals{
		Income:          autoMoney(totals.income),
		Expenses:        autoMoney(totals.expenses),
		Net:             autoMoney(totals.net),
		PendingIncome:   autoMoney(totals.pendingIncome),
		PendingExpenses: autoMoney(totals.pendingExpenses),
	}
	return summary, nil
}

func autoMoney(source map[string]float64) []models.AutoFinanceMoney {
	out := make([]models.AutoFinanceMoney, 0, len(source))
	for currency, amount := range source {
		if amount == 0 {
			continue
		}
		out = append(out, models.AutoFinanceMoney{Currency: currency, Amount: amount})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Currency < out[j].Currency })
	return out
}

func autoMergeMoney(dest map[string]float64, source map[string]float64) {
	for currency, amount := range source {
		dest[currency] += amount
	}
}
