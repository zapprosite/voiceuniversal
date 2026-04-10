package ui

import (
	"fmt"
	"runtime"
)

type Tray struct {
	iconPath string
	menu     *Menu
	tooltip  string
	running  bool
}

type Menu struct {
	Items []MenuItem
}

type MenuItem struct {
	Label   string
	Action  func()
	Hotkey  string
}

func NewTray(iconPath string) (*Tray, error) {
	t := &Tray{
		iconPath: iconPath,
	}
	return t, nil
}

func (t *Tray) SetMenu(menu *Menu) {
	t.menu = menu
}

func (t *Tray) SetTooltip(text string) {
	t.tooltip = text
}

func (t *Tray) Run() {
	t.running = true
	switch runtime.GOOS {
	case "linux":
		t.runLinux()
	case "darwin":
		t.runMacOS()
	case "windows":
		t.runWindows()
	}
}

func (t *Tray) Stop() {
	t.running = false
}

func (t *Tray) runLinux() {
	// Linux: AppIndicator via dbus
	// Requires libappindicator3-dev on Debian/Ubuntu
	fmt.Println("[ui] Tray: Linux AppIndicator not fully implemented in this scaffold")
	fmt.Println("[ui] Tray: Use system tray with status icon approach")
	// In production, use github.com/getlantern/systray or similar
}

func (t *Tray) runMacOS() {
	// macOS: NSStatusItem
	fmt.Println("[ui] Tray: macOS NSStatusItem not fully implemented in this scaffold")
	// In production, use github.com/getlantern/systray or上门行github.com/andlabs/ui
}

func (t *Tray) runWindows() {
	// Windows: System Tray API
	fmt.Println("[ui] Tray: Windows System Tray not fully implemented in this scaffold")
	// In production, use github.com/getlantern/systray
}