package entities

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// ServicesCreateInput es la entrada de services_create.
type ServicesCreateInput struct {
	Name            string             `json:"name" jsonschema:"Nombre del servicio (obligatorio)"`
	Scope           string             `json:"scope,omitempty" jsonschema:"Destino: home (default) o auto"`
	Home            string             `json:"home,omitempty" jsonschema:"Nombre del hogar (uno de home o home_id; solo scope=home)"`
	HomeID          *int64             `json:"home_id,omitempty" jsonschema:"ID del hogar (uno de home o home_id; solo scope=home)"`
	Auto            string             `json:"auto,omitempty" jsonschema:"Placa o Marca Modelo del auto (uno de auto o auto_id; solo scope=auto)"`
	AutoID          *int64             `json:"auto_id,omitempty" jsonschema:"ID del auto (uno de auto o auto_id; solo scope=auto)"`
	Currency        string             `json:"currency,omitempty" jsonschema:"Código o nombre de la moneda (uno de currency o currency_id)"`
	CurrencyID      *int64             `json:"currency_id,omitempty" jsonschema:"ID de la moneda (uno de currency o currency_id)"`
	Institution     string             `json:"institution,omitempty" jsonschema:"Nombre de la institución (opcional)"`
	InstitutionID   *int64             `json:"institution_id,omitempty" jsonschema:"ID de la institución (opcional; gana sobre institution)"`
	Frequency       string             `json:"frequency,omitempty" jsonschema:"monthly (default) o yearly"`
	SuggestedAmount *float64           `json:"suggested_amount,omitempty" jsonschema:"Monto sugerido; default 0"`
	IconKey         string             `json:"icon_key,omitempty" jsonschema:"Clave de ícono; default other"`
	BillingType     string             `json:"billing_type,omitempty" jsonschema:"fixed o variable (default)"`
	BillingDay      *int               `json:"billing_day,omitempty" jsonschema:"Día de facturación 1..31 (opcional)"`
	Active          *bool              `json:"active,omitempty" jsonschema:"Activo; default true. Con true se genera la factura del período actual"`
	AutoGenerate    bool               `json:"auto_generate,omitempty" jsonschema:"Generación automática (default false)"`
	IsRecurring     bool               `json:"is_recurring,omitempty" jsonschema:"Recurrente (default false)"`
	StartDate       *string            `json:"start_date,omitempty" jsonschema:"Fecha de inicio YYYY-MM-DD (opcional)"`
	EndDate         *string            `json:"end_date,omitempty" jsonschema:"Fecha de fin YYYY-MM-DD (opcional)"`
	Residential     string             `json:"residential,omitempty" jsonschema:"Residencial del que es gasto común (opcional; solo scope=home)"`
	ResidentialID   *int64             `json:"residential_id,omitempty" jsonschema:"ID del residencial (opcional; gana sobre residential)"`
	Policy          *api.ServicePolicy `json:"policy,omitempty" jsonschema:"Póliza opcional para un servicio de auto de institución aseguradora"`
}

// ServicesCreateOutput es el resultado de services_create.
type ServicesCreateOutput struct {
	api.Service
	CurrentBillGenerated bool `json:"current_bill_generated"`
}

var (
	serviceFrequencies = map[string]bool{"monthly": true, "yearly": true}
	billingTypes       = map[string]bool{"fixed": true, "variable": true}
)

