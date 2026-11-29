import CardMenu from '../CardMenu'
import { Icon } from '../Icons'
import { useI18nStore } from '../../stores/i18nStore'
import type { AutoFuelLog } from '../../types'

type Props = {
  item: AutoFuelLog
  money: (amount: number, currencyId: number) => string
  onEdit: () => void
  onDelete: () => void
}

// AutoFuelLogCard muestra una carga de combustible en modo lectura (SPEC-175).
export default function AutoFuelLogCard({ item, money, onEdit, onDelete }: Props) {
  const { t } = useI18nStore()
  const unit = item.unit === 'gallons' ? t('autos.fuel.unit_gallons') : t('autos.fuel.unit_liters')
  const fuel = t(`autos.fuel_types.${item.fuel_type}`)

  return (
    <article className="rounded-ios-sm border border-border bg-bg p-3 sm:p-4">
      <div className="flex items-start gap-3">
        <div aria-hidden className="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-ios bg-primary/10 text-primary">
          <Icon name="fuel" className="h-4 w-4" />
        </div>
        <div className="min-w-0 flex-1">
          <h3 className="break-words text-sm font-semibold leading-snug">{item.institution_name}</h3>
          <div className="mt-1 flex flex-wrap items-center gap-1.5">
            <span className="inline-flex items-center rounded-full border border-border bg-card px-2 py-0.5 text-sm text-text-secondary">
              {fuel}
            </span>
            <span className="inline-flex items-center rounded-full border border-border bg-card px-2 py-0.5 text-sm text-text-secondary tabular-nums">
              {item.quantity.toLocaleString()} {unit}
            </span>
          </div>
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

      <div className="mt-3 flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1 border-t border-border pt-2">
        <span className="text-sm text-text-secondary">{item.filled_on}</span>
        <span className="text-lg font-semibold tabular-nums">{money(item.amount, item.currency_id)}</span>
      </div>
    </article>
  )
}
