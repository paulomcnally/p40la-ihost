package api

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/paulomcnally/p40la-ihost/internal/services"
)

// BuildRouter configura y devuelve el enrutador principal.
func BuildRouter(handler *Handler, auth *services.AuthService, staticDir string) http.Handler {
	mux := http.NewServeMux()

	authMiddleware := SessionOrAPIKeyMiddleware(auth, handler.apiKeys)
	sessionOnlyAuth := AuthMiddleware(auth)

	// APIs públicas
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /api/setup-status", handler.SetupStatus)
	mux.HandleFunc("POST /api/setup", handler.Setup)
	mux.HandleFunc("POST /api/login", handler.Login)
	mux.HandleFunc("POST /api/logout", handler.Logout)
	mux.Handle("GET /api/me", authMiddleware(http.HandlerFunc(handler.Me)))

	// Webhooks de facturas por servicio (SPEC-069). Autenticados por api_key
	// global vía header X-Webhook-Key, no por sesión.
	webhookAuth := WebhookAuthMiddleware(handler.webhooks.webhooks)
	mux.Handle("POST /webhooks/{uuid}", webhookAuth(http.HandlerFunc(handler.webhooks.UpsertBill)))

	// Gestión de la api_key global y del uuid de webhook (autenticado por sesión)
	mux.Handle("GET /api/webhook/key", authMiddleware(http.HandlerFunc(handler.webhooks.GetWebhookKey)))
	mux.Handle("POST /api/webhook/key/regenerate", authMiddleware(http.HandlerFunc(handler.webhooks.RegenerateWebhookKey)))
	mux.Handle("POST /api/services/{id}/webhook/regenerate", authMiddleware(http.HandlerFunc(handler.webhooks.RegenerateServiceWebhookUUID)))

	// API key global del sistema (SPEC-145). Solo sesión: una key no administra keys.
	mux.Handle("GET /api/api-key", sessionOnlyAuth(http.HandlerFunc(handler.apiKey.GetAPIKey)))
	mux.Handle("POST /api/api-key/regenerate", sessionOnlyAuth(http.HandlerFunc(handler.apiKey.RegenerateAPIKey)))
	mux.Handle("DELETE /api/api-key", sessionOnlyAuth(http.HandlerFunc(handler.apiKey.RevokeAPIKey)))

	// APIs de configuraciones
	mux.Handle("GET /api/settings", authMiddleware(http.HandlerFunc(handler.settings.GetSettings)))
	mux.Handle("POST /api/settings/language", authMiddleware(http.HandlerFunc(handler.settings.SetLanguage)))

	// APIs de system settings
	mux.Handle("GET /api/system-settings", authMiddleware(http.HandlerFunc(handler.systemSettings.GetSystemSettings)))
	mux.Handle("PUT /api/system-settings", authMiddleware(http.HandlerFunc(handler.systemSettings.UpdateSystemSettings)))
	mux.Handle("POST /api/system-settings/test-email", authMiddleware(http.HandlerFunc(handler.systemSettings.TestEmail)))
	mux.Handle("POST /api/system-settings/test-voice", authMiddleware(http.HandlerFunc(handler.systemSettings.TestVoice)))
	mux.Handle("DELETE /api/system-settings/voicemonkey", authMiddleware(http.HandlerFunc(handler.systemSettings.DeleteVoiceMonkey)))
	mux.Handle("DELETE /api/system-settings/smtp", authMiddleware(http.HandlerFunc(handler.systemSettings.DeleteSMTP)))
	mux.Handle("POST /api/system-settings/email-palette/reset", authMiddleware(http.HandlerFunc(handler.systemSettings.ResetEmailPalette)))
	mux.Handle("POST /api/system-settings/preview-email", authMiddleware(http.HandlerFunc(handler.systemSettings.PreviewEmail)))

	// APIs de alertas (catálogo + toggles de canal + envío manual)
	mux.Handle("GET /api/alerts", authMiddleware(http.HandlerFunc(handler.alerts.ListAlerts)))
	mux.Handle("PUT /api/alerts/{key}", authMiddleware(http.HandlerFunc(handler.alerts.UpdateAlert)))
	mux.Handle("POST /api/alerts/send-now", authMiddleware(http.HandlerFunc(handler.alerts.SendNow)))

	// APIs de monedas
	mux.Handle("GET /api/currencies", authMiddleware(http.HandlerFunc(handler.currency.ListCurrencies)))
	mux.Handle("POST /api/currencies", authMiddleware(http.HandlerFunc(handler.currency.CreateCurrency)))
	mux.Handle("PUT /api/currencies/{id}", authMiddleware(http.HandlerFunc(handler.currency.UpdateCurrency)))
	mux.Handle("DELETE /api/currencies/{id}", authMiddleware(http.HandlerFunc(handler.currency.DeleteCurrency)))

	// APIs de hogares
	mux.Handle("GET /api/homes", authMiddleware(http.HandlerFunc(handler.home.ListHomes)))
	mux.Handle("GET /api/homes/count", authMiddleware(http.HandlerFunc(handler.home.CountHomes)))
	mux.Handle("GET /api/homes/{id}", authMiddleware(http.HandlerFunc(handler.home.GetHome)))
	mux.Handle("POST /api/homes", authMiddleware(http.HandlerFunc(handler.home.CreateHome)))
	if handler.photo != nil {
		mux.Handle("POST /api/homes/{id}/photo", authMiddleware(http.HandlerFunc(handler.photo.UploadHomePhoto)))
		mux.Handle("GET /api/homes/{id}/photo", authMiddleware(http.HandlerFunc(handler.photo.DownloadHomePhoto)))
		mux.Handle("DELETE /api/homes/{id}/photo", authMiddleware(http.HandlerFunc(handler.photo.DeleteHomePhoto)))
	}
	mux.Handle("PUT /api/homes/reorder", authMiddleware(http.HandlerFunc(handler.home.ReorderHomes)))
	mux.Handle("PUT /api/homes/{id}", authMiddleware(http.HandlerFunc(handler.home.UpdateHome)))
	mux.Handle("DELETE /api/homes/{id}", authMiddleware(http.HandlerFunc(handler.home.DeleteHome)))

	// APIs de servicios
	mux.Handle("GET /api/services", authMiddleware(http.HandlerFunc(handler.service.ListServices)))
	mux.Handle("GET /api/services/{id}", authMiddleware(http.HandlerFunc(handler.service.GetService)))
	mux.Handle("POST /api/services", authMiddleware(http.HandlerFunc(handler.service.CreateService)))
	mux.Handle("PUT /api/services/{id}", authMiddleware(http.HandlerFunc(handler.service.UpdateService)))
	mux.Handle("DELETE /api/services/{id}", authMiddleware(http.HandlerFunc(handler.service.DeleteService)))
	mux.Handle("POST /api/services/{id}/sync", authMiddleware(http.HandlerFunc(handler.service.SyncService)))
	// Contratos PDF de servicios (SPEC-123)
	mux.Handle("POST /api/services/{id}/contract", authMiddleware(http.HandlerFunc(handler.service.UploadContract)))
	mux.Handle("GET /api/services/{id}/contract", authMiddleware(http.HandlerFunc(handler.service.DownloadContract)))
	mux.Handle("DELETE /api/services/{id}/contract", authMiddleware(http.HandlerFunc(handler.service.DeleteContract)))

	// Autos asociados a un servicio (reverse lookup de pólizas, SPEC-091)
	mux.Handle("GET /api/services/{id}/autos", authMiddleware(http.HandlerFunc(handler.autoService.ListServiceAutos)))

	// Ciclos y renovación de servicios (SPEC-091)
	mux.Handle("GET /api/services/{id}/cycles", authMiddleware(http.HandlerFunc(handler.serviceCycle.ListServiceCycles)))
	mux.Handle("POST /api/services/{id}/renew", authMiddleware(http.HandlerFunc(handler.serviceCycle.RenewService)))

	// APIs de facturas
	mux.Handle("GET /api/services/{service_id}/bills", authMiddleware(http.HandlerFunc(handler.bill.ListBills)))
	// Operaciones masivas de facturas (SPEC-145)
	mux.Handle("POST /api/services/{service_id}/bills/generate", authMiddleware(http.HandlerFunc(handler.bill.GenerateBills)))
	mux.Handle("POST /api/services/{service_id}/bills/pay", authMiddleware(http.HandlerFunc(handler.bill.PayBills)))
	// Home global de Servicios (SPEC-120)
	mux.Handle("GET /api/service-bills", authMiddleware(http.HandlerFunc(handler.bill.ListServiceBillsByMonth)))
	mux.Handle("GET /api/service-bills/summary", authMiddleware(http.HandlerFunc(handler.bill.ServiceBillsSummary)))
	mux.Handle("GET /api/service-bills/projection", authMiddleware(http.HandlerFunc(handler.bill.ServiceBillsProjection)))
	mux.Handle("GET /api/bills/{id}", authMiddleware(http.HandlerFunc(handler.bill.GetBill)))
	mux.Handle("GET /api/bills/{id}/history", authMiddleware(http.HandlerFunc(handler.bill.GetBillHistory)))
	mux.Handle("POST /api/bills", authMiddleware(http.HandlerFunc(handler.bill.CreateBill)))
	mux.Handle("POST /api/bills/{id}/pay", authMiddleware(http.HandlerFunc(handler.bill.PayBill)))
	mux.Handle("PUT /api/bills/{id}", authMiddleware(http.HandlerFunc(handler.bill.UpdateBill)))
	mux.Handle("DELETE /api/bills/{id}", authMiddleware(http.HandlerFunc(handler.bill.DeleteBill)))

	// APIs de documentos
	mux.Handle("POST /api/services/{service_id}/bills/upload", authMiddleware(http.HandlerFunc(handler.document.UploadAndAnalyze)))
	mux.Handle("POST /api/services/{service_id}/bills/from-extracted", authMiddleware(http.HandlerFunc(handler.document.CreateBillFromExtracted)))

	// Reconocimiento de comprobantes bancarios a nivel proyecto (SPEC-127)
	mux.Handle("POST /api/documents/recognize", authMiddleware(http.HandlerFunc(handler.documentRecognition.Recognize)))
	mux.Handle("POST /api/documents/recognitions/{id}/confirm", authMiddleware(http.HandlerFunc(handler.documentRecognition.Confirm)))

	// APIs de automation unificada (SPEC-110)
	mux.Handle("GET /api/automation/accounts", authMiddleware(http.HandlerFunc(handler.automation.ListAccounts)))
	mux.Handle("POST /api/automation/accounts", authMiddleware(http.HandlerFunc(handler.automation.CreateAccount)))
	mux.Handle("GET /api/automation/accounts/{id}", authMiddleware(http.HandlerFunc(handler.automation.GetAccount)))
	mux.Handle("PUT /api/automation/accounts/{id}", authMiddleware(http.HandlerFunc(handler.automation.UpdateAccount)))
	mux.Handle("DELETE /api/automation/accounts/{id}", authMiddleware(http.HandlerFunc(handler.automation.DeleteAccount)))
	mux.Handle("POST /api/automation/accounts/{id}/credentials:reveal", authMiddleware(http.HandlerFunc(handler.automation.RevealCredentials)))
	mux.Handle("GET /api/automation/accounts/{id}/bills", authMiddleware(http.HandlerFunc(handler.automation.ListBills)))
	mux.Handle("POST /api/automation/accounts/{id}/bills:fetch", authMiddleware(http.HandlerFunc(handler.automation.FetchBills)))
	mux.Handle("GET /api/automation/accounts/{id}/webhook", authMiddleware(http.HandlerFunc(handler.automation.GetAccountWebhook)))
	mux.Handle("PUT /api/automation/accounts/{id}/webhook", authMiddleware(http.HandlerFunc(handler.automation.UpdateAccountWebhook)))
	mux.Handle("GET /api/automation/accounts/{id}/webhook/logs", authMiddleware(http.HandlerFunc(handler.automation.ListWebhookLogs)))
	mux.Handle("GET /api/automation/plugins", authMiddleware(http.HandlerFunc(handler.automation.ListPlugins)))
	mux.Handle("GET /api/automation/plugins/{name}/schema", authMiddleware(http.HandlerFunc(handler.automation.GetPluginSchema)))

	// APIs de instituciones
	mux.Handle("GET /api/institutions", authMiddleware(http.HandlerFunc(handler.institution.ListInstitutions)))
	mux.Handle("GET /api/institutions/{id}", authMiddleware(http.HandlerFunc(handler.institution.GetInstitution)))
	mux.Handle("POST /api/institutions", authMiddleware(http.HandlerFunc(handler.institution.CreateInstitution)))
	mux.Handle("PUT /api/institutions/{id}", authMiddleware(http.HandlerFunc(handler.institution.UpdateInstitution)))
	mux.Handle("DELETE /api/institutions/{id}", authMiddleware(http.HandlerFunc(handler.institution.DeleteInstitution)))
	mux.Handle("PUT /api/institutions/{id}/analyzers", authMiddleware(http.HandlerFunc(handler.institution.SetAnalyzers)))
	mux.Handle("GET /api/institutions/{id}/analyzers", authMiddleware(http.HandlerFunc(handler.institution.GetAnalyzers)))

	// APIs de analyzers
	mux.Handle("GET /api/analyzers", authMiddleware(http.HandlerFunc(handler.institution.ListAnalyzers)))
	mux.Handle("GET /api/services/{id}/analyzer-options", authMiddleware(http.HandlerFunc(handler.institution.GetAnalyzerOptions)))

	// APIs de autos
	mux.Handle("GET /api/autos", authMiddleware(http.HandlerFunc(handler.auto.ListAutos)))
	mux.Handle("GET /api/autos/{id}", authMiddleware(http.HandlerFunc(handler.auto.GetAuto)))
	mux.Handle("POST /api/autos", authMiddleware(http.HandlerFunc(handler.auto.CreateAuto)))
	if handler.photo != nil {
		mux.Handle("POST /api/autos/{id}/photo", authMiddleware(http.HandlerFunc(handler.photo.UploadAutoPhoto)))
		mux.Handle("GET /api/autos/{id}/photo", authMiddleware(http.HandlerFunc(handler.photo.DownloadAutoPhoto)))
		mux.Handle("DELETE /api/autos/{id}/photo", authMiddleware(http.HandlerFunc(handler.photo.DeleteAutoPhoto)))
	}
	mux.Handle("PUT /api/autos/{id}", authMiddleware(http.HandlerFunc(handler.auto.UpdateAuto)))
	mux.Handle("DELETE /api/autos/{id}", authMiddleware(http.HandlerFunc(handler.auto.DeleteAuto)))
	mux.Handle("GET /api/autos/{id}/fuel-logs", authMiddleware(http.HandlerFunc(handler.autoFuelLog.ListFuelLogs)))
	mux.Handle("POST /api/autos/{id}/fuel-logs", authMiddleware(http.HandlerFunc(handler.autoFuelLog.CreateFuelLog)))
	mux.Handle("PUT /api/autos/{id}/fuel-logs/{log_id}", authMiddleware(http.HandlerFunc(handler.autoFuelLog.UpdateFuelLog)))
	mux.Handle("DELETE /api/autos/{id}/fuel-logs/{log_id}", authMiddleware(http.HandlerFunc(handler.autoFuelLog.DeleteFuelLog)))
	mux.Handle("GET /api/autos/{id}/mileage-logs", authMiddleware(http.HandlerFunc(handler.autoMileageLog.ListMileageLogs)))
	mux.Handle("POST /api/autos/{id}/mileage-logs", authMiddleware(http.HandlerFunc(handler.autoMileageLog.CreateMileageLog)))
	mux.Handle("PUT /api/autos/{id}/mileage-logs/{log_id}", authMiddleware(http.HandlerFunc(handler.autoMileageLog.UpdateMileageLog)))
	mux.Handle("DELETE /api/autos/{id}/mileage-logs/{log_id}", authMiddleware(http.HandlerFunc(handler.autoMileageLog.DeleteMileageLog)))
	if handler.photo != nil && handler.photo.mileage != nil {
		mux.Handle("POST /api/autos/{id}/mileage-logs/{log_id}/photo", authMiddleware(http.HandlerFunc(handler.photo.UploadMileageLogPhoto)))
		mux.Handle("GET /api/autos/{id}/mileage-logs/{log_id}/photo", authMiddleware(http.HandlerFunc(handler.photo.DownloadMileageLogPhoto)))
		mux.Handle("DELETE /api/autos/{id}/mileage-logs/{log_id}/photo", authMiddleware(http.HandlerFunc(handler.photo.DeleteMileageLogPhoto)))
	}

	// APIs de mantenimientos e inspecciones mecánicas (SPEC-124)
	if handler.autoRental != nil {
		mux.Handle("GET /api/autos/finance/summary", authMiddleware(http.HandlerFunc(handler.autoRental.AutoFinanceSummary)))
		mux.Handle("GET /api/autos/{id}/finances", authMiddleware(http.HandlerFunc(handler.autoRental.AutoFinanceDetail)))
		mux.Handle("GET /api/autos/{id}/rentals", authMiddleware(http.HandlerFunc(handler.autoRental.ListAutoRentals)))
		mux.Handle("POST /api/autos/{id}/rentals", authMiddleware(http.HandlerFunc(handler.autoRental.CreateAutoRental)))
		mux.Handle("PUT /api/autos/{id}/rentals/{rental_id}", authMiddleware(http.HandlerFunc(handler.autoRental.UpdateAutoRental)))
		mux.Handle("DELETE /api/autos/{id}/rentals/{rental_id}", authMiddleware(http.HandlerFunc(handler.autoRental.DeleteAutoRental)))
	}

	mux.Handle("GET /api/autos/inspection-alerts", authMiddleware(http.HandlerFunc(handler.autoInspection.ListInspectionAlerts)))
	mux.Handle("GET /api/autos/{id}/maintenances", authMiddleware(http.HandlerFunc(handler.autoMaintenance.ListMaintenances)))
	mux.Handle("POST /api/autos/{id}/maintenances", authMiddleware(http.HandlerFunc(handler.autoMaintenance.CreateMaintenance)))
	mux.Handle("GET /api/autos/{id}/maintenances/{maintenance_id}", authMiddleware(http.HandlerFunc(handler.autoMaintenance.GetMaintenance)))
	mux.Handle("PUT /api/autos/{id}/maintenances/{maintenance_id}", authMiddleware(http.HandlerFunc(handler.autoMaintenance.UpdateMaintenance)))
	mux.Handle("DELETE /api/autos/{id}/maintenances/{maintenance_id}", authMiddleware(http.HandlerFunc(handler.autoMaintenance.DeleteMaintenance)))
	mux.Handle("POST /api/autos/{id}/maintenances/{maintenance_id}/items", authMiddleware(http.HandlerFunc(handler.autoMaintenance.CreateMaintenanceItem)))
	mux.Handle("PUT /api/autos/{id}/maintenances/{maintenance_id}/items/{item_id}", authMiddleware(http.HandlerFunc(handler.autoMaintenance.UpdateMaintenanceItem)))
	mux.Handle("DELETE /api/autos/{id}/maintenances/{maintenance_id}/items/{item_id}", authMiddleware(http.HandlerFunc(handler.autoMaintenance.DeleteMaintenanceItem)))
	mux.Handle("POST /api/autos/{id}/maintenances/{maintenance_id}/attachments", authMiddleware(http.HandlerFunc(handler.autoAttachment.UploadMaintenanceAttachment)))
	mux.Handle("GET /api/autos/{id}/maintenances/{maintenance_id}/attachments/{attachment_id}", authMiddleware(http.HandlerFunc(handler.autoAttachment.DownloadMaintenanceAttachment)))
	mux.Handle("DELETE /api/autos/{id}/maintenances/{maintenance_id}/attachments/{attachment_id}", authMiddleware(http.HandlerFunc(handler.autoAttachment.DeleteMaintenanceAttachment)))
	mux.Handle("GET /api/autos/{id}/inspections", authMiddleware(http.HandlerFunc(handler.autoInspection.ListInspections)))
	mux.Handle("POST /api/autos/{id}/inspections", authMiddleware(http.HandlerFunc(handler.autoInspection.CreateInspection)))
	mux.Handle("POST /api/autos/{id}/inspections/ignored", authMiddleware(http.HandlerFunc(handler.autoInspection.IgnoreInspection)))
	mux.Handle("GET /api/autos/{id}/inspections/{inspection_id}", authMiddleware(http.HandlerFunc(handler.autoInspection.GetInspection)))
	mux.Handle("PUT /api/autos/{id}/inspections/{inspection_id}", authMiddleware(http.HandlerFunc(handler.autoInspection.UpdateInspection)))
	mux.Handle("DELETE /api/autos/{id}/inspections/{inspection_id}", authMiddleware(http.HandlerFunc(handler.autoInspection.DeleteInspection)))
	mux.Handle("POST /api/autos/{id}/inspections/{inspection_id}/attachments", authMiddleware(http.HandlerFunc(handler.autoAttachment.UploadInspectionAttachment)))
	mux.Handle("GET /api/autos/{id}/inspections/{inspection_id}/attachments/{attachment_id}", authMiddleware(http.HandlerFunc(handler.autoAttachment.DownloadInspectionAttachment)))
	mux.Handle("DELETE /api/autos/{id}/inspections/{inspection_id}/attachments/{attachment_id}", authMiddleware(http.HandlerFunc(handler.autoAttachment.DeleteInspectionAttachment)))

	// APIs de deudas y cuotas (SPEC-054)
	mux.Handle("GET /api/debts", authMiddleware(http.HandlerFunc(handler.debt.ListDebts)))
	mux.Handle("GET /api/debts/history", authMiddleware(http.HandlerFunc(handler.debt.GetDebtHistory)))
	mux.Handle("GET /api/debts/{id}", authMiddleware(http.HandlerFunc(handler.debt.GetDebt)))
	mux.Handle("POST /api/debts", authMiddleware(http.HandlerFunc(handler.debt.CreateDebt)))
	mux.Handle("PUT /api/debts/{id}", authMiddleware(http.HandlerFunc(handler.debt.UpdateDebt)))
	mux.Handle("DELETE /api/debts/{id}", authMiddleware(http.HandlerFunc(handler.debt.DeleteDebt)))
	mux.Handle("GET /api/debts/{id}/bills", authMiddleware(http.HandlerFunc(handler.debt.ListDebtBills)))
	// Contratos PDF de deudas (SPEC-123)
	mux.Handle("POST /api/debts/{id}/contract", authMiddleware(http.HandlerFunc(handler.debt.UploadContract)))
	mux.Handle("GET /api/debts/{id}/contract", authMiddleware(http.HandlerFunc(handler.debt.DownloadContract)))
	mux.Handle("DELETE /api/debts/{id}/contract", authMiddleware(http.HandlerFunc(handler.debt.DeleteContract)))
	// Plantillas de información y forma de pago por deuda (SPEC-131)
	mux.Handle("GET /api/debt-information-templates", authMiddleware(http.HandlerFunc(handler.debtInformation.ListTemplates)))
	mux.Handle("POST /api/debt-information-templates", authMiddleware(http.HandlerFunc(handler.debtInformation.CreateTemplate)))
	mux.Handle("GET /api/debt-information-templates/tokens", authMiddleware(http.HandlerFunc(handler.debtInformation.ListTokens)))
	mux.Handle("GET /api/debt-information-templates/variables", authMiddleware(http.HandlerFunc(handler.debtInformation.ListVariables)))
	mux.Handle("GET /api/debt-information-templates/{id}", authMiddleware(http.HandlerFunc(handler.debtInformation.GetTemplate)))
	mux.Handle("PUT /api/debt-information-templates/{id}", authMiddleware(http.HandlerFunc(handler.debtInformation.UpdateTemplate)))
	mux.Handle("DELETE /api/debt-information-templates/{id}", authMiddleware(http.HandlerFunc(handler.debtInformation.DeleteTemplate)))
	mux.Handle("GET /api/debts/{id}/payment-information", authMiddleware(http.HandlerFunc(handler.debtInformation.GetDebtPaymentInformation)))
	mux.Handle("PUT /api/debts/{id}/payment-information", authMiddleware(http.HandlerFunc(handler.debtInformation.PutDebtPaymentInformation)))
	mux.Handle("DELETE /api/debts/{id}/payment-information", authMiddleware(http.HandlerFunc(handler.debtInformation.DeleteDebtPaymentInformation)))

	// APIs de bancos, cuentas y formatos de transferencia (SPEC-133)
	mux.Handle("GET /api/banks", authMiddleware(http.HandlerFunc(handler.bank.ListBanks)))
	mux.Handle("POST /api/banks", authMiddleware(http.HandlerFunc(handler.bank.CreateBank)))
	mux.Handle("GET /api/banks/{id}", authMiddleware(http.HandlerFunc(handler.bank.GetBank)))
	mux.Handle("PUT /api/banks/{id}", authMiddleware(http.HandlerFunc(handler.bank.UpdateBank)))
	mux.Handle("DELETE /api/banks/{id}", authMiddleware(http.HandlerFunc(handler.bank.DeleteBank)))
	mux.Handle("GET /api/banks/{id}/accounts", authMiddleware(http.HandlerFunc(handler.bank.ListAccounts)))
	mux.Handle("POST /api/banks/{id}/accounts", authMiddleware(http.HandlerFunc(handler.bank.CreateAccount)))
	mux.Handle("GET /api/bank-accounts/{id}", authMiddleware(http.HandlerFunc(handler.bank.GetAccount)))
	mux.Handle("PUT /api/bank-accounts/{id}", authMiddleware(http.HandlerFunc(handler.bank.UpdateAccount)))
	mux.Handle("DELETE /api/bank-accounts/{id}", authMiddleware(http.HandlerFunc(handler.bank.DeleteAccount)))
	mux.Handle("GET /api/bank-accounts/{id}/transfer-formats", authMiddleware(http.HandlerFunc(handler.bank.ListFormats)))
	mux.Handle("PUT /api/bank-accounts/{id}/transfer-formats/{kind}", authMiddleware(http.HandlerFunc(handler.bank.UpsertFormat)))
	mux.Handle("DELETE /api/bank-accounts/{id}/transfer-formats/{kind}", authMiddleware(http.HandlerFunc(handler.bank.DeleteFormat)))
	mux.Handle("GET /api/bank-transfer-variables", authMiddleware(http.HandlerFunc(handler.bank.ListVariables)))

	// Módulos namespaced (ARCH-MODULES, SPEC-137)
	mux.Handle("GET /api/modules", authMiddleware(http.HandlerFunc(handler.ListModules)))
	if handler.moduleRegistry != nil {
		handler.moduleRegistry.RegisterRoutes(mux, authMiddleware)
	}

	mux.Handle("GET /api/debt-bills", authMiddleware(http.HandlerFunc(handler.debt.ListDebtBillsByMonth)))
	mux.Handle("PUT /api/debt-bills/{id}/pay", authMiddleware(http.HandlerFunc(handler.debt.PayDebtBill)))
	mux.Handle("PUT /api/debt-bills/{id}/payment-reference", authMiddleware(http.HandlerFunc(handler.debt.UpdateDebtBillPaymentReference)))
	mux.Handle("PUT /api/debt-bills/{id}/paid-at", authMiddleware(http.HandlerFunc(handler.debt.UpdateDebtBillPaidAt)))
	mux.Handle("GET /api/debt-bills/{id}/invoice", authMiddleware(http.HandlerFunc(handler.debt.DownloadDebtInvoice)))
	mux.Handle("POST /api/debt-bills/{id}/invoice", authMiddleware(http.HandlerFunc(handler.debt.UploadDebtInvoice)))
	mux.Handle("DELETE /api/debt-bills/{id}/invoice", authMiddleware(http.HandlerFunc(handler.debt.DeleteDebtInvoice)))
	mux.Handle("GET /api/debt-bills/{id}/receipt", authMiddleware(http.HandlerFunc(handler.debt.DownloadDebtReceipt)))
	mux.Handle("POST /api/debt-bills/{id}/receipt", authMiddleware(http.HandlerFunc(handler.debt.UploadDebtReceipt)))
	mux.Handle("DELETE /api/debt-bills/{id}/receipt", authMiddleware(http.HandlerFunc(handler.debt.DeleteDebtReceipt)))

	// APIs de seguros de autos
	mux.Handle("GET /api/autos/{id}/services", authMiddleware(http.HandlerFunc(handler.autoService.ListAutoServices)))
	mux.Handle("POST /api/autos/{id}/services", authMiddleware(http.HandlerFunc(handler.autoService.CreateAutoService)))
	mux.Handle("PUT /api/autos/{id}/services/{service_id}", authMiddleware(http.HandlerFunc(handler.autoService.UpdateAutoService)))
	mux.Handle("DELETE /api/autos/{id}/services/{service_id}", authMiddleware(http.HandlerFunc(handler.autoService.DeleteAutoService)))
	mux.Handle("GET /api/autos/{id}/available-services", authMiddleware(http.HandlerFunc(handler.autoService.ListAvailableServices)))

	// APIs de reclamos de seguros de autos (SPEC-187)
	mux.Handle("GET /api/autos/{id}/claims", authMiddleware(http.HandlerFunc(handler.autoClaim.ListClaims)))
	mux.Handle("POST /api/autos/{id}/claims", authMiddleware(http.HandlerFunc(handler.autoClaim.CreateClaim)))
	mux.Handle("GET /api/autos/{id}/claims/{claim_id}", authMiddleware(http.HandlerFunc(handler.autoClaim.GetClaim)))
	mux.Handle("PUT /api/autos/{id}/claims/{claim_id}", authMiddleware(http.HandlerFunc(handler.autoClaim.UpdateClaim)))
	mux.Handle("DELETE /api/autos/{id}/claims/{claim_id}", authMiddleware(http.HandlerFunc(handler.autoClaim.DeleteClaim)))

	// Eventos y evidencia de reclamos de seguros (SPEC-189)
	if handler.autoClaimEvent != nil {
		mux.Handle("GET /api/autos/{id}/claims/{claim_id}/events", authMiddleware(http.HandlerFunc(handler.autoClaimEvent.ListEvents)))
		mux.Handle("POST /api/autos/{id}/claims/{claim_id}/events", authMiddleware(http.HandlerFunc(handler.autoClaimEvent.CreateEvent)))
		mux.Handle("GET /api/autos/{id}/claims/{claim_id}/events/{event_id}", authMiddleware(http.HandlerFunc(handler.autoClaimEvent.GetEvent)))
		mux.Handle("PUT /api/autos/{id}/claims/{claim_id}/events/{event_id}", authMiddleware(http.HandlerFunc(handler.autoClaimEvent.UpdateEvent)))
		mux.Handle("DELETE /api/autos/{id}/claims/{claim_id}/events/{event_id}", authMiddleware(http.HandlerFunc(handler.autoClaimEvent.DeleteEvent)))
		mux.Handle("GET /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments", authMiddleware(http.HandlerFunc(handler.autoClaimEvent.ListAttachments)))
		mux.Handle("POST /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments", authMiddleware(http.HandlerFunc(handler.autoClaimEvent.UploadAttachment)))
		mux.Handle("GET /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments/{attachment_id}", authMiddleware(http.HandlerFunc(handler.autoClaimEvent.DownloadAttachment)))
		mux.Handle("DELETE /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments/{attachment_id}", authMiddleware(http.HandlerFunc(handler.autoClaimEvent.DeleteAttachment)))
	}

	// APIs de categorías de instituciones
	mux.Handle("GET /api/institution-categories", authMiddleware(http.HandlerFunc(handler.institutionCategory.ListCategories)))
	mux.Handle("GET /api/institution-categories/{id}", authMiddleware(http.HandlerFunc(handler.institutionCategory.GetCategory)))
	mux.Handle("POST /api/institution-categories", authMiddleware(http.HandlerFunc(handler.institutionCategory.CreateCategory)))
	mux.Handle("PUT /api/institution-categories/{id}", authMiddleware(http.HandlerFunc(handler.institutionCategory.UpdateCategory)))
	mux.Handle("DELETE /api/institution-categories/{id}", authMiddleware(http.HandlerFunc(handler.institutionCategory.DeleteCategory)))

	// APIs de notificaciones
	mux.Handle("GET /api/notifications", authMiddleware(http.HandlerFunc(handler.notification.ListNotifications)))
	mux.Handle("GET /api/notifications/{id}", authMiddleware(http.HandlerFunc(handler.notification.GetNotification)))
	mux.Handle("POST /api/notifications", authMiddleware(http.HandlerFunc(handler.notification.CreateNotification)))
	mux.Handle("PUT /api/notifications/{id}", authMiddleware(http.HandlerFunc(handler.notification.UpdateNotification)))
	mux.Handle("DELETE /api/notifications/{id}", authMiddleware(http.HandlerFunc(handler.notification.DeleteNotification)))

	// APIs de hijos (pensión alimenticia)
	mux.Handle("GET /api/children", authMiddleware(http.HandlerFunc(handler.child.ListChildren)))
	mux.Handle("GET /api/children/{id}", authMiddleware(http.HandlerFunc(handler.child.GetChild)))
	mux.Handle("POST /api/children", authMiddleware(http.HandlerFunc(handler.child.CreateChild)))
	mux.Handle("PUT /api/children/{id}", authMiddleware(http.HandlerFunc(handler.child.UpdateChild)))
	mux.Handle("DELETE /api/children/{id}", authMiddleware(http.HandlerFunc(handler.child.DeleteChild)))

	// APIs de salarios (pensión alimenticia)
	mux.Handle("GET /api/salaries", authMiddleware(http.HandlerFunc(handler.salary.ListSalaries)))
	mux.Handle("GET /api/salaries/{id}", authMiddleware(http.HandlerFunc(handler.salary.GetSalary)))
	mux.Handle("POST /api/salaries", authMiddleware(http.HandlerFunc(handler.salary.CreateSalary)))
	mux.Handle("PUT /api/salaries/{id}", authMiddleware(http.HandlerFunc(handler.salary.UpdateSalary)))
	mux.Handle("DELETE /api/salaries/{id}", authMiddleware(http.HandlerFunc(handler.salary.DeleteSalary)))

	// APIs de categorías de pensión alimenticia
	mux.Handle("GET /api/pension-categories", authMiddleware(http.HandlerFunc(handler.pensionCategory.ListCategories)))
	mux.Handle("GET /api/pension-categories/{id}", authMiddleware(http.HandlerFunc(handler.pensionCategory.GetCategory)))
	mux.Handle("POST /api/pension-categories", authMiddleware(http.HandlerFunc(handler.pensionCategory.CreateCategory)))
	mux.Handle("PUT /api/pension-categories/{id}", authMiddleware(http.HandlerFunc(handler.pensionCategory.UpdateCategory)))
	mux.Handle("DELETE /api/pension-categories/{id}", authMiddleware(http.HandlerFunc(handler.pensionCategory.DeleteCategory)))

	// APIs de registros de manutención (SPEC-049)
	mux.Handle("GET /api/pension/records", authMiddleware(http.HandlerFunc(handler.supportRecord.ListRecords)))
	mux.Handle("GET /api/pension/records/{id}", authMiddleware(http.HandlerFunc(handler.supportRecord.GetRecord)))
	mux.Handle("POST /api/pension/records", authMiddleware(http.HandlerFunc(handler.supportRecord.CreateRecord)))
	mux.Handle("PUT /api/pension/records/{id}", authMiddleware(http.HandlerFunc(handler.supportRecord.UpdateRecord)))
	mux.Handle("DELETE /api/pension/records/{id}", authMiddleware(http.HandlerFunc(handler.supportRecord.DeleteRecord)))
	mux.Handle("POST /api/pension/records/{id}/mark-paid", authMiddleware(http.HandlerFunc(handler.supportRecord.MarkPaid)))
	mux.Handle("POST /api/pension/records/{id}/mark-pending", authMiddleware(http.HandlerFunc(handler.supportRecord.MarkPending)))
	mux.Handle("POST /api/pension/records/{id}/mark-rejected", authMiddleware(http.HandlerFunc(handler.supportRecord.MarkRejected)))
	mux.Handle("POST /api/pension/records/{id}/upload-proof", authMiddleware(http.HandlerFunc(handler.supportRecord.UploadProof)))
	mux.Handle("GET /api/pension/records/{id}/proof", authMiddleware(http.HandlerFunc(handler.supportRecord.DownloadProof)))

	// APIs de pagos de salario (SPEC-049)
	mux.Handle("GET /api/pension/salary-payments", authMiddleware(http.HandlerFunc(handler.salaryPayment.ListSalaryPayments)))
	mux.Handle("GET /api/pension/salary-payments/{id}", authMiddleware(http.HandlerFunc(handler.salaryPayment.GetSalaryPayment)))
	mux.Handle("POST /api/pension/salary-payments/{id}/mark-received", authMiddleware(http.HandlerFunc(handler.salaryPayment.MarkSalaryReceived)))
	mux.Handle("POST /api/pension/salary-payments/{id}/mark-pending", authMiddleware(http.HandlerFunc(handler.salaryPayment.MarkSalaryPending)))

	// APIs de cierre de mes (SPEC-049)
	mux.Handle("GET /api/pension/closing/{year}/{month}", authMiddleware(http.HandlerFunc(handler.monthClosing.GetClosingStatus)))
	mux.Handle("POST /api/pension/closing/{year}/{month}", authMiddleware(http.HandlerFunc(handler.monthClosing.CloseMonth)))
	mux.Handle("DELETE /api/pension/closing/{year}/{month}", authMiddleware(http.HandlerFunc(handler.monthClosing.ReopenMonth)))

	// APIs de configs de pensión (SPEC-051)
	mux.Handle("GET /api/pension/configs", authMiddleware(http.HandlerFunc(handler.config.ListConfigs)))
	mux.Handle("GET /api/pension/configs/{id}", authMiddleware(http.HandlerFunc(handler.config.GetConfig)))
	mux.Handle("POST /api/pension/configs", authMiddleware(http.HandlerFunc(handler.config.CreateConfig)))
	mux.Handle("PUT /api/pension/configs/{id}", authMiddleware(http.HandlerFunc(handler.config.UpdateConfig)))
	mux.Handle("DELETE /api/pension/configs/{id}", authMiddleware(http.HandlerFunc(handler.config.DeleteConfig)))

	// Generación mensual de pensión (SPEC-051)
	mux.Handle("POST /api/pension/generate", authMiddleware(http.HandlerFunc(handler.pensionDashboard.GenerateMonth)))

	// Finanzas de pensión: resumen agregado de solo lectura (SPEC-182)
	mux.Handle("GET /api/pension/finance/summary", authMiddleware(http.HandlerFunc(handler.pensionFinance.Summary)))

	// Importador mensual de gastos escolares y pensión (SPEC-119)
	mux.Handle("POST /api/pension/import/preview", authMiddleware(http.HandlerFunc(handler.pensionImport.Preview)))
	mux.Handle("POST /api/pension/import/confirm", authMiddleware(http.HandlerFunc(handler.pensionImport.Confirm)))
	mux.Handle("GET /api/pension/import/batches", authMiddleware(http.HandlerFunc(handler.pensionImport.ListBatches)))
	mux.Handle("GET /api/pension/import/template.csv", authMiddleware(http.HandlerFunc(handler.pensionImport.TemplateCSV)))
	mux.Handle("GET /api/pension/import/export", authMiddleware(http.HandlerFunc(handler.pensionImport.ExportCSV)))
	mux.Handle("GET /api/pension/keywords", authMiddleware(http.HandlerFunc(handler.pensionImport.ListKeywords)))
	mux.Handle("POST /api/pension/keywords", authMiddleware(http.HandlerFunc(handler.pensionImport.CreateKeyword)))
	mux.Handle("DELETE /api/pension/keywords/{id}", authMiddleware(http.HandlerFunc(handler.pensionImport.DeleteKeyword)))

	// APIs de presupuesto (SPEC-093)
	mux.Handle("GET /api/budget/months/{year}/{month}", authMiddleware(http.HandlerFunc(handler.budget.MonthView)))
	mux.Handle("PUT /api/budget/months/{year}/{month}/assignments/{category_id}", authMiddleware(http.HandlerFunc(handler.budget.Assign)))
	mux.Handle("PUT /api/budget/recurring-rules/{id}", authMiddleware(http.HandlerFunc(handler.budget.ToggleRecurring)))
	mux.Handle("DELETE /api/budget/recurring-rules/{id}", authMiddleware(http.HandlerFunc(handler.budget.DeleteRecurringRule)))
	mux.Handle("GET /api/budget/category-groups", authMiddleware(http.HandlerFunc(handler.budget.ListCategoryGroups)))
	mux.Handle("POST /api/budget/category-groups", authMiddleware(http.HandlerFunc(handler.budget.CreateCategoryGroup)))
	mux.Handle("PUT /api/budget/category-groups/reorder", authMiddleware(http.HandlerFunc(handler.budget.ReorderCategoryGroups)))
	mux.Handle("PUT /api/budget/category-groups/{id}", authMiddleware(http.HandlerFunc(handler.budget.UpdateCategoryGroup)))
	mux.Handle("DELETE /api/budget/category-groups/{id}", authMiddleware(http.HandlerFunc(handler.budget.DeleteCategoryGroup)))
	mux.Handle("POST /api/budget/categories", authMiddleware(http.HandlerFunc(handler.budget.CreateCategory)))
	mux.Handle("PUT /api/budget/categories/{id}", authMiddleware(http.HandlerFunc(handler.budget.UpdateCategory)))
	mux.Handle("DELETE /api/budget/categories/{id}", authMiddleware(http.HandlerFunc(handler.budget.DeleteCategory)))
	mux.Handle("GET /api/budget/categories/{id}/suggested-assignment", authMiddleware(http.HandlerFunc(handler.budget.SuggestedAssignment)))
	mux.Handle("GET /api/budget/accounts", authMiddleware(http.HandlerFunc(handler.budget.ListAccounts)))
	mux.Handle("POST /api/budget/accounts", authMiddleware(http.HandlerFunc(handler.budget.CreateAccount)))
	mux.Handle("PUT /api/budget/accounts/{id}", authMiddleware(http.HandlerFunc(handler.budget.UpdateAccount)))
	mux.Handle("DELETE /api/budget/accounts/{id}", authMiddleware(http.HandlerFunc(handler.budget.DeleteAccount)))
	mux.Handle("GET /api/budget/transactions", authMiddleware(http.HandlerFunc(handler.budget.ListTransactions)))
	mux.Handle("GET /api/budget/transactions/{id}", authMiddleware(http.HandlerFunc(handler.budget.GetTransaction)))
	mux.Handle("GET /api/budget/categories/{category_id}/transactions", authMiddleware(http.HandlerFunc(handler.budget.ListCategoryTransactions)))
	mux.Handle("POST /api/budget/transactions", authMiddleware(http.HandlerFunc(handler.budget.CreateTransaction)))
	mux.Handle("PUT /api/budget/transactions/{id}", authMiddleware(http.HandlerFunc(handler.budget.UpdateTransaction)))
	mux.Handle("DELETE /api/budget/transactions/{id}", authMiddleware(http.HandlerFunc(handler.budget.DeleteTransaction)))
	mux.Handle("GET /api/budget/transfers", authMiddleware(http.HandlerFunc(handler.budget.ListTransfers)))
	mux.Handle("POST /api/budget/transfers", authMiddleware(http.HandlerFunc(handler.budget.CreateTransfer)))
	mux.Handle("PUT /api/budget/transfers/{id}", authMiddleware(http.HandlerFunc(handler.budget.UpdateTransfer)))
	mux.Handle("DELETE /api/budget/transfers/{id}", authMiddleware(http.HandlerFunc(handler.budget.DeleteTransfer)))

	// Assets estáticos (JS/CSS bundles del build de Vite). Los nombres llevan
	// hash, por lo que se pueden cachear de forma inmutable (SPEC-130).
	assetsFS := http.FileServer(http.Dir(filepath.Join(staticDir, "assets")))
	mux.Handle("GET /assets/{file...}", withCacheControl(pwaAssetsCacheControl, http.StripPrefix("/assets/", assetsFS)))

	// Iconos PWA (manifest / apple-touch-icon). No llevan hash: caché corta.
	iconsFS := http.FileServer(http.Dir(filepath.Join(staticDir, "icons")))
	mux.Handle("GET /icons/{file...}", withCacheControl(pwaIconsCacheControl, http.StripPrefix("/icons/", iconsFS)))

	// Manifest y service worker: rutas explícitas para que un archivo faltante
	// devuelva 404 y no index.html con 200 (SPEC-130, REQ-006).
	mux.Handle("GET /manifest.webmanifest", pwaManifestHandler(staticDir))
	mux.Handle("GET /sw.js", pwaServiceWorkerHandler(staticDir))

	// i18n JSON files
	i18nFS := http.FileServer(http.Dir(filepath.Join(staticDir, "i18n")))
	mux.Handle("GET /i18n/{file...}", http.StripPrefix("/i18n/", i18nFS))

	// SPA fallback — sirve index.html para cualquier ruta no-API no-asset
	mux.Handle("GET /{path...}", spaHandler(staticDir))

	return mux
}

func spaHandler(staticDir string) http.HandlerFunc {
	indexFile := filepath.Join(staticDir, "index.html")

	return func(w http.ResponseWriter, r *http.Request) {
		// index.html y los archivos servidos por el fallback deben revalidarse
		// para que un deploy nuevo se vea en la próxima carga (SPEC-130,
		// REQ-008).
		w.Header().Set("Cache-Control", "no-cache")

		staticPath := filepath.Join(staticDir, r.URL.Path)
		if info, err := os.Stat(staticPath); err == nil && !info.IsDir() {
			http.ServeFile(w, r, staticPath)
			return
		}
		http.ServeFile(w, r, indexFile)
	}
}
