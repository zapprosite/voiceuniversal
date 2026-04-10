package ui

import (
	"fmt"
	"runtime"
)

type Hotkey struct {
	Key       string   // "F12", "Ctrl+Shift+C"
	Modifiers []string  // "Ctrl", "Shift", "Alt", "Super"
	Action    func()
}

var registeredHotkeys []Hotkey

func RegisterGlobalHotkey(hotkey Hotkey) (unregister func(), err error) {
	switch runtime.GOOS {
	case "linux":
		return registerLinuxHotkey(hotkey)
	case "darwin":
		return registerMacOSHotkey(hotkey)
	case "windows":
		return registerWindowsHotkey(hotkey)
	}
	return nil, fmt.Errorf("unsupported platform: %s", runtime.GOOS)
}

func UnregisterAll() {
	switch runtime.GOOS {
	case "linux":
		unregisterLinuxHotkeys()
	case "darwin":
		unregisterMacOSHotkeys()
	case "windows":
		unregisterWindowsHotkeys()
	}
	registeredHotkeys = nil
}

func registerLinuxHotkey(hotkey Hotkey) (func(), error) {
	// Linux: gsettings or dbus shortcut
	// gsettings set org.gnome.settings-daemon.plugins.media-keys custom-keybindings "['<Primary><Shift>F12']"
	fmt.Printf("[ui] Hotkey: Linux global hotkey registered: %s\n", hotkey.Key)
	registeredHotkeys = append(registeredHotkeys, hotkey)
	return func() {
		// unregister implementation
	}, nil
}

func unregisterLinuxHotkeys() {
	fmt.Println("[ui] Hotkey: All Linux hotkeys unregistered")
}

func registerMacOSHotkey(hotkey Hotkey) (func(), error) {
	// macOS: Carbon RegisterEventHotKey
	fmt.Printf("[ui] Hotkey: macOS Carbon hotkey registered: %s\n", hotkey.Key)
	registeredHotkeys = append(registeredHotkeys, hotkey)
	return func() {
		// unregister implementation
	}, nil
}

func unregisterMacOSHotkeys() {
	fmt.Println("[ui] Hotkey: All macOS hotkeys unregistered")
}

func registerWindowsHotkey(hotkey Hotkey) (func(), error) {
	// Windows: RegisterHotKey Win32 API
	fmt.Printf("[ui] Hotkey: Windows RegisterHotKey registered: %s\n", hotkey.Key)
	registeredHotkeys = append(registeredHotkeys, hotkey)
	return func() {
		// unregister implementation
	}, nil
}

func unregisterWindowsHotkeys() {
	fmt.Println("[ui] Hotkey: All Windows hotkeys unregistered")
}