import { useState } from 'react'
import { hashColor, initials } from '../lib/format'

/** 32px circle with initials on a pastel derived from the email hash (PRD §9.4). */
export function Avatar({ name, email, size = 32, url }: { name?: string; email: string; size?: number; url?: string }) {
  const [broken, setBroken] = useState(false)
  const style = { width: size, height: size, background: hashColor(email || name || '?'), fontSize: size * 0.4 }
  if (url && !broken) {
    return <img src={url} alt="" onError={() => setBroken(true)} className="rounded-full shrink-0 object-cover" style={style} />
  }
  return (
    <div aria-hidden className="rounded-full shrink-0 grid place-items-center font-semibold text-[#1F2A23]" style={style}>
      {initials(name || email)}
    </div>
  )
}

export function AvatarStack({ people }: { people: { name?: string; email: string }[] }) {
  const shown = people.slice(0, 3)
  return (
    <div className="flex -space-x-2">
      {shown.map(p => (
        <div key={p.email} className="rounded-full ring-2 ring-[var(--bg-surface)]">
          <Avatar name={p.name} email={p.email} size={shown.length > 1 ? 28 : 36} />
        </div>
      ))}
    </div>
  )
}
