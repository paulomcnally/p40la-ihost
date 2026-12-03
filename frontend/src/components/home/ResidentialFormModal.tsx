import { useState } from 'react'
import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import { Icon } from '../Icons'
import type { Residential } from '../../types/residential'

interface ResidentialFormModalProps {
  initial?: Residential | null
  onSaved: (residential: Residential) => void
  onCancel: () => void
}

export default function ResidentialFormModal({ initial, onSaved, onCancel }: ResidentialFormModalProps) {
  const { t } = useI18nStore()
  const isEdit = !!initial
  const [name, setName] = useState(initial?.name ?? '')
  const [address, setAddress] = useState(initial?.address ?? '')
  const [notes, setNotes] = useState(initial?.notes ?? '')
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const trimmed = name.trim()
    if (!trimmed) {
      setError(t('residential.residential_required'))
      return
    }
    setSaving(true)
    setError('')
    try {
      const body = { name: trimmed, address: address.trim(), notes: notes.trim() }
      const saved = initial
        ? await api.residentials.update(initial.id, body)
        : await api.residentials.create(body)
      if (saved) onSaved(saved)
    } catch (err) {
      setError(err instanceof Error ? err.message : t('errors.generic'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center bg-black/50 p-4">
      <div className="w-full max-w-md rounded-ios bg-card shadow-ios-lg">
        <div className="flex items-center justify-between border-b border-border px-4 py-3">
          <h3 className="text-base font-semibold">{t(isEdit ? 'residential.edit' : 'residential.add')}</h3>
          <button
            type="button"
            onClick={onCancel}
            className="w-9 h-9 rounded-full flex items-center justify-center hover:bg-bg transition-colors"
            aria-label={t('app.close')}
          >
            <Icon name="cancel" className="w-5 h-5" />
          </button>
        </div>
        <form onSubmit={handleSubmit} className="space-y-4 p-4">
          <div>
            <label className="block text-sm font-medium mb-1">{t('home.name')}</label>
            <input
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text placeholder:text-text-secondary focus:outline-none focus:border-primary min-h-[44px]"
              required
            />
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">{t('residential.address')}</label>
            <input
              type="text"
              value={address}
              onChange={(e) => setAddress(e.target.value)}
              className="w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text placeholder:text-text-secondary focus:outline-none focus:border-primary min-h-[44px]"
            />
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">{t('residential.notes')}</label>
            <textarea
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
              rows={3}
              className="w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text placeholder:text-text-secondary focus:outline-none focus:border-primary"
            />
          </div>
          {error && <p className="text-sm text-danger">{error}</p>}
          <div className="flex justify-end gap-3 border-t border-border pt-4">
            <button
              type="button"
              onClick={onCancel}
              className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors flex items-center gap-2 min-h-[44px]"
            >
              <Icon name="cancel" className="w-4 h-4" />
              {t('app.cancel')}
            </button>
            <button
              type="submit"
              disabled={saving}
              className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors flex items-center gap-2 min-h-[44px]"
            >
              <Icon name="save" className="w-4 h-4" />
              {t('app.save')}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
