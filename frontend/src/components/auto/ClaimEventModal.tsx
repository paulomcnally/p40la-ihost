import { useEffect, useMemo, useRef, useState } from 'react'
import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import { Icon } from '../Icons'
import DeleteModal from '../DeleteModal'
import { useToast } from '../Toast'
import type { AutoClaimEvent, AutoClaimEventAttachment } from '../../types'
import { claimEventErrorKey, claimEventMediaKind } from '../../utils/claimEvent'

type FieldError = { field: 'date' | 'title' | 'description'; messageKey: string }

type QueueItem = {
  key: string
  file: File
  previewUrl: string | null
  status: 'pending' | 'uploading' | 'error' | 'done'
  errorKey?: string
}

function todayISO(): string {
  const now = new Date()
  const offset = now.getTimezoneOffset()
  return new Date(now.getTime() - offset * 60 * 1000).toISOString().slice(0, 10)
}

function queueId(): string {
  return `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
}

// compressImage reduce fotos grandes a JPEG 2560 px, calidad 0.82 y descarta
// metadatos EXIF/GPS (REQ-020). Si el navegador no puede decodificar el
// formato, se sube el original.
async function compressImage(file: File): Promise<File> {
  if (!file.type.startsWith('image/') || file.type === 'image/heic' || file.size <= 1.5 * 1024 * 1024) {
    return file
  }
  try {
    const bitmap = await createImageBitmap(file)
    const maxSide = Math.max(bitmap.width, bitmap.height)
    const scale = maxSide > 2560 ? 2560 / maxSide : 1
    const canvas = document.createElement('canvas')
    canvas.width = Math.round(bitmap.width * scale)
    canvas.height = Math.round(bitmap.height * scale)
    const context = canvas.getContext('2d')
    if (!context) return file
    context.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
    bitmap.close()
    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.82))
    if (!blob) return file
    const baseName = file.name.replace(/\.[^.]+$/, '') || 'foto-demo'
    return new File([blob], `${baseName}.jpg`, { type: 'image/jpeg' })
  } catch {
    return file
  }
}

export default function ClaimEventModal({
  autoId,
  claimId,
  event,
  claimOccurredOn,
  onSaved,
  onClose,
  onEvidenceChanged,
}: {
  autoId: number
  claimId: number
  event?: AutoClaimEvent | null
  claimOccurredOn: string
  onSaved: () => void
  onClose: () => void
  onEvidenceChanged?: () => void
}) {
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const isEditing = Boolean(event)
  const today = todayISO()

  const [eventOn, setEventOn] = useState(event?.event_on ?? today)
  const [title, setTitle] = useState(event?.title ?? '')
  const [description, setDescription] = useState(event?.description ?? '')
  const [fieldError, setFieldError] = useState<FieldError | null>(null)
  const [formError, setFormError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [createdEvent, setCreatedEvent] = useState<AutoClaimEvent | null>(event ?? null)
  const [queue, setQueue] = useState<QueueItem[]>([])
  const [existing, setExisting] = useState<AutoClaimEventAttachment[]>(event?.attachments ?? [])
  const [deleteAttachment, setDeleteAttachment] = useState<AutoClaimEventAttachment | null>(null)
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [uploadErrorKey, setUploadErrorKey] = useState('')
  const fileInputRef = useRef<HTMLInputElement>(null)
  const cameraInputRef = useRef<HTMLInputElement>(null)
  const queueRef = useRef<QueueItem[]>([])
  const mountedRef = useRef(true)

  useEffect(() => {
    queueRef.current = queue
  }, [queue])

  useEffect(() => {
    return () => {
      mountedRef.current = false
      for (const item of queueRef.current) {
        if (item.previewUrl) URL.revokeObjectURL(item.previewUrl)
      }
    }
  }, [])

  const uploading = queue.some((item) => item.status === 'uploading')
  const pendingCount = queue.filter((item) => item.status !== 'done').length
  const busy = submitting || uploading
  const dateMax = useMemo(() => (today > claimOccurredOn ? today : claimOccurredOn), [today, claimOccurredOn])

  const clearError = (field: FieldError['field']) => {
    setFieldError((current) => (current?.field === field ? null : current))
  }

  const focusField = (field: FieldError['field']) => {
    const ids = { date: 'claim-event-date', title: 'claim-event-title', description: 'claim-event-description' }
    window.requestAnimationFrame(() => {
      const target = document.getElementById(ids[field])
      target?.scrollIntoView({ block: 'center' })
      target?.focus({ preventScroll: true })
    })
  }

  const validate = (): FieldError | null => {
    if (!eventOn) return { field: 'date', messageKey: 'autos.claims.events.errors.date_required' }
    if (eventOn < claimOccurredOn) return { field: 'date', messageKey: 'autos.claims.events.errors.date_before_claim' }
    if (eventOn > today) return { field: 'date', messageKey: 'autos.claims.events.errors.date_future' }
    const cleanTitle = title.trim()
    if (!cleanTitle) return { field: 'title', messageKey: 'autos.claims.events.errors.title_required' }
    if (cleanTitle.length > 120) return { field: 'title', messageKey: 'autos.claims.events.errors.title_too_long' }
    if (description.trim().length > 2000) {
      return { field: 'description', messageKey: 'autos.claims.events.errors.description_too_long' }
    }
    return null
  }

  const addFiles = async (files: FileList | null) => {
    if (!files || files.length === 0) return
    const prepared: QueueItem[] = []
    for (const original of Array.from(files)) {
      const file = await compressImage(original)
      prepared.push({
        key: queueId(),
        file,
        previewUrl: file.type.startsWith('image/') ? URL.createObjectURL(file) : null,
        status: 'pending',
      })
    }
    if (!mountedRef.current) return
    setQueue((current) => [...current, ...prepared])
    setUploadErrorKey('')
    if (isEditing && createdEvent) {
      await uploadPrepared(createdEvent.id, prepared)
    }
  }

  const uploadPrepared = async (eventId: number, items: QueueItem[]): Promise<boolean> => {
    let allOk = true
    for (const item of items) {
      if (item.status === 'done') continue
      setQueue((current) => current.map((entry) => (entry.key === item.key ? { ...entry, status: 'uploading' } : entry)))
      try {
        await api.autos.claims.events.attachments.add(autoId, claimId, eventId, item.file)
        setQueue((current) => current.map((entry) => (entry.key === item.key ? { ...entry, status: 'done' } : entry)))
        onEvidenceChanged?.()
      } catch (err) {
        allOk = false
        const message = err instanceof Error ? err.message : ''
        setQueue((current) =>
          current.map((entry) =>
            entry.key === item.key ? { ...entry, status: 'error', errorKey: claimEventErrorKey(message) } : entry,
          ),
        )
        setUploadErrorKey(claimEventErrorKey(message))
      }
    }
    return allOk
  }

  const retryUploads = async () => {
    if (!createdEvent) return
    setUploadErrorKey('')
    const ok = await uploadPrepared(createdEvent.id, queueRef.current)
    if (ok) {
      showToast(t('autos.claims.events.toasts.evidence_uploaded'), 'success')
      onSaved()
    }
  }

  const removeQueued = (key: string) => {
    setQueue((current) => {
      const target = current.find((item) => item.key === key)
      if (target?.previewUrl) URL.revokeObjectURL(target.previewUrl)
      return current.filter((item) => item.key !== key)
    })
  }

  const handleSubmit = async () => {
    setFormError('')
    const issue = validate()
    if (issue) {
      setFieldError(issue)
      focusField(issue.field)
      return
    }
    setFieldError(null)
    setSubmitting(true)
    try {
      const body = { event_on: eventOn, title: title.trim(), description: description.trim() }
      let savedEvent = createdEvent
      if (isEditing && event) {
        savedEvent = await api.autos.claims.events.update(autoId, claimId, event.id, body)
      } else if (!savedEvent) {
        savedEvent = await api.autos.claims.events.create(autoId, claimId, body)
      }
      if (!savedEvent) {
        setFormError(t('autos.claims.events.errors.save_error'))
        return
      }
      setCreatedEvent(savedEvent)
      if (!isEditing) {
        const pending = queueRef.current.filter((item) => item.status !== 'done')
        if (pending.length > 0) {
          const ok = await uploadPrepared(savedEvent.id, pending)
          if (!ok) return
        }
        showToast(t('autos.claims.events.toasts.created'), 'success')
      } else {
        showToast(t('autos.claims.events.toasts.updated'), 'success')
      }
      onSaved()
    } catch (err) {
      setFormError(err instanceof Error ? err.message : t('autos.claims.events.errors.save_error'))
    } finally {
      if (mountedRef.current) setSubmitting(false)
    }
  }

  const handleDeleteAttachment = async () => {
    if (!deleteAttachment || !createdEvent) return
    setDeleteBusy(true)
    try {
      await api.autos.claims.events.attachments.delete(autoId, claimId, createdEvent.id, deleteAttachment.id)
      setExisting((current) => current.filter((item) => item.id !== deleteAttachment.id))
      setDeleteAttachment(null)
      showToast(t('autos.claims.events.toasts.evidence_deleted'), 'success')
      onEvidenceChanged?.()
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('autos.claims.events.evidence.delete_error'), 'error')
    } finally {
      setDeleteBusy(false)
    }
  }

  const handleClose = () => {
    if (createdEvent && !isEditing) {
      onSaved()
      return
    }
    onClose()
  }

  const errorText = (field: FieldError['field']) =>
    fieldError?.field === field ? t(fieldError.messageKey) : ''

  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center bg-black/50 p-4">
      <div
        className="flex max-h-[90vh] w-full max-w-lg flex-col rounded-ios bg-card shadow-ios-lg"
        onClick={(event_) => event_.stopPropagation()}
      >
        <div className="flex items-center justify-between gap-3 border-b border-border p-4">
          <h3 className="text-lg font-bold">
            {isEditing ? t('autos.claims.events.edit') : t('autos.claims.events.add')}
          </h3>
          <button
            type="button"
            onClick={handleClose}
            aria-label={t('app.close')}
            className="rounded-full p-2 text-text-secondary transition-colors hover:text-text"
          >
            <Icon name="cancel" className="h-5 w-5" />
          </button>
        </div>

        <div className="flex-1 space-y-4 overflow-y-auto p-4">
          <div>
            <label htmlFor="claim-event-date" className="mb-1 block text-sm font-medium">
              {t('autos.claims.events.fields.date')}
              <span className="ml-0.5 text-danger" aria-hidden="true">*</span>
            </label>
            <input
              id="claim-event-date"
              type="date"
              value={eventOn}
              min={claimOccurredOn}
              max={dateMax}
              onChange={(event_) => {
                setEventOn(event_.target.value)
                clearError('date')
              }}
              aria-invalid={fieldError?.field === 'date'}
              aria-describedby={fieldError?.field === 'date' ? 'claim-event-date-error' : undefined}
              className="min-h-[44px] w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text focus:border-primary focus:outline-none"
              required
            />
            {errorText('date') && (
              <p id="claim-event-date-error" role="alert" className="mt-1 text-sm text-danger">
                {errorText('date')}
              </p>
            )}
          </div>

          <div>
            <label htmlFor="claim-event-title" className="mb-1 block text-sm font-medium">
              {t('autos.claims.events.fields.title')}
              <span className="ml-0.5 text-danger" aria-hidden="true">*</span>
            </label>
            <input
              id="claim-event-title"
              type="text"
              value={title}
              maxLength={140}
              onChange={(event_) => {
                setTitle(event_.target.value)
                clearError('title')
              }}
              aria-invalid={fieldError?.field === 'title'}
              aria-describedby={fieldError?.field === 'title' ? 'claim-event-title-error' : undefined}
              className="min-h-[44px] w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text focus:border-primary focus:outline-none"
              placeholder={t('autos.claims.events.fields.title')}
              required
            />
            {errorText('title') && (
              <p id="claim-event-title-error" role="alert" className="mt-1 text-sm text-danger">
                {errorText('title')}
              </p>
            )}
          </div>

          <div>
            <label htmlFor="claim-event-description" className="mb-1 block text-sm font-medium">
              {t('autos.claims.events.fields.description')}
            </label>
            <textarea
              id="claim-event-description"
              value={description}
              rows={3}
              maxLength={2200}
              onChange={(event_) => {
                setDescription(event_.target.value)
                clearError('description')
              }}
              aria-invalid={fieldError?.field === 'description'}
              aria-describedby={fieldError?.field === 'description' ? 'claim-event-description-error' : undefined}
              className="w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text placeholder:text-text-secondary focus:border-primary focus:outline-none"
              placeholder={t('autos.claims.events.fields.description')}
            />
            {errorText('description') && (
              <p id="claim-event-description-error" role="alert" className="mt-1 text-sm text-danger">
                {errorText('description')}
              </p>
            )}
          </div>

          <div className="rounded-ios-sm border border-border bg-bg p-3">
            <p className="text-sm font-semibold">{t('autos.claims.events.evidence.title')}</p>
            <p className="mt-0.5 text-xs text-text-secondary">{t('autos.claims.events.evidence.hint')}</p>

            {existing.length > 0 && (
              <ul className="mt-3 space-y-2">
                {existing.map((item) => (
                  <li key={item.id} className="flex items-center gap-2 rounded-ios-sm border border-border bg-card p-2">
                    <Icon
                      name={claimEventMediaKind(item.mime_type, item.media_type) === 'document' ? 'pdf' : claimEventMediaKind(item.mime_type, item.media_type) === 'video' ? 'film' : 'camera'}
                      className="h-4 w-4 shrink-0 text-text-secondary"
                    />
                    <span className="min-w-0 flex-1 truncate text-xs">{item.file_name}</span>
                    <button
                      type="button"
                      onClick={() => setDeleteAttachment(item)}
                      className="min-h-[36px] min-w-[36px] rounded-full text-danger transition-colors hover:bg-danger/10"
                      aria-label={t('autos.claims.events.evidence.delete_title')}
                    >
                      <Icon name="delete" className="mx-auto h-4 w-4" />
                    </button>
                  </li>
                ))}
              </ul>
            )}

            {queue.length > 0 && (
              <ul className="mt-3 space-y-2">
                {queue.map((item) => (
                  <li key={item.key} className="flex items-center gap-2 rounded-ios-sm border border-border bg-card p-2">
                    {item.previewUrl ? (
                      <img src={item.previewUrl} alt={t('autos.claims.events.photo_alt').replace('{title}', item.file.name)} className="h-10 w-10 rounded object-cover" />
                    ) : (
                      <Icon name="pdf" className="h-4 w-4 shrink-0 text-text-secondary" />
                    )}
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-xs">{item.file.name}</p>
                      {item.status === 'error' && item.errorKey && (
                        <p className="text-xs text-danger">{t(item.errorKey)}</p>
                      )}
                    </div>
                    {item.status === 'uploading' && (
                      <span className="text-xs text-text-secondary">{t('autos.claims.events.evidence.uploading')}</span>
                    )}
                    {item.status === 'done' && <Icon name="check" className="h-4 w-4 text-success" />}
                    {item.status !== 'uploading' && (
                      <button
                        type="button"
                        onClick={() => removeQueued(item.key)}
                        className="min-h-[36px] min-w-[36px] rounded-full text-text-secondary transition-colors hover:text-text"
                        aria-label={t('app.delete')}
                      >
                        <Icon name="cancel" className="mx-auto h-4 w-4" />
                      </button>
                    )}
                  </li>
                ))}
              </ul>
            )}

            <div className="mt-3 flex flex-wrap gap-2">
              <button
                type="button"
                onClick={() => cameraInputRef.current?.click()}
                className="inline-flex min-h-[44px] items-center gap-2 rounded-ios-sm bg-bg px-3 py-2 text-sm font-medium text-text ring-1 ring-border transition-colors hover:bg-border"
              >
                <Icon name="camera" className="h-4 w-4" />
                {t('autos.claims.events.evidence.take_photo')}
              </button>
              <button
                type="button"
                onClick={() => fileInputRef.current?.click()}
                className="inline-flex min-h-[44px] items-center gap-2 rounded-ios-sm bg-bg px-3 py-2 text-sm font-medium text-text ring-1 ring-border transition-colors hover:bg-border"
              >
                <Icon name="upload" className="h-4 w-4" />
                {t('autos.claims.events.evidence.add_file')}
              </button>
            </div>

            <input
              ref={cameraInputRef}
              type="file"
              accept="image/*"
              capture="environment"
              multiple
              className="hidden"
              onChange={(event_) => {
                void addFiles(event_.target.files)
                event_.target.value = ''
              }}
            />
            <input
              ref={fileInputRef}
              type="file"
              accept="image/*,application/pdf,video/mp4,video/quicktime,video/webm"
              multiple
              className="hidden"
              onChange={(event_) => {
                void addFiles(event_.target.files)
                event_.target.value = ''
              }}
            />

            {uploadErrorKey && (
              <div className="mt-3 flex flex-wrap items-center gap-2 rounded-ios-sm border border-danger/40 bg-danger/5 p-2">
                <p className="min-w-0 flex-1 text-xs text-danger">{t(uploadErrorKey)}</p>
                {createdEvent && (
                  <button
                    type="button"
                    onClick={() => void retryUploads()}
                    className="min-h-[36px] rounded-ios-sm bg-primary px-3 py-1.5 text-xs font-semibold text-white"
                  >
                    {t('autos.claims.events.evidence.retry')}
                  </button>
                )}
              </div>
            )}

            {!isEditing && pendingCount > 0 && createdEvent && (
              <p className="mt-2 text-xs text-text-secondary">
                {t('autos.claims.events.evidence.pending').replace('{count}', String(pendingCount))}
              </p>
            )}
          </div>
        </div>

        <div className="border-t border-border p-4">
          {formError && (
            <p role="alert" className="mb-2 text-sm text-danger">{formError}</p>
          )}
          <div className="flex justify-end gap-3">
            <button
              type="button"
              onClick={handleClose}
              className="min-h-[44px] rounded-ios-sm bg-bg px-4 py-2 text-text transition-colors hover:bg-border"
            >
              {t('app.cancel')}
            </button>
            <button
              type="button"
              onClick={() => void handleSubmit()}
              disabled={busy}
              className="min-h-[44px] rounded-ios-sm bg-primary px-4 py-2 text-white transition-colors hover:bg-primary-hover disabled:opacity-50"
            >
              {submitting || uploading ? t('app.saving') : t('app.save')}
            </button>
          </div>
        </div>
      </div>

      {deleteAttachment && (
        <DeleteModal
          title={t('autos.claims.events.evidence.delete_title')}
          subtitle={t('autos.claims.events.evidence.delete_subtitle').replace('{name}', deleteAttachment.file_name)}
          onConfirm={handleDeleteAttachment}
          onCancel={() => (deleteBusy ? undefined : setDeleteAttachment(null))}
        />
      )}
    </div>
  )
}
