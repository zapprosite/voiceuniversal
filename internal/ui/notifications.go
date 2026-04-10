package ui

import (
	"fmt"
	"os/exec"
	"runtime"
)

func Notify(title, body string) error {
	switch runtime.GOOS {
	case "linux":
		return notifyLinux(title, body)
	case "darwin":
		return notifyMacOS(title, body)
	case "windows":
		return notifyWindows(title, body)
	}
	return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
}

func notifyLinux(title, body string) error {
	// notify-send (requires libnotify-bin)
	cmd := exec.Command("notify-send", title, body)
	return cmd.Run()
}

func notifyMacOS(title, body string) error {
	// osascript -e 'display notification "body" with title "title"'
	script := fmt.Sprintf(`display notification "%s" with title "%s"`, body, title)
	cmd := exec.Command("osascript", "-e", script)
	return cmd.Run()
}

func notifyWindows(title, body string) error {
	// PowerShell [Windows.UI.Notifications.ToastNotificationManager]
	script := fmt.Sprintf(`
		[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
		$template = [Windows.UI.Notifications.ToastTemplate]::ToastText02
		$xml = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent($template)
		$text = $xml.GetElementsByTagName("text")
		$text[0].AppendChild($xml.CreateTextNode("%s")) | Out-Null
		$text[1].AppendChild($xml.CreateTextNode("%s")) | Out-Null
		$toast = [Windows.UI.Notifications.ToastNotification]::new($xml)
		[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("VoiceUniversal").Show($toast)
	`, title, body)
	cmd := exec.Command("powershell", "-Command", script)
	return cmd.Run()
}