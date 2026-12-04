import { Icon } from './Icons'
import { useI18nStore } from '../stores/i18nStore'

export interface SearchNoResultsProps {
  onClear: () => void
}

// SearchNoResults distingue «sin datos» de «sin resultados» (SPEC-184).
// Se usa solo cuando hay datos y ninguno coincide con la búsqueda.
export default function SearchNoResults({ onClear }: SearchNoResultsProps) {
  const { t } = useI18nStore()
  return (
    <div className="bg-card rounded-ios shadow-ios p-8 sm:p-12 text-center max-w-md mx-auto">
      <div className="w-16 h-16 mx-auto mb-5 text-primary opacity-80">
        <Icon name="search" className="w-full h-full" />
      </div>
      <h3 className="text-lg sm:text-xl font-semibold mb-2">{t('app.no_results')}</h3>
      <p className="text-text-secondary mb-6">{t('app.search_no_results_hint')}</p>
      <button
        type="button"
        onClick={onClear}
        className="inline-flex items-center justify-center gap-2 px-4 py-2 rounded-ios-sm border border-border bg-card text-text hover:bg-bg transition-colors min-h-[44px]"
      >
        <Icon name="cancel" className="w-4 h-4" />
        {t('app.clear_search')}
      </button>
    </div>
  )
}
