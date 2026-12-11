import { Outlet, useNavigate, useLocation } from 'react-router-dom'
import { useEffect, useState } from 'react'
import { useI18nStore } from '../stores/i18nStore'
import { useAuthStore } from '../stores/authStore'
import { useCurrencyFormatStore } from '../stores/currencyFormatStore'
import { usePageTitleStore } from '../stores/pageTitleStore'
import { Icon } from '../components/Icons'
import Sidebar from '../components/Sidebar'

const BACK_ROUTES: { pattern: RegExp; to: string | ((pathname: string) => string); desktopBack?: boolean }[] = [
  { pattern: /^\/deudas\/plantillas$/, to: '/deudas' },
  { pattern: /^\/deudas\/plantillas\/informacion$/, to: '/deudas/plantillas' },
  { pattern: /^\/deudas\/plantillas\/informacion\/(new|edit\/\d+)$/, to: '/deudas/plantillas/informacion' },
  { pattern: /^\/deudas\/\d+$/, to: '/deudas' },
  { pattern: /^\/deudas\/(new|edit\/\d+)$/, to: '/deudas' },
  { pattern: /^\/bancos\/(new|edit\/\d+)$/, to: '/bancos' },
  {
    pattern: /^\/bancos\/\d+\/cuentas\/\d+\/transferencias$/,
    to: (pathname) => `/bancos/${pathname.split('/')[2]}/cuentas/${pathname.split('/')[4]}`,
  },
  {
    pattern: /^\/bancos\/\d+\/cuentas\/\d+\/edit$/,
    to: (pathname) => `/bancos/${pathname.split('/')[2]}/cuentas/${pathname.split('/')[4]}`,
  },
  {
    pattern: /^\/bancos\/\d+\/cuentas\/(new|\d+)$/,
    to: (pathname) => `/bancos/${pathname.split('/')[2]}`,
  },
  {
    pattern: /^\/bancos\/\d+\/tarjetas\/new$/,
    to: (pathname) => `/bancos/${pathname.split('/')[2]}?tab=tarjetas`,
  },
  {
    pattern: /^\/bancos\/\d+\/tarjetas\/\d+\/edit$/,
    to: (pathname) => `/bancos/${pathname.split('/')[2]}/tarjetas/${pathname.split('/')[4]}`,
  },
  {
    pattern: /^\/bancos\/\d+\/tarjetas\/\d+\/importar$/,
    to: (pathname) => `/bancos/${pathname.split('/')[2]}/tarjetas/${pathname.split('/')[4]}`,
  },
  {
    pattern: /^\/bancos\/\d+\/tarjetas\/\d+\/estados\/new$/,
    to: (pathname) => `/bancos/${pathname.split('/')[2]}/tarjetas/${pathname.split('/')[4]}`,
  },
  {
    pattern: /^\/bancos\/\d+\/tarjetas\/\d+\/estados\/\d+\/edit$/,
    to: (pathname) => `/bancos/${pathname.split('/')[2]}/tarjetas/${pathname.split('/')[4]}/estados/${pathname.split('/')[6]}`,
  },
  {
    pattern: /^\/bancos\/\d+\/tarjetas\/\d+\/estados\/\d+$/,
    to: (pathname) => `/bancos/${pathname.split('/')[2]}/tarjetas/${pathname.split('/')[4]}`,
  },
  {
    pattern: /^\/bancos\/\d+\/tarjetas\/\d+$/,
    to: (pathname) => `/bancos/${pathname.split('/')[2]}?tab=tarjetas`,
  },
  { pattern: /^\/bancos\/\d+$/, to: '/bancos' },
  { pattern: /^\/services\/bills\/\d+$/, to: '/services' },
  { pattern: /^\/services\/(new|edit\/\d+)$/, to: '/services' },
  { pattern: /^\/bills\/(new|edit\/\d+)$/, to: '/services' },
  {
    pattern: /^\/autos\/\d+\/maintenances\/\d+$/,
    desktopBack: true,
    to: (pathname) => {
      const autoId = pathname.split('/')[2]
      return `/autos/${autoId}?tab=mantenimientos`
    },
  },
  {
    pattern: /^\/autos\/\d+\/inspections\/\d+$/,
    desktopBack: true,
    to: (pathname) => {
      const autoId = pathname.split('/')[2]
      return `/autos/${autoId}?tab=inspecciones`
    },
  },
  {
    pattern: /^\/autos\/\d+\/claims\/\d+$/,
    desktopBack: true,
    to: (pathname) => {
      const autoId = pathname.split('/')[2]
      return `/autos/${autoId}?tab=seguros&view=claims`
    },
  },
  { pattern: /^\/autos\/\d+$/, desktopBack: true, to: '/autos' },
  { pattern: /^\/autos\/(new|edit\/\d+)$/, to: '/autos' },
  { pattern: /^\/home\/(new|edit\/\d+)$/, to: '/home' },
  {
    pattern: /^\/home\/\d+\/maintenances\/new$/,
    to: (pathname) => `/home/${pathname.split('/')[2]}?tab=maintenance`,
  },
  {
    pattern: /^\/home\/\d+\/maintenances\/\d+\/edit$/,
    desktopBack: true,
    to: (pathname) => `/home/${pathname.split('/')[2]}?tab=maintenance`,
  },
  {
    pattern: /^\/home\/\d+\/maintenances\/\d+$/,
    desktopBack: true,
    to: (pathname) => `/home/${pathname.split('/')[2]}?tab=maintenance`,
  },
  {
    pattern: /^\/home\/\d+\/workrequests\/new$/,
    to: (pathname) => `/home/${pathname.split('/')[2]}?tab=reports`,
  },
  {
    pattern: /^\/home\/\d+\/workrequests\/\d+\/edit$/,
    desktopBack: true,
    to: (pathname) => `/home/${pathname.split('/')[2]}?tab=reports`,
  },
  {
    pattern: /^\/home\/\d+\/workrequests\/\d+$/,
    desktopBack: true,
    to: (pathname) => `/home/${pathname.split('/')[2]}?tab=reports`,
  },
  {
    pattern: /^\/home\/\d+\/devices\/new$/,
    to: (pathname) => `/home/${pathname.split('/')[2]}?tab=devices`,
  },
  {
    pattern: /^\/home\/\d+\/devices\/\d+\/edit$/,
    desktopBack: true,
    to: (pathname) => `/home/${pathname.split('/')[2]}?tab=devices`,
  },
  {
    pattern: /^\/home\/\d+\/devices\/\d+$/,
    desktopBack: true,
    to: (pathname) => `/home/${pathname.split('/')[2]}?tab=devices`,
  },
  { pattern: /^\/home\/\d+$/, desktopBack: true, to: '/home' },
  { pattern: /^\/leases\/new$/, to: '/home' },
  { pattern: /^\/leases\/\d+\/edit$/, to: (pathname) => `/leases/${pathname.split('/')[2]}` },
  { pattern: /^\/leases\/\d+$/, desktopBack: true, to: '/home' },
  { pattern: /^\/reservations\/new$/, to: '/home' },
  { pattern: /^\/reservations\/\d+\/edit$/, to: (pathname) => `/reservations/${pathname.split('/')[2]}` },
  { pattern: /^\/reservations\/\d+$/, to: '/home' },
  { pattern: /^\/invoices\/\d+$/, to: '/home' },
  { pattern: /^\/institutions\/(new|edit\/\d+)$/, to: '/institutions' },
  { pattern: /^\/institutions\/\d+$/, to: '/institutions' },
  { pattern: /^\/pension\/hijos\/(new|edit\/\d+)$/, to: '/pension/hijos' },
  { pattern: /^\/pension\/categorias\/(new|edit\/\d+)$/, to: '/pension/categorias' },
  { pattern: /^\/pension\/salarios\/(new|edit\/\d+)$/, to: '/pension/salarios' },
  { pattern: /^\/pension\/notificaciones\/(new|edit\/\d+)$/, to: '/pension/notificaciones' },
  { pattern: /^\/pension\/import$/, to: '/pension/registros' },
  { pattern: /^\/automation\/new$/, to: '/automation' },
  { pattern: /^\/automation\/edit\/\d+$/, to: '/automation' },
  { pattern: /^\/automation\/plugins$/, to: '/automation' },
  { pattern: /^\/automation\/\d+$/, to: '/automation' },
  { pattern: /^\/settings\/.+$/, to: '/settings' },
]

