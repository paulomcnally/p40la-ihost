import { useState, useEffect, useRef } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api'
import { useI18nStore } from '../stores/i18nStore'
import { usePageTitle } from '../hooks/usePageTitle'
import { Icon } from '../components/Icons'
import { useToast } from '../components/Toast'
import Select from '../components/Select'
import NumberInput from '../components/NumberInput'
import PhotoField from '../components/PhotoField'
import { AUTO_COLORS, isAutoColor } from '../constants/autoColors'
import { VEHICLE_TYPES, defaultVehicleIcon, vehicleCapabilities } from '../constants/vehicleTypes'
import type { Auto, AutoFuelType, AutoVehicleType } from '../types'

const vehicleIcons = ['van', 'truck', 'vehicle', 'moto', 'bicycle', 'scooter']
const defaultIcons = new Set(['vehicle', 'moto', 'bicycle', 'scooter'])

const fieldClass =
  'w-full px-3 py-2 bg-card text-text border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]'

export default function AutoFormPage() {
  const navigate = useNavigate()
  const { id } = useParams()
  const { showToast } = useToast()
  const { t } = useI18nStore()
  const isEdit = !!id
  const [year, setYear] = useState(new Date().getFullYear())
  const [model, setModel] = useState('')
  const [brand, setBrand] = useState('')
  const [color, setColor] = useState('')
  const [icon, setIcon] = useState('vehicle')
  const [motor, setMotor] = useState('')
  const [chasis, setChasis] = useState('')
  const [vin, setVin] = useState('')
  const [placa, setPlaca] = useState('')
  const [vehicleType, setVehicleType] = useState<AutoVehicleType | ''>('')
  const [typeError, setTypeError] = useState(false)
  const [fuelError, setFuelError] = useState(false)
  const [fuelType, setFuelType] = useState<AutoFuelType | ''>('')
  const [fuelBars, setFuelBars] = useState<number | ''>('')
  const [fuelBarsError, setFuelBarsError] = useState('')
  const [photoFile, setPhotoFile] = useState<File | null>(null)
  const [photoRemoved, setPhotoRemoved] = useState(false)
  const [photoPreview, setPhotoPreview] = useState<string | null>(null)
  const photoPreviewRef = useRef<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [loadingData, setLoadingData] = useState(isEdit)

  useEffect(() => {
    if (isEdit) {
      api.autos.get(Number(id)).then((auto) => {
        if (auto) {
          setYear(auto.year)
          setModel(auto.model)
          setBrand(auto.brand)
          // Los colores fuera de la paleta (legado) requieren reselección.
          setColor(isAutoColor(auto.color) ? auto.color : '')
          setIcon(auto.icon)
          setMotor(auto.motor)
          setChasis(auto.chasis)
          setVin(auto.vin)
          setPlaca(auto.placa)
          setVehicleType(auto.vehicle_type ?? 'car')
          setFuelType(auto.fuel_type ?? '')
          setFuelBars(auto.fuel_bars ?? '')
          if (auto.photo_updated_at) {
            setPhotoPreview(api.autos.photoUrl(auto.id, auto.photo_updated_at))
          }
        }
        setLoadingData(false)
      })
    }
  }, [id, isEdit])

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

  usePageTitle(isEdit ? (brand ? `${brand} ${model}`.trim() : null) : t('autos.create'))

  const capabilities = vehicleCapabilities(vehicleType)

  const handleTypeChange = (value: string | number) => {
    const next = String(value) as AutoVehicleType
    setVehicleType(next)
    setTypeError(false)
    if (!vehicleCapabilities(next).fuelLogs) {
      setFuelType('')
      setFuelError(false)
      setFuelBars('')
      setFuelBarsError('')
    }
    if (defaultIcons.has(icon)) {
      setIcon(defaultVehicleIcon(next))
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!color) {
      showToast(t('autos.color_required'), 'error')
      return
    }
    if (!vehicleType) {
      setTypeError(true)
      return
    }
    if (capabilities.fuelLogs && !fuelType) {
      setFuelError(true)
      return
    }
    const showFuelBars = capabilities.fuelLogs && fuelType !== 'electric'
    if (showFuelBars && fuelBars !== '') {
      if (!Number.isInteger(Number(fuelBars)) || Number(fuelBars) < 2 || Number(fuelBars) > 20) {
        setFuelBarsError(t('autos.fuel_bars_invalid'))
        return
      }
    }
    setLoading(true)
    try {
      const data: Partial<Auto> = {
        year,
        model,
        brand,
        color,
        icon,
        motor,
        chasis,
        vin,
        placa,
        fuel_type: capabilities.fuelLogs ? fuelType : '',
        fuel_bars: showFuelBars && fuelBars !== '' ? Number(fuelBars) : null,
        vehicle_type: vehicleType,
      }
      let saved: Auto | null = null
      if (isEdit) {
        saved = await api.autos.update(Number(id), data)
      } else {
        saved = await api.autos.create(data)
      }
      let photoFailed = false
      if (saved) {
        try {
          if (photoFile) {
            await api.autos.uploadPhoto(saved.id, photoFile)
          } else if (isEdit && photoRemoved) {
            await api.autos.deletePhoto(saved.id)
          }
        } catch {
          photoFailed = true
        }
      }
      if (photoFailed) {
        showToast(t('photo.save_error'), 'error')
      } else {
        showToast(isEdit ? t('autos.updated') : t('autos.created'), 'success')
      }
      navigate('/autos')
    } catch (err: any) {
      showToast(err.message || t('autos.save_error'), 'error')
    } finally {
      setLoading(false)
    }
  }

  if (loadingData) {
    return (
      <div className="flex items-center justify-center min-h-[200px]">
        <div className="text-text-secondary">{t('app.loading')}</div>
      </div>
    )
  }

  return (
    <div className="max-w-xl mx-auto bg-card rounded-ios shadow-ios p-4 sm:p-6">
      <h2 className="text-lg sm:text-xl font-bold mb-4 sm:mb-6">
        {isEdit ? t('autos.form_title_edit') : t('autos.form_title_create')}
      </h2>
      <form onSubmit={handleSubmit} className="space-y-5">
        <PhotoField
          value={photoPreview}
          label={t('photo.vehicle_label')}
          onFile={handlePhotoFile}
          onRemove={handlePhotoRemove}
        />
        <div>
          <label htmlFor="auto-vehicle-type" className="block text-sm font-medium mb-1">{t('autos.type')}</label>
          <Select
            id="auto-vehicle-type"
            options={VEHICLE_TYPES.map((code) => ({
              value: code,
              label: t(`autos.types.${code}`),
              icon: defaultVehicleIcon(code),
            }))}
            value={vehicleType}
            onChange={handleTypeChange}
            placeholder={t('autos.type_placeholder')}
            ariaRequired
            ariaInvalid={typeError}
          />
          <p className="mt-1 text-xs text-text-secondary">{t('autos.type_hint')}</p>
          {typeError && (
            <p role="alert" className="mt-1 text-sm text-danger">{t('autos.type_required')}</p>
          )}
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">{t('autos.year')}</label>
          <input
            type="number"
            value={year}
            onChange={(e) => setYear(Number(e.target.value))}
            min={1900}
            max={2100}
            className={fieldClass}
            required
          />
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">{t('autos.brand')}</label>
          <input
            type="text"
            value={brand}
            onChange={(e) => setBrand(e.target.value)}
            placeholder={t('autos.brand_placeholder')}
            className={fieldClass}
            required
          />
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">{t('autos.model')}</label>
          <input
            type="text"
            value={model}
            onChange={(e) => setModel(e.target.value)}
            placeholder={t('autos.model_placeholder')}
            className={fieldClass}
            required
          />
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">{t('autos.color')}</label>
          <Select
            options={AUTO_COLORS.map((code) => ({ value: code, label: t(`autos.colors.${code}`) }))}
            value={color}
            onChange={(value) => setColor(String(value))}
            placeholder={t('autos.color_placeholder')}
            searchable
            searchPlaceholder={t('app.search')}
            emptyLabel={t('app.no_results')}
          />
        </div>
        {capabilities.fuelLogs && (
        <div>
          <label className="block text-sm font-medium mb-1">
            {t('autos.motor')}{' '}
            <span className="text-text-secondary font-normal">{t('autos.optional')}</span>
          </label>
          <input
            type="text"
            value={motor}
            onChange={(e) => setMotor(e.target.value)}
            placeholder={t('autos.motor_placeholder')}
            className={fieldClass}
          />
        </div>
        )}
        {capabilities.fuelLogs && (
        <div>
          <label className="block text-sm font-medium mb-1">
            {t('autos.chasis')}{' '}
            <span className="text-text-secondary font-normal">{t('autos.optional')}</span>
          </label>
          <input
            type="text"
            value={chasis}
            onChange={(e) => setChasis(e.target.value)}
            placeholder={t('autos.chasis_placeholder')}
            className={fieldClass}
          />
        </div>
        )}
        <div>
          <label className="block text-sm font-medium mb-1">
            {capabilities.plate ? t('autos.vin') : t('autos.serial')}{' '}
            <span className="text-text-secondary font-normal">{t('autos.optional')}</span>
          </label>
          <input
            type="text"
            value={vin}
            onChange={(e) => setVin(e.target.value.toUpperCase())}
            placeholder={capabilities.plate ? t('autos.vin_placeholder') : t('autos.serial_placeholder')}
            className={fieldClass}
          />
        </div>
        {capabilities.plate && (
        <div>
          <label className="block text-sm font-medium mb-1">
            {t('autos.placa')}{' '}
            <span className="text-text-secondary font-normal">{t('autos.optional')}</span>
          </label>
          <input
            type="text"
            value={placa}
            onChange={(e) => setPlaca(e.target.value.toUpperCase())}
            placeholder={t('autos.placa_placeholder')}
            className={fieldClass}
          />
        </div>
        )}
        {capabilities.fuelLogs && (
        <div>
          <label className="block text-sm font-medium mb-1">{t('autos.fuel_type')}</label>
          <Select
            options={[
              { value: 'gasoline', label: t('autos.fuel_types.gasoline') },
              { value: 'diesel', label: t('autos.fuel_types.diesel') },
              { value: 'electric', label: t('autos.fuel_types.electric') },
            ]}
            value={fuelType}
            onChange={(value) => {
              const next = String(value) as AutoFuelType
              setFuelType(next)
              setFuelError(false)
              if (next === 'electric') {
                setFuelBars('')
                setFuelBarsError('')
              }
            }}
            placeholder={t('autos.fuel_type_placeholder')}
            ariaRequired
            ariaInvalid={fuelError}
          />
          {fuelError && (
            <p role="alert" className="mt-1 text-sm text-danger">{t('autos.fuel_type_required')}</p>
          )}
        </div>
        )}
        {capabilities.fuelLogs && fuelType !== 'electric' && (
        <div>
          <label htmlFor="auto-fuel-bars" className="block text-sm font-medium mb-1">
            {t('autos.fuel_bars')}{' '}
            <span className="text-text-secondary font-normal">{t('autos.optional')}</span>
          </label>
          <NumberInput
            id="auto-fuel-bars"
            value={fuelBars}
            onValueChange={(value) => {
              setFuelBars(value)
              if (fuelBarsError) setFuelBarsError('')
            }}
            inputMode="numeric"
            placeholder={t('autos.fuel_bars_placeholder')}
            min={2}
            max={20}
            aria-invalid={!!fuelBarsError}
            aria-describedby={fuelBarsError ? 'auto-fuel-bars-hint auto-fuel-bars-error' : 'auto-fuel-bars-hint'}
          />
          <p id="auto-fuel-bars-hint" className="mt-1 text-xs text-text-secondary">
            {t('autos.fuel_bars_hint')}
          </p>
          {fuelBarsError && (
            <p id="auto-fuel-bars-error" role="alert" className="mt-1 text-sm text-danger">
              {fuelBarsError}
            </p>
          )}
        </div>
        )}
        <div>
          <label className="block text-sm font-medium mb-2">{t('autos.icon')}</label>
          <div className="grid grid-cols-4 gap-2">
            {vehicleIcons.map((iconName) => (
              <button
                key={iconName}
                type="button"
                onClick={() => setIcon(iconName)}
                className={`flex flex-col items-center gap-1 p-3 rounded-ios-sm border-2 transition-colors min-h-[44px] ${
                  icon === iconName
                    ? 'border-primary bg-primary/10 text-primary'
                    : 'border-border hover:border-primary/50 text-text-secondary'
                }`}
              >
                <Icon name={iconName} className="w-6 h-6" />
                <span className="text-xs">{t(`autos.icons.${iconName}`)}</span>
              </button>
            ))}
          </div>
        </div>
        <div className="flex justify-end gap-3 pt-4 border-t border-border">
          <button
            type="button"
            onClick={() => navigate('/autos')}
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
            {isEdit ? t('autos.update') : t('app.save')}
          </button>
        </div>
      </form>
    </div>
  )
}
