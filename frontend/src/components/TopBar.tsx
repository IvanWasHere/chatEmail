import { useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { Search as SearchIcon, X } from 'lucide-react'
import { useApp } from '../store/app'

// macOS draws the traffic lights over the top-left corner (hidden-inset title bar).
const IS_MAC = navigator.userAgent.includes('Mac')

/** Full-width bar above every pane: window drag area plus the global search. */
export function TopBar() {
  const { t } = useTranslation()
  const searchText = useApp(s => s.searchText)
  const f = useApp(s => s.searchFilters)
  const debounce = useRef(0)
  const active = !!(searchText.trim() || f.from || f.hasAttachment || f.range || f.accountId || f.labelId)

  const onSearch = (v: string) => {
    useApp.getState().setSearchText(v)
    window.clearTimeout(debounce.current)
    debounce.current = window.setTimeout(() => void useApp.getState().runSearch(), 180)
  }
  const clear = () => { window.clearTimeout(debounce.current); useApp.getState().clearSearch() }

  return (
    <header className="drag shrink-0 h-11 flex items-center gap-3 border-b border-[var(--border-soft)] bg-[var(--bg-surface-alt)]"
      style={{ paddingLeft: IS_MAC ? 84 : 12, paddingRight: 12 }}>
      <div className="flex-1" />
      <div className="relative no-drag w-full max-w-[560px]">
        <SearchIcon size={14} className="absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--text-secondary)] pointer-events-none" />
        <input
          id="global-search"
          className="input !py-[5px] pl-8 pr-8"
          placeholder={t('search.placeholder', 'Search mail, attachments, contacts  ( / )')}
          value={searchText}
          onChange={e => onSearch(e.target.value)}
          onFocus={() => useApp.getState().set({ searchFocused: true })}
          // Delay so a click on a filter chip lands before the chips hide.
          onBlur={() => window.setTimeout(() => useApp.getState().set({ searchFocused: false }), 200)}
          onKeyDown={e => { if (e.key === 'Escape') { clear(); (e.target as HTMLInputElement).blur() } }}
          aria-label="Search"
        />
        {active && (
          <button className="absolute right-2 top-1/2 -translate-y-1/2 text-[var(--text-secondary)]" aria-label="Clear search" onClick={clear}>
            <X size={14} />
          </button>
        )}
      </div>
      <div className="flex-1" />
    </header>
  )
}