func (t *Toolset) servicesCreate(ctx context.Context, _ *mcp.CallToolRequest, in ServicesCreateInput) (*mcp.CallToolResult, any, error) {
	if result, output, err := t.checkWrites(); result != nil {
		return result, output, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return toolkit.ToolError("invalid_request", "name es obligatorio.", "")
	}

	scope := strings.ToLower(strings.TrimSpace(in.Scope))
	if scope == "" {
		scope = "home"
	}
	if scope != "home" && scope != "auto" {
		return toolkit.ToolError("invalid_value", "scope debe ser home o auto.", "Valores válidos: home, auto.")
	}

	hasHomeID := in.HomeID != nil && *in.HomeID > 0
	hasHomeName := strings.TrimSpace(in.Home) != ""
	hasAutoID := in.AutoID != nil && *in.AutoID > 0
	hasAutoName := strings.TrimSpace(in.Auto) != ""
	if scope == "home" {
		if hasHomeID == hasHomeName {
			return toolkit.ToolError("invalid_request", "Indicá exactamente uno: home o home_id.", "")
		}
		if hasAutoID || hasAutoName {
			return toolkit.ToolError("invalid_request", "scope=home no admite auto ni auto_id.", "")
		}
	} else {
		if hasAutoID == hasAutoName {
			return toolkit.ToolError("invalid_request", "Indicá exactamente uno: auto o auto_id.", "")
		}
		if hasHomeID || hasHomeName {
			return toolkit.ToolError("invalid_request", "scope=auto no admite home ni home_id.", "")
		}
	}
	if scope == "home" && in.Policy != nil {
		return toolkit.ToolError("invalid_request", "policy solo aplica a scope=auto.", "")
	}
	hasCurrencyID := in.CurrencyID != nil && *in.CurrencyID > 0
	hasCurrencyName := strings.TrimSpace(in.Currency) != ""
	if hasCurrencyID == hasCurrencyName {
		return toolkit.ToolError("invalid_request", "Indicá exactamente uno: currency o currency_id.", "")
	}

	frequency := strings.ToLower(strings.TrimSpace(in.Frequency))
	if frequency == "" {
		frequency = "monthly"
	}
	if !serviceFrequencies[frequency] {
		return toolkit.ToolError("invalid_value", "frequency debe ser monthly o yearly.",
			"Valores válidos: monthly, yearly.")
	}
	billingType := strings.ToLower(strings.TrimSpace(in.BillingType))
	if billingType == "" {
		billingType = "variable"
	}
	if !billingTypes[billingType] {
		return toolkit.ToolError("invalid_value", "billing_type debe ser fixed o variable.",
			"Valores válidos: fixed, variable.")
	}
	if in.BillingDay != nil && (*in.BillingDay < 1 || *in.BillingDay > 31) {
		return toolkit.ToolError("invalid_value", "billing_day debe estar entre 1 y 31.", "")
	}
	amount := 0.0
	if in.SuggestedAmount != nil {
		amount = *in.SuggestedAmount
	}
	if amount < 0 {
		return toolkit.ToolError("invalid_value", "suggested_amount no puede ser negativo.", "")
	}
	if err := validateDate("start_date", in.StartDate); err != nil {
		return toolkit.ToolError("invalid_value", err.Error(), "Formato: YYYY-MM-DD.")
	}
	if err := validateDate("end_date", in.EndDate); err != nil {
		return toolkit.ToolError("invalid_value", err.Error(), "Formato: YYYY-MM-DD.")
	}
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	iconKey := strings.TrimSpace(in.IconKey)
	if iconKey == "" {
		iconKey = "other"
	}

	var home *api.Home
	var auto *api.Auto
	var err error
	if scope == "home" {
		home, err = t.resolveHome(ctx, in.HomeID, in.Home)
		if err != nil {
			return toResult(err)
		}
	} else {
		auto, err = t.resolveAuto(ctx, in.AutoID, in.Auto)
		if err != nil {
			return toResult(err)
		}
	}
	currency, err := t.resolveCurrency(ctx, in.CurrencyID, in.Currency)
	if err != nil {
		return toResult(err)
	}
	var residentialID *int64
	if scope == "home" && (in.ResidentialID != nil || strings.TrimSpace(in.Residential) != "") {
		residential, err := t.resolveResidential(ctx, in.ResidentialID, in.Residential)
		if err != nil {
			return toResult(err)
		}
		residentialID = &residential.ID
	}
	var institution *api.Institution
	if in.InstitutionID != nil {
		institution, err = t.resolveInstitution(ctx, in.InstitutionID, "")
		if err != nil {
			return toResult(err)
		}
	} else if strings.TrimSpace(in.Institution) != "" {
		institution, err = t.resolveInstitution(ctx, nil, in.Institution)
		if err != nil {
			return toResult(err)
		}
	}

	services, err := t.client.ListServices(ctx, nil)
	if err != nil {
		return toolkit.APIError(err)
	}
	var existing *api.Service
	for i := range services {
		candidate := &services[i]
		if !sameName(candidate.Name, name) || candidate.Scope != scope {
			continue
		}
		if scope == "home" {
			if candidate.HomeID != nil && *candidate.HomeID == home.ID {
				existing = candidate
				break
			}
			continue
		}
		if candidate.AutoID != nil && *candidate.AutoID == auto.ID {
			existing = candidate
			break
		}
	}
	if existing != nil {
		destination := fmt.Sprintf("auto_id=%d", auto.ID)
		if scope == "home" {
			destination = fmt.Sprintf("home_id=%d", home.ID)
		}
		return toolkit.ToolError("already_exists", "Ya existe un servicio con ese nombre en el destino.",
			fmt.Sprintf("Usá el existente: id=%d, name=%q, scope=%s, %s", existing.ID, existing.Name, scope, destination))
	}

	req := api.ServiceCreateRequest{
		Scope:           scope,
		HomeID:          nil,
		AutoID:          nil,
		Name:            name,
		CurrencyID:      currency.ID,
		Frequency:       frequency,
		SuggestedAmount: amount,
		Active:          active,
		IconKey:         iconKey,
		BillingType:     billingType,
		BillingDay:      in.BillingDay,
		AutoGenerate:    in.AutoGenerate,
		IsRecurring:     in.IsRecurring,
		StartDate:       trimPtr(in.StartDate),
		EndDate:         trimPtr(in.EndDate),
		ResidentialID:   residentialID,
	}
	if scope == "home" {
		req.HomeID = &home.ID
	} else {
		req.AutoID = &auto.ID
		if in.Policy != nil {
			policy := *in.Policy
			policy.CoverageType = strings.TrimSpace(policy.CoverageType)
			if policy.CoverageType == "" {
				policy.CoverageType = "daños_a_terceros"
			}
			if policy.CoverageType != "daños_a_terceros" && policy.CoverageType != "full_cover" {
				return toolkit.ToolError("invalid_value", "coverage_type debe ser daños_a_terceros o full_cover.",
					"Valores válidos: daños_a_terceros, full_cover.")
			}
			policy.PolicyNumber = strings.TrimSpace(policy.PolicyNumber)
			policy.InsurerNumber = strings.TrimSpace(policy.InsurerNumber)
			req.Policy = &policy
		}
	}
	if institution != nil {
		req.InstitutionID = &institution.ID
		req.Institution = institution.Name
	}

	created, err := t.client.CreateService(ctx, req)
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(ServicesCreateOutput{
		Service:              *created,
		CurrentBillGenerated: created.Active,
	})
}

