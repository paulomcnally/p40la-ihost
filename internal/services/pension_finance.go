package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// Errores centinela de finanzas de pensión (SPEC-182). El handler los traduce
// a códigos HTTP estables.
var (
	ErrPensionFinancePeriod = errors.New("período de finanzas inválido")
	ErrPensionFinanceFilter = errors.New("filtro de finanzas inválido")
)

const pensionFinanceMaxMonths = 60

// PensionFinanceInput es la entrada cruda del endpoint/tool.
type PensionFinanceInput struct {
	From          string
	To            string
	ChildID       int64
	CategoryID    int64
	Status        string
	IncludeSeries bool
}

// PensionFinanceService agrega los registros de pensión para la vista de
// finanzas. Toda la lógica de rangos, filtros y monedas vive acá.
type PensionFinanceService struct {
	storage *storage.PensionFinanceStorage
	now     func() time.Time
}

// NewPensionFinanceService crea un nuevo PensionFinanceService.
func NewPensionFinanceService(st *storage.PensionFinanceStorage) *PensionFinanceService {
	return &PensionFinanceService{storage: st, now: time.Now}
}

// Summary valida el rango, consulta el storage y arma los cortes por moneda.
func (s *PensionFinanceService) Summary(ctx context.Context, input PensionFinanceInput) (*models.PensionFinanceSummary, error) {
	fromYear, fromMonth, toYear, toMonth, err := s.resolveRange(input.From, input.To)
	if err != nil {
		return nil, err
	}

	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status != "" && status != "pending" && status != "paid" && status != "rejected" {
		return nil, fmt.Errorf("%w: status debe ser pending, paid o rejected", ErrPensionFinanceFilter)
	}
	if input.ChildID < 0 {
		return nil, fmt.Errorf("%w: child_id debe ser mayor o igual que cero", ErrPensionFinanceFilter)
	}
	if input.CategoryID < 0 {
		return nil, fmt.Errorf("%w: category_id debe ser mayor o igual que cero", ErrPensionFinanceFilter)
	}

	rows, err := s.storage.Summary(ctx, models.PensionFinanceFilters{
		FromYear:   fromYear,
		FromMonth:  fromMonth,
		ToYear:     toYear,
		ToMonth:    toMonth,
		ChildID:    input.ChildID,
		CategoryID: input.CategoryID,
		Status:     status,
	})
	if err != nil {
		return nil, err
	}

	summary := buildPensionFinanceSummary(rows)
	summary.Range = models.PensionFinanceRange{
		From:   fmt.Sprintf("%04d-%02d", fromYear, fromMonth),
		To:     fmt.Sprintf("%04d-%02d", toYear, toMonth),
		Months: monthIndex(toYear, toMonth) - monthIndex(fromYear, fromMonth) + 1,
	}
	if input.ChildID > 0 {
		childID := input.ChildID
		summary.Filters.ChildID = &childID
	}
	if input.CategoryID > 0 {
		categoryID := input.CategoryID
		summary.Filters.CategoryID = &categoryID
	}
	if status != "" {
		statusCopy := status
		summary.Filters.Status = &statusCopy
	}
	if !input.IncludeSeries {
		summary.ByMonth = nil
	}
	return summary, nil
}

// resolveRange aplica defaults y valida el rango. El default es el mes actual
// y los 11 meses anteriores.
func (s *PensionFinanceService) resolveRange(from, to string) (int, int, int, int, error) {
	if strings.TrimSpace(from) == "" && strings.TrimSpace(to) == "" {
		now := s.now()
		toYear, toMonth := now.Year(), int(now.Month())
		fromYear, fromMonth := shiftMonth(toYear, toMonth, -11)
		return fromYear, fromMonth, toYear, toMonth, nil
	}
	if strings.TrimSpace(from) == "" || strings.TrimSpace(to) == "" {
		return 0, 0, 0, 0, fmt.Errorf("%w: from y to deben enviarse juntos", ErrPensionFinancePeriod)
	}

	fromYear, fromMonth, err := parseFinancePeriod(from)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	toYear, toMonth, err := parseFinancePeriod(to)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	months := monthIndex(toYear, toMonth) - monthIndex(fromYear, fromMonth) + 1
	if months <= 0 {
		return 0, 0, 0, 0, fmt.Errorf("%w: from no puede ser posterior a to", ErrPensionFinancePeriod)
	}
	if months > pensionFinanceMaxMonths {
		return 0, 0, 0, 0, fmt.Errorf("%w: el rango máximo es de %d meses", ErrPensionFinancePeriod, pensionFinanceMaxMonths)
	}
	return fromYear, fromMonth, toYear, toMonth, nil
}

