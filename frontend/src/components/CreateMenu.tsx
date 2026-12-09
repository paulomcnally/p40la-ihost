import { useState, useRef, useEffect } from 'react'
import { Icon } from './Icons'
import { useI18nStore } from '../stores/i18nStore'

export interface CreateMenuOption {
  label: string
  icon?: string
  onClick: () => void
}

export default function CreateMenu({ options, title }: { options: CreateMenuOption[]; title?: string }) {
  const { t } = useI18nStore()
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)
  const btnRef = useRef<HTMLButtonElement>(null)

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        setOpen(false)
      }
    }
    document.addEventListener('mousedown', handler)
    return () => document.removeEventListener('mousedown', handler)
  }, [])

  useEffect(() => {
    if (!open) return
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setOpen(false)
        btnRef.current?.focus()
      }
    }
    document.addEventListener('keydown', handler, true)
    return () => document.removeEventListener('keydown', handler, true)
  }, [open])

  return (
    <div className="relative" ref={ref}>
      <button
        ref={btnRef}
        onClick={() => setOpen(!open)}
        className="w-11 h-11 border border-border bg-card rounded-full flex items-center justify-center hover:bg-bg transition-colors"
        title={title ?? t('app.create')}
        aria-label={title ?? t('app.actions')}
        aria-haspopup="menu"
        aria-expanded={open}
      >
        <Icon name="more" className="w-5 h-5 text-text-secondary" />
      </button>
      {open && (
        <div className="absolute right-0 top-full mt-1 bg-card border border-border rounded-ios-sm shadow-ios-lg z-50 min-w-44 overflow-hidden">
          {options.map((opt, i) => (
            <button
              key={i}
              onClick={() => {
                setOpen(false)
                opt.onClick()
              }}
              className="w-full min-h-11 flex items-center gap-2 px-3 py-2 text-sm text-left hover:bg-bg transition-colors"
            >
              {opt.icon && <Icon name={opt.icon} className="w-4 h-4 shrink-0" />}
              {opt.label}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
