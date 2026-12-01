import { useState } from 'react'
import { api } from '../api'
import { useI18nStore } from '../stores/i18nStore'
import { useToast } from './Toast'
import { Icon } from './Icons'
import Select from './Select'
import type { Institution } from '../types'

interface QuickInstitutionModalProps {
  title: string
  categoryID: number
  categoryName: string
  scope?: 'home' | 'auto' | 'both'
  onCreated: (institution: Institution) => void
  onClose: () => void
}

export default function QuickInstitutionModal({
  title,
  categoryID,
  categoryName,
  scope = 'both',
  onCreated,
  onClose,
}: QuickInstitutionModalProps) {
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const [name, setName] = useState('')
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  const handleCreate = async () => {
    const trimmed = name.trim()
    if (!trimmed) {
      setError(t('institutions.name_required'))
      return
    }
    if (!categoryID) {
      setError(t('errors.generic'))
      return
    }
    setSaving(true)
    setError('')
    try {
      const created = await api.institutions.create({
        name: trimmed,
        category_id: categoryID,
        scope,
      })
      if (created) {
        showToast(t('institutions.created'), 'success')
        onCreated(created)
      }
      onClose()
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t('errors.generic'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <div
      className="fixed inset-0 bg-black/50 flex items-center justify-center z-[70] p-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby="quick-institution-title"
    >
      <div className="bg-card rounded-ios shadow-ios w-full max-w-sm">
        <div className="p-4 border-b border-border flex items-center justify-between gap-3">
          <h3 id="quick-institution-title" className="text-lg font-bold">{title}</h3>
          <button
            type="button"
            onClick={onClose}
            className="p-2 text-text-secondary hover:text-text rounded-full transition-colors"
            aria-label={t('app.close')}
          >
            <Icon name="cancel" className="w-5 h-5" />
          </button>
        </div>

        <div className="p-4 space-y-4">
          <div>
            <label className="block text-sm font-medium mb-1">{t('institutions.name')}</label>
            <input
              type="text"
              value={name}
              onChange={(event) => {
                setName(event.target.value)
                if (error) setError('')
              }}
              placeholder={t('institutions.name_placeholder')}
              className="w-full px-3 py-2 bg-card text-text border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px] placeholder:text-text-secondary"
              autoFocus
            />
            {error && <p className="text-sm text-danger mt-1">{error}</p>}
          </div>
          {scope !== 'both' && (
            <div>
              <label className="block text-sm font-medium mb-1">{t('institutions.scope')}</label>
              <Select
                options={[{ value: scope, label: t(`institutions.scope_${scope}`) }]}
                value={scope}
                onChange={() => {}}
                disabled
              />
            </div>
          )}
          <p className="text-sm text-text-secondary">
            {t('autos.maintenances.workshop_category_hint').replace('{category}', categoryName)}
          </p>
        </div>

        <div className="p-4 border-t border-border flex justify-end gap-3">
          <button
            type="button"
            onClick={onClose}
            className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors min-h-[44px]"
          >
            {t('app.cancel')}
          </button>
          <button
            type="button"
            onClick={handleCreate}
            disabled={saving}
            className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors min-h-[44px]"
          >
            {saving ? t('app.saving') : t('app.create')}
          </button>
        </div>
      </div>
    </div>
  )
}
