package residential

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

var (
	// ErrResidentialNotFound indica que el residencial no existe.
	ErrResidentialNotFound = errors.New("residencial no encontrado")
	// ErrResidentialExists indica un nombre duplicado.
	ErrResidentialExists = errors.New("ya existe un residencial con ese nombre")
	// ErrResidentialInUse indica que el residencial tiene casas o gastos.
	ErrResidentialInUse = errors.New("el residencial tiene casas o gastos asociados")
	// ErrExpenseNotFound indica que el gasto común no existe.
	ErrExpenseNotFound = errors.New("gasto común no encontrado")
	// ErrHomeNotFound indica que la casa no existe.
	ErrHomeNotFound = errors.New("casa no encontrada")
	// ErrHomeNotInResidential indica que la casa pertenece a otro residencial.
	ErrHomeNotInResidential = errors.New("la casa no pertenece al residencial")
	// ErrCurrencyNotFound indica que la moneda no existe.
	ErrCurrencyNotFound = errors.New("moneda no encontrada")
	// ErrInvalidExpense indica datos inválidos del gasto común.
	ErrInvalidExpense = errors.New("gasto común inválido")
	// ErrInvalidResidential indica datos inválidos del residencial.
	ErrInvalidResidential = errors.New("residencial inválido")
)

const (
	maxNameLen    = 120
	maxConceptLen = 200
	maxNotesLen   = 500
)

// Service contiene la lógica de negocio del módulo (ARCH-LAYERS).
type Service struct {
	storage *Storage
	now     func() time.Time
}

// NewService crea el servicio del módulo.
func NewService(storage *Storage) *Service {
	return &Service{storage: storage, now: time.Now}
}

// List devuelve los residenciales no eliminados.
func (s *Service) List(ctx context.Context, activeOnly bool, query string) ([]models.Residential, error) {
	items, err := s.storage.List(ctx, activeOnly, query)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.Residential{}
	}
	return items, nil
}

// Get devuelve un residencial por ID.
func (s *Service) Get(ctx context.Context, id int64) (*models.Residential, error) {
	item, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrResidentialNotFound
	}
	return item, nil
}

// Create da de alta un residencial.
func (s *Service) Create(ctx context.Context, input ResidentialInput) (*models.Residential, error) {
	name, err := normalizeName(input.Name, "")
	if err != nil {
		return nil, err
	}
	address := strings.TrimSpace(derefString(input.Address))
	notes := strings.TrimSpace(derefString(input.Notes))
	if utf8.RuneCountInString(notes) > maxNotesLen {
		return nil, fmt.Errorf("%w: notes no puede superar los %d caracteres", ErrInvalidResidential, maxNotesLen)
	}
	exists, err := s.storage.NameExists(ctx, name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrResidentialExists
	}
	return s.storage.Create(ctx, name, address, notes)
}

// Update edita un residencial. Los campos omitidos conservan su valor.
func (s *Service) Update(ctx context.Context, id int64, input ResidentialInput) (*models.Residential, error) {
	current, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	name, err := normalizeName(input.Name, current.Name)
	if err != nil {
		return nil, err
	}
	address := current.Address
	if input.Address != nil {
		address = strings.TrimSpace(*input.Address)
	}
	notes := current.Notes
	if input.Notes != nil {
		notes = strings.TrimSpace(*input.Notes)
	}
	if utf8.RuneCountInString(notes) > maxNotesLen {
		return nil, fmt.Errorf("%w: notes no puede superar los %d caracteres", ErrInvalidResidential, maxNotesLen)
	}
	active := current.Active
	if input.Active != nil {
		active = *input.Active
	}
	exists, err := s.storage.NameExists(ctx, name, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrResidentialExists
	}
	if !active {
		if current.HomeCount > 0 || current.ExpenseCount > 0 {
			return nil, ErrResidentialInUse
		}
	}
	return s.storage.Update(ctx, id, name, address, notes, active)
}

// Delete elimina lógicamente un residencial sin casas ni gastos.
func (s *Service) Delete(ctx context.Context, id int64) error {
	current, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if current.HomeCount > 0 || current.ExpenseCount > 0 {
		return ErrResidentialInUse
	}
	return s.storage.SoftDelete(ctx, id)
}

