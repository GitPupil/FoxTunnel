//go:generate go tool rsrc -arch amd64 -ico ../../ui/icons/FoxTunnel.ico -o icon_windows_amd64.syso

package main

import "foxtunnel/internal/app"

func main() {
	app.Run()
}
