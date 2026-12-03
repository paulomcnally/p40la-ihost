import { useState, useEffect, useRef } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { useAppStore } from '../stores/appStore'
import { useI18nStore } from '../stores/i18nStore'
import { usePageTitle } from '../hooks/usePageTitle'
import { api } from '../api'
import { Icon } from '../components/Icons'
import Select, { ADD_OPTION_VALUE, addOption } from '../components/Select'
import PhotoField from '../components/PhotoField'
import ResidentialFormModal from '../components/home/ResidentialFormModal'
import { useToast } from '../components/Toast'
import type { Home, HomeUsage } from '../types'
import type { Residential } from '../types/residential'

export default function HomeFormPage() {
  const navigate = useNavigate()
  const { id } = useParams()
  const { homes, loadHomes } = useAppStore()
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const isEdit = !!id
  const [name, setName] = useState('')
  const [address, setAddress] = useState('')
  const [usage, setUsage] = useState<HomeUsage>('rental')
  const [residentials, setResidentials] = useState<Residential[]>([])
  const [residentialId, setResidentialId] = useState<number | ''>('')
  const [residentialModal, setResidentialModal] = useState(false)
  const [usageError, setUsageError] = useState('')
  const [saveError, setSaveError] = useState('')
  const [photoFile, setPhotoFile] = useState<File | null>(null)
  const [photoRemoved, setPhotoRemoved] = useState(false)
  const [photoPreview, setPhotoPreview] = useState<string | null>(null)
  const photoPreviewRef = useRef<string | null>(null)
  const [loading, setLoading] = useState(false)

  usePageTitle(isEdit ? (name || null) : t('home.create'))

  useEffect(() => {
    if (!isEdit) return
    const applyHome = (home: Home) => {
      setName(home.name)
      setAddress(home.address)
      setUsage(home.usage || 'rental')
      setResidentialId(home.residential_id ?? '')
      if (home.photo_updated_at) {
        setPhotoPreview(api.homes.photoUrl(home.id, home.photo_updated_at))
      }
    }
    const cached = homes.find(h => h.id === Number(id))
    if (cached) {
      applyHome(cached)
      return
    }
    api.homes.get(Number(id)).then((home) => {
      if (home) applyHome(home)
    })
  }, [id, homes, isEdit])

  useEffect(() => {
    api.residentials.list().then((items) => setResidentials(items ?? [])).catch(() => setResidentials([]))
  }, [])

  useEffect(() => {
    photoPreviewRef.current = photoPreview
  }, [photoPreview])

  useEffect(() => () => {
    if (photoPreviewRef.current?.startsWith('blob:')) {
      URL.revokeObjectURL(photoPreviewRef.current)
    }
  }, [])

  const handlePhotoFile = (file: File) => {
    if (photoPreviewRef.current?.startsWith('blob:')) {
      URL.revokeObjectURL(photoPreviewRef.current)
    }
    const url = URL.createObjectURL(file)
    setPhotoFile(file)
    setPhotoRemoved(false)
    setPhotoPreview(url)
  }

  const handlePhotoRemove = () => {
    if (photoPreviewRef.current?.startsWith('blob:')) {
      URL.revokeObjectURL(photoPreviewRef.current)
    }
    setPhotoFile(null)
    setPhotoRemoved(true)
    setPhotoPreview(null)
  }

  const usageOptions = [
    { value: 'rental', label: t('home.usage.rental') },
    { value: 'inhabited', label: t('home.usage.inhabited') },
    { value: 'unused', label: t('home.usage.unused') },
  ]

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setUsageError('')
    setSaveError('')
    try {
      const data: Partial<Home> = {
        name,
        address,
        usage,
        residential_id: residentialId === '' ? null : Number(residentialId),
      }
      let saved: Home | null = null
      if (isEdit) {
        saved = await api.homes.update(Number(id), data)
      } else {
        saved = await api.homes.create(data)
      }
      let photoFailed = false
      if (saved) {
        try {
          if (photoFile) {
            await api.homes.uploadPhoto(saved.id, photoFile)
          } else if (isEdit && photoRemoved) {
            await api.homes.deletePhoto(saved.id)
          }
        } catch {
          photoFailed = true
        }
      }
      if (photoFailed) {
        showToast(t('photo.save_error'), 'error')
      }
      loadHomes()
      navigate('/home')
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : t('errors.generic')
      if (/contrato|reserva|rental|lease|reservation/i.test(message)) {
        setUsageError(message)
      } else {
        setSaveError(message)
      }
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="max-w-xl mx-auto bg-card rounded-ios shadow-ios p-4 sm:p-6">
      <h2 className="text-lg sm:text-xl font-bold mb-4 sm:mb-6">{t(isEdit ? 'home.edit' : 'home.create')}</h2>
      <form onSubmit={handleSubmit} className="space-y-5">
        <PhotoField
          value={photoPreview}
          label={t('photo.home_label')}
          onFile={handlePhotoFile}
          onRemove={handlePhotoRemove}
        />
        <div>
          <label className="block text-sm font-medium mb-1">{t('home.name')}</label>
          <input
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
            required
          />
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">{t('home.address')}</label>
          <input
            type="text"
            value={address}
            onChange={(e) => setAddress(e.target.value)}
            className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
          />
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">{t('residential.select')}</label>
          <Select
            options={[
              { value: '', label: t('residential.none') },
              ...residentials.map((item) => ({ value: item.id, label: item.name })),
              addOption(t('app.add')),
            ]}
            value={residentialId}
            onChange={(value) => {
              if (value === ADD_OPTION_VALUE) {
                setResidentialModal(true)
                return
              }
              setResidentialId(value === '' ? '' : Number(value))
            }}
            searchable
            placeholder={t('residential.select')}
            emptyLabel={t('app.no_results')}
          />
          <p className="text-xs text-text-secondary mt-1">{t('residential.help')}</p>
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">{t('home.usage_label')}</label>
          <Select
            options={usageOptions}
            value={usage}
            onChange={(value) => setUsage(value as HomeUsage)}
          />
          <p className="text-xs text-text-secondary mt-1">{t('home.usage_hint')}</p>
          {usageError && <p className="text-sm text-danger mt-1">{usageError}</p>}
        </div>
        {saveError && <p className="text-sm text-danger">{saveError}</p>}
        <div className="flex justify-end gap-3 pt-4 border-t border-border">
          <button
            type="button"
            onClick={() => navigate('/home')}
            className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors flex items-center gap-2 min-h-[44px]"
          >
            <Icon name="cancel" className="w-4 h-4" />
            {t('app.cancel')}
          </button>
          <button
            type="submit"
            disabled={loading}
            className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors flex items-center gap-2 min-h-[44px]"
          >
            <Icon name="save" className="w-4 h-4" />
            {t('app.save')}
          </button>
        </div>
      </form>
      {residentialModal && (
        <ResidentialFormModal
          onSaved={(saved) => {
            setResidentials((items) => [...items.filter((item) => item.id !== saved.id), saved])
            setResidentialId(saved.id)
            setResidentialModal(false)
          }}
          onCancel={() => setResidentialModal(false)}
        />
      )}
    </div>
  )
}
