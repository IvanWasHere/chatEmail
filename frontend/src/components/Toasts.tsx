import { X } from 'lucide-react'
import { useApp } from '../store/app'

export function Toasts() {
  const toasts = useApp(s => s.toasts)
  const dismiss = useApp(s => s.dismissToast)
  return (
    <div className="fixed bottom-5 left-1/2 -translate-x-1/2 z-[100] flex flex-col gap-2 items-center" aria-live="polite">
      {toasts.map(t => (
        <div key={t.id} className="card fade-in flex items-center gap-3 px-4 py-2 text-[13px]"
          style={{ borderColor: t.tone === 'error' ? 'var(--accent-secondary)' : t.tone === 'success' ? 'var(--accent-primary-strong)' : undefined }}>
          <span className="max-w-[520px]">{t.text}</span>
          {t.action && (
            <button className="font-semibold text-[#2a7f62] hover:underline" onClick={() => { t.action!.run(); dismiss(t.id) }}>
              {t.action.label}
            </button>
          )}
          <button className="text-[var(--text-secondary)]" aria-label="Dismiss" onClick={() => dismiss(t.id)}><X size={14} /></button>
        </div>
      ))}
    </div>
  )
}
