import { useEffect, useRef, useState } from 'react'
import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import { Icon } from '../Icons'
import Select from '../Select'
import { useToast } from '../Toast'
import type { Currency, PensionCategory } from '../../types'

const inputCls =
  'w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text focus:outline-none focus:border-primary min-h-[44px]'

interface AddPensionCategoryModalProps {
  onClose: () => void
  onCreated: (category: PensionCategory) => void
  /** Monedas ya usadas por categorías existentes, para no perderlas del selector. */
  extraCurrencyCodes?: string[]
}

// AddPensionCategoryModal crea una categoría de pensión sin salir de la página
// de registros (SPEC-181). Reutiliza POST /api/pension-categories.
export default function AddPensionCategoryModal({
  onClose,
  onCreated,
  extraCurrencyCodes = [],
}: AddPensionCategoryModalProps) {
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const [name, setName] = useState('')
  const [touched, setTouched] = useState(false)
  const [sharePercent, setSharePercent] = useState<50 | 100>(50)
  const [currency, setCurrency] = useState('NIO')
  const [currencies, setCurrencies] = useState<Currency[]>([])
  const [creating, setCreating] = useState(false)
  const nameRef = useRef<HTMLInputElement>(null)

  const nameError = touched && !name.trim()

  useEffect(() => {
    nameRef.current?.focus()
    api.currencies
      .list()
      .then((data) => setCurrencies(Array.isArray(data) ? data : []))
      .catch(() => setCurrencies([]))
  }, [])

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !creating) onClose()
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [creating, onClose])

  const shareOptions = [
    { value: 50, label: t('pensionImport.share_shared') },
    { value: 100, label: t('pensionImport.share_full') },
  ]

  const knownCodes = new Set<string>(['NIO', 'USD', ...extraCurrencyCodes])
  for (const c of currencies) knownCodes.add(c.code)
  const currencyOptions = [...knownCodes].map((code) => {
    const found = currencies.find((c) => c.code === code)
    return { value: code, label: found ? `${code} · ${found.name}` : code }
  })

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!name.trim() || creating) {
      setTouched(true)
      return
    }
    setCreating(true)
    try {
      const created = await api.pensionCategories.create({
        name: name.trim(),
        description: '',
        auto_generate: false,
        share_percent: sharePercent,
        currency,
      })
      if (created) {
        showToast(t('categorias.created'), 'success')
        onCreated(created)
      }
    } catch (err: any) {
      showToast(err?.message || t('categorias.save_error'), 'error')
    } finally {
      setCreating(false)
    }
  }

  return (
    <div className="fixed inset-0 bg-black/40 flex items-center justify-center z-[60] p-4">
      <div
        className="bg-card rounded-ios shadow-ios-lg w-full max-w-md max-h-[90vh] overflow-y-auto"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between px-5 pt-4">
          <h3 className="text-base sm:text-lg font-semibold">{t('categorias.new')}</h3>
          <button
            type="button"
            onClick={onClose}
            disabled={creating}
            className="w-8 h-8 rounded-full flex items-center justify-center hover:bg-bg transition-colors disabled:opacity-50"
            aria-label={t('app.cancel')}
          >
            <Icon name="cancel" className="w-4 h-4" />
          </button>
        </div>
        <form onSubmit={handleSubmit} className="p-5 space-y-4">
          <div>
            <label className="block text-sm font-medium mb-1" htmlFor="new-pension-category-name">
              {t('categorias.name')} *
            </label>
            <input
              id="new-pension-category-name"
              ref={nameRef}
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              onBlur={() => setTouched(true)}
              className={inputCls}
              placeholder={t('categorias.name_placeholder')}
              autoComplete="off"
              required
              aria-invalid={nameError}
            />
            {nameError && <p className="text-xs text-red-500 dark:text-red-400 mt-1">{t('errors.required')}</p>}
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">{t('pensionImport.share')}</label>
            <Select
              options={shareOptions}
              value={sharePercent}
              onChange={(v) => setSharePercent(Number(v) as 50 | 100)}
            />
            <p className="text-xs text-text-secondary mt-1">{t('categorias.share_hint')}</p>
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">{t('pensionImport.currency')}</label>
            <Select
              options={currencyOptions}
              value={currency}
              onChange={(v) => setCurrency(String(v))}
              searchable
              searchPlaceholder={t('app.search')}
            />
          </div>
          <div className="flex justify-end gap-3 pt-4 border-t border-border">
            <button
              type="button"
              onClick={onClose}
              disabled={creating}
              className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors min-h-[44px]"
            >
              {t('app.cancel')}
            </button>
            <button
              type="submit"
              disabled={creating || !name.trim()}
              className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors min-h-[44px]"
            >
              {creating ? t('app.saving') : t('app.create')}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
