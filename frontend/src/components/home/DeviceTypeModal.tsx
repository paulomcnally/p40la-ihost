import { useEffect, useState } from 'react'
import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import { useToast } from '../Toast'
import { Icon } from '../Icons'
import { Field, Modal, PrimaryButton, SecondaryButton, TextInput } from '../rental/RentalUI'
import type { HomeDeviceType } from '../../types/homeDevice'

interface DeviceTypeModalProps {
  open: boolean
  onClose: () => void
  onCreated: (type: HomeDeviceType) => void
}

export default function DeviceTypeModal({ open, onClose, onCreated }: DeviceTypeModalProps) {
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const [name, setName] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (!open) {
      setName('')
      setError('')
      setSubmitting(false)
    }
  }, [open])

  const handleSubmit = async () => {
    setError('')
    const trimmed = name.trim()
    if (!trimmed) {
      setError(t('homeDevice.type_name_required'))
      return
    }
    setSubmitting(true)
    try {
      const created = await api.homeDevice.types.create({ name: trimmed, icon: 'other' })
      if (!created) throw new Error(t('errors.generic'))
      showToast(t('homeDevice.type_created_ok'), 'success')
      onCreated(created)
      onClose()
    } catch (err) {
      setError(err instanceof Error ? err.message : t('errors.generic'))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal
      open={open}
      title={t('homeDevice.type_modal_title')}
      onClose={() => { if (!submitting) onClose() }}
      footer={(
        <>
          <SecondaryButton type="button" onClick={onClose} disabled={submitting}>
            {t('app.cancel')}
          </SecondaryButton>
          <PrimaryButton type="button" onClick={handleSubmit} disabled={submitting}>
            <Icon name="save" className="w-4 h-4" />
            {submitting ? t('app.saving') : t('app.create')}
          </PrimaryButton>
        </>
      )}
    >
      <p className="text-sm text-text-secondary">{t('homeDevice.type_modal_hint')}</p>
      <Field label={t('homeDevice.type_name')} error={error || undefined}>
        <TextInput
          value={name}
          onChange={(event) => setName(event.target.value)}
          placeholder={t('homeDevice.type_name_placeholder')}
          maxLength={80}
          autoFocus
          required
        />
      </Field>
    </Modal>
  )
}
