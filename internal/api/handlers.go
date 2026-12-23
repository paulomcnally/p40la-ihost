package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/modules"
	"github.com/paulomcnally/p40la-ihost/internal/services"
)

// Handler agrupa los handlers HTTP de la aplicación.
type Handler struct {
	auth                *services.AuthService
	settings            *SettingsHandlers
	systemSettings      *SystemSettingsHandlers
	alerts              *AlertsHandlers
	currency            *CurrencyHandlers
	home                *HomeHandlers
	service             *ServiceHandlers
	bill                *BillHandlers
	institution         *InstitutionHandlers
	document            *DocumentHandlers
	documentRecognition *DocumentRecognitionHandlers
	auto                *AutoHandlers
	autoService         *AutoServiceHandlers
	autoClaim           *AutoClaimHandlers
	autoClaimEvent      *AutoClaimEventHandlers
	autoMaintenance     *AutoMaintenanceHandlers
	autoInspection      *AutoInspectionHandlers
	autoAttachment      *AutoAttachmentHandlers
	autoRental          *AutoRentalHandlers
	autoFuelLog         *AutoFuelLogHandlers
	autoMileageLog      *AutoMileageLogHandlers
	photo               *PhotoHandlers
	serviceCycle        *ServiceCycleHandlers
	institutionCategory *InstitutionCategoryHandlers
	notification        *NotificationHandlers
	child               *ChildHandlers
	salary              *SalaryHandlers
	pensionCategory     *PensionCategoryHandlers
	supportRecord       *SupportRecordHandlers
	salaryPayment       *SalaryPaymentHandlers
	monthClosing        *MonthClosingHandlers
	config              *ChildSupportConfigHandlers
	pensionDashboard    *PensionDashboardHandlers
	pensionImport       *PensionImportHandlers
	pensionFinance      *PensionFinanceHandlers
	debt                *DebtHandlers
	debtInformation     *DebtInformationHandlers
	webhooks            *WebhookHandlers
	budget              *BudgetHandlers
	automation          *AutomationHandlers
	bank                *BankHandlers
	apiKeys             *services.APIKeyService
	apiKey              *APIKeyHandlers
	moduleRegistry      *modules.Registry
}

// NewHandler crea un nuevo Handler.
func NewHandler(
	auth *services.AuthService,
	settings *SettingsHandlers,
	systemSettings *SystemSettingsHandlers,
	alerts *AlertsHandlers,
	currency *CurrencyHandlers,
	home *HomeHandlers,
	service *ServiceHandlers,
	bill *BillHandlers,
	institution *InstitutionHandlers,
	document *DocumentHandlers,
	documentRecognition *DocumentRecognitionHandlers,
	auto *AutoHandlers,
	autoService *AutoServiceHandlers,
	autoMaintenance *AutoMaintenanceHandlers,
	autoInspection *AutoInspectionHandlers,
	autoAttachment *AutoAttachmentHandlers,
	serviceCycle *ServiceCycleHandlers,
	institutionCategory *InstitutionCategoryHandlers,
	notification *NotificationHandlers,
	child *ChildHandlers,
	salary *SalaryHandlers,
	pensionCategory *PensionCategoryHandlers,
	supportRecord *SupportRecordHandlers,
	salaryPayment *SalaryPaymentHandlers,
	monthClosing *MonthClosingHandlers,
	config *ChildSupportConfigHandlers,
	pensionDashboard *PensionDashboardHandlers,
	pensionImport *PensionImportHandlers,
	debt *DebtHandlers,
	debtInformation *DebtInformationHandlers,
	webhooks *WebhookHandlers,
	budget *BudgetHandlers,
	automation *AutomationHandlers,
	bank *BankHandlers,
	moduleRegistry *modules.Registry,
) *Handler {
	return &Handler{
		auth:                auth,
		settings:            settings,
		systemSettings:      systemSettings,
		alerts:              alerts,
		currency:            currency,
		home:                home,
		service:             service,
		bill:                bill,
		institution:         institution,
		document:            document,
		documentRecognition: documentRecognition,
		auto:                auto,
		autoService:         autoService,
		autoMaintenance:     autoMaintenance,
		autoInspection:      autoInspection,
		autoAttachment:      autoAttachment,
		serviceCycle:        serviceCycle,
		institutionCategory: institutionCategory,
		notification:        notification,
		child:               child,
		salary:              salary,
		pensionCategory:     pensionCategory,
		supportRecord:       supportRecord,
		salaryPayment:       salaryPayment,
		monthClosing:        monthClosing,
		config:              config,
		pensionDashboard:    pensionDashboard,
		pensionImport:       pensionImport,
		debt:                debt,
		debtInformation:     debtInformation,
		webhooks:            webhooks,
		budget:              budget,
		automation:          automation,
		bank:                bank,
		moduleRegistry:      moduleRegistry,
	}
}

