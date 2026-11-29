import { useEffect, useState } from 'react'
import { api } from '../api'
import { useI18nStore } from '../stores/i18nStore'
import { Icon } from './Icons'
import Select from './Select'

export default function IgnoreInspectionModal({
  autoId,
  years,
  defaultYear,
  onSaved,
  onCancel,
}: {
  autoId: number
  years: number[]
  defaultYear?: number
  onSaved: () => void
  onCancel: () => void
}) {
  const { t } = useI18nStore()
  const [inspectionYear, setInspectionYear] = useState<number>(defaultYear ?? years[0] ?? 0)
  const [reason, setReason] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (years.length === 0) {
      setInspectionYear(0)
      return
    }
    if (!years.includes(inspectionYear)) {
      setInspectionYear(defaultYear && years.includes(defaultYear) ? defaultYear : years[0])
    }
  }, [years, defaultYear, inspectionYear])

  const yearOptions = years.map((year) => ({ value: year, label: String(year) }))
  const canSubmit = years.length > 0 && inspectionYear > 0 && !submitting

  const handleSubmit = async () => {
    setError('')
    if (!inspectionYear) {
      setError(t('autos.inspections.select_year'))
      return
    }
    setSubmitting(true)
    try {
      await api.autos.ignoreInspection(autoId, {
        inspection_year: inspectionYear,
        reason: reason.trim() || undefined,
      })
      onSaved()
    } catch (err) {
      const message = err instanceof Error ? err.message : ''
      setError(
        message.includes('ya tiene')
          ? t('autos.inspections.ignore_conflict')
          : message || t('autos.inspections.save_error'),
      )
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-[60] p-4">
      <div
        className="bg-card rounded-ios shadow-ios w-full max-w-lg max-h-[90vh] flex flex-col"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="p-4 border-b border-border flex items-center justify-between gap-3">
          <h3 className="text-lg font-bold">{t('autos.inspections.ignore_title')}</h3>
          <button
            type="button"
            onClick={onCancel}
            className="p-2 text-text-secondary hover:text-text rounded-full transition-colors"
            aria-label={t('app.cancel')}
          >
            <Icon name="cancel" className="w-5 h-5" />
          </button>
        </div>

        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          {years.length === 0 ? (
            <div className="text-center py-6">
              <div className="w-12 h-12 mx-auto mb-3 text-text-secondary opacity-50">
                <Icon name="calendar" className="w-full h-full" />
              </div>
              <p className="text-text-secondary">{t('autos.inspections.ignore_empty')}</p>
            </div>
          ) : (
            <>
              <div>
                <label className="block text-sm font-medium mb-1">{t('autos.inspections.ignore_year')}</label>
                <Select
                  options={yearOptions}
                  value={inspectionYear}
                  onChange={(value) => setInspectionYear(Number(value))}
                  placeholder={t('autos.inspections.select_year')}
                />
              </div>

              <div>
                <label className="block text-sm font-medium mb-1">{t('autos.inspections.ignore_reason')}</label>
                <textarea
                  value={reason}
                  onChange={(e) => setReason(e.target.value)}
                  placeholder={t('autos.inspections.ignore_reason_placeholder')}
                  rows={2}
                  className="w-full px-3 py-2 bg-card text-text border border-border rounded-ios-sm focus:outline-none focus:border-primary placeholder:text-text-secondary"
                />
              </div>

              <p className="text-xs text-text-secondary">{t('autos.inspections.ignore_hint')}</p>
              {error && <p className="text-sm text-danger">{error}</p>}
            </>
          )}
        </div>

        <div className="p-4 border-t border-border flex justify-end gap-3">
          <button
            type="button"
            onClick={onCancel}
            className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors min-h-[44px]"
          >
            {t('app.cancel')}
          </button>
          <button
            type="button"
            onClick={handleSubmit}
            disabled={!canSubmit}
            className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors min-h-[44px]"
          >
            {submitting ? t('app.saving') : t('autos.inspections.ignore_confirm')}
          </button>
        </div>
      </div>
    </div>
  )
}
