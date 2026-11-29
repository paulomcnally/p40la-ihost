import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api'
import { useI18nStore } from '../stores/i18nStore'
import { usePageTitle } from '../hooks/usePageTitle'
import { useToast } from '../components/Toast'
import { Icon } from '../components/Icons'
import LoadingSpinner from '../components/LoadingSpinner'
import NumberInput from '../components/NumberInput'
import Select, { ADD_OPTION_VALUE, addOption } from '../components/Select'
import Toggle from '../components/Toggle'
import DeviceTypeModal from '../components/home/DeviceTypeModal'
import {
  Field,
  PrimaryButton,
  SecondaryButton,
  SectionCard,
  TextArea,
  TextInput,
} from '../components/rental/RentalUI'
import {
  CAPABILITY_VALUES,
  PROTOCOLS,
  capabilityLabel,
  deviceTypeLabel,
  templateCapabilities,
} from '../utils/deviceType'
import type {
  HomeDeviceAttribute,
  HomeDeviceCapability,
  HomeDeviceInput,
  HomeDeviceProtocol,
  HomeDeviceType,
} from '../types/homeDevice'

interface AttributeRow {
  label: string
  value: string
  unit: string
}

const MAC_PATTERN = /^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$/
const HOST_PATTERN = /^[a-zA-Z0-9]([a-zA-Z0-9.-]{0,118}[a-zA-Z0-9])?$/
const IPV4_PATTERN = /^(\d{1,3}\.){3}\d{1,3}$/

function emptyAttribute(): AttributeRow {
  return { label: '', value: '', unit: '' }
}

