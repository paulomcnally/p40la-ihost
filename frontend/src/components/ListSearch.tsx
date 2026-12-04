import { useRef } from 'react'
import { Icon } from './Icons'
import { useI18nStore } from '../stores/i18nStore'

export interface ListSearchProps {
  value: string
  onChange: (value: string) => void
  resultCount?: number
}

// ListSearch es la barra de búsqueda de los listados (SPEC-184).
// No se autoenfoca, limpia con Escape y anuncia el conteo en role="status".
export default function ListSearch({ value, onChange, resultCount }: ListSearchProps) {
  const { t } = useI18nStore()
  const inputRef = useRef<HTMLInputElement>(null)
  const statusText = value.trim() === ''
    ? ''
    : resultCount === 0
      ? t('app.no_results')
      : resultCount !== undefined
        ? `${resultCount} ${t('app.search_results')}`
        : ''

  const clear = () => {
    onChange('')
    inputRef.current?.focus()
  }

  return (
    <div role="search" aria-label={t('app.search')} className="mb-4">
      <div className="relative">
        <span
          aria-hidden="true"
          className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-text-secondary pointer-events-none"
        >
          <Icon name="search" className="w-5 h-5" />
        </span>
        <input
          ref={inputRef}
          type="search"
          value={value}
          onChange={(e) => onChange(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Escape') {
              e.preventDefault()
              onChange('')
            }
          }}
          maxLength={100}
          autoComplete="off"
          spellCheck={false}
          placeholder={t('app.search')}
          aria-label={t('app.search')}
          className="w-full pl-10 pr-14 py-2 min-h-[44px] bg-card text-text placeholder:text-text-secondary border border-border rounded-ios focus:outline-none focus:border-primary [&::-webkit-search-cancel-button]:hidden [&::-webkit-search-decoration]:hidden"
        />
        {value !== '' && (
          <button
            type="button"
            onClick={clear}
            aria-label={t('app.clear_search')}
            className="absolute right-1 top-1/2 -translate-y-1/2 w-11 h-11 rounded-full flex items-center justify-center text-text-secondary hover:bg-bg focus:outline-none focus-visible:ring-2 focus-visible:ring-primary"
          >
            <Icon name="cancel" className="w-4 h-4" />
          </button>
        )}
      </div>
      <span role="status" aria-live="polite" className="sr-only">{statusText}</span>
    </div>
  )
}
