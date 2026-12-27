package foxtunnel

import "embed"

//go:embed ui/icons/off.ico ui/icons/busy.ico ui/icons/on.ico ui/icons/error.ico
var trayIcons embed.FS

// TrayIcon returns the native icon for a connection state.
func TrayIcon(state string) []byte {
	data, err := trayIcons.ReadFile("ui/icons/" + state + ".ico")
	if err != nil {
		panic(err)
	}
	return data
}
