import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'

/** Anchored floating menu that closes on outside click / Escape. */
export function Popover({ anchor, open, onClose, children, align = 'left', placement = 'bottom' }: {
  anchor: HTMLElement | null | { x: number; y: number }
  open: boolean
  onClose: () => void
  children: ReactNode
  align?: 'left' | 'right'
  placement?: 'bottom' | 'top'
}) {
  const ref = useRef<HTMLDivElement>(null)
  const [pos, setPos] = useState<{ left: number; top: number } | null>(null)

  useLayoutEffect(() => {
    if (!open || !anchor) return
    const el = ref.current
    const w = el?.offsetWidth ?? 220
    const h = el?.offsetHeight ?? 200
    let left: number, top: number
    if ('x' in anchor) {
      left = anchor.x
      top = anchor.y
    } else {
      const r = anchor.getBoundingClientRect()
      left = align === 'right' ? r.right - w : r.left
      top = placement === 'top' ? r.top - h - 6 : r.bottom + 6
    }
    left = Math.max(8, Math.min(left, window.innerWidth - w - 8))
    top = Math.max(8, Math.min(top, window.innerHeight - h - 8))
    setPos({ left, top })
  }, [open, anchor, align, placement])

  useEffect(() => {
    if (!open) return
    const onDown = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node) && !(anchor instanceof HTMLElement && anchor.contains(e.target as Node))) onClose()
    }
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') { e.stopPropagation(); onClose() } }
    document.addEventListener('mousedown', onDown)
    document.addEventListener('keydown', onKey, true)
    return () => {
      document.removeEventListener('mousedown', onDown)
      document.removeEventListener('keydown', onKey, true)
    }
  }, [open, onClose, anchor])

  if (!open) return null
  return createPortal(
    <div ref={ref} className="menu fixed fade-in" style={{ left: pos?.left ?? -9999, top: pos?.top ?? -9999 }} role="menu">
      {children}
    </div>,
    document.body,
  )
}

export function MenuItem({ icon, children, onClick, danger, shortcut }: {
  icon?: ReactNode; children: ReactNode; onClick: () => void; danger?: boolean; shortcut?: string
}) {
  return (
    <button role="menuitem" className={`menu-item ${danger ? 'btn-danger' : ''}`} onClick={onClick}>
      {icon && <span className="w-4 h-4 grid place-items-center text-[var(--text-secondary)]">{icon}</span>}
      <span className="flex-1">{children}</span>
      {shortcut && <kbd className="text-[11px] text-[var(--text-secondary)]">{shortcut}</kbd>}
    </button>
  )
}

export function MenuDivider() {
  return <div className="my-1 h-px bg-[var(--border-soft)]" />
}
