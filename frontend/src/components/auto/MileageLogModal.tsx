import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import { useToast } from '../Toast'
import { Icon } from '../Icons'
import NumberInput from '../NumberInput'
import PhotoField from '../PhotoField'
import { FuelBarSelector, fuelPercent, formatBarValue } from './FuelBarSelector'
import { vehicleCapabilities } from '../../constants/vehicleTypes'
import type { Auto, AutoMileageLog } from '../../types'

const fieldClass =
  'w-full px-3 py-2 bg-card text-text border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px] placeholder:text-text-secondary'

function nowLocalMinute(): string {
  const now = new Date()
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}T${pad(now.getHours())}:${pad(now.getMinutes())}`
}

const RECORDED_AT_RE = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/

type Props = {
  auto: Auto
  log?: AutoMileageLog | null
  onSaved: () => void
  onCancel: () => void
}

type FieldErrors = {
  mileage?: string
  recorded_at?: string
  fuel_level?: string
  note?: string
  form?: string
}

export default function MileageLogModal({ auto, log, onSaved, onCancel }: Props) {
  const navigate = useNavigate()
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const isEditing = !!log

  const capabilities = vehicleCapabilities(auto.vehicle_type)
  const fuelApplicable = capabilities.fuelLogs && auto.fuel_type !== 'electric'
  const fuelBars = auto.fuel_bars ?? null
  const hasFuelBars = !!fuelBars && fuelBars >= 2

  const [mileage, setMileage] = useState<number | ''>(log?.mileage ?? '')
  const [recordedAt, setRecordedAt] = useState(log?.recorded_at ?? nowLocalMinute())
  const [fuelLevel, setFuelLevel] = useState<number | ''>(log?.fuel_level ?? '')
  const [note, setNote] = useState(log?.note ?? '')
  const [photoFile, setPhotoFile] = useState<File | null>(null)
  const [photoPreview, setPhotoPreview] = useState<string | null>(null)
  const [removePhoto, setRemovePhoto] = useState(false)
  const [errors, setErrors] = useState<FieldErrors>({})
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (!photoFile) {
      setPhotoPreview(null)
      return
    }
    const url = URL.createObjectURL(photoFile)
    setPhotoPreview(url)
    return () => URL.revokeObjectURL(url)
  }, [photoFile])

  const existingPhotoUrl = !removePhoto && log?.photo_updated_at
    ? api.autos.mileageLogPhotoUrl(auto.id, log.id, log.photo_updated_at)
    : null
  const photoValue = photoPreview ?? existingPhotoUrl

  const showFuelSelector = fuelApplicable && hasFuelBars
  const missingFuelBars = fuelApplicable && !hasFuelBars
  const percent = useMemo(
    () => (fuelLevel !== '' && fuelBars ? fuelPercent(fuelLevel, fuelBars) : 0),
    [fuelLevel, fuelBars],
  )

  const validate = (): FieldErrors => {
    const next: FieldErrors = {}
    if (mileage === '' || !Number.isInteger(mileage) || mileage <= 0) {
      next.mileage = t('autos.mileage.errors.mileage_required')
    }
    if (!recordedAt) {
      next.recorded_at = t('autos.mileage.errors.recorded_at_required')
    } else if (!RECORDED_AT_RE.test(recordedAt) || Number.isNaN(new Date(recordedAt).getTime())) {
      next.recorded_at = t('autos.mileage.errors.recorded_at_invalid')
    }
    if (Array.from(note.trim()).length > 1000) {
      next.note = t('autos.mileage.errors.note_too_long')
    }
    if (showFuelSelector) {
      if (fuelLevel === '' || fuelBars === null) {
        next.fuel_level = t('autos.mileage.errors.fuel_required')
      } else if (fuelLevel < 1 || fuelLevel > fuelBars || Math.abs(fuelLevel * 2 - Math.round(fuelLevel * 2)) > 1e-9) {
        next.fuel_level = t('autos.mileage.errors.fuel_out_of_range').replace('{bars}', String(fuelBars))
      }
    }
    return next
  }

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault()
    if (submitting) return
    setErrors({})
    const next = validate()
    if (Object.keys(next).length > 0) {
      setErrors(next)
      return
    }
    setSubmitting(true)
    try {
      const body = {
        mileage: Number(mileage),
        recorded_at: recordedAt,
        note: note.trim(),
        ...(showFuelSelector && fuelLevel !== '' ? { fuel_level: Number(fuelLevel) } : {}),
      }
      const saved = isEditing && log
        ? await api.autos.updateMileageLog(auto.id, log.id, body)
        : await api.autos.createMileageLog(auto.id, body)
      if (!saved) throw new Error(t('autos.mileage.save_error'))
      try {
        if (photoFile) {
          const uploaded = await api.autos.uploadMileageLogPhoto(auto.id, saved.id, photoFile)
          if (!uploaded) throw new Error(t('autos.mileage.photo_save_error'))
        } else if (isEditing && removePhoto && log?.photo_updated_at) {
          const removed = await api.autos.deleteMileageLogPhoto(auto.id, log.id)
          if (!removed) throw new Error(t('autos.mileage.photo_save_error'))
        }
      } catch {
        showToast(t('autos.mileage.photo_save_error'), 'error')
      }
      onSaved()
    } catch (err: unknown) {
      const code = (err as { code?: string })?.code
      const message = err instanceof Error ? err.message : ''
      if (code === 'mileage_out_of_order') {
        setErrors({ mileage: t('autos.mileage.errors.mileage_out_of_order') })
      } else if (code === 'fuel_level_out_of_range') {
        setErrors({
          fuel_level: t('autos.mileage.errors.fuel_level_out_of_range').replace('{bars}', String(fuelBars ?? '')),
        })
      } else if (code === 'fuel_level_required') {
        setErrors({ fuel_level: t('autos.mileage.errors.fuel_required') })
      } else if (code === 'fuel_bars_required') {
        setErrors({ form: t('autos.mileage.fuel_missing_hint') })
      } else if (code === 'not_found') {
        setErrors({ form: t('autos.mileage.errors.not_found') })
      } else if (code === 'invalid_request' && Array.from(note.trim()).length > 1000) {
        setErrors({ note: t('autos.mileage.errors.note_too_long') })
      } else {
        showToast(message || t('autos.mileage.save_error'), 'error')
        setErrors({ form: message || t('autos.mileage.errors.invalid') })
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-[60] p-4">
      <div
        className="bg-card rounded-ios shadow-ios w-full max-w-lg max-h-[90vh] flex flex-col"
        onClick={(event) => event.stopPropagation()}
      >
        <div className="p-4 border-b border-border flex items-center justify-between gap-3">
          <h3 className="text-lg font-bold">
            {isEditing ? t('autos.mileage.edit') : t('autos.mileage.add')}
          </h3>
          <button
            type="button"
            onClick={onCancel}
            className="p-2 text-text-secondary hover:text-text rounded-full transition-colors"
            aria-label={t('app.close')}
          >
            <Icon name="cancel" className="w-5 h-5" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="flex min-h-0 flex-1 flex-col" noValidate>
          <div className="flex-1 overflow-y-auto p-4 space-y-4">
            <div>
              <label htmlFor="mileage-value" className="block text-sm font-medium mb-1">
                {t('autos.mileage.mileage')} *
              </label>
              <NumberInput
                id="mileage-value"
                value={mileage}
                onValueChange={(value) => {
                  setMileage(value)
                  if (errors.mileage) setErrors((prev) => ({ ...prev, mileage: undefined }))
                }}
                inputMode="numeric"
                placeholder={t('autos.mileage.mileage_placeholder')}
                min={1}
                required
                disabled={submitting}
                aria-invalid={!!errors.mileage}
                aria-describedby={errors.mileage ? 'mileage-value-error' : undefined}
              />
              {errors.mileage && (
                <p id="mileage-value-error" role="alert" className="mt-1 text-sm text-danger">
                  {errors.mileage}
                </p>
              )}
            </div>

            <div>
              <label htmlFor="mileage-recorded-at" className="block text-sm font-medium mb-1">
                {t('autos.mileage.recorded_at')} *
              </label>
              <input
                id="mileage-recorded-at"
                type="datetime-local"
                value={recordedAt}
                onChange={(event) => {
                  setRecordedAt(event.target.value)
                  if (errors.recorded_at) setErrors((prev) => ({ ...prev, recorded_at: undefined }))
                }}
                className={fieldClass}
                required
                disabled={submitting}
                aria-invalid={!!errors.recorded_at}
                aria-describedby={errors.recorded_at ? 'mileage-recorded-at-error' : undefined}
              />
              {errors.recorded_at && (
                <p id="mileage-recorded-at-error" role="alert" className="mt-1 text-sm text-danger">
                  {errors.recorded_at}
                </p>
              )}
            </div>

            <div>
              <label htmlFor="mileage-note" className="block text-sm font-medium mb-1">
                {t('autos.mileage.note')}
              </label>
              <input
                id="mileage-note"
                type="text"
                value={note}
                onChange={(event) => {
                  setNote(event.target.value)
                  if (errors.note) setErrors((prev) => ({ ...prev, note: undefined }))
                }}
                maxLength={1000}
                className={fieldClass}
                placeholder={t('autos.mileage.note_placeholder')}
                disabled={submitting}
                aria-invalid={!!errors.note}
                aria-describedby={errors.note ? 'mileage-note-error' : undefined}
              />
              {errors.note && (
                <p id="mileage-note-error" role="alert" className="mt-1 text-sm text-danger">
                  {errors.note}
                </p>
              )}
            </div>

            {showFuelSelector && fuelBars !== null && (
              <div>
                <label id="mileage-fuel-label" className="block text-sm font-medium mb-1">
                  {t('autos.mileage.fuel_level')} *
                </label>
                <p id="mileage-fuel-hint" className="mb-2 text-xs text-text-secondary">
                  {t('autos.mileage.fuel_level_hint')}
                </p>
                <FuelBarSelector
                  bars={fuelBars}
                  value={fuelLevel}
                  onChange={(value) => {
                    setFuelLevel(value)
                    if (errors.fuel_level) setErrors((prev) => ({ ...prev, fuel_level: undefined }))
                  }}
                  disabled={submitting}
                  labelledBy="mileage-fuel-label"
                  describedBy={errors.fuel_level ? 'mileage-fuel-hint mileage-fuel-error' : 'mileage-fuel-hint'}
                  ariaInvalid={!!errors.fuel_level}
                />
                {fuelLevel !== '' && (
                  <p className="mt-1 text-xs text-text-secondary tabular-nums">
                    {t('autos.mileage.fuel_value_text')
                      .replace('{value}', formatBarValue(fuelLevel))
                      .replace('{bars}', String(fuelBars))
                      .replace('{percent}', String(percent))}
                  </p>
                )}
                {errors.fuel_level && (
                  <p id="mileage-fuel-error" role="alert" className="mt-1 text-sm text-danger">
                    {errors.fuel_level}
                  </p>
                )}
              </div>
            )}

            {missingFuelBars && (
              <div className="rounded-ios-sm border border-border bg-bg p-3">
                <p className="text-sm font-medium">{t('autos.mileage.fuel_missing_title')}</p>
                <p className="mt-1 text-xs text-text-secondary">{t('autos.mileage.fuel_missing_hint')}</p>
                <button
                  type="button"
                  onClick={() => navigate(`/autos/edit/${auto.id}`)}
                  className="mt-2 inline-flex min-h-[44px] items-center gap-2 rounded-ios-sm bg-primary px-3 py-2 text-sm text-white hover:bg-primary-hover transition-colors"
                >
                  <Icon name="settings" className="w-4 h-4" />
                  {t('autos.mileage.fuel_missing_action')}
                </button>
              </div>
            )}

            <div>
              <PhotoField
                value={photoValue}
                aspect={4 / 3}
                label={t('autos.mileage.photo')}
                onFile={(file) => {
                  setPhotoFile(file)
                  setRemovePhoto(false)
                }}
                onRemove={() => {
                  setPhotoFile(null)
                  setRemovePhoto(true)
                }}
                disabled={submitting}
              />
              <p className="mt-1 text-xs text-text-secondary">{t('autos.mileage.photo_hint')}</p>
            </div>

            {errors.form && (
              <p role="alert" className="text-sm text-danger">{errors.form}</p>
            )}
          </div>

          <div className="p-4 border-t border-border flex justify-end gap-3">
            <button
              type="button"
              onClick={onCancel}
              className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors flex items-center gap-2 min-h-[44px]"
            >
              {t('app.cancel')}
            </button>
            <button
              type="submit"
              disabled={submitting || missingFuelBars}
              className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors flex items-center gap-2 min-h-[44px]"
            >
              <Icon name="save" className="w-4 h-4" />
              {submitting ? t('app.saving') : t('app.save')}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
