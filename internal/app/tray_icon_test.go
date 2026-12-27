package app

import (
	"bytes"
	"image/png"
	"testing"

	assets "foxtunnel"
)

func TestTrayIcons(t *testing.T) {
	for _, tc := range []struct {
		view  View
		state string
	}{
		{View{}, "off"},
		{View{Active: true, Color: 1}, "busy"},
		{View{Active: true, Color: 2}, "on"},
		{View{Color: 1}, "error"},
		{View{RestoreWarning: true}, "error"},
	} {
		if got := tc.view.trayState(); got != tc.state {
			t.Fatalf("%+v: %s, want %s", tc.view, got, tc.state)
		}
		data := assets.TrayIcon(tc.state)
		if len(data) < 32 {
			t.Fatal("missing icon", tc.state)
		}
		if bytes.HasPrefix(data, []byte{0, 0, 1, 0}) {
			data = data[6+16*int(data[4]):]
		}
		if _, err := png.Decode(bytes.NewReader(data)); err != nil {
			t.Fatal(tc.state, err)
		}
	}
}
