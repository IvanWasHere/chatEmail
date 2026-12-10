import { useEffect, useMemo, useRef, useState } from 'react'
import { SettingsApi } from '../lib/api'

/**
 * Renders sanitized email HTML in a sandboxed iframe (no scripts). Remote images arrive as
 * data-remote-src and are only loaded when the user allows it (PRD §6.9).
 */
export function HtmlFrame({ html, loadRemote, dark }: { html: string; loadRemote: boolean; dark: boolean }) {
  const ref = useRef<HTMLIFrameElement>(null)
  const [height, setHeight] = useState(60)

  const doc = useMemo(() => {
    const body = loadRemote ? html.replace(/data-remote-src=/g, 'src=') : html
    const csp = `default-src 'none'; img-src 'self' data: ${loadRemote ? 'https: http:' : ''}; style-src 'unsafe-inline'; font-src data:`
    return `<!doctype html><html><head><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="${csp}">
<base target="_blank"><style>
html,body{margin:0;padding:0;background:transparent;color:${dark ? '#E6EFE9' : '#1F2A23'};font:14px/1.45 -apple-system,"Segoe UI",Inter,sans-serif;overflow-wrap:anywhere}
img{max-width:100%;height:auto}table{max-width:100%}a{color:${dark ? '#A8E6CF' : '#2a7f62'}}
img[data-remote-src]{display:inline-block;min-width:24px;min-height:24px;background:repeating-linear-gradient(45deg,#0000 0 6px,#0000000d 6px 12px);border-radius:4px}
blockquote{margin:0 0 0 .8ex;border-left:2px solid #0002;padding-left:1ex}pre{white-space:pre-wrap}
</style></head><body>${body}</body></html>`
  }, [html, loadRemote, dark])

  useEffect(() => {
    const frame = ref.current
    if (!frame) return
    let ro: ResizeObserver | undefined
    const onLoad = () => {
      const d = frame.contentDocument
      if (!d) return
      const measure = () => setHeight(Math.min(Math.max(d.documentElement.scrollHeight, 20), 4000))
      measure()
      ro = new ResizeObserver(measure)
      ro.observe(d.body)
      // Links open in the system browser, never inside the app.
      d.addEventListener('click', e => {
        const a = (e.target as HTMLElement).closest('a')
        if (a?.href) {
          e.preventDefault()
          SettingsApi.OpenURL(a.href)
        }
      })
    }
    frame.addEventListener('load', onLoad)
    return () => { frame.removeEventListener('load', onLoad); ro?.disconnect() }
  }, [doc])

  return (
    <iframe
      ref={ref}
      title="Email content"
      sandbox="allow-same-origin"
      srcDoc={doc}
      className="w-full border-0 block"
      style={{ height }}
    />
  )
}