func parseFinancePeriod(value string) (int, int, error) {
	value = strings.TrimSpace(value)
	if len(value) != 7 || value[4] != '-' {
		return 0, 0, fmt.Errorf("%w: usá el formato YYYY-MM", ErrPensionFinancePeriod)
	}
	parsed, err := time.Parse("2006-01", value)
	if err != nil {
		return 0, 0, fmt.Errorf("%w: usá el formato YYYY-MM", ErrPensionFinancePeriod)
	}
	if parsed.Year() < 1900 || parsed.Year() > 2100 {
		return 0, 0, fmt.Errorf("%w: el año debe estar entre 1900 y 2100", ErrPensionFinancePeriod)
	}
	return parsed.Year(), int(parsed.Month()), nil
}

func monthIndex(year, month int) int {
	return year*12 + (month - 1)
}

func shiftMonth(year, month, delta int) (int, int) {
	index := monthIndex(year, month) + delta
	return index / 12, index%12 + 1
}

// buildPensionFinanceSummary arma todos los cortes a partir de las filas
// agrupadas por SQL.
func buildPensionFinanceSummary(rows []models.PensionFinanceRow) *models.PensionFinanceSummary {
	totals := map[string]*models.PensionFinanceTotal{}
	categories := map[string]*models.PensionFinanceCategory{}
	children := map[string]*models.PensionFinanceChild{}
	statuses := map[string]*models.PensionFinanceStatus{}
	months := map[string]*models.PensionFinanceMonth{}
	recordsCount := 0

	for _, row := range rows {
		recordsCount += row.Count

		total := totals[row.Currency]
		if total == nil {
			total = &models.PensionFinanceTotal{Currency: row.Currency}
			totals[row.Currency] = total
		}
		total.Total += row.Total
		total.Count += row.Count
		addToStatus(&total.Paid, &total.Pending, &total.Rejected, row.Status, row.Total)

		categoryKey := fmt.Sprintf("%d|%s", row.PensionCategoryID, row.Currency)
		category := categories[categoryKey]
		if category == nil {
			category = &models.PensionFinanceCategory{
				PensionCategoryID: row.PensionCategoryID,
				CategoryName:      row.CategoryName,
				Currency:          row.Currency,
			}
			categories[categoryKey] = category
		}
		category.Total += row.Total
		category.Count += row.Count
		addToStatus(&category.Paid, &category.Pending, &category.Rejected, row.Status, row.Total)

		childKey := fmt.Sprintf("%d|%s", row.ChildID, row.Currency)
		child := children[childKey]
		if child == nil {
			child = &models.PensionFinanceChild{
				ChildID:   row.ChildID,
				ChildName: row.ChildName,
				Currency:  row.Currency,
			}
			children[childKey] = child
		}
		child.Total += row.Total
		child.Count += row.Count
		addToStatus(&child.Paid, &child.Pending, &child.Rejected, row.Status, row.Total)

		statusKey := fmt.Sprintf("%s|%s", row.Status, row.Currency)
		status := statuses[statusKey]
		if status == nil {
			status = &models.PensionFinanceStatus{Status: row.Status, Currency: row.Currency}
			statuses[statusKey] = status
		}
		status.Total += row.Total
		status.Count += row.Count

		period := fmt.Sprintf("%04d-%02d", row.Year, row.Month)
		monthKey := fmt.Sprintf("%s|%s", period, row.Currency)
		month := months[monthKey]
		if month == nil {
			month = &models.PensionFinanceMonth{Period: period, Currency: row.Currency}
			months[monthKey] = month
		}
		month.Total += row.Total
		month.Count += row.Count
		addToStatus(&month.Paid, &month.Pending, &month.Rejected, row.Status, row.Total)
	}

	summary := &models.PensionFinanceSummary{
		RecordsCount: recordsCount,
		Totals:       make([]models.PensionFinanceTotal, 0, len(totals)),
		ByCategory:   make([]models.PensionFinanceCategory, 0, len(categories)),
		ByChild:      make([]models.PensionFinanceChild, 0, len(children)),
		ByStatus:     make([]models.PensionFinanceStatus, 0, len(statuses)),
		ByMonth:      make([]models.PensionFinanceMonth, 0, len(months)),
	}
	for _, item := range totals {
		roundFinanceTotal(item)
		summary.Totals = append(summary.Totals, *item)
	}
	for _, item := range categories {
		roundFinanceCategory(item)
		summary.ByCategory = append(summary.ByCategory, *item)
	}
	for _, item := range children {
		roundFinanceChild(item)
		summary.ByChild = append(summary.ByChild, *item)
	}
	for _, item := range statuses {
		item.Total = round2(item.Total)
		summary.ByStatus = append(summary.ByStatus, *item)
	}
	for _, item := range months {
		roundFinanceMonth(item)
		summary.ByMonth = append(summary.ByMonth, *item)
	}

	sort.Slice(summary.Totals, func(i, j int) bool { return summary.Totals[i].Currency < summary.Totals[j].Currency })
	sort.Slice(summary.ByCategory, func(i, j int) bool {
		if summary.ByCategory[i].Total != summary.ByCategory[j].Total {
			return summary.ByCategory[i].Total > summary.ByCategory[j].Total
		}
		if summary.ByCategory[i].CategoryName != summary.ByCategory[j].CategoryName {
			return summary.ByCategory[i].CategoryName < summary.ByCategory[j].CategoryName
		}
		return summary.ByCategory[i].Currency < summary.ByCategory[j].Currency
	})
	sort.Slice(summary.ByChild, func(i, j int) bool {
		if summary.ByChild[i].ChildName != summary.ByChild[j].ChildName {
			return summary.ByChild[i].ChildName < summary.ByChild[j].ChildName
		}
		return summary.ByChild[i].Currency < summary.ByChild[j].Currency
	})
	statusRank := map[string]int{"paid": 0, "pending": 1, "rejected": 2}
	sort.Slice(summary.ByStatus, func(i, j int) bool {
		if statusRank[summary.ByStatus[i].Status] != statusRank[summary.ByStatus[j].Status] {
			return statusRank[summary.ByStatus[i].Status] < statusRank[summary.ByStatus[j].Status]
		}
		return summary.ByStatus[i].Currency < summary.ByStatus[j].Currency
	})
	sort.Slice(summary.ByMonth, func(i, j int) bool {
		if summary.ByMonth[i].Period != summary.ByMonth[j].Period {
			return summary.ByMonth[i].Period < summary.ByMonth[j].Period
		}
		return summary.ByMonth[i].Currency < summary.ByMonth[j].Currency
	})

	return summary
}

func addToStatus(paid, pending, rejected *float64, status string, amount float64) {
	switch status {
	case "paid":
		*paid += amount
	case "pending":
		*pending += amount
	case "rejected":
		*rejected += amount
	}
}

func roundFinanceTotal(item *models.PensionFinanceTotal) {
	item.Total = round2(item.Total)
	item.Paid = round2(item.Paid)
	item.Pending = round2(item.Pending)
	item.Rejected = round2(item.Rejected)
}

func roundFinanceCategory(item *models.PensionFinanceCategory) {
	item.Total = round2(item.Total)
	item.Paid = round2(item.Paid)
	item.Pending = round2(item.Pending)
	item.Rejected = round2(item.Rejected)
}

func roundFinanceChild(item *models.PensionFinanceChild) {
	item.Total = round2(item.Total)
	item.Paid = round2(item.Paid)
	item.Pending = round2(item.Pending)
	item.Rejected = round2(item.Rejected)
}

func roundFinanceMonth(item *models.PensionFinanceMonth) {
	item.Total = round2(item.Total)
	item.Paid = round2(item.Paid)
	item.Pending = round2(item.Pending)
	item.Rejected = round2(item.Rejected)
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}
