import { Icon } from './Icons'

export interface TabItem<K extends string = string> {
  key: K
  label: string
  icon?: string
  count?: number
  dot?: 'danger' | 'warning' | 'success' | 'info'
  disabled?: boolean
}

const DOT_CLASS: Record<NonNullable<TabItem['dot']>, string> = {
  danger: 'bg-danger',
  warning: 'bg-warning',
  success: 'bg-success',
  info: 'bg-info',
}

const SM_COLUMNS: Record<number, string> = {
  2: 'sm:grid-cols-2',
  3: 'sm:grid-cols-3',
  4: 'sm:grid-cols-3',
  5: 'sm:grid-cols-3',
}

const LG_COLUMNS: Record<number, string> = {
  2: 'lg:grid-cols-2',
  3: 'lg:grid-cols-3',
  4: 'lg:grid-cols-4',
  5: 'lg:grid-cols-5',
}

// Tabs es el único tab bar del sistema (UI-TABS). Usa la misma estética que el
// detalle del auto: grilla responsive, tarjetas, ícono, contador y punto de
// estado. Si se pasa `id`, al cambiar de tab hace scroll al inicio del bloque.
export default function Tabs<K extends string>({
  items,
  value,
  onChange,
  id,
  ariaLabel,
  className = '',
}: {
  items: TabItem<K>[]
  value: K
  onChange: (key: K) => void
  id?: string
  ariaLabel?: string
  className?: string
}) {
  const columnCount = Math.min(Math.max(items.length, 2), 5)
  const smColumns = SM_COLUMNS[columnCount] ?? SM_COLUMNS[5]
  const lgColumns = LG_COLUMNS[columnCount] ?? LG_COLUMNS[5]

  const handleChange = (key: K) => {
    onChange(key)
    if (!id) return
    requestAnimationFrame(() => {
      document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    })
  }

  return (
    <div
      id={id}
      role="tablist"
      aria-label={ariaLabel}
      className={`grid grid-cols-2 ${smColumns} ${lgColumns} gap-2 scroll-mt-20 ${className}`}
    >
      {items.map((item) => {
        const active = value === item.key
        return (
          <button
            key={item.key}
            type="button"
            role="tab"
            aria-selected={active}
            disabled={item.disabled}
            onClick={() => handleChange(item.key)}
            className={`inline-flex min-h-[44px] items-center justify-center gap-1.5 rounded-ios-sm px-2 py-2 text-[11px] font-medium transition-colors sm:px-4 sm:text-sm disabled:cursor-not-allowed disabled:opacity-50 ${
              active ? 'bg-primary text-white' : 'bg-card text-text-secondary hover:bg-border'
            }`}
          >
            {item.icon && <Icon name={item.icon} className="h-4 w-4 flex-shrink-0" />}
            <span className="truncate">{item.label}</span>
            {item.count !== undefined && (
              <span
                className={`hidden min-w-5 items-center justify-center rounded-full px-1.5 py-0.5 text-[10px] sm:inline-flex ${
                  active ? 'bg-white/20 text-white' : 'bg-bg text-text-secondary'
                }`}
              >
                {item.count}
              </span>
            )}
            {item.dot && (
              <span className={`h-2 w-2 flex-shrink-0 rounded-full ${DOT_CLASS[item.dot]}`} aria-hidden="true" />
            )}
          </button>
        )
      })}
    </div>
  )
}
