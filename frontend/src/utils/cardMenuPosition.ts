export interface CardMenuAnchorRect {
  top: number
  bottom: number
  right: number
  left: number
}

export interface CardMenuViewport {
  width: number
  height: number
}

export interface CardMenuPosition {
  align: 'left' | 'right'
  offset: number
  maxWidth: number
  minWidth: number
  top: number
  maxHeight: number | null
}

export const CARD_MENU_MAX_WIDTH = 320
export const CARD_MENU_MIN_WIDTH = 160
export const CARD_MENU_ROW_HEIGHT = 44
export const CARD_MENU_GAP = 4
export const CARD_MENU_MARGIN = 8
export const CARD_MENU_BORDER = 2

export function cardMenuHeight(optionCount: number): number {
  return optionCount * CARD_MENU_ROW_HEIGHT + CARD_MENU_BORDER
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), max)
}

export function computeCardMenuPosition(input: {
  anchor: CardMenuAnchorRect
  viewport: CardMenuViewport
  optionCount: number
}): CardMenuPosition {
  const { anchor, viewport, optionCount } = input
  const height = cardMenuHeight(optionCount)

  if (viewport.width <= 2 * CARD_MENU_MARGIN || height <= 0) {
    return {
      align: 'left',
      offset: CARD_MENU_MARGIN,
      maxWidth: 0,
      minWidth: 0,
      top: CARD_MENU_MARGIN,
      maxHeight: 0,
    }
  }

  const usableWidth = Math.max(0, viewport.width - 2 * CARD_MENU_MARGIN)
  const rightEdge = clamp(anchor.right, CARD_MENU_MARGIN, viewport.width - CARD_MENU_MARGIN)
  const leftEdge = clamp(anchor.left, CARD_MENU_MARGIN, viewport.width - CARD_MENU_MARGIN)
  const roomLeft = Math.max(0, rightEdge - CARD_MENU_MARGIN)
  const roomRight = Math.max(0, viewport.width - leftEdge - CARD_MENU_MARGIN)

  const useRight = roomLeft >= Math.min(CARD_MENU_MIN_WIDTH, usableWidth)
  const align: 'left' | 'right' = useRight ? 'right' : 'left'
  const offset = useRight ? viewport.width - rightEdge : leftEdge
  const maxWidth = useRight
    ? Math.min(CARD_MENU_MAX_WIDTH, usableWidth, roomLeft)
    : Math.min(CARD_MENU_MAX_WIDTH, usableWidth, roomRight)
  const minWidth = Math.min(CARD_MENU_MIN_WIDTH, maxWidth)

  const below = anchor.bottom + CARD_MENU_GAP
  if (below + height <= viewport.height - CARD_MENU_MARGIN) {
    return { align, offset, maxWidth, minWidth, top: below, maxHeight: null }
  }

  const above = anchor.top - height - CARD_MENU_GAP
  if (above >= CARD_MENU_MARGIN) {
    return { align, offset, maxWidth, minWidth, top: above, maxHeight: null }
  }

  return {
    align,
    offset,
    maxWidth,
    minWidth,
    top: CARD_MENU_MARGIN,
    maxHeight: viewport.height - 2 * CARD_MENU_MARGIN,
  }
}
