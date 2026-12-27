// Package foxtunnel embeds the public notices and browser resources shared
// by the desktop app. Keep the notices at their published repository paths.
package foxtunnel

import _ "embed"

//go:embed docs/images/foxtunnel.svg
var Logo []byte

//go:embed ui/FoxTunnel.pac
var PAC string

//go:embed DISCLAIMER.md
var Disclaimer string

//go:embed ui/settings.html
var Settings string

//go:embed PRIVACY.md
var PrivacyPolicy string

//go:embed ui/privacy.html
var Privacy string

//go:embed ui/language.html
var Language string

//go:embed ui/monitor.html
var Monitor string