type setupStatusResponse struct {
	SetupCompleted bool `json:"setup_completed"`
}

// SetupStatus responde si el sistema ya fue configurado.
// SetAutoRentalHandlers inyecta los handlers de alquileres de autos después
// de construir el Handler (SPEC-167 ampliación).
func (h *Handler) SetAutoRentalHandlers(handlers *AutoRentalHandlers) {
	h.autoRental = handlers
}

// SetAutoClaimHandlers inyecta los handlers de reclamos de seguros (SPEC-187).
func (h *Handler) SetAutoClaimHandlers(handlers *AutoClaimHandlers) {
	h.autoClaim = handlers
}

// SetAutoClaimEventHandlers inyecta los handlers de eventos de reclamos (SPEC-189).
func (h *Handler) SetAutoClaimEventHandlers(handlers *AutoClaimEventHandlers) {
	h.autoClaimEvent = handlers
}

// SetPensionFinanceHandlers inyecta el handler de finanzas de pensión (SPEC-182).
func (h *Handler) SetPensionFinanceHandlers(handlers *PensionFinanceHandlers) {
	h.pensionFinance = handlers
}

// SetAutoFuelLogHandlers inyecta los handlers de cargas de combustible (SPEC-175).
func (h *Handler) SetAutoFuelLogHandlers(handlers *AutoFuelLogHandlers) {
	h.autoFuelLog = handlers
}

// SetAutoMileageLogHandlers inyecta los handlers de registros de kilometraje (SPEC-192).
func (h *Handler) SetAutoMileageLogHandlers(handlers *AutoMileageLogHandlers) {
	h.autoMileageLog = handlers
}

// SetPhotoHandlers inyecta los handlers de fotos de autos y casas.
func (h *Handler) SetPhotoHandlers(handlers *PhotoHandlers) {
	h.photo = handlers
}

func (h *Handler) SetupStatus(w http.ResponseWriter, r *http.Request) {
	completed, err := h.auth.IsSetupComplete(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal_error", "Error al verificar estado")
		return
	}
	respondJSON(w, http.StatusOK, setupStatusResponse{SetupCompleted: completed})
}

type setupRequest struct {
	Email           string `json:"email"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
}

type authResponse struct {
	UserID int64  `json:"user_id,omitempty"`
	Email  string `json:"email"`
}

// Setup crea el primer usuario y establece la sesión.
func (h *Handler) Setup(w http.ResponseWriter, r *http.Request) {
	var req setupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}

	user, cookie, err := h.auth.CreateFirstUser(r.Context(), req.Email, req.Password, req.PasswordConfirm)
	if err != nil {
		if err.Error() == "ya existe un usuario configurado" {
			respondError(w, http.StatusConflict, "already_setup", "El sistema ya fue configurado")
			return
		}
		respondError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	setSessionCookie(w, r, cookie)
	respondJSON(w, http.StatusCreated, authResponse{UserID: user.ID, Email: user.Email})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

// Login autentica a un usuario existente.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Cuerpo JSON inválido")
		return
	}

	user, cookie, err := h.auth.Login(r.Context(), req.Email, req.Password, req.Remember)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid_credentials", "Email o contraseña incorrectos")
		return
	}

	setSessionCookie(w, r, cookie)
	respondJSON(w, http.StatusOK, authResponse{Email: user.Email})
}

// Logout cierra la sesión actual.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	setSessionCookie(w, r, h.auth.Logout())
	respondJSON(w, http.StatusOK, map[string]string{"message": "Sesión cerrada"})
}

// Me devuelve información del usuario autenticado.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Sesión no válida")
		return
	}
	respondJSON(w, http.StatusOK, authResponse{Email: user.Email})
}

// Health responde el estado del servicio.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func respondError(w http.ResponseWriter, status int, code, message string) {
	respondJSON(w, status, errorResponse{Error: code, Message: message})
}
