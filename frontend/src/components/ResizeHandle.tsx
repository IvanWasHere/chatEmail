import { useRef, useState } from 'react'
import { useLayout, PANE_LIMITS, type Pane } from '../store/layout'

/**
 * A draggable border. Place it inside a `relative` pane; it straddles the pane's edge.
 * `edge="right"` grows the pane when dragged right (sidebar, list);
 * `edge="left"` grows it when dragged left (composer docked on the right).
 * Double-click resets; arrow keys nudge it when focused.
 */
export function ResizeHandle({ pane, edge = 'right', label }: { pane: Pane; edge?: 'left' | 'right'; label: string }) {
  const width = useLayout(s => s.widths[pane])
  const setWidth = useLayout(s => s.setWidth)
  const reset = useLayout(s => s.reset)
  const [dragging, setDragging] = useState(false)
  const start = useRef({ x: 0, w: 0 })
  const dir = edge === 'right' ? 1 : -1
  const { min, max } = PANE_LIMITS[pane]

  const onPointerDown = (e: React.PointerEvent<HTMLDivElement>) => {
    if (e.button !== 0) return
    e.preventDefault()
    e.currentTarget.setPointerCapture(e.pointerId)
    start.current = { x: e.clientX, w: width }
    setDragging(true)
    // Keep the resize cursor and stop text selection / iframes stealing events mid-drag.
    document.body.style.cursor = 'col-resize'
    document.body.classList.add('resizing')
  }
  const onPointerMove = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!dragging) return
    setWidth(pane, start.current.w + (e.clientX - start.current.x) * dir)
  }
  const end = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!dragging) return
    e.currentTarget.releasePointerCapture(e.pointerId)
    setDragging(false)
    document.body.style.cursor = ''
    document.body.classList.remove('resizing')
  }

  return (
    <div
      role="separator"
      aria-orientation="vertical"
      aria-label={label}
      aria-valuenow={width}
      aria-valuemin={min}
      aria-valuemax={max}
      tabIndex={0}
      title="Drag to resize · double-click to reset"
      className={`resize-handle no-drag ${edge === 'right' ? 'right-0 translate-x-1/2' : 'left-0 -translate-x-1/2'}`}
      data-dragging={dragging}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={end}
      onPointerCancel={end}
      onDoubleClick={() => reset(pane)}
      onKeyDown={e => {
        if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') {
          e.preventDefault()
          e.stopPropagation()
          const step = (e.shiftKey ? 40 : 10) * (e.key === 'ArrowRight' ? 1 : -1) * dir
          setWidth(pane, width + step)
        }
      }}
    />
  )
}
