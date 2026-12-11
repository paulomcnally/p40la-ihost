import { useState, useRef, useEffect } from 'react'
import { createPortal } from 'react-dom'
import { Icon } from './Icons'
import { foldText } from '../utils/search'

export interface SelectOption {
  value: string | number
  label: string
  icon?: string
}

// Valor centinela para opciones que abren un alta en vez de seleccionar.
export const ADD_OPTION_VALUE = -1

// addOption construye la opción canónica "Agregar" con ícono plus (UI-SELECT-ADD).
export function addOption(label: string, value: string | number = ADD_OPTION_VALUE): SelectOption {
  return { value, label, icon: 'plus' }
}

export interface SelectProps {
  options: SelectOption[]
  value: string | number
  onChange: (value: string | number) => void
  placeholder?: string
  searchable?: boolean
  searchPlaceholder?: string
  emptyLabel?: string
  zIndex?: string
  disabled?: boolean
  /** id del control para asociarlo con `<label htmlFor>` (UX-FORMS). */
  id?: string
  /** Nombre accesible cuando el `<label>` visible no alcanza. */
  ariaLabel?: string
  ariaInvalid?: boolean
  ariaRequired?: boolean
  ariaDescribedBy?: string
}

// normalizeText quita acentos y mayúsculas para que el buscador encuentre
// "marron" al escribir sobre "Marrón" (SPEC-118). La regla vive en foldText
// para que toda la app use la misma normalización (SPEC-184 ADR-005).
const normalizeText = foldText

export default function Select({
  options,
  value,
  onChange,
  placeholder,
  searchable = false,
  searchPlaceholder = 'Buscar...',
  emptyLabel = 'Sin resultados',
  zIndex = 'z-[90]',
  disabled = false,
  id,
  ariaLabel,
  ariaInvalid,
  ariaRequired,
  ariaDescribedBy,
}: SelectProps) {
  const [open, setOpen] = useState(false)
  const [search, setSearch] = useState('')
  const [menuPos, setMenuPos] = useState<{ top: number; left: number; width: number } | null>(null)
  const ref = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)

  const selected = options.find(o => o.value === value)
  const normalizedSearch = normalizeText(search)
  // La opción «Agregar» (ADD_OPTION_VALUE) nunca se filtra: el usuario
  // necesita crear aunque el texto buscado no coincida con nada (SPEC-181).
  const filtered = searchable
    ? options.filter(o => o.value === ADD_OPTION_VALUE || normalizeText(o.label).includes(normalizedSearch))
    : options
  const onlyAddVisible =
    searchable &&
    search.trim() !== '' &&
    filtered.length > 0 &&
    filtered.every(o => o.value === ADD_OPTION_VALUE)
  const showEmpty = filtered.length === 0 || onlyAddVisible

  const close = () => {
    setOpen(false)
    setSearch('')
  }

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        close()
      }
    }
    document.addEventListener('mousedown', handler)
    return () => document.removeEventListener('mousedown', handler)
  }, [])

  useEffect(() => {
    if (!open) return
    const updatePos = () => {
      if (!ref.current) return
      const rect = ref.current.getBoundingClientRect()
      setMenuPos({ top: rect.bottom + 4, left: rect.left, width: rect.width })
    }
    updatePos()
    window.addEventListener('scroll', updatePos, true)
    window.addEventListener('resize', updatePos)
    return () => {
      window.removeEventListener('scroll', updatePos, true)
      window.removeEventListener('resize', updatePos)
    }
  }, [open])

  useEffect(() => {
    if (open && searchable && inputRef.current) {
      inputRef.current.focus()
    }
  }, [open, searchable])

  const handleSelect = (opt: SelectOption) => {
    onChange(opt.value)
    close()
  }

  return (
    <div className="relative" ref={ref}>
      <button
        type="button"
        id={id}
        aria-label={ariaLabel}
        aria-invalid={ariaInvalid}
        aria-required={ariaRequired}
        aria-describedby={ariaDescribedBy}
        onClick={() => { if (!disabled) setOpen(!open) }}
        disabled={disabled}
        className={`w-full min-h-[44px] flex items-center justify-between px-3 py-2 border border-border rounded-ios-sm bg-card focus:outline-none focus:border-primary transition-colors text-left text-text ${
          disabled ? 'opacity-60 cursor-not-allowed' : 'hover:border-primary/50'
        }`}
      >
        <span className={`flex items-center gap-2 min-w-0 ${selected ? '' : 'text-text-secondary'}`}>
          {selected?.icon && <Icon name={selected.icon} className="w-4 h-4 shrink-0" />}
          <span className="truncate">{selected?.label || placeholder || 'Seleccionar...'}</span>
        </span>
        <Icon name="chevron" className={`w-4 h-4 text-text-secondary transition-transform ${open ? 'rotate-180' : ''}`} />
      </button>

      {open &&
        menuPos &&
        createPortal(
          <div
            className={`fixed bg-card border border-border rounded-ios-sm shadow-ios-lg ${zIndex} overflow-hidden`}
            style={{ top: menuPos.top, left: menuPos.left, width: menuPos.width }}
            onMouseDown={(e) => e.stopPropagation()}
          >
            {searchable && (
              <div className="p-2 border-b border-border">
                <input
                  ref={inputRef}
                  type="text"
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  placeholder={searchPlaceholder}
                  className="w-full px-2 py-1.5 border border-border rounded-ios-sm focus:outline-none focus:border-primary bg-card"
                />
              </div>
            )}
            <div className="max-h-48 overflow-y-auto">
              {showEmpty && (
                <div className="px-3 py-2 text-sm text-text-secondary">{emptyLabel}</div>
              )}
              {filtered.map(opt => (
                <button
                  key={opt.value}
                  type="button"
                  onClick={() => handleSelect(opt)}
                  className={`w-full text-left px-3 py-2 text-sm hover:bg-bg transition-colors flex items-center gap-2 ${
                    opt.value === value ? 'text-primary font-medium bg-primary/5' : ''
                  }`}
                >
                  {opt.icon && <Icon name={opt.icon} className="w-4 h-4 shrink-0" />}
                  <span className="truncate">{opt.label}</span>
                </button>
              ))}
            </div>
          </div>,
          document.body
        )}
    </div>
  )
}