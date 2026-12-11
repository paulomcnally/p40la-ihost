import { useEffect, useState } from 'react'
import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuthStore } from './stores/authStore'
import { useI18nStore } from './stores/i18nStore'
import { ToastProvider } from './components/Toast'
import DashboardLayout from './components/DashboardLayout'
import LoginPage from './pages/LoginPage'
import SetupPage from './pages/SetupPage'
import HomesPage from './pages/HomesPage'
import HomeFormPage from './pages/HomeFormPage'
import HomeShowPage from './pages/HomeShowPage'
import HomeMaintenanceFormPage from './pages/HomeMaintenanceFormPage'
import HomeMaintenanceShowPage from './pages/HomeMaintenanceShowPage'
import HomeWorkRequestFormPage from './pages/HomeWorkRequestFormPage'
import HomeWorkRequestShowPage from './pages/HomeWorkRequestShowPage'
import HomeDeviceFormPage from './pages/HomeDeviceFormPage'
import HomeDeviceShowPage from './pages/HomeDeviceShowPage'
import LeaseFormPage from './pages/LeaseFormPage'
import LeaseShowPage from './pages/LeaseShowPage'
import ReservationFormPage from './pages/ReservationFormPage'
import ReservationShowPage from './pages/ReservationShowPage'
import InvoiceShowPage from './pages/InvoiceShowPage'
import RentalSettingsPage from './pages/RentalSettingsPage'
import ServicesPage from './pages/ServicesPage'
import ServiceFormPage from './pages/ServiceFormPage'
import BillsPage from './pages/BillsPage'
import BillFormPage from './pages/BillFormPage'
import SettingsPage from './pages/SettingsPage'
import LanguagePage from './pages/LanguagePage'
import CurrencyFormPage from './pages/CurrencyFormPage'
import SettingsBillingPage from './pages/SettingsBillingPage'
import SettingsCountryPage from './pages/SettingsCountryPage'
import SettingsAlertsPage from './pages/SettingsAlertsPage'
import SettingsEmailAlertsPage from './pages/SettingsEmailAlertsPage'
import SettingsVoiceMonkeyPage from './pages/SettingsVoiceMonkeyPage'
import SettingsTelegramBotPage from './pages/SettingsTelegramBotPage'
import SettingsWebhooksPage from './pages/SettingsWebhooksPage'
import SettingsMCPPage from './pages/SettingsMCPPage'
import SettingsCurrenciesPage from './pages/SettingsCurrenciesPage'
import SettingsCurrencyFormatPage from './pages/SettingsCurrencyFormatPage'
import SettingsEmailAppearancePage from './pages/SettingsEmailAppearancePage'
import InstitutionsPage from './pages/InstitutionsPage'
import InstitutionFormPage from './pages/InstitutionFormPage'
import InstitutionShowPage from './pages/InstitutionShowPage'
import AutosPage from './pages/AutosPage'
import AutoFormPage from './pages/AutoFormPage'
import AutoShowPage from './pages/AutoShowPage'
import AutoClaimShowPage from './pages/AutoClaimShowPage'
import AutoMaintenanceShowPage from './pages/AutoMaintenanceShowPage'
import AutoInspectionShowPage from './pages/AutoInspectionShowPage'
import AutomationPage from './pages/AutomationPage'
import AutomationFormPage from './pages/AutomationFormPage'
import AutomationDetailPage from './pages/AutomationDetailPage'
import AutomationPluginsPage from './pages/AutomationPluginsPage'
import NotificationsPage from './pages/NotificationsPage'
import NotificationFormPage from './pages/NotificationFormPage'
import HijosPage from './pages/HijosPage'
import HijoFormPage from './pages/HijoFormPage'
import SalariesPage from './pages/SalariesPage'
import SalaryFormPage from './pages/SalaryFormPage'
import CategoriasPage from './pages/CategoriasPage'
import CategoryFormPage from './pages/CategoryFormPage'
import RegistrosPage from './pages/RegistrosPage'
import PensionFinancePage from './pages/PensionFinancePage'
import PensionImportPage from './pages/PensionImportPage'
import DeudasPage from './pages/DeudasPage'
import DebtFormPage from './pages/DebtFormPage'
import DebtBillsPage from './pages/DebtBillsPage'
import DebtTemplatesHubPage from './pages/DebtTemplatesHubPage'
import DebtInformationTemplatesPage from './pages/DebtInformationTemplatesPage'
import DebtInformationTemplateFormPage from './pages/DebtInformationTemplateFormPage'
import BanksPage from './pages/BanksPage'
import BankFormPage from './pages/BankFormPage'
import BankDetailPage from './pages/BankDetailPage'
import CreditCardFormPage from './modules/bank/creditcard/pages/CreditCardFormPage'
import CreditCardShowPage from './modules/bank/creditcard/pages/CreditCardShowPage'
import CreditCardImportPage from './modules/bank/creditcard/pages/CreditCardImportPage'
import CreditCardStatementFormPage from './modules/bank/creditcard/pages/CreditCardStatementFormPage'
import CreditCardStatementShowPage from './modules/bank/creditcard/pages/CreditCardStatementShowPage'
import BankAccountFormPage from './pages/BankAccountFormPage'
import BankAccountShowPage from './pages/BankAccountShowPage'
import BankAccountTransfersPage from './pages/BankAccountTransfersPage'
import BudgetPage from './pages/BudgetPage'
import BudgetTransactionsPage from './pages/BudgetTransactionsPage'

