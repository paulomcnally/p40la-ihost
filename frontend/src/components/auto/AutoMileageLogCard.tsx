import CardMenu from '../CardMenu'
import { Icon } from '../Icons'
import { useI18nStore } from '../../stores/i18nStore'
import { api } from '../../api'
import { FuelBarGauge, formatBarValue, fuelPercent } from './FuelBarSelector'
import type { AutoMileageLog } from '../../types'

type Props = {
  item: AutoMileageLog
  fuelBars?: number | null
  fuelApplicable?: boolean
  onEdit: () => void
  onDelete: () => void
}

// AutoMileageLogCard muestra un registro de kilometraje en modo lectura
// (SPEC-192), con su nivel de combustible en barras cuando aplica.
export default function AutoMileageLogCard({ item, fuelBars, fuelApplicable = false, onEdit, onDelete }: Props) {
  const { t } = useI18nStore()
  const showFuel = fuelApplicable && item.fuel_level != null && !!fuelBars && fuelBars >= 2
  const percent = item.fuel_level != null && fuelBars
    ? (item.fuel_percent != null ? Math.round(item.fuel_percent) : fuelPercent(item.fuel_level, fuelBars))
    : 0
  const fuelText = item.fuel_level != null && fuelBars
    ? t('autos.mileage.fuel_value_text')
        .replace('{value}', formatBarValue(item.fuel_level))
        .replace('{bars}', String(fuelBars))
        .replace('{percent}', String(percent))
    : ''

  return (
    <article className="rounded-ios-sm border border-border bg-bg p-3 sm:p-4">
      <div className="flex items-start gap-3">
        <div aria-hidden className="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-ios bg-primary/10 text-primary">
          <Icon name="toll" className="h-4 w-4" />
        </div>
        <div className="min-w-0 flex-1">
          <h3 className="break-words text-sm font-semibold leading-snug tabular-nums">
            {item.mileage.toLocaleString()} km
          </h3>
          <p className="mt-0.5 text-sm text-text-secondary">
            {item.recorded_at.replace('T', ' ')}
          </p>
          {showFuel && (
            <div
              className="mt-2 flex flex-wrap items-center gap-2"
              aria-label={fuelText}
            >
              <FuelBarGauge bars={fuelBars as number} value={item.fuel_level as number} />
              <span className="inline-flex items-center gap-1 rounded-full border border-border bg-card px-2 py-0.5 text-xs text-text-secondary tabular-nums">
                {formatBarValue(item.fuel_level as number)} / {fuelBars} {t('autos.mileage.fuel_unit_bars')} · {percent} %
              </span>
            </div>
          )}
          {item.note && (
            <p className="mt-2 break-words text-sm text-text whitespace-pre-wrap">{item.note}</p>
          )}
          {item.photo_updated_at && (
            <a
              href={api.autos.mileageLogPhotoUrl(item.auto_id, item.id, item.photo_updated_at)}
              target="_blank"
              rel="noreferrer"
              className="mt-2 block w-fit overflow-hidden rounded-ios-sm border border-border"
              aria-label={t('autos.mileage.photo_open')}
            >
              <img
                src={api.autos.mileageLogPhotoUrl(item.auto_id, item.id, item.photo_updated_at)}
                alt={t('autos.mileage.photo')}
                className="h-20 w-28 object-cover"
              />
            </a>
          )}
        </div>
        <CardMenu
          inline
          size="lg"
          options={[
            { label: t('app.edit'), icon: 'edit', onClick: onEdit },
            { label: t('app.delete'), icon: 'delete', danger: true, onClick: onDelete },
          ]}
        />
      </div>
    </article>
  )
}
