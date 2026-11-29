import { useState, useRef, useEffect, useId } from 'react'
import type { RefObject } from 'react'
import { createPortal } from 'react-dom'
import { Icon } from './Icons'
import { useI18nStore } from '../stores/i18nStore'
import {
  computeCardMenuPosition,
  type CardMenuPosition,
} from '../utils/cardMenuPosition'

export interface CardMenuOption {
  label: string
  icon?: string
  danger?: boolean
  disabled?: boolean
  hint?: string
  ariaLabel?: string
  onClick: () => void
}

export default function CardMenu({
  options,
  buttonClassName = '',
  inline = false,
  size = 'sm',
  anchorRef,
}: {
  options: CardMenuOption[]
  buttonClassName?: string
  inline?: boolean
  size?: 'sm' | 'lg'
  anchorRef?: RefObject<HTMLElement | null>
}) {
  const { t } = useI18nStore()
  const [open, setOpen] = useState(false)
  const [pos, setPos] = useState<CardMenuPosition | null>(null)
  const btnRef = useRef<HTMLButtonElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)
  const menuId = useId()
  const sizeClass = size === 'lg' ? 'w-11 h-11' : inline ? 'w-10 h-10' : 'w-8 h-8'
  const chromeClass = inline ? 'border border-border bg-card' : ''

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (
        btnRef.current && !btnRef.current.contains(e.target as Node) &&
        menuRef.current && !menuRef.current.contains(e.target as Node)
      ) {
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

  const toggle = () => {
    if (!open) {
      const anchorEl = anchorRef?.current ?? btnRef.current
      if (!anchorEl) return
      const rect = anchorEl.getBoundingClientRect()
      setPos(computeCardMenuPosition({
        anchor: { top: rect.top, bottom: rect.bottom, right: rect.right, left: rect.left },
        viewport: {
          width: document.documentElement.clientWidth,
          height: window.innerHeight,
        },
        optionCount: options.length,
      }))
    }
    setOpen(!open)
  }

  const handleOptionClick = (opt: CardMenuOption) => {
    setOpen(false)
    opt.onClick()
  }

  return (
    <div className={inline ? 'relative z-50' : 'absolute top-3 right-3 z-50'}>
      <button
        ref={btnRef}
        data-no-dnd
        onClick={(e) => {
          e.stopPropagation()
          toggle()
        }}
        onKeyDown={(e) => e.stopPropagation()}
        className={`${sizeClass} ${chromeClass} rounded-full flex items-center justify-center hover:bg-bg transition-colors ${buttonClassName}`}
        aria-label={t('app.actions')}
        aria-expanded={open}
        aria-controls={menuId}
      >
        <Icon name="more" className="w-5 h-5 text-text-secondary" />
      </button>
      {open && pos &&
        createPortal(
          <div
            ref={menuRef}
            id={menuId}
            style={{
              position: 'fixed',
              top: pos.top,
              ...(pos.align === 'right' ? { right: pos.offset } : { left: pos.offset }),
              width: 'max-content',
              minWidth: pos.minWidth,
              maxWidth: pos.maxWidth,
              maxHeight: pos.maxHeight ?? undefined,
              zIndex: 50,
            }}
            className={`bg-card border border-border rounded-ios-sm shadow-ios-lg overflow-x-hidden ${
              pos.maxHeight !== null ? 'overflow-y-auto' : ''
            }`}
          >
            {options.map((opt, i) => (
              <button
                key={i}
                disabled={opt.disabled}
                title={opt.hint}
                aria-label={opt.ariaLabel}
                onClick={(e) => {
                  e.stopPropagation()
                  if (opt.disabled) return
                  handleOptionClick(opt)
                }}
                className={`w-full min-h-11 flex items-center gap-2 px-3 py-2 text-sm text-left transition-colors ${
                  opt.disabled
                    ? 'opacity-50 cursor-not-allowed'
                    : opt.danger
                      ? 'text-danger hover:bg-danger/5'
                      : 'hover:bg-bg'
                }`}
              >
                {opt.icon && <Icon name={opt.icon} className="w-4 h-4 shrink-0" />}
                <span className="min-w-0 flex-1 truncate text-left">{opt.label}</span>
              </button>
            ))}
          </div>,
          document.body
        )}
    </div>
  )
}