// ServicesUpdateInput es la entrada de services_update. Los campos omitidos
// conservan el valor actual; el destino se resuelve según scope.
type ServicesUpdateInput struct {
	ServiceID          int64              `json:"service_id" jsonschema:"ID del servicio (obligatorio)"`
	Scope              *string            `json:"scope,omitempty" jsonschema:"Nuevo destino: home o auto (opcional)"`
	Home               *string            `json:"home,omitempty" jsonschema:"Nombre del hogar (uno de home o home_id)"`
	HomeID             *int64             `json:"home_id,omitempty" jsonschema:"ID del hogar (uno de home o home_id)"`
	Auto               *string            `json:"auto,omitempty" jsonschema:"Placa o Marca Modelo del auto (uno de auto o auto_id)"`
	AutoID             *int64             `json:"auto_id,omitempty" jsonschema:"ID del auto (uno de auto o auto_id)"`
	Name               *string            `json:"name,omitempty" jsonschema:"Nombre del servicio"`
	Currency           *string            `json:"currency,omitempty" jsonschema:"Código o nombre de la moneda (uno de currency o currency_id)"`
	CurrencyID         *int64             `json:"currency_id,omitempty" jsonschema:"ID de la moneda (uno de currency o currency_id)"`
	Institution        *string            `json:"institution,omitempty" jsonschema:"Nombre de la institución"`
	InstitutionID      *int64             `json:"institution_id,omitempty" jsonschema:"ID de la institución"`
	Frequency          *string            `json:"frequency,omitempty" jsonschema:"monthly o yearly"`
	SuggestedAmount    *float64           `json:"suggested_amount,omitempty" jsonschema:"Monto sugerido"`
	IconKey            *string            `json:"icon_key,omitempty" jsonschema:"Clave de ícono"`
	BillingType        *string            `json:"billing_type,omitempty" jsonschema:"fixed o variable"`
	BillingDay         *int               `json:"billing_day,omitempty" jsonschema:"Día de facturación 1..31"`
	Active             *bool              `json:"active,omitempty" jsonschema:"Activo"`
	AutoGenerate       *bool              `json:"auto_generate,omitempty" jsonschema:"Generación automática"`
	IsRecurring        *bool              `json:"is_recurring,omitempty" jsonschema:"Recurrente"`
	StartDate          *string            `json:"start_date,omitempty" jsonschema:"Fecha de inicio YYYY-MM-DD"`
	EndDate            *string            `json:"end_date,omitempty" jsonschema:"Fecha de fin YYYY-MM-DD"`
	Residential        *string            `json:"residential,omitempty" jsonschema:"Nombre del residencial (opcional; solo scope=home)"`
	ResidentialID      *int64             `json:"residential_id,omitempty" jsonschema:"ID del residencial (opcional; gana sobre residential)"`
	ClearResidential   bool               `json:"clear_residential,omitempty" jsonschema:"Si es true quita la etiqueta de residencial"`
	Policy             *api.ServicePolicy `json:"policy,omitempty" jsonschema:"Póliza opcional para un servicio de auto"`
	ConfirmScopeChange bool               `json:"confirm_scope_change,omitempty" jsonschema:"Confirmar el cambio de ámbito con facturas existentes"`
}