// ListExpenses devuelve los gastos comunes y sus totales por moneda.
func (s *Service) ListExpenses(ctx context.Context, filter ExpenseFilter) (*models.ResidentialExpenseList, error) {
	items, err := s.storage.ListExpenses(ctx, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.ResidentialExpense{}
	}
	return &models.ResidentialExpenseList{Items: items, Totals: totalsByCurrency(items)}, nil
}

// GetExpense devuelve un gasto común por ID.
func (s *Service) GetExpense(ctx context.Context, id int64) (*models.ResidentialExpense, error) {
	item, err := s.storage.GetExpense(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrExpenseNotFound
	}
	return item, nil
}

// CreateExpense da de alta un gasto común de un solo pago.
func (s *Service) CreateExpense(ctx context.Context, input ExpenseInput) (*models.ResidentialExpense, error) {
	if input.ResidentialID == nil || *input.ResidentialID <= 0 {
		return nil, fmt.Errorf("%w: residential_id es obligatorio", ErrInvalidExpense)
	}
	expense, err := s.buildExpense(ctx, &models.ResidentialExpense{
		ResidentialID: *input.ResidentialID,
		Kind:          models.ResidentialExpenseOther,
	}, input, true)
	if err != nil {
		return nil, err
	}
	return s.storage.CreateExpense(ctx, expense)
}

// UpdateExpense edita un gasto común. Los campos omitidos conservan su valor.
func (s *Service) UpdateExpense(ctx context.Context, id int64, input ExpenseInput) (*models.ResidentialExpense, error) {
	current, err := s.GetExpense(ctx, id)
	if err != nil {
		return nil, err
	}
	updated, err := s.buildExpense(ctx, current, input, false)
	if err != nil {
		return nil, err
	}
	return s.storage.UpdateExpense(ctx, updated)
}

// DeleteExpense elimina lógicamente un gasto común.
func (s *Service) DeleteExpense(ctx context.Context, id int64) error {
	if _, err := s.GetExpense(ctx, id); err != nil {
		return err
	}
	return s.storage.SoftDeleteExpense(ctx, id)
}

// ListServices devuelve los servicios recurrentes etiquetados del residencial.
func (s *Service) ListServices(ctx context.Context, residentialID int64) ([]models.ResidentialService, error) {
	if _, err := s.Get(ctx, residentialID); err != nil {
		return nil, err
	}
	items, err := s.storage.ListServices(ctx, residentialID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.ResidentialService{}
	}
	return items, nil
}

// ExpensesByHome expone los gastos imputados a una casa para el módulo de
// finanzas (P1). Recibe fechas ISO inclusivas.
func (s *Service) ExpensesByHome(ctx context.Context, homeID int64, from, to string) ([]models.ResidentialExpense, error) {
	return s.storage.ExpensesByHome(ctx, homeID, from, to)
}