function AuthGuard({ children }: { children: React.ReactNode }) {
  const { isAuthenticated } = useAuthStore()
  if (!isAuthenticated) return <Navigate to="/login" replace />
  return <>{children}</>
}

function App() {
  const { checkSetup, checkSession, isSetupComplete } = useAuthStore()
  const { lang, load } = useI18nStore()
  const [initialized, setInitialized] = useState(false)

  useEffect(() => {
    const init = async () => {
      // SPEC-130: si una llamada falla (por ejemplo, sin conexión), la app
      // igual debe salir del estado "Loading..." y mostrar el shell cacheado.
      await Promise.allSettled([checkSetup(), checkSession(), load(lang)])
      setInitialized(true)
    }
    init()
  }, [])

  if (!initialized) {
    return (
      <div className="flex items-center justify-center min-h-screen bg-bg">
        <div className="text-text-secondary text-lg">Loading...</div>
      </div>
    )
  }

  if (isSetupComplete === false) {
    return <SetupPage />
  }

  return (
    <ToastProvider>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route
          path="/*"
          element={
            <AuthGuard>
              <Routes>
                <Route path="/" element={<DashboardLayout />}>
                  <Route index element={<Navigate to="/home" replace />} />
                  <Route path="home" element={<HomesPage />} />
                  <Route path="home/new" element={<HomeFormPage />} />
                  <Route path="home/edit/:id" element={<HomeFormPage />} />
                  <Route path="home/:id/maintenances/new" element={<HomeMaintenanceFormPage />} />
                  <Route path="home/:id/maintenances/:maintenanceId/edit" element={<HomeMaintenanceFormPage />} />
                  <Route path="home/:id/maintenances/:maintenanceId" element={<HomeMaintenanceShowPage />} />
                  <Route path="home/:id/workrequests/new" element={<HomeWorkRequestFormPage />} />
                  <Route path="home/:id/workrequests/:workRequestId/edit" element={<HomeWorkRequestFormPage />} />
                  <Route path="home/:id/workrequests/:workRequestId" element={<HomeWorkRequestShowPage />} />
                  <Route path="home/:id/devices/new" element={<HomeDeviceFormPage />} />
                  <Route path="home/:id/devices/:deviceId/edit" element={<HomeDeviceFormPage />} />
                  <Route path="home/:id/devices/:deviceId" element={<HomeDeviceShowPage />} />
                  <Route path="home/:id" element={<HomeShowPage />} />
                  <Route path="leases/new" element={<LeaseFormPage />} />
                  <Route path="leases/:id" element={<LeaseShowPage />} />
                  <Route path="leases/:id/edit" element={<LeaseFormPage />} />
                  <Route path="reservations/new" element={<ReservationFormPage />} />
                  <Route path="reservations/:id" element={<ReservationShowPage />} />
                  <Route path="reservations/:id/edit" element={<ReservationFormPage />} />
                  <Route path="invoices/:id" element={<InvoiceShowPage />} />
                  <Route path="settings/alquiler" element={<RentalSettingsPage />} />
                  <Route path="services" element={<ServicesPage />} />
                  <Route path="services/new" element={<ServiceFormPage />} />
                  <Route path="services/edit/:id" element={<ServiceFormPage />} />
                  <Route path="services/bills/:serviceId" element={<BillsPage />} />
                  <Route path="automation" element={<AutomationPage />} />
                  <Route path="automation/new" element={<AutomationFormPage />} />
                  <Route path="automation/edit/:id" element={<AutomationFormPage />} />
                  <Route path="automation/plugins" element={<AutomationPluginsPage />} />
                  <Route path="automation/:id" element={<AutomationDetailPage />} />
                  <Route path="bills/new" element={<BillFormPage />} />
                  <Route path="bills/edit/:id" element={<BillFormPage />} />
                  <Route path="settings" element={<SettingsPage />} />
                  <Route path="settings/language" element={<LanguagePage />} />
                  <Route path="settings/currency" element={<CurrencyFormPage />} />
                  <Route path="settings/currency/:id" element={<CurrencyFormPage />} />
                  <Route path="settings/facturacion" element={<SettingsBillingPage />} />
                  <Route path="settings/pais" element={<SettingsCountryPage />} />
                  <Route path="settings/alertas" element={<SettingsAlertsPage />} />
                  <Route path="settings/alertas/email" element={<SettingsEmailAlertsPage />} />
                  <Route path="settings/alertas/voz" element={<SettingsVoiceMonkeyPage />} />
                  <Route path="settings/telegram-bot" element={<SettingsTelegramBotPage />} />
                  <Route path="settings/webhooks" element={<SettingsWebhooksPage />} />
                  <Route path="settings/mcp" element={<SettingsMCPPage />} />
                  <Route path="settings/monedas" element={<SettingsCurrenciesPage />} />
                  <Route path="settings/formato-moneda" element={<SettingsCurrencyFormatPage />} />
                  <Route path="settings/email-appearance" element={<SettingsEmailAppearancePage />} />
                  <Route path="institutions" element={<InstitutionsPage />} />
                  <Route path="institutions/new" element={<InstitutionFormPage />} />
                  <Route path="institutions/edit/:id" element={<InstitutionFormPage />} />
                  <Route path="institutions/:id" element={<InstitutionShowPage />} />
                  <Route path="autos" element={<AutosPage />} />
                  <Route path="autos/new" element={<AutoFormPage />} />
                  <Route path="autos/edit/:id" element={<AutoFormPage />} />
                  <Route path="autos/:id/maintenances/:maintenanceId" element={<AutoMaintenanceShowPage />} />
                  <Route path="autos/:id/claims/:claimId" element={<AutoClaimShowPage />} />
                  <Route path="autos/:id/inspections/:inspectionId" element={<AutoInspectionShowPage />} />
                  <Route path="autos/:id" element={<AutoShowPage />} />
                  <Route path="pension/hijos" element={<HijosPage />} />
                  <Route path="pension/hijos/new" element={<HijoFormPage />} />
                  <Route path="pension/hijos/edit/:id" element={<HijoFormPage />} />
                  <Route path="pension/categorias" element={<CategoriasPage />} />
                  <Route path="pension/categorias/new" element={<CategoryFormPage />} />
                  <Route path="pension/categorias/edit/:id" element={<CategoryFormPage />} />
                  <Route path="pension/salarios" element={<SalariesPage />} />
                  <Route path="pension/salarios/new" element={<SalaryFormPage />} />
                  <Route path="pension/salarios/edit/:id" element={<SalaryFormPage />} />
                  <Route path="pension/registros" element={<RegistrosPage />} />
                  <Route path="pension/finanzas" element={<PensionFinancePage />} />
                  <Route path="pension/import" element={<PensionImportPage />} />
                  <Route path="pension/notificaciones" element={<NotificationsPage />} />
                  <Route path="pension/notificaciones/new" element={<NotificationFormPage />} />
                  <Route path="pension/notificaciones/edit/:id" element={<NotificationFormPage />} />
                  <Route path="deudas" element={<DeudasPage />} />
                  <Route path="deudas/new" element={<DebtFormPage />} />
                  <Route path="deudas/edit/:id" element={<DebtFormPage />} />
                  <Route path="deudas/plantillas" element={<DebtTemplatesHubPage />} />
                  <Route path="deudas/plantillas/informacion" element={<DebtInformationTemplatesPage />} />
                  <Route path="deudas/plantillas/informacion/new" element={<DebtInformationTemplateFormPage />} />
                  <Route path="deudas/plantillas/informacion/edit/:id" element={<DebtInformationTemplateFormPage />} />
                  <Route path="deudas/:id" element={<DebtBillsPage />} />
                  <Route path="bancos" element={<BanksPage />} />
                  <Route path="bancos/new" element={<BankFormPage />} />
                  <Route path="bancos/edit/:id" element={<BankFormPage />} />
                  <Route path="bancos/:id/cuentas/new" element={<BankAccountFormPage />} />
                  <Route path="bancos/:id/cuentas/:accountId/edit" element={<BankAccountFormPage />} />
                  <Route
                    path="bancos/:id/cuentas/:accountId/transferencias"
                    element={<BankAccountTransfersPage />}
                  />
                  <Route path="bancos/:id/cuentas/:accountId" element={<BankAccountShowPage />} />
                  <Route path="bancos/:id/tarjetas/new" element={<CreditCardFormPage />} />
                  <Route path="bancos/:id/tarjetas/:cardId/edit" element={<CreditCardFormPage />} />
                  <Route path="bancos/:id/tarjetas/:cardId/importar" element={<CreditCardImportPage />} />
                  <Route path="bancos/:id/tarjetas/:cardId/estados/new" element={<CreditCardStatementFormPage />} />
                  <Route path="bancos/:id/tarjetas/:cardId/estados/:statementId/edit" element={<CreditCardStatementFormPage />} />
                  <Route path="bancos/:id/tarjetas/:cardId/estados/:statementId" element={<CreditCardStatementShowPage />} />
                  <Route path="bancos/:id/tarjetas/:cardId" element={<CreditCardShowPage />} />
                  <Route path="bancos/:id" element={<BankDetailPage />} />
                  <Route path="budget" element={<BudgetPage />} />
                  <Route path="budget/transacciones" element={<BudgetTransactionsPage />} />
                </Route>
              </Routes>
            </AuthGuard>
          }
        />
      </Routes>
    </ToastProvider>
  )
}

export default App
