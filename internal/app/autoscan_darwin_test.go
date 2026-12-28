package app

import (
	"os"
	"path/filepath"
	"testing"

	"poe2filter/internal/filter"
	"poe2filter/internal/overlay"
)

func TestMacManualOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, mode := range []string{overlay.ScanAuto, overlay.ScanArea, overlay.ScanManual, overlay.ScanOff} {
		if err := os.WriteFile(path, []byte(`{"inventory_scan":"`+mode+`","inventory_scan_hotkey":"Alt+J"}`), 0600); err != nil {
			t.Fatal(err)
		}
		cfg := overlay.LoadSettings(path)
		want := overlay.ScanManual
		if mode == overlay.ScanOff {
			want = overlay.ScanOff
		}
		if cfg.InventoryScan != want || cfg.InventoryScanHotkey != "Alt+J" {
			t.Fatalf("%s became %s with %q", mode, cfg.InventoryScan, cfg.InventoryScanHotkey)
		}
	}

	s := &AppService{overlaySettings: overlay.Settings{Enabled: true, InventoryScan: overlay.ScanAuto}}
	s.autoScan.gridSeen = true
	s.autoScanTick()
	if s.autoScan.gridSeen {
		t.Fatal("stale automatic scan state survived a tick")
	}

	cfg := filter.Config{ReloadInGame: true}
	cfg.Normalize()
	if cfg.ReloadInGame {
		t.Fatal("imported filter enabled automatic chat input")
	}
}