func (s *Service) buildExpense(ctx context.Context, base *models.ResidentialExpense, input ExpenseInput, creating bool) (*models.ResidentialExpense, error) {
	result := *base

	if input.ResidentialID != nil {
		if *input.ResidentialID <= 0 {
			return nil, fmt.Errorf("%w: residential_id inválido", ErrInvalidExpense)
		}
		result.ResidentialID = *input.ResidentialID
	}
	if creating || input.ResidentialID != nil {
		exists, err := s.storage.GetByID(ctx, result.ResidentialID)
		if err != nil {
			return nil, err
		}
		if exists == nil {
			return nil, ErrResidentialNotFound
		}
	}

	if input.ClearHome {
		result.HomeID = nil
	} else if input.HomeID != nil {
		if *input.HomeID <= 0 {
			result.HomeID = nil
		} else {
			residentialID, found, err := s.storage.HomeResidential(ctx, *input.HomeID)
			if err != nil {
				return nil, err
			}
			if !found {
				return nil, ErrHomeNotFound
			}
			if residentialID == nil || *residentialID != result.ResidentialID {
				return nil, ErrHomeNotInResidential
			}
			value := *input.HomeID
			result.HomeID = &value
		}
	}
	// Al cambiar de residencial, la casa anterior puede dejar de pertenecer.
	if result.HomeID != nil && (creating || input.ResidentialID != nil) {
		residentialID, found, err := s.storage.HomeResidential(ctx, *result.HomeID)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, ErrHomeNotFound
		}
		if residentialID == nil || *residentialID != result.ResidentialID {
			return nil, ErrHomeNotInResidential
		}
	}

	concept := result.Concept
	if input.Concept != nil || creating {
		concept = strings.TrimSpace(derefString(input.Concept))
	}
	if concept == "" {
		return nil, fmt.Errorf("%w: concept es obligatorio", ErrInvalidExpense)
	}
	if utf8.RuneCountInString(concept) > maxConceptLen {
		return nil, fmt.Errorf("%w: concept no puede superar los %d caracteres", ErrInvalidExpense, maxConceptLen)
	}
	result.Concept = concept

	kind := result.Kind
	if input.Kind != nil || creating {
		kind = strings.ToLower(strings.TrimSpace(derefString(input.Kind)))
		if kind == "" {
			kind = models.ResidentialExpenseOther
		}
	}
	if !validKind(kind) {
		return nil, fmt.Errorf("%w: kind debe ser maintenance, security, cleaning, fee u other", ErrInvalidExpense)
	}
	result.Kind = kind

	if input.Amount != nil || creating {
		amount := 0.0
		if input.Amount != nil {
			amount = *input.Amount
		}
		if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
			return nil, fmt.Errorf("%w: amount debe ser mayor que cero", ErrInvalidExpense)
		}
		result.Amount = amount
	}

	if input.CurrencyID != nil || creating {
		currencyID := int64(0)
		if input.CurrencyID != nil {
			currencyID = *input.CurrencyID
		}
		if currencyID <= 0 {
			return nil, fmt.Errorf("%w: currency_id es obligatorio", ErrInvalidExpense)
		}
		exists, err := s.storage.CurrencyExists(ctx, currencyID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrCurrencyNotFound
		}
		result.CurrencyID = currencyID
	}

	if input.ExpenseDate != nil || creating {
		date := strings.TrimSpace(derefString(input.ExpenseDate))
		if err := validateDate(date); err != nil {
			return nil, err
		}
		result.ExpenseDate = date
	}

	if input.Notes != nil {
		result.Notes = strings.TrimSpace(*input.Notes)
	}
	if utf8.RuneCountInString(result.Notes) > maxNotesLen {
		return nil, fmt.Errorf("%w: notes no puede superar los %d caracteres", ErrInvalidExpense, maxNotesLen)
	}

	if input.Paid != nil {
		result.Paid = *input.Paid
	}
	if result.Paid {
		if result.PaidAt == nil {
			now := s.now().UTC()
			result.PaidAt = &now
		}
	} else {
		result.PaidAt = nil
	}
	return &result, nil
}

func normalizeName(value *string, fallback string) (string, error) {
	name := fallback
	if value != nil {
		name = strings.TrimSpace(*value)
	}
	if name == "" {
		return "", fmt.Errorf("%w: name es obligatorio", ErrInvalidResidential)
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		return "", fmt.Errorf("%w: name no puede superar los %d caracteres", ErrInvalidResidential, maxNameLen)
	}
	return name, nil
}

func validateDate(value string) error {
	if value == "" {
		return fmt.Errorf("%w: expense_date es obligatoria", ErrInvalidExpense)
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil || parsed.Format("2006-01-02") != value {
		return fmt.Errorf("%w: expense_date debe ser YYYY-MM-DD", ErrInvalidExpense)
	}
	return nil
}

func validKind(value string) bool {
	for _, kind := range models.ResidentialExpenseKinds {
		if kind == value {
			return true
		}
	}
	return false
}

func totalsByCurrency(items []models.ResidentialExpense) models.ResidentialExpenseTotals {
	paid := map[string]float64{}
	pending := map[string]float64{}
	for _, item := range items {
		currency := item.CurrencyCode
		if currency == "" {
			currency = fmt.Sprintf("#%d", item.CurrencyID)
		}
		if item.Paid {
			paid[currency] += item.Amount
			continue
		}
		pending[currency] += item.Amount
	}
	return models.ResidentialExpenseTotals{
		Paid:    moneyList(paid),
		Pending: moneyList(pending),
	}
}

func moneyList(values map[string]float64) []models.ResidentialMoney {
	out := make([]models.ResidentialMoney, 0, len(values))
	for currency, amount := range values {
		out = append(out, models.ResidentialMoney{Currency: currency, Amount: round2(amount)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Currency < out[j].Currency })
	return out
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
