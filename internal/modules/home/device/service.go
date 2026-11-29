package device

import (
	"context"
	"errors"
	"net"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultProtocol = "manual"
	defaultIcon     = "other"
	maxTypeNameLen  = 80
	maxIconLen      = 40
	maxQueryLen     = 120
)

var (
	macPattern      = regexp.MustCompile(`^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$`)
	hostnamePattern = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]{0,118}[a-zA-Z0-9])?$`)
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

// SetClock permite fijar el reloj en tests.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// ListTypes devuelve el catálogo de tipos para el dropdown.
func (s *Service) ListTypes(ctx context.Context) ([]DeviceType, error) {
	return s.storage.ListTypes(ctx)
}

// CreateType crea un tipo propio con slug normalizado y único.
func (s *Service) CreateType(ctx context.Context, input TypeInput) (*DeviceType, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > maxTypeNameLen {
		return nil, invalid("invalid_request", "El nombre del tipo es obligatorio y debe tener hasta 80 caracteres")
	}
	icon := strings.TrimSpace(input.Icon)
	if icon == "" {
		icon = defaultIcon
	}
	if utf8.RuneCountInString(icon) > maxIconLen {
		return nil, invalid("invalid_request", "El ícono del tipo no es válido")
	}
	slug := slugify(name)
	if slug == "" {
		return nil, invalid("invalid_request", "El nombre del tipo no permite generar un identificador")
	}
	exists, err := s.storage.TypeSlugExists(ctx, slug)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, conflict("type_exists", "Ya existe un tipo de dispositivo con ese nombre")
	}
	item, err := s.storage.CreateType(ctx, slug, name, icon)
	if err != nil {
		if errors.Is(err, ErrTypeExists) {
			return nil, conflict("type_exists", "Ya existe un tipo de dispositivo con ese nombre")
		}
		return nil, err
	}
	return item, nil
}

// List devuelve los dispositivos de una vivienda con sus contadores.
func (s *Service) List(ctx context.Context, homeID int64, filter Filter) (*List, error) {
	if err := s.requireHome(ctx, homeID); err != nil {
		return nil, err
	}
	filter.Status = strings.TrimSpace(filter.Status)
	if filter.Status != "" && !contains(Statuses, filter.Status) {
		return nil, invalid("invalid_status", "El estado del dispositivo no es válido")
	}
	if filter.TypeID < 0 {
		return nil, invalid("invalid_request", "El tipo de dispositivo no es válido")
	}
	filter.Query = normalizeQuery(filter.Query)
	if filter.TypeID > 0 {
		deviceType, err := s.storage.GetType(ctx, filter.TypeID)
		if err != nil {
			return nil, err
		}
		if deviceType == nil {
			return nil, invalid("invalid_type", "El tipo de dispositivo no existe")
		}
	}
	if filter.Limit <= 0 || filter.Limit > MaxListItems {
		filter.Limit = MaxListItems
	}
	items, err := s.storage.List(ctx, homeID, filter)
	if err != nil {
		return nil, err
	}
	total, active, archived, err := s.storage.Counts(ctx, homeID)
	if err != nil {
		return nil, err
	}
	return &List{Items: items, Total: total, ActiveCount: active, ArchivedCount: archived}, nil
}

// Get devuelve el detalle de un dispositivo de la vivienda.
func (s *Service) Get(ctx context.Context, homeID, id int64) (*Device, error) {
	if err := s.requireHome(ctx, homeID); err != nil {
		return nil, err
	}
	item, err := s.storage.Get(ctx, homeID, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrDeviceNotFound
	}
	return item, nil
}

// Create registra un dispositivo activo con atributos y capabilities.
func (s *Service) Create(ctx context.Context, homeID int64, input Input) (*Device, error) {
	if err := s.requireHome(ctx, homeID); err != nil {
		return nil, err
	}
	if err := s.prepare(&input); err != nil {
		return nil, err
	}
	if err := s.requireType(ctx, input.TypeID); err != nil {
		return nil, err
	}
	nameNormalized := normalizeName(input.Name)
	if err := s.ensureUnique(ctx, homeID, 0, nameNormalized, input.SerialNumber, input.MAC); err != nil {
		return nil, err
	}
	id, err := s.storage.Create(ctx, homeID, input, nameNormalized)
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, homeID, id)
}

// Update edita todos los campos y reemplaza atributos y capabilities.
func (s *Service) Update(ctx context.Context, homeID, id int64, input Input) (*Device, error) {
	current, err := s.Get(ctx, homeID, id)
	if err != nil {
		return nil, err
	}
	if err := s.prepare(&input); err != nil {
		return nil, err
	}
	if err := s.requireType(ctx, input.TypeID); err != nil {
		return nil, err
	}
	nameNormalized := normalizeName(input.Name)
	if current.Status == StatusActive {
		if err := s.ensureUnique(ctx, homeID, id, nameNormalized, input.SerialNumber, input.MAC); err != nil {
			return nil, err
		}
	}
	found, err := s.storage.Update(ctx, homeID, id, input, nameNormalized)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrDeviceNotFound
	}
	return s.Get(ctx, homeID, id)
}

// SetStatus archiva o restaura un dispositivo validando la unicidad al restaurar.
func (s *Service) SetStatus(ctx context.Context, homeID, id int64, input StatusInput) (*Device, error) {
	status := strings.TrimSpace(input.Status)
	if !contains(Statuses, status) {
		return nil, invalid("invalid_status", "El estado del dispositivo no es válido")
	}
	current, err := s.Get(ctx, homeID, id)
	if err != nil {
		return nil, err
	}
	if current.Status == status {
		return current, nil
	}
	if status == StatusActive {
		if err := s.ensureUnique(ctx, homeID, id, normalizeName(current.Name), current.SerialNumber, current.MAC); err != nil {
			return nil, err
		}
	}
	found, err := s.storage.SetStatus(ctx, homeID, id, status)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrDeviceNotFound
	}
	return s.Get(ctx, homeID, id)
}

// Delete borra un dispositivo y sus hijos por cascada.
func (s *Service) Delete(ctx context.Context, homeID, id int64) error {
	if _, err := s.Get(ctx, homeID, id); err != nil {
		return err
	}
	found, err := s.storage.Delete(ctx, homeID, id)
	if err != nil {
		return err
	}
	if !found {
		return ErrDeviceNotFound
	}
	return nil
}

func (s *Service) requireHome(ctx context.Context, homeID int64) error {
	if homeID <= 0 {
		return ErrHomeNotFound
	}
	exists, err := s.storage.HomeExists(ctx, homeID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrHomeNotFound
	}
	return nil
}

func (s *Service) requireType(ctx context.Context, typeID int64) error {
	if typeID <= 0 {
		return invalid("invalid_type", "Elegí un tipo de dispositivo")
	}
	item, err := s.storage.GetType(ctx, typeID)
	if err != nil {
		return err
	}
	if item == nil {
		return invalid("invalid_type", "El tipo de dispositivo no existe")
	}
	return nil
}

func (s *Service) ensureUnique(ctx context.Context, homeID, excludeID int64, nameNormalized, serial, mac string) error {
	code, err := s.storage.ActiveConflict(ctx, homeID, excludeID, nameNormalized, serial, mac)
	if err != nil {
		return err
	}
	if code != "" {
		return conflict(code, conflictMessage(code))
	}
	return nil
}

func (s *Service) prepare(input *Input) error {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > MaxNameLen {
		return invalid("invalid_request", "El nombre es obligatorio y debe tener hasta 120 caracteres")
	}
	input.Brand = strings.TrimSpace(input.Brand)
	input.Model = strings.TrimSpace(input.Model)
	input.Location = strings.TrimSpace(input.Location)
	input.Notes = strings.TrimSpace(input.Notes)
	input.SerialNumber = strings.TrimSpace(input.SerialNumber)
	input.Host = strings.TrimSpace(input.Host)
	input.MAC = strings.ToUpper(strings.TrimSpace(input.MAC))
	input.IntegrationRef = strings.TrimSpace(input.IntegrationRef)
	input.Protocol = strings.ToLower(strings.TrimSpace(input.Protocol))
	if input.Protocol == "" {
		input.Protocol = defaultProtocol
	}

	if utf8.RuneCountInString(input.Brand) > MaxBrandLen {
		return invalid("invalid_request", "La marca debe tener hasta 80 caracteres")
	}
	if utf8.RuneCountInString(input.Model) > MaxModelLen {
		return invalid("invalid_request", "El modelo debe tener hasta 80 caracteres")
	}
	if utf8.RuneCountInString(input.Location) > MaxLocationLen {
		return invalid("invalid_request", "La ubicación debe tener hasta 80 caracteres")
	}
	if utf8.RuneCountInString(input.Notes) > MaxNotesLen {
		return invalid("invalid_request", "Las notas deben tener hasta 1000 caracteres")
	}
	for _, value := range []string{input.SerialNumber, input.Host, input.MAC, input.IntegrationRef} {
		if utf8.RuneCountInString(value) > MaxBindingLen {
			return invalid("invalid_request", "Los datos de integración deben tener hasta 120 caracteres")
		}
	}
	if input.Year != nil {
		maxYear := s.now().Year() + 1
		if *input.Year < MinYear || *input.Year > maxYear {
			return invalid("invalid_year", "El año debe estar entre 1900 y el año actual + 1")
		}
	}
	if input.MAC != "" && !macPattern.MatchString(input.MAC) {
		return invalid("invalid_mac", "La MAC debe tener el formato 02:00:00:00:00:01")
	}
	if input.Host != "" && !validHost(input.Host) {
		return invalid("invalid_host", "El host debe ser una IPv4 o un nombre de host válido")
	}
	if !contains(Protocols, input.Protocol) {
		return invalid("invalid_request", "El protocolo no es válido")
	}
	if err := prepareAttributes(input); err != nil {
		return err
	}
	return prepareCapabilities(input)
}

func prepareAttributes(input *Input) error {
	attributes := make([]AttributeInput, 0, len(input.Attributes))
	for _, attribute := range input.Attributes {
		label := strings.TrimSpace(attribute.Label)
		value := strings.TrimSpace(attribute.Value)
		unit := strings.TrimSpace(attribute.Unit)
		if label == "" && value == "" && unit == "" {
			continue
		}
		if label == "" {
			return invalid("invalid_request", "Cada dato técnico necesita una etiqueta")
		}
		if utf8.RuneCountInString(label) > MaxAttributeLabel {
			return invalid("invalid_request", "La etiqueta del dato técnico debe tener hasta 60 caracteres")
		}
		if utf8.RuneCountInString(value) > MaxAttributeValue {
			return invalid("invalid_request", "El valor del dato técnico debe tener hasta 200 caracteres")
		}
		if utf8.RuneCountInString(unit) > MaxAttributeUnit {
			return invalid("invalid_request", "La unidad del dato técnico debe tener hasta 20 caracteres")
		}
		attributes = append(attributes, AttributeInput{Label: label, Value: value, Unit: unit})
	}
	if len(attributes) > MaxAttributes {
		return invalid("too_many_attributes", "Un dispositivo admite hasta 30 datos técnicos")
	}
	input.Attributes = attributes
	return nil
}

func prepareCapabilities(input *Input) error {
	capabilities := make([]CapabilityInput, 0, len(input.Capabilities))
	seen := make(map[string]struct{}, len(input.Capabilities))
	for _, capability := range input.Capabilities {
		name := strings.TrimSpace(capability.Capability)
		source := strings.TrimSpace(capability.Source)
		if name == "" {
			return invalid("invalid_capability", "La capability no es válida")
		}
		if !contains(Capabilities, name) {
			return invalid("invalid_capability", "La capability no pertenece al vocabulario permitido")
		}
		if source == "" {
			source = SourceTemplate
		}
		if source != SourceTemplate && source != SourceManual {
			return invalid("invalid_capability", "El origen de la capability debe ser template o manual")
		}
		if _, exists := seen[name]; exists {
			return invalid("invalid_capability", "La capability está duplicada")
		}
		seen[name] = struct{}{}
		capabilities = append(capabilities, CapabilityInput{Capability: name, Source: source})
	}
	if len(capabilities) > len(Capabilities) {
		return invalid("invalid_capability", "El dispositivo tiene demasiadas capabilities")
	}
	input.Capabilities = capabilities
	return nil
}

func validHost(host string) bool {
	if ip := net.ParseIP(host); ip != nil {
		return ip.To4() != nil
	}
	return hostnamePattern.MatchString(host)
}

// normalizeName deja el nombre en minúsculas, sin acentos y con espacios
// colapsados para comparar unicidad por vivienda (REQ-004).
func normalizeName(value string) string {
	return strings.Join(strings.Fields(foldAccents(strings.ToLower(value))), " ")
}

// normalizeQuery aplica la misma normalización a la búsqueda del listado.
func normalizeQuery(value string) string {
	value = normalizeName(value)
	if utf8.RuneCountInString(value) > maxQueryLen {
		value = string([]rune(value)[:maxQueryLen])
	}
	return value
}

// slugify genera el identificador estable de un tipo propio.
func slugify(value string) string {
	value = strings.ToLower(foldAccents(value))
	var builder strings.Builder
	previousDash := false
	for _, runeValue := range value {
		switch {
		case runeValue >= 'a' && runeValue <= 'z', runeValue >= '0' && runeValue <= '9':
			builder.WriteRune(runeValue)
			previousDash = false
		default:
			if !previousDash {
				builder.WriteByte('-')
				previousDash = true
			}
		}
	}
	return strings.Trim(builder.String(), "-")
}

func foldAccents(value string) string {
	replacer := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	)
	return replacer.Replace(value)
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
