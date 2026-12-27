package app

import (
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func TestMacChatSequence(t *testing.T) {
	for _, tc := range []struct {
		name, line string
		failAt     int
		want       []string
	}{
		{"hideout", "/hideout", 0, []string{"enter", "wait", "/hideout", "wait", "enter"}},
		{"reload", "/reloaditemfilter", 0, []string{"enter", "wait", "/reloaditemfilte", "r", "wait", "enter"}},
		{"unicode", strings.Repeat("я", 15) + "🙂Привет", 0, []string{"enter", "wait", strings.Repeat("я", 15), "🙂Привет", "wait", "enter"}},
		{"cannot open", "/hideout", 1, []string{"enter"}},
		{"cannot type", "/hideout", 2, []string{"enter", "wait", "/hideout"}},
		{"lost focus mid-line", "/reloaditemfilter", 3, []string{"enter", "wait", "/reloaditemfilte", "r"}},
		{"cannot submit", "/hideout", 3, []string{"enter", "wait", "/hideout", "wait", "enter"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var steps []string
			posts := 0
			ok := macChatSequence(tc.line, func(key uint16, units []uint16) bool {
				switch {
				case key == 0x24 && len(units) == 0: // Return
					steps = append(steps, "enter")
				case key == 0x2c && len(units) > 0 && len(units) <= 16: // Slash with Unicode payload
					steps = append(steps, string(utf16.Decode(units)))
				default:
					t.Fatalf("unexpected key %#x with %d UTF-16 units", key, len(units))
				}
				posts++
				return posts != tc.failAt
			}, func(d time.Duration) {
				if d <= 0 {
					t.Fatal("missing delay between game inputs")
				}
				steps = append(steps, "wait")
			})
			if ok != (tc.failAt == 0) || !slices.Equal(steps, tc.want) {
				t.Fatalf("success=%t, steps=%v, expected %q", ok, steps, tc.want)
			}
		})
	}
}
