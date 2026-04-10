package ui

import (
	"fmt"
	"runtime"
)

type Window struct {
	title  string
	width  int
	height int
	html   string
}

func NewWindow(title string, w, h int) (*Window, error) {
	return &Window{
		title:  title,
		width:  w,
		height: h,
	}, nil
}

func (w *Window) SetContent(html string) {
	w.html = html
}

func (w *Window) Open() {
	switch runtime.GOOS {
	case "linux":
		w.openLinux()
	case "darwin":
		w.openMacOS()
	case "windows":
		w.openWindows()
	}
}

func (w *Window) Close() {
	fmt.Println("[ui] Window: Closed")
}

func (w *Window) openLinux() {
	// Linux: webview via github.com/webview/webview or zserge/webview
	fmt.Printf("[ui] Window: Linux webview opened (%s)\n", w.title)
	fmt.Println("[ui] Window: For production, use zserge/webview or webkit2gtk")
}

func (w *Window) openMacOS() {
	// macOS: WebView via Cocoa or zserge/webview
	fmt.Printf("[ui] Window: macOS WebView opened (%s)\n", w.title)
	fmt.Println("[ui] Window: For production, use zserge/webview for cross-platform")
}

func (w *Window) openWindows() {
	// Windows: WebView2 via Microsoft.Web.WebView2
	fmt.Printf("[ui] Window: Windows WebView2 opened (%s)\n", w.title)
	fmt.Println("[ui] Window: For production, use zserge/webview or webview2")
}