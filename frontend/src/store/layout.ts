import { create } from 'zustand'
import { persist } from 'zustand/middleware'

export type Pane = 'sidebar' | 'list' | 'composer'

/** Default width and allowed range per resizable pane (px). Defaults follow PRD §8. */
export const PANE_LIMITS: Record<Pane, { def: number; min: number; max: number }> = {
  sidebar: { def: 260, min: 190, max: 420 },
  list: { def: 360, min: 260, max: 640 },
  composer: { def: 480, min: 360, max: 900 },
}

/** Narrowest the chat pane may get before the docked composer hides the list. */
export const MIN_CHAT_WIDTH = 420

interface LayoutState {
  widths: Record<Pane, number>
  setWidth: (pane: Pane, w: number) => void
  reset: (pane: Pane) => void
}

const clamp = (pane: Pane, w: number) => Math.round(Math.min(PANE_LIMITS[pane].max, Math.max(PANE_LIMITS[pane].min, w)))

export const useLayout = create<LayoutState>()(
  persist(
    set => ({
      widths: { sidebar: PANE_LIMITS.sidebar.def, list: PANE_LIMITS.list.def, composer: PANE_LIMITS.composer.def },
      setWidth: (pane, w) => set(s => ({ widths: { ...s.widths, [pane]: clamp(pane, w) } })),
      reset: pane => set(s => ({ widths: { ...s.widths, [pane]: PANE_LIMITS[pane].def } })),
    }),
    { name: 'chatmail.layout' },
  ),
)
