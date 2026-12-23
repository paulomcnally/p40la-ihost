package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	// tzdata embebida (SPEC-078): resuelve zonas IANA sin depender de tzdata
	// en la imagen distroless del iHost.
	_ "time/tzdata"

	_ "github.com/paulomcnally/p40la-ihost/internal/analyzers/all"
	"github.com/paulomcnally/p40la-ihost/internal/api"
	"github.com/paulomcnally/p40la-ihost/internal/config"
	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/modules"
	modulesall "github.com/paulomcnally/p40la-ihost/internal/modules/all"
	"github.com/paulomcnally/p40la-ihost/internal/modules/home/workrequest"
	"github.com/paulomcnally/p40la-ihost/internal/services"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

func main() {
	var (
		healthcheck = flag.Bool("healthcheck", false, "Verificar estado de salud del servidor")
		versionFlag = flag.Bool("version", false, "Mostrar versión")
	)
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	if *versionFlag {
		fmt.Println(cfg.Version)
		os.Exit(0)
	}

	initLogger(cfg.LogLevel)

	if *healthcheck {
		if err := runHealthcheck(cfg.Port); err != nil {
			slog.Error("healthcheck falló", "error", err)
			os.Exit(1)
		}
		slog.Info("healthcheck ok")
		os.Exit(0)
	}

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		slog.Error("crear directorio de datos", "error", err)
		os.Exit(1)
	}

	database, err := db.OpenDB(
		filepath.Join(cfg.DataDir, "app.db"),
		"./migrations",
	)
	if err != nil {
		slog.Error("abrir base de datos", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	userStorage := storage.NewUserStorage(database)
	settingsStorage := storage.NewSettingsStorage(database)
	systemSettingsStorage := storage.NewSystemSettingsStorage(database)
	alertStorage := storage.NewAlertStorage(database)
	currencyStorage := storage.NewCurrencyStorage(database)
	homeStorage := storage.NewHomeStorage(database)
	serviceStorage := storage.NewServiceStorage(database)
	billStorage := storage.NewBillStorage(database)
	institutionStorage := storage.NewInstitutionStorage(database)
	autoStorage := storage.NewAutoStorage(database)
	autoServiceStorage := storage.NewAutoServiceStorage(database)
	autoRentalStorage := storage.NewAutoRentalStorage(database)
	autoFuelLogStorage := storage.NewAutoFuelLogStorage(database)
	autoMileageLogStorage := storage.NewAutoMileageLogStorage(database)
	autoMaintenanceStorage := storage.NewAutoMaintenanceStorage(database)
	autoClaimStorage := storage.NewAutoClaimStorage(database)
	autoClaimEventStorage := storage.NewAutoClaimEventStorage(database)
	autoInspectionStorage := storage.NewAutoInspectionStorage(database)
	autoAttachmentStorage := storage.NewAutoAttachmentStorage(database)
	institutionCategoryStorage := storage.NewInstitutionCategoryStorage(database)
	notificationStorage := storage.NewNotificationStorage(database)
	childStorage := storage.NewChildStorage(database)
	salaryStorage := storage.NewSalaryStorage(database)
	pensionCategoryStorage := storage.NewPensionCategoryStorage(database)
	supportRecordStorage := storage.NewSupportRecordStorage(database)
	pensionImportStorage := storage.NewPensionImportStorage(database)
	salaryPaymentStorage := storage.NewSalaryPaymentStorage(database)
	monthClosingStorage := storage.NewMonthClosingStorage(database)
	childSupportConfigStorage := storage.NewChildSupportConfigStorage(database)
	debtStorage := storage.NewDebtStorage(database)
	debtBillStorage := storage.NewDebtBillStorage(database)
	debtInformationStorage := storage.NewDebtInformationStorage(database)
	bankStorage := storage.NewBankStorage(database)
	documentRecognitionStorage := storage.NewDocumentRecognitionStorage(database)
	billHistoryStorage := storage.NewBillHistoryStorage(database)
	serviceCycleStorage := storage.NewServiceCycleStorage(database)
	categoryGroupStorage := storage.NewCategoryGroupStorage(database)
	categoryStorage := storage.NewCategoryStorage(database)
	accountStorage := storage.NewAccountStorage(database)
	budgetMonthStorage := storage.NewBudgetMonthStorage(database)
	recurringRuleStorage := storage.NewRecurringRuleStorage(database)
	assignmentStorage := storage.NewAssignmentStorage(database)
	budgetTransactionStorage := storage.NewTransactionStorage(database)
	transferStorage := storage.NewTransferStorage(database)
	automationStorage := storage.NewAutomationStorage(database)

	authService := services.NewAuthService(userStorage, settingsStorage, cfg)
	appSettingsService := services.NewAppSettingsService(settingsStorage)
	systemSettingsService := services.NewSystemSettingsService(systemSettingsStorage)
	emailService := services.NewEmailService(systemSettingsService)
	voiceMonkeyService := services.NewVoiceMonkeyService(systemSettingsService)
	alertService := services.NewAlertService(alertStorage)
	currencyService := services.NewCurrencyService(currencyStorage)
	homeService := services.NewHomeService(homeStorage)
	contractStore := services.NewContractStore(cfg.DataDir)
	serviceService := services.NewServiceService(serviceStorage, homeStorage, currencyStorage, billStorage)
	serviceService.SetContractStore(contractStore)
	serviceService.SetAutoStores(autoStorage, autoServiceStorage)
	billService := services.NewBillService(billStorage, serviceStorage)
	billService.SetBillHistoryStorage(billHistoryStorage)
	billService.SetCurrencyStorage(currencyStorage)
	institutionService := services.NewInstitutionService(institutionStorage)
	institutionService.SetCategoryStorage(institutionCategoryStorage)
	documentService := services.NewDocumentService(serviceStorage, billStorage, institutionStorage)
	documentService.SetBillHistoryStorage(billHistoryStorage)
	autoService := services.NewAutoService(autoStorage)
	photoService := services.NewEntityPhotoService(cfg.DataDir)
	autoService.SetPhotoService(photoService)
	homeService.SetPhotoService(photoService)
	autoInsuranceService := services.NewAutoServiceService(autoServiceStorage)
	autoInsuranceService.SetAutoStorage(autoStorage)
	autoInsuranceService.SetServiceStorage(serviceStorage)
	autoInsuranceService.SetClaimStorage(autoClaimStorage)
	autoClaimService := services.NewAutoClaimService(autoClaimStorage, autoStorage, serviceStorage, autoServiceStorage, currencyStorage)
	autoClaimEventService := services.NewAutoClaimEventService(autoClaimEventStorage, autoClaimStorage, autoStorage, cfg.DataDir)
	autoClaimService.SetEventFilesCleaner(autoClaimEventService)
	serviceService.SetClaimStorage(autoClaimStorage)
	autoRentalService := services.NewAutoRentalService(autoRentalStorage, autoStorage, currencyStorage)
	autoFuelLogService := services.NewAutoFuelLogService(autoFuelLogStorage, autoStorage, institutionStorage, currencyStorage)
	autoMileageLogService := services.NewAutoMileageLogService(autoMileageLogStorage, autoStorage)
	autoMileageLogService.SetPhotoService(photoService)
	autoService.SetMileagePhotoCleaner(autoMileageLogService)
	autoAttachmentService := services.NewAutoAttachmentService(autoAttachmentStorage, autoStorage, cfg.DataDir)
	autoMaintenanceService := services.NewAutoMaintenanceService(autoMaintenanceStorage, autoStorage, institutionStorage, currencyStorage, autoAttachmentService)
	autoMaintenanceService.SetClaimStorage(autoClaimStorage)
	autoInspectionService := services.NewAutoInspectionService(autoInspectionStorage, autoStorage, institutionStorage, currencyStorage, autoAttachmentService)
	autoService.SetFilesCleaner(autoAttachmentService)
	serviceCycleService := services.NewServiceCycleService(serviceStorage, serviceCycleStorage)
	institutionCategoryService := services.NewInstitutionCategoryService(institutionCategoryStorage)
	notificationService := services.NewNotificationService(notificationStorage)
	childService := services.NewChildService(childStorage)
	salaryService := services.NewSalaryService(salaryStorage, currencyStorage)
	pensionCategoryService := services.NewPensionCategoryService(pensionCategoryStorage)
	supportRecordService := services.NewSupportRecordService(supportRecordStorage, monthClosingStorage, childStorage, pensionCategoryStorage, cfg.DataDir)
	pensionImportService := services.NewPensionImportService(pensionImportStorage, pensionCategoryStorage, childStorage, supportRecordStorage, monthClosingStorage)
	salaryPaymentService := services.NewSalaryPaymentService(salaryPaymentStorage, monthClosingStorage)
	monthClosingService := services.NewMonthClosingService(monthClosingStorage)
	childSupportConfigService := services.NewChildSupportConfigService(childSupportConfigStorage, childStorage, pensionCategoryStorage)
	webhookService := services.NewWebhookService(systemSettingsStorage, systemSettingsService, serviceStorage, billStorage)
	webhookService.SetBillHistoryStorage(billHistoryStorage)
	automationService := services.NewAutomationService(automationStorage)
	automationService.SetSyncDependencies(serviceStorage, webhookService, systemSettingsService, services.NewAutomationPluginRegistry())
	if err := automationService.SyncPluginCatalog(context.Background()); err != nil {
		slog.Error("sincronizar catálogo de plugins de automation", "error", err)
	}
	// Servicios del módulo de presupuesto (SPEC-093). Se crean antes del bot de
	// Telegram porque /budget_transaction (SPEC-097) los inyecta.
	categoryGroupService := services.NewCategoryGroupService(categoryGroupStorage, categoryStorage)
	categoryService := services.NewCategoryService(categoryStorage, categoryGroupStorage)
	accountService := services.NewAccountService(accountStorage, currencyStorage)
	budgetService := services.NewBudgetService(categoryGroupStorage, categoryStorage, budgetMonthStorage, assignmentStorage, recurringRuleStorage, budgetTransactionStorage, currencyStorage)
	budgetTransactionService := services.NewBudgetTransactionService(budgetTransactionStorage, accountStorage, categoryStorage, currencyStorage)
	transferService := services.NewTransferService(transferStorage, accountStorage, currencyStorage)
	budgetBillLinkService := services.NewBudgetBillLinkService(serviceStorage, categoryStorage, accountStorage, budgetTransactionStorage)
	billService.SetBillBudgetLinker(budgetBillLinkService)
	categoryService.SetServiceStorage(serviceStorage)
	categoryService.SetBillStorage(billStorage)
	telegramBotService := services.NewTelegramBotService(systemSettingsService, billStorage, debtBillStorage, serviceStorage, automationService, categoryGroupService, accountService, currencyService, budgetTransactionService)
	pensionNotificationService := services.NewPensionNotificationService(notificationStorage, emailService, alertService, systemSettingsService, supportRecordStorage, salaryPaymentStorage, telegramBotService)
	pensionGenerationService := services.NewPensionGenerationService(salaryStorage, currencyStorage, salaryPaymentStorage, supportRecordStorage, childSupportConfigStorage, pensionNotificationService)
	pensionFinanceStorage := storage.NewPensionFinanceStorage(database)
	pensionFinanceService := services.NewPensionFinanceService(pensionFinanceStorage)
	debtService := services.NewDebtService(debtStorage, debtBillStorage, institutionStorage, currencyStorage, cfg.DataDir)
	debtInformationService := services.NewDebtInformationService(debtInformationStorage, debtStorage)
	bankService := services.NewBankService(bankStorage, currencyStorage)
	moduleRegistry := modules.NewRegistry()
	modulesall.Register(moduleRegistry, database, emailService, systemSettingsService, cfg.DataDir,
		workrequest.UploadConfig{Secret: cfg.UploadTokenSecret, TTL: cfg.UploadLinkTTL})
	documentRecognitionService := services.NewDocumentRecognitionService(documentRecognitionStorage, debtBillStorage, cfg.DataDir)

	// SPEC-140: scheduler de alquileres (apartados vencidos y recordatorios).
	// SPEC-143: el módulo de alquiler también bloquea cambios de uso de casas.
	if mod, ok := moduleRegistry.Get("realestate.rental"); ok {
		if guard, ok := mod.(services.HomeRentalGuard); ok {
			homeService.SetRentalGuard(guard)
		}
		if starter, ok := mod.(interface{ Start() }); ok {
			starter.Start()
			defer mod.(interface{ Stop() }).Stop()
		}
	}

	// Seed del catálogo de alertas (idempotente, no borra toggles del usuario).
	if err := alertService.Seed(context.Background()); err != nil {
		slog.Error("seed de alertas", "error", err)
	}

	billingScheduler := services.NewBillingScheduler(serviceStorage, billStorage, systemSettingsService, emailService, currencyStorage, alertService, voiceMonkeyService, telegramBotService)
	billingScheduler.Start()
	defer billingScheduler.Stop()

	alertScheduler := services.NewAlertScheduler(autoStorage, autoServiceStorage, emailService, systemSettingsService, alertService, voiceMonkeyService, telegramBotService)
	alertScheduler.Start()
	defer alertScheduler.Stop()

	billSummaryScheduler := services.NewBillSummaryScheduler(billStorage, emailService, systemSettingsService, alertService, voiceMonkeyService, telegramBotService)
	billSummaryScheduler.Start()
	defer billSummaryScheduler.Stop()

	debtDueScheduler := services.NewDebtDueScheduler(debtBillStorage, emailService, systemSettingsService, alertService, telegramBotService)
	debtDueScheduler.Start()
	defer debtDueScheduler.Stop()

	automationScheduler := services.NewAutomationScheduler(automationService, systemSettingsService)
	automationScheduler.Start()
	defer automationScheduler.Stop()

	telegramBotService.Start()
	defer telegramBotService.Stop()

	settingsHandlers := api.NewSettingsHandlers(appSettingsService)
	systemSettingsHandlers := api.NewSystemSettingsHandlers(systemSettingsService, emailService, voiceMonkeyService)
	systemSettingsHandlers.SetTelegramBotService(telegramBotService)
	alertsHandlers := api.NewAlertsHandlers(alertService, systemSettingsService)
	alertsHandlers.SetSchedulers(
		[]api.AlertSenders{
			alertScheduler,
			billSummaryScheduler,
			debtDueScheduler,
		},
		billingScheduler,
	)
	currencyHandlers := api.NewCurrencyHandlers(currencyService)
	homeHandlers := api.NewHomeHandlers(homeService)
	serviceHandlers := api.NewServiceHandlers(serviceService, homeService, institutionStorage, automationService)
	billHandlers := api.NewBillHandlers(billService)
	institutionHandlers := api.NewInstitutionHandlers(institutionService, documentService)
	documentHandlers := api.NewDocumentHandlers(documentService)
	documentRecognitionHandlers := api.NewDocumentRecognitionHandlers(documentRecognitionService)
	autoHandlers := api.NewAutoHandlers(autoService)
	autoServiceHandlers := api.NewAutoServiceHandlers(autoInsuranceService)
	autoMaintenanceHandlers := api.NewAutoMaintenanceHandlers(autoMaintenanceService)
	autoInspectionHandlers := api.NewAutoInspectionHandlers(autoInspectionService)
	autoAttachmentHandlers := api.NewAutoAttachmentHandlers(autoAttachmentService)
	serviceCycleHandlers := api.NewServiceCycleHandlers(serviceCycleService)
	institutionCategoryHandlers := api.NewInstitutionCategoryHandlers(institutionCategoryService)
	notificationHandlers := api.NewNotificationHandlers(notificationService)
	childHandlers := api.NewChildHandlers(childService)
	salaryHandlers := api.NewSalaryHandlers(salaryService)
	pensionCategoryHandlers := api.NewPensionCategoryHandlers(pensionCategoryService)
	supportRecordHandlers := api.NewSupportRecordHandlers(supportRecordService, pensionNotificationService)
	pensionImportHandlers := api.NewPensionImportHandlers(pensionImportService)
	salaryPaymentHandlers := api.NewSalaryPaymentHandlers(salaryPaymentService, pensionNotificationService)
	monthClosingHandlers := api.NewMonthClosingHandlers(monthClosingService, pensionNotificationService)
	configHandlers := api.NewChildSupportConfigHandlers(childSupportConfigService)
	pensionDashboardHandlers := api.NewPensionDashboardHandlers(pensionGenerationService)
	pensionFinanceHandlers := api.NewPensionFinanceHandlers(pensionFinanceService)
	debtHandlers := api.NewDebtHandlers(debtService)
	debtInformationHandlers := api.NewDebtInformationHandlers(debtInformationService)
	bankHandlers := api.NewBankHandlers(bankService)
	webhookHandlers := api.NewWebhookHandlers(webhookService, serviceService)
	budgetHandlers := api.NewBudgetHandlers(budgetService, categoryGroupService, categoryService, accountService, budgetTransactionService, transferService)
	automationHandlers := api.NewAutomationHandlers(automationService, authService)

	handler := api.NewHandler(authService, settingsHandlers, systemSettingsHandlers, alertsHandlers, currencyHandlers, homeHandlers, serviceHandlers, billHandlers, institutionHandlers, documentHandlers, documentRecognitionHandlers, autoHandlers, autoServiceHandlers, autoMaintenanceHandlers, autoInspectionHandlers, autoAttachmentHandlers, serviceCycleHandlers, institutionCategoryHandlers, notificationHandlers, childHandlers, salaryHandlers, pensionCategoryHandlers, supportRecordHandlers, salaryPaymentHandlers, monthClosingHandlers, configHandlers, pensionDashboardHandlers, pensionImportHandlers, debtHandlers, debtInformationHandlers, webhookHandlers, budgetHandlers, automationHandlers, bankHandlers, moduleRegistry)
	handler.SetAPIKeyService(services.NewAPIKeyService(systemSettingsStorage))
	handler.SetAutoRentalHandlers(api.NewAutoRentalHandlers(autoRentalService))
	handler.SetAutoClaimHandlers(api.NewAutoClaimHandlers(autoClaimService))
	handler.SetAutoClaimEventHandlers(api.NewAutoClaimEventHandlers(autoClaimEventService))
	handler.SetPensionFinanceHandlers(pensionFinanceHandlers)
	handler.SetAutoFuelLogHandlers(api.NewAutoFuelLogHandlers(autoFuelLogService))
	handler.SetAutoMileageLogHandlers(api.NewAutoMileageLogHandlers(autoMileageLogService))
	photoHandlers := api.NewPhotoHandlers(autoService, homeService)
	photoHandlers.SetMileageLogService(autoMileageLogService)
	handler.SetPhotoHandlers(photoHandlers)

	// Backfill de webhook_uuid para servicios existentes (REQ-010, SPEC-069).
	if err := serviceService.EnsureWebhookUUIDs(context.Background()); err != nil {
		slog.Error("backfill webhook_uuid de servicios", "error", err)
	}

	router := api.BuildRouter(handler, authService, "./public")

	addr := ":" + cfg.Port
	slog.Info("iniciando servidor", "addr", addr, "version", cfg.Version)
	if err := http.ListenAndServe(addr, router); err != nil {
		slog.Error("servidor detenido", "error", err)
		os.Exit(1)
	}
}

func initLogger(level slog.Level) {
	opts := &slog.HandlerOptions{Level: level}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, opts)))
}

func runHealthcheck(port string) error {
	resp, err := http.Get("http://localhost:" + port + "/health")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}