func (t *Toolset) servicesUpdate(ctx context.Context, _ *mcp.CallToolRequest, in ServicesUpdateInput) (*mcp.CallToolResult, any, error) {
	if result, output, err := t.checkWrites(); result != nil {
		return result, output, err
	}
	if in.ServiceID <= 0 {
		return toolkit.ToolError("invalid_request", "service_id es obligatorio.", "")
	}
	current, err := t.client.GetService(ctx, in.ServiceID)
	if err != nil {
		return toolkit.APIError(err)
	}
	if current == nil {
		return toolkit.ToolError("not_found", "El servicio no existe.", "")
	}

	scope := current.Scope
	if in.Scope != nil {
		scope = strings.ToLower(strings.TrimSpace(*in.Scope))
		if scope != "home" && scope != "auto" {
			return toolkit.ToolError("invalid_value", "scope debe ser home o auto.", "Valores válidos: home, auto.")
		}
	}

	var homeID, autoID *int64
	if scope == "home" {
		if in.HomeID != nil && *in.HomeID > 0 {
			homeID = in.HomeID
		} else if in.Home != nil && strings.TrimSpace(*in.Home) != "" {
			home, err := t.resolveHome(ctx, nil, *in.Home)
			if err != nil {
				return toResult(err)
			}
			homeID = &home.ID
		} else if current.HomeID != nil {
			value := *current.HomeID
			homeID = &value
		} else {
			return toolkit.ToolError("invalid_request", "scope=home requiere home o home_id.", "")
		}
	} else {
		if in.AutoID != nil && *in.AutoID > 0 {
			autoID = in.AutoID
		} else if in.Auto != nil && strings.TrimSpace(*in.Auto) != "" {
			auto, err := t.resolveAuto(ctx, nil, *in.Auto)
			if err != nil {
				return toResult(err)
			}
			autoID = &auto.ID
		} else if current.AutoID != nil {
			value := *current.AutoID
			autoID = &value
		} else {
			return toolkit.ToolError("invalid_request", "scope=auto requiere auto o auto_id.", "")
		}
	}

	currencyID := current.CurrencyID
	if in.CurrencyID != nil && *in.CurrencyID > 0 {
		currencyID = *in.CurrencyID
	} else if in.Currency != nil && strings.TrimSpace(*in.Currency) != "" {
		currency, err := t.resolveCurrency(ctx, nil, *in.Currency)
		if err != nil {
			return toResult(err)
		}
		currencyID = currency.ID
	}

	residentialID := current.ResidentialID
	if in.ClearResidential || scope != "home" {
		residentialID = nil
	} else if in.ResidentialID != nil || (in.Residential != nil && strings.TrimSpace(*in.Residential) != "") {
		residential, err := t.resolveResidential(ctx, in.ResidentialID, derefOrEmpty(in.Residential))
		if err != nil {
			return toResult(err)
		}
		residentialID = &residential.ID
	}

	req := api.ServiceCreateRequest{
		Scope:           scope,
		HomeID:          homeID,
		AutoID:          autoID,
		ResidentialID:   residentialID,
		Name:            current.Name,
		Institution:     current.Institution,
		InstitutionID:   current.InstitutionID,
		CurrencyID:      currencyID,
		Frequency:       current.Frequency,
		SuggestedAmount: current.SuggestedAmount,
		Active:          current.Active,
		IconKey:         current.IconKey,
		BillingType:     current.BillingType,
		BillingDay:      current.BillingDay,
		AutoGenerate:    current.AutoGenerate,
		IsRecurring:     current.IsRecurring,
		StartDate:       current.StartDate,
		EndDate:         current.EndDate,
		Policy:          nil,
	}
	if in.Name != nil {
		req.Name = strings.TrimSpace(*in.Name)
		if req.Name == "" {
			return toolkit.ToolError("invalid_request", "name no puede quedar vacío.", "")
		}
	}
	if in.InstitutionID != nil {
		institution, err := t.resolveInstitution(ctx, in.InstitutionID, "")
		if err != nil {
			return toResult(err)
		}
		req.InstitutionID = &institution.ID
		req.Institution = institution.Name
	} else if in.Institution != nil {
		institution, err := t.resolveInstitution(ctx, nil, *in.Institution)
		if err != nil {
			return toResult(err)
		}
		req.InstitutionID = &institution.ID
		req.Institution = institution.Name
	}
	if in.Frequency != nil {
		req.Frequency = strings.ToLower(strings.TrimSpace(*in.Frequency))
	}
	if in.SuggestedAmount != nil {
		if *in.SuggestedAmount < 0 {
			return toolkit.ToolError("invalid_value", "suggested_amount no puede ser negativo.", "")
		}
		req.SuggestedAmount = *in.SuggestedAmount
	}
	if in.IconKey != nil {
		req.IconKey = strings.TrimSpace(*in.IconKey)
	}
	if in.BillingType != nil {
		req.BillingType = strings.ToLower(strings.TrimSpace(*in.BillingType))
	}
	if in.BillingDay != nil {
		if *in.BillingDay < 1 || *in.BillingDay > 31 {
			return toolkit.ToolError("invalid_value", "billing_day debe estar entre 1 y 31.", "")
		}
		req.BillingDay = in.BillingDay
	}
	if in.Active != nil {
		req.Active = *in.Active
	}
	if in.AutoGenerate != nil {
		req.AutoGenerate = *in.AutoGenerate
	}
	if in.IsRecurring != nil {
		req.IsRecurring = *in.IsRecurring
	}
	if in.StartDate != nil {
		if err := validateDate("start_date", in.StartDate); err != nil {
			return toolkit.ToolError("invalid_value", err.Error(), "Formato: YYYY-MM-DD.")
		}
		req.StartDate = trimPtr(in.StartDate)
	}
	if in.EndDate != nil {
		if err := validateDate("end_date", in.EndDate); err != nil {
			return toolkit.ToolError("invalid_value", err.Error(), "Formato: YYYY-MM-DD.")
		}
		req.EndDate = trimPtr(in.EndDate)
	}
	if in.Policy != nil {
		if scope != "auto" {
			return toolkit.ToolError("invalid_request", "policy solo aplica a scope=auto.", "")
		}
		policy := *in.Policy
		policy.CoverageType = strings.TrimSpace(policy.CoverageType)
		if policy.CoverageType == "" {
			policy.CoverageType = "daños_a_terceros"
		}
		if policy.CoverageType != "daños_a_terceros" && policy.CoverageType != "full_cover" {
			return toolkit.ToolError("invalid_value", "coverage_type debe ser daños_a_terceros o full_cover.",
				"Valores válidos: daños_a_terceros, full_cover.")
		}
		req.Policy = &policy
	}
	if in.ConfirmScopeChange {
		req.ConfirmScopeChange = true
	}

	updater, ok := t.client.(interface {
		UpdateService(context.Context, int64, api.ServiceCreateRequest) (*api.Service, error)
	})
	if !ok {
		return toolkit.ToolError("unsupported", "El cliente MCP no soporta editar servicios.", "")
	}
	updated, err := updater.UpdateService(ctx, in.ServiceID, req)
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(updated)
}

