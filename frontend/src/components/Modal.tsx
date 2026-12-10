import { useEffect, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { X } from 'lucide-react'

export function Modal({ title, onClose, children, width = 560, footer }: {
  title?: ReactNode; onClose: () => void; children: ReactNode; width?: number; footer?: ReactNode
}) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose() }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])
  return createPortal(
    <div className="fixed inset-0 z-40 grid place-items-center bg-black/20 fade-in" onMouseDown={e => { if (e.target === e.currentTarget) onClose() }}>
      <div role="dialog" aria-modal className="card flex flex-col max-h-[88vh]" style={{ width, maxWidth: '94vw' }}>
        {title !== undefined && (
          <div className="flex items-center justify-between px-5 py-3 border-b border-[var(--border-soft)]">
            <h2 className="text-[16px] font-semibold">{title}</h2>
            <button className="btn btn-ghost btn-square" aria-label="Close" onClick={onClose}><X size={16} /></button>
          </div>
        )}
        <div className="overflow-auto flex-1">{children}</div>
        {footer && <div className="px-5 py-3 border-t border-[var(--border-soft)] flex justify-end gap-2">{footer}</div>}
      </div>
    </div>,
    document.body,
  )
}