export default function DashboardLayout() {
  const navigate = useNavigate()
  const location = useLocation()
  const { t } = useI18nStore()
  const { logout } = useAuthStore()
  const loadCurrencyFormat = useCurrencyFormatStore(s => s.load)
  const pageTitle = usePageTitleStore((s) => s.title)
  const [sidebarOpen, setSidebarOpen] = useState(false)

  useEffect(() => {
    loadCurrencyFormat()
  }, [loadCurrencyFormat])

  const activeBase = location.pathname.split('/')[1] || 'home'

  const backRoute = BACK_ROUTES.find(r => r.pattern.test(location.pathname))

  const handleLogout = async () => {
    await logout()
  }

  return (
    <div className="flex min-h-screen">
      {sidebarOpen && (
        <div
          className="fixed inset-0 bg-black/30 z-40 lg:hidden"
          onClick={() => setSidebarOpen(false)}
        />
      )}
      <Sidebar
        activeBase={activeBase}
        isOpen={sidebarOpen}
        onClose={() => setSidebarOpen(false)}
      />
      <div className="flex-1 min-w-0 ml-0 lg:ml-60 flex flex-col min-h-screen">
        <header className="min-h-[calc(3.5rem+env(safe-area-inset-top))] safe-top bg-card border-b border-border flex items-center justify-between px-3 sm:px-5 sticky top-0 z-50">
          <div className="flex items-center gap-2">
            {backRoute ? (
              <button
                onClick={() => navigate(typeof backRoute.to === 'function' ? backRoute.to(location.pathname) : backRoute.to)}
                className={`${backRoute.desktopBack ? '' : 'lg:hidden'} w-10 h-10 rounded-full flex items-center justify-center hover:bg-bg transition-colors min-h-[44px]`}
                title={t('app.back')}
              >
                <Icon name="back" className="w-5 h-5" />
              </button>
            ) : (
              <button
                onClick={() => setSidebarOpen(true)}
                className="lg:hidden w-10 h-10 rounded-full flex items-center justify-center hover:bg-bg transition-colors min-h-[44px]"
                title={t('menu.home')}
              >
                <Icon name="menu" className="w-5 h-5" />
              </button>
            )}
            <h1 className="text-base sm:text-lg font-semibold min-w-0 truncate">{pageTitle ?? t(`${activeBase}.title`, t('app.title'))}</h1>
          </div>
          <div className="flex items-center gap-2">
            <button
              onClick={() => navigate('/settings')}
              className="w-9 h-9 rounded-full flex items-center justify-center hover:bg-bg transition-colors"
              title={t('menu.settings')}
            >
              <Icon name="settings" className="w-5 h-5" />
            </button>
            <button
              onClick={handleLogout}
              className="w-9 h-9 rounded-full flex items-center justify-center hover:bg-bg transition-colors"
              title={t('app.close')}
            >
              <Icon name="logout" className="w-5 h-5" />
            </button>
          </div>
        </header>
        <main className="flex-1 min-w-0 p-3 sm:p-5 safe-bottom overflow-y-auto overflow-x-hidden">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