// ServicesDeleteInput es la entrada de services_delete.
type ServicesDeleteInput struct {
	ServiceID int64 `json:"service_id" jsonschema:"ID del servicio (obligatorio)"`
	DryRun    *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) servicesDelete(ctx context.Context, _ *mcp.CallToolRequest, in ServicesDeleteInput) (*mcp.CallToolResult, any, error) {
	if in.ServiceID <= 0 {
		return toolkit.ToolError("invalid_request", "service_id es obligatorio.", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	current, err := t.client.GetService(ctx, in.ServiceID)
	if err != nil {
		return toolkit.APIError(err)
	}
	if current == nil {
		return toolkit.ToolError("not_found", "El servicio no existe.", "")
	}
	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"service": current,
		})
	}
	deleter, ok := t.client.(interface {
		DeleteService(context.Context, int64) error
	})
	if !ok {
		return toolkit.ToolError("unsupported", "El cliente MCP no soporta eliminar servicios.", "")
	}
	if err := deleter.DeleteService(ctx, in.ServiceID); err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{
		"status":     "deleted",
		"dry_run":    false,
		"service_id": in.ServiceID,
	})
}

func (t *Toolset) writeMode(dryRun *bool) (bool, *mcp.CallToolResult, any) {
	preview := dryRun == nil || *dryRun
	if preview {
		return true, nil, nil
	}
	if result, output, _ := t.checkWrites(); result != nil {
		return false, result, output
	}
	return false, nil, nil
}

func validateDate(field string, raw *string) error {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	value := strings.TrimSpace(*raw)
	if _, err := time.Parse("2006-01-02", value); err != nil {
		return fmt.Errorf("%s debe tener formato YYYY-MM-DD", field)
	}
	return nil
}

func trimPtr(raw *string) *string {
	if raw == nil {
		return nil
	}
	value := strings.TrimSpace(*raw)
	if value == "" {
		return nil
	}
	return &value
}

func derefOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
