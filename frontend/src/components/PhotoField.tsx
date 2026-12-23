import { useRef, useState } from 'react'
import { useI18nStore } from '../stores/i18nStore'
import { Icon } from './Icons'
import PhotoCropModal from './PhotoCropModal'

export default function PhotoField({
  value,
  aspect = 16 / 10,
  label,
  onFile,
  onRemove,
  disabled = false,
}: {
  value: string | null
  aspect?: number
  label: string
  onFile: (file: File) => void
  onRemove: () => void
  disabled?: boolean
}) {
  const { t } = useI18nStore()
  const inputRef = useRef<HTMLInputElement>(null)
  const [cropFile, setCropFile] = useState<File | null>(null)
  const [error, setError] = useState('')

  const handleSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (disabled) return
    const file = e.target.files?.[0]
    e.target.value = ''
    if (!file) return
    if (file.type && !file.type.startsWith('image/')) {
      setError(t('photo.invalid'))
      return
    }
    setError('')
    setCropFile(file)
  }

  return (
    <div>
      <label className="mb-1 block text-sm font-medium">{label}</label>
      <div
        className="relative w-full overflow-hidden rounded-ios border border-border bg-bg"
        style={{ aspectRatio: String(aspect) }}
      >
        {value ? (
          <img src={value} alt={label} className="h-full w-full object-cover" />
        ) : (
          <button
            type="button"
            disabled={disabled}
            onClick={() => inputRef.current?.click()}
            className="flex h-full w-full flex-col items-center justify-center gap-2 text-text-secondary transition-colors hover:bg-primary/5 hover:text-primary disabled:opacity-50"
          >
            <Icon name="camera" className="h-8 w-8" />
            <span className="text-sm font-medium">{t('photo.upload')}</span>
            <span className="text-xs">{t('photo.upload_hint')}</span>
          </button>
        )}
      </div>

      <div className="mt-2 flex flex-wrap gap-2">
        <button
          type="button"
          disabled={disabled}
          onClick={() => inputRef.current?.click()}
          className="inline-flex min-h-[44px] items-center gap-2 rounded-ios-sm border border-border bg-card px-3 py-2 text-sm font-medium transition-colors hover:bg-bg disabled:opacity-50"
        >
          <Icon name="camera" className="h-4 w-4" />
          {value ? t('photo.change') : t('photo.upload')}
        </button>
        {value && (
          <button
            type="button"
            disabled={disabled}
            onClick={onRemove}
            className="inline-flex min-h-[44px] items-center gap-2 rounded-ios-sm border border-border bg-card px-3 py-2 text-sm font-medium text-danger transition-colors hover:bg-danger/5 disabled:opacity-50"
          >
            <Icon name="delete" className="h-4 w-4" />
            {t('photo.remove')}
          </button>
        )}
      </div>

      <input
        ref={inputRef}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        className="hidden"
        disabled={disabled}
        onChange={handleSelect}
      />
      {error && <p className="mt-1 text-sm text-danger">{error}</p>}

      {cropFile && (
        <PhotoCropModal
          file={cropFile}
          aspect={aspect}
          onCancel={() => setCropFile(null)}
          onCropped={(file) => {
            setCropFile(null)
            onFile(file)
          }}
        />
      )}
    </div>
  )
}
