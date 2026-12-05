//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"strings"
	"testing"
)

// The controls' sheet carries Breeze's repair under a Breeze theme only:
// under another theme, the buttons hover as the theme draws them (#2794).
func TestControlsSheet(t *testing.T) {
	for _, tc := range []struct {
		theme  string
		breeze bool
	}{
		{"Breeze", true},
		{"Breeze-Dark", true},
		{"breeze-light", true},
		{"Adwaita", false},
		{"Yaru", false},
		{"", false},
	} {
		sheet := controlsSheet(tc.theme)
		if !strings.HasPrefix(sheet, controlsCSS) {
			t.Errorf("controlsSheet(%q) does not start with the controls' own rules", tc.theme)
		}
		if got := strings.Contains(sheet, breezeCSS); got != tc.breeze {
			t.Errorf("controlsSheet(%q) carries Breeze's repair: %v, want %v", tc.theme, got, tc.breeze)
		}
	}
}

// GTK_THEME names the theme GTK loads over the setting, without the variant
// it may end in: under GTK_THEME=Adwaita:dark, a Breeze setting repairs
// nothing.
func TestGTKThemeFromEnvironment(t *testing.T) {
	for env, want := range map[string]string{"Breeze": "Breeze", "Adwaita:dark": "Adwaita", "Yaru:light": "Yaru"} {
		t.Setenv("GTK_THEME", env)
		if got := gtkTheme(); got != want {
			t.Errorf("gtkTheme() with GTK_THEME=%s = %q, want %q", env, got, want)
		}
	}
}
