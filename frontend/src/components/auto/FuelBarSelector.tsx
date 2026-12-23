import { useI18nStore } from '../../stores/i18nStore'

// Helpers de barras de combustible (SPEC-192).
export function formatBarValue(value: number): string {
  const rounded = Math.round(value * 2) / 2
  const whole = Math.floor(rounded)
  const isHalf = Math.abs(rounded - whole - 0.5) < 1e-9
  if (isHalf) return `${whole}½`
  return String(rounded)
}

export function fuelPercent(level: number, bars: number): number {
  if (bars <= 0) return 0
  return Math.round((level / bars) * 100)
}

export function clampFuelLevel(value: number, bars: number): number {
  const snapped = Math.round(value * 2) / 2
  return Math.min(bars, Math.max(1, snapped))
}

type SelectorProps = {
  bars: number
  value: number | ''
  onChange: (value: number) => void
  disabled?: boolean
  labelledBy?: string
  describedBy?: string
  ariaInvalid?: boolean
}

// FuelBarSelector elige el nivel de combustible en barras: clic en una barra
// fija el entero y los botones −/+ o las flechas del teclado cambian media
// barra (SPEC-192).
export function FuelBarSelector({
  bars,
  value,
  onChange,
  disabled = false,
  labelledBy,
  describedBy,
  ariaInvalid = false,
}: SelectorProps) {
  const { t } = useI18nStore()
  const current = value === '' ? 1 : value
  const pct = value === '' ? 0 : fuelPercent(value, bars)
  const fillClass = pct < 20 ? 'bg-danger' : pct < 40 ? 'bg-warning' : 'bg-primary'

  const handleKeyDown = (event: React.KeyboardEvent<HTMLDivElement>) => {
    if (disabled) return
    let next = value === '' ? 1 : value
    switch (event.key) {
      case 'ArrowRight':
      case 'ArrowUp':
        next += 0.5
        break
      case 'ArrowLeft':
      case 'ArrowDown':
        next -= 0.5
        break
      case 'PageUp':
        next += 1
        break
      case 'PageDown':
        next -= 1
        break
      case 'Home':
        next = 1
        break
      case 'End':
        next = bars
        break
      default:
        return
    }
    event.preventDefault()
    onChange(clampFuelLevel(next, bars))
  }

  const decrease = () => {
    if (value === '') return
    onChange(clampFuelLevel(value - 0.5, bars))
  }
  const increase = () => {
    if (value === '') {
      onChange(1)
      return
    }
    onChange(clampFuelLevel(value + 0.5, bars))
  }

  const valueText =
    value === ''
      ? `— / ${bars}`
      : `${formatBarValue(value)} / ${bars} · ${pct} %`

  return (
    <div>
      <div
        role="slider"
        tabIndex={disabled ? -1 : 0}
        aria-labelledby={labelledBy}
        aria-valuemin={1}
        aria-valuemax={bars}
        aria-valuenow={current}
        aria-valuetext={valueText}
        aria-disabled={disabled}
        aria-invalid={ariaInvalid || undefined}
        aria-describedby={describedBy}
        onKeyDown={handleKeyDown}
        className={`flex items-end gap-1.5 overflow-x-auto rounded-ios-sm border border-border bg-bg p-2 min-h-[68px] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary ${
          disabled ? 'opacity-60 cursor-not-allowed' : ''
        }`}
      >
        {Array.from({ length: bars }, (_, index) => {
          const position = index + 1
          const fraction = value === '' ? 0 : Math.min(1, Math.max(0, value - (position - 1)))
          return (
            <div
              key={position}
              aria-hidden
              onClick={() => {
                if (!disabled) onChange(position)
              }}
              className={`relative h-14 min-w-[22px] flex-1 overflow-hidden rounded-[4px] border border-border bg-card ${
                disabled ? '' : 'cursor-pointer'
              }`}
            >
              {fraction > 0 && (
                <div
                  className={`absolute bottom-0 left-0 right-0 ${fillClass}`}
                  style={{ height: `${fraction * 100}%` }}
                />
              )}
            </div>
          )
        })}
      </div>

      <div className="mt-2 flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={decrease}
            disabled={disabled || value === '' || value <= 1}
            aria-label={t('autos.mileage.fuel_decrease')}
            className="flex min-h-[44px] min-w-[44px] items-center justify-center rounded-ios-sm border border-border bg-card px-3 text-text disabled:opacity-40"
          >
            <span aria-hidden className="text-lg font-semibold">−</span>
          </button>
          <button
            type="button"
            onClick={increase}
            disabled={disabled || (value !== '' && value >= bars)}
            aria-label={t('autos.mileage.fuel_increase')}
            className="flex min-h-[44px] min-w-[44px] items-center justify-center rounded-ios-sm border border-border bg-card px-3 text-text disabled:opacity-40"
          >
            <span aria-hidden className="text-lg font-semibold">+</span>
          </button>
        </div>
        <span aria-live="polite" className="text-sm text-text-secondary tabular-nums">
          {valueText}
        </span>
      </div>
    </div>
  )
}

type GaugeProps = {
  bars: number
  value: number
}

// FuelBarGauge dibuja el nivel en barras compactas de solo lectura.
export function FuelBarGauge({ bars, value }: GaugeProps) {
  const pct = fuelPercent(value, bars)
  const fillClass = pct < 20 ? 'bg-danger' : pct < 40 ? 'bg-warning' : 'bg-primary'
  return (
    <div aria-hidden className="flex items-end gap-0.5 h-5">
      {Array.from({ length: bars }, (_, index) => {
        const position = index + 1
        const fraction = Math.min(1, Math.max(0, value - (position - 1)))
        return (
          <div
            key={position}
            className="relative h-full w-1.5 overflow-hidden rounded-[2px] border border-border bg-card"
          >
            {fraction > 0 && (
              <div
                className={`absolute bottom-0 left-0 right-0 ${fillClass}`}
                style={{ height: `${fraction * 100}%` }}
              />
            )}
          </div>
        )
      })}
    </div>
  )
}