export default function HomeDeviceFormPage() {
  const navigate = useNavigate()
  const { id, deviceId } = useParams()
  const homeId = Number(id)
  const isEdit = !!deviceId
  const { t } = useI18nStore()
  const { showToast } = useToast()

  const [homeName, setHomeName] = useState('')
  const [types, setTypes] = useState<HomeDeviceType[]>([])
  const [name, setName] = useState('')
  const [typeId, setTypeId] = useState<number | ''>('')
  const [brand, setBrand] = useState('')
  const [model, setModel] = useState('')
  const [year, setYear] = useState<number | ''>('')
  const [serialNumber, setSerialNumber] = useState('')
  const [location, setLocation] = useState('')
  const [notes, setNotes] = useState('')
  const [protocol, setProtocol] = useState<HomeDeviceProtocol>('manual')
  const [host, setHost] = useState('')
  const [mac, setMac] = useState('')
  const [integrationRef, setIntegrationRef] = useState('')
  const [attributes, setAttributes] = useState<AttributeRow[]>([emptyAttribute()])
  const [capabilities, setCapabilities] = useState<Record<string, HomeDeviceCapability['source']>>({})
  const [loading, setLoading] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})
  const [typeModalOpen, setTypeModalOpen] = useState(false)

  usePageTitle(isEdit ? t('homeDevice.edit_title') : t('homeDevice.new'))

  useEffect(() => {
    const tasks: Promise<unknown>[] = [
      api.homes.get(homeId).then((home) => setHomeName(home?.name ?? '')),
      api.homeDevice.types.list().then((data) => setTypes(data?.items ?? [])),
    ]
    if (isEdit) {
      tasks.push(
        api.homeDevice.get(homeId, Number(deviceId)).then((record) => {
          if (!record) return
          setName(record.name)
          setTypeId(record.type_id)
          setBrand(record.brand)
          setModel(record.model)
          setYear(record.year ?? '')
          setSerialNumber(record.serial_number)
          setLocation(record.location)
          setNotes(record.notes)
          setProtocol(record.protocol)
          setHost(record.host)
          setMac(record.mac)
          setIntegrationRef(record.integration_ref)
          const rows = record.attributes?.map((item: HomeDeviceAttribute) => ({
            label: item.label,
            value: item.value,
            unit: item.unit,
          })) ?? []
          setAttributes(rows.length > 0 ? rows : [emptyAttribute()])
          const selected: Record<string, HomeDeviceCapability['source']> = {}
          for (const item of record.capabilities ?? []) {
            selected[item.capability] = item.source
          }
          setCapabilities(selected)
        }),
      )
    }
    Promise.all(tasks)
      .catch((err) => setError(err instanceof Error ? err.message : t('errors.generic')))
      .finally(() => setLoading(false))
  }, [homeId, isEdit, deviceId, t])

  const selectedType = useMemo(
    () => types.find((item) => item.id === typeId) ?? null,
    [types, typeId],
  )

  const typeOptions = useMemo(
    () => [
      ...types.map((type) => ({
        value: type.id,
        label: deviceTypeLabel(t, type),
        icon: type.icon,
      })),
      addOption(t('app.add')),
    ],
    [types, t],
  )
  const protocolOptions = PROTOCOLS.map((value) => ({
    value,
    label: t(`homeDevice.protocol_${value.replace('-', '_')}`),
  }))
  const sourceOptions = [
    { value: 'template', label: t('homeDevice.source_template') },
    { value: 'manual', label: t('homeDevice.source_manual') },
  ]

  const applyTemplate = (type: HomeDeviceType | null) => {
    if (isEdit || !type) return
    const selected: Record<string, HomeDeviceCapability['source']> = {}
    for (const capability of templateCapabilities(type)) {
      selected[capability] = 'template'
    }
    setCapabilities(selected)
  }

  const handleTypeChange = (value: string | number) => {
    if (Number(value) === ADD_OPTION_VALUE) {
      setTypeModalOpen(true)
      return
    }
    const next = Number(value)
    setTypeId(next)
    applyTemplate(types.find((item) => item.id === next) ?? null)
  }

  const handleTypeCreated = (type: HomeDeviceType) => {
    setTypes((current) => [...current, type])
    setTypeId(type.id)
    applyTemplate(type)
  }

  const addAttribute = () => {
    if (attributes.length >= 30) return
    setAttributes((current) => [...current, emptyAttribute()])
  }

  const updateAttribute = (index: number, patch: Partial<AttributeRow>) => {
    setAttributes((current) => current.map((row, position) => (
      position === index ? { ...row, ...patch } : row
    )))
  }

  const removeAttribute = (index: number) => {
    setAttributes((current) => {
      const next = current.filter((_, position) => position !== index)
      return next.length > 0 ? next : [emptyAttribute()]
    })
  }

  const toggleCapability = (capability: string, checked: boolean) => {
    setCapabilities((current) => {
      const next = { ...current }
      if (checked) next[capability] = 'manual'
      else delete next[capability]
      return next
    })
  }

  const setCapabilitySource = (capability: string, source: string) => {
    setCapabilities((current) => ({
      ...current,
      [capability]: source === 'template' ? 'template' : 'manual',
    }))
  }

  const validate = (): boolean => {
    const errors: Record<string, string> = {}
    if (!name.trim()) errors.name = t('homeDevice.name_required')
    if (typeId === '') errors.type = t('homeDevice.type_required')
    if (year !== '' && (!Number.isInteger(year) || year < 1900 || year > new Date().getFullYear() + 1)) {
      errors.year = t('homeDevice.year_invalid')
    }
    if (mac.trim() && !MAC_PATTERN.test(mac.trim())) {
      errors.mac = t('homeDevice.mac_invalid')
    }
    const hostValue = host.trim()
    if (hostValue && !IPV4_PATTERN.test(hostValue) && !HOST_PATTERN.test(hostValue)) {
      errors.host = t('homeDevice.host_invalid')
    }
    for (const [index, attribute] of attributes.entries()) {
      if (!attribute.label.trim() && (attribute.value.trim() || attribute.unit.trim())) {
        errors[`attribute_${index}`] = t('homeDevice.attribute_label_required')
      }
    }
    setFieldErrors(errors)
    return Object.keys(errors).length === 0
  }

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault()
    setError('')
    if (!validate()) return

    const body: HomeDeviceInput = {
      name: name.trim(),
      type_id: typeId === '' ? 0 : typeId,
      brand: brand.trim(),
      model: model.trim(),
      year: year === '' ? null : Number(year),
      serial_number: serialNumber.trim(),
      location: location.trim(),
      notes: notes.trim(),
      protocol,
      host: host.trim(),
      mac: mac.trim(),
      integration_ref: integrationRef.trim(),
      attributes: attributes
        .map((item) => ({ label: item.label.trim(), value: item.value.trim(), unit: item.unit.trim() }))
        .filter((item) => item.label || item.value || item.unit),
      capabilities: CAPABILITY_VALUES
        .filter((capability) => capabilities[capability])
        .map((capability) => ({ capability, source: capabilities[capability] })),
    }

    setSubmitting(true)
    try {
      const saved = isEdit
        ? await api.homeDevice.update(homeId, Number(deviceId), body)
        : await api.homeDevice.create(homeId, body)
      if (!saved) throw new Error(t('errors.generic'))
      showToast(t('homeDevice.saved_ok'), 'success')
      navigate(`/home/${homeId}/devices/${saved.id}`)
    } catch (err) {
      setError(err instanceof Error ? err.message : t('errors.generic'))
    } finally {
      setSubmitting(false)
    }
  }

  const backToHome = () => navigate(`/home/${homeId}?tab=devices`)

  if (loading) return <LoadingSpinner />

  return (
    <>
      <form onSubmit={handleSubmit} className="max-w-3xl mx-auto space-y-4">
        <div className="bg-card rounded-ios shadow-ios p-4 sm:p-6">
          <div className="flex items-center gap-3">
            <div className="w-11 h-11 rounded-ios bg-primary/10 text-primary flex items-center justify-center shrink-0">
              <Icon name={selectedType?.icon || 'monitor'} className="w-5 h-5" />
            </div>
            <div className="min-w-0">
              <h2 className="text-lg font-bold truncate">
                {isEdit ? t('homeDevice.edit_title') : t('homeDevice.new')}
              </h2>
              {homeName && <p className="text-sm text-text-secondary truncate">{homeName}</p>}
            </div>
          </div>
        </div>

        <SectionCard title={t('homeDevice.identification')}>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Field label={t('homeDevice.name')} error={fieldErrors.name}>
              <TextInput
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder={t('homeDevice.name_placeholder')}
                maxLength={120}
                required
              />
            </Field>
            <Field label={t('homeDevice.type')} error={fieldErrors.type}>
              <Select
                options={typeOptions}
                value={typeId}
                onChange={handleTypeChange}
                placeholder={t('homeDevice.type_placeholder')}
                searchable
                searchPlaceholder={t('app.search')}
                emptyLabel={t('app.no_results')}
              />
            </Field>
            <Field label={t('homeDevice.brand')}>
              <TextInput
                value={brand}
                onChange={(event) => setBrand(event.target.value)}
                placeholder={t('homeDevice.brand_placeholder')}
                maxLength={80}
              />
            </Field>
            <Field label={t('homeDevice.model')}>
              <TextInput
                value={model}
                onChange={(event) => setModel(event.target.value)}
                placeholder={t('homeDevice.model_placeholder')}
                maxLength={80}
              />
            </Field>
            <Field label={t('homeDevice.year')} error={fieldErrors.year}>
              <NumberInput
                value={year}
                onValueChange={(value) => setYear(value)}
                placeholder={t('homeDevice.year_placeholder')}
                inputMode="numeric"
              />
            </Field>
            <Field label={t('homeDevice.location')}>
              <TextInput
                value={location}
                onChange={(event) => setLocation(event.target.value)}
                placeholder={t('homeDevice.location_placeholder')}
                maxLength={80}
              />
            </Field>
            <Field label={t('homeDevice.serial_number')}>
              <TextInput
                value={serialNumber}
                onChange={(event) => setSerialNumber(event.target.value)}
                placeholder={t('homeDevice.serial_placeholder')}
                maxLength={120}
              />
            </Field>
          </div>
          <div className="mt-4">
            <Field label={t('homeDevice.notes')}>
              <TextArea
                value={notes}
                onChange={(event) => setNotes(event.target.value)}
                placeholder={t('homeDevice.notes_placeholder')}
                rows={3}
                maxLength={1000}
              />
            </Field>
          </div>
        </SectionCard>

        <SectionCard
          title={t('homeDevice.technical')}
          subtitle={t('homeDevice.technical_subtitle')}
          action={(
            <button
              type="button"
              onClick={addAttribute}
              disabled={attributes.length >= 30}
              className="inline-flex items-center gap-1.5 px-3 py-2 rounded-ios-sm bg-bg text-sm font-medium hover:bg-border disabled:opacity-50 transition-colors min-h-[44px]"
            >
              <Icon name="plus" className="w-4 h-4" />
              {t('homeDevice.add_attribute')}
            </button>
          )}
        >
          <div className="space-y-3">
            {attributes.map((attribute, index) => (
              <div key={index} className="grid grid-cols-1 sm:grid-cols-[1fr_1fr_0.6fr_auto] gap-2 items-end">
                <Field label={t('homeDevice.attribute_label')} error={fieldErrors[`attribute_${index}`]}>
                  <TextInput
                    value={attribute.label}
                    onChange={(event) => updateAttribute(index, { label: event.target.value })}
                    placeholder={t('homeDevice.attribute_label_placeholder')}
                    maxLength={60}
                  />
                </Field>
                <Field label={t('homeDevice.attribute_value')}>
                  <TextInput
                    value={attribute.value}
                    onChange={(event) => updateAttribute(index, { value: event.target.value })}
                    placeholder={t('homeDevice.attribute_value_placeholder')}
                    maxLength={200}
                  />
                </Field>
                <Field label={t('homeDevice.attribute_unit')}>
                  <TextInput
                    value={attribute.unit}
                    onChange={(event) => updateAttribute(index, { unit: event.target.value })}
                    placeholder={t('homeDevice.attribute_unit_placeholder')}
                    maxLength={20}
                  />
                </Field>
                <button
                  type="button"
                  onClick={() => removeAttribute(index)}
                  className="w-11 h-11 rounded-ios-sm bg-bg text-danger flex items-center justify-center hover:bg-danger/10 transition-colors"
                  aria-label={t('homeDevice.remove_attribute')}
                  title={t('homeDevice.remove_attribute')}
                >
                  <Icon name="delete" className="w-4 h-4" />
                </button>
              </div>
            ))}
          </div>
        </SectionCard>

        <SectionCard title={t('homeDevice.capabilities')} subtitle={t('homeDevice.capabilities_subtitle')}>
          <div className="space-y-2">
            {CAPABILITY_VALUES.map((capability) => {
              const source = capabilities[capability]
              return (
                <div
                  key={capability}
                  className="flex flex-wrap items-center gap-3 justify-between border-b border-border last:border-0 py-2"
                >
                  <span className="text-sm font-medium">{capabilityLabel(t, capability)}</span>
                  <div className="flex items-center gap-3">
                    {source && (
                      <div className="w-32">
                        <Select
                          options={sourceOptions}
                          value={source}
                          onChange={(value) => setCapabilitySource(capability, String(value))}
                          placeholder={t('homeDevice.source')}
                          emptyLabel={t('app.no_results')}
                        />
                      </div>
                    )}
                    <Toggle
                      checked={!!source}
                      onChange={(checked) => toggleCapability(capability, checked)}
                      ariaLabel={capabilityLabel(t, capability)}
                    />
                  </div>
                </div>
              )
            })}
          </div>
        </SectionCard>

        <SectionCard title={t('homeDevice.integration')} subtitle={t('homeDevice.integration_subtitle')}>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <Field label={t('homeDevice.protocol')}>
              <Select
                options={protocolOptions}
                value={protocol}
                onChange={(value) => setProtocol(String(value) as HomeDeviceProtocol)}
                placeholder={t('homeDevice.protocol')}
                emptyLabel={t('app.no_results')}
              />
            </Field>
            <Field label={t('homeDevice.host')} hint={t('homeDevice.host_hint')} error={fieldErrors.host}>
              <TextInput
                value={host}
                onChange={(event) => setHost(event.target.value)}
                placeholder="192.0.2.10"
                maxLength={120}
              />
            </Field>
            <Field label={t('homeDevice.mac')} error={fieldErrors.mac}>
              <TextInput
                value={mac}
                onChange={(event) => setMac(event.target.value)}
                placeholder="02:00:00:00:00:01"
                maxLength={120}
              />
            </Field>
            <Field label={t('homeDevice.integration_ref')} hint={t('homeDevice.integration_ref_hint')}>
              <TextInput
                value={integrationRef}
                onChange={(event) => setIntegrationRef(event.target.value)}
                placeholder={t('homeDevice.integration_ref_placeholder')}
                maxLength={120}
              />
            </Field>
          </div>
          <p className="text-xs text-text-secondary mt-4">{t('homeDevice.no_secrets_hint')}</p>
        </SectionCard>

        {error && <p className="text-sm text-danger">{error}</p>}

        <div className="flex flex-col sm:flex-row gap-3">
          <PrimaryButton type="submit" disabled={submitting}>
            <Icon name="save" className="w-4 h-4" />
            {submitting ? t('app.saving') : t('app.save')}
          </PrimaryButton>
          <SecondaryButton type="button" onClick={backToHome} disabled={submitting}>
            {t('app.cancel')}
          </SecondaryButton>
        </div>
      </form>

      <DeviceTypeModal
        open={typeModalOpen}
        onClose={() => setTypeModalOpen(false)}
        onCreated={handleTypeCreated}
      />
    </>
  )
}
