//go:build !darwin

package core

// setDockBadge is a no-op where the platform exposes no badge API to Wails v2
// (unread totals are still shown in the window title and sidebar).
func setDockBadge(label string) {}
