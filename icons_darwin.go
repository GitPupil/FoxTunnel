package foxtunnel

import "embed"

//go:embed ui/icons/off.png ui/icons/busy.png ui/icons/on.png ui/icons/error.png
var trayIcons embed.FS

// TrayIcon returns the native icon for a connection state.
func TrayIcon(state string) []byte {
	data, err := trayIcons.ReadFile("ui/icons/" + state + ".png")
	if err != nil {
		panic(err)
	}
	return data
}
