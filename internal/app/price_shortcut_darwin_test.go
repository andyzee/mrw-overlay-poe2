package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"

	"poe2filter/internal/engine"
	"poe2filter/internal/i18n"
	"poe2filter/internal/overlay"
	"poe2filter/internal/trade"
	"poe2filter/internal/tradehistory"
)

func TestMacPriceSnapshot(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "data")
	if err := os.Mkdir(cache, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"stats", "items", "filters", "static"} {
		if err := os.WriteFile(filepath.Join(cache, "trade_"+name+".json"), []byte(`{"result":[]}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := &AppService{overlayCatalog: overlay.NewCatalogStore(dir), overlayClient: trade.NewInteractiveClient("Standard", 1)}
	if got := s.macPriceSnapshot(t.Context(), " ", false); got.Error != i18n.T("overlay.noCopy") || got.Item != nil {
		t.Fatalf("empty copy: %+v", got)
	}
	if got := s.macPriceSnapshot(t.Context(), "ordinary clipboard text", false); got.Error != i18n.T("overlay.notAnItem") || got.Item != nil {
		t.Fatalf("non-item copy: %+v", got)
	}
	got := s.macPriceSnapshot(t.Context(), "Item Class: Rings\nRarity: Rare\nStorm Band\nRuby Ring\n--------\nItem Level: 80\n--------\n+45 to maximum Life", false)
	if got.Error != "" || got.Item == nil || got.Item.BaseType != "Ruby Ring" || got.Item.ItemLevel != 80 {
		t.Fatalf("copied rare item: %+v", got)
	}
}

func TestAwaitMacItemCopy(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		ok, cancel bool
		want       string
	}{
		{"success", "new item", true, false, "new item"},
		{"empty", "", true, false, ""},
		{"unavailable", "stale", false, false, ""},
		{"focus lost", "late item", true, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			reads := 0
			got, screen := awaitMacItemCopy(ctx, func() bool { return true }, func() (string, bool) {
				reads++
				if tc.cancel {
					cancel()
				}
				return tc.text, tc.ok
			})
			if got != tc.want || reads != 1 || screen {
				t.Fatalf("got %q after %d reads, screen fallback %v", got, reads, screen)
			}
		})
	}
	noRead := func() (string, bool) { t.Fatal("read previous item"); return "", false }
	unchanged := func() bool { return false }
	if got, screen := awaitMacItemCopy(t.Context(), unchanged, noRead); got != "" || !screen {
		t.Fatal("only an unchanged clipboard permits a screen read")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, screen := awaitMacItemCopy(ctx, unchanged, noRead); screen {
		t.Fatal("cancelled shortcut permitted a screen read")
	}
}

func TestMacPriceShortcutSettings(t *testing.T) {
	cfg := overlay.DefaultSettings()
	cfg.Enabled = true
	dir := t.TempDir()
	s := &AppService{
		eng: &engine.Engine{}, overlayClient: trade.NewInteractiveClient("Standard", 1),
		history:         tradeHistoryState{store: tradehistory.New(dir)},
		overlaySettings: cfg, overlaySettingsPath: filepath.Join(dir, "overlay.json"),
	}
	cfg.Hotkey = "Alt+J"
	if _, err := s.SaveOverlaySettings(cfg); err != nil {
		t.Fatal(err)
	}
	if got := overlay.LoadSettings(s.overlaySettingsPath).Hotkey; got != cfg.Hotkey {
		t.Fatalf("reloaded shortcut = %q", got)
	}
	cfg.PanelHotkey = cfg.Hotkey
	if _, err := s.SaveOverlaySettings(cfg); err != overlay.ErrSameHotkey {
		t.Fatalf("conflicting panel key: got %v", err)
	}
	if got := overlay.LoadSettings(s.overlaySettingsPath).PanelHotkey; got != "F9" {
		t.Fatalf("rejected panel shortcut persisted: %q", got)
	}
	for recorded, want := range map[string]string{
		"Alt+Back": "Alt+Backspace", "Ctrl+Alt+Prior": "Ctrl+Alt+Page Up",
		"Shift+Next": "Shift+Page Down", "Alt+M": "Alt+M", "F5": "F5",
	} {
		if got := macAccelerator(recorded); got != want {
			t.Errorf("%s: got %q, want %q", recorded, got, want)
		}
	}
}

func TestMacGameShortcuts(t *testing.T) {
	cfg := overlay.DefaultSettings()
	s := &AppService{overlaySettings: cfg, settingsWindow: &page{}}
	check := func(active bool, want macShortcuts) {
		t.Helper()
		if got := s.macShortcutKeys(active); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	check(false, macShortcuts{})
	check(true, macShortcuts{macPanel: "F9"})
	s.overlaySettings.Enabled = true
	all := macShortcuts{macPanel: "F9", macPrice: "Alt+E", macMarket: "Alt+M", macCraft: "Alt+F", macTracker: "Alt+K", macHide: "Alt+H", macExpedition: "Alt+Q", macUndo: "Alt+Shift+Q"}
	check(true, all)
	s.overlaySettings.SpeedrunBox = true
	all[macSplits] = "Alt+T"
	check(true, all)
	s.macPage.Store(&macPageRequest{page: &page{}})
	check(true, macShortcuts{macPanel: "F9", macMarket: "Alt+M", macTracker: "Alt+K", macCraft: "Alt+F"})
	s.macPage.Store(&macPageRequest{page: s.settingsWindow})
	check(true, macShortcuts{macPanel: "F9"})
	s.hotkeyCapture = true
	check(true, macShortcuts{})
	s.hotkeyCapture = false
	s.macPage.Store(nil)
	s.overlaySettings.Hotkey = "alt+m"
	all[macPrice], all[macMarket] = "alt+m", ""
	check(true, all)
	check(false, macShortcuts{})
	old := s.overlaySettings
	s.overlaySettings.EarningsOverlay = true
	if err := validateMacBindings(old, s.overlaySettings); err != nil {
		t.Fatal(err)
	}
	s.overlaySettings.Hotkey = "Alt+T"
	if err := validateMacBindings(old, s.overlaySettings); err != overlay.ErrSameHotkey {
		t.Fatalf("collision: %v", err)
	}
}

type priceCardTestWindow struct {
	application.Window
	height int
}

func (w *priceCardTestWindow) SetSize(_, h int) application.Window         { w.height = h; return w }
func (w *priceCardTestWindow) NativeWindow() unsafe.Pointer                { return nil }
func (w *priceCardTestWindow) SetZoom(float64) application.Window          { return w }
func (w *priceCardTestWindow) Name() string                                { return "overlay" }
func (w *priceCardTestWindow) DispatchWailsEvent(*application.CustomEvent) {}

func TestMacPriceCardFitsDestination(t *testing.T) {
	w := &priceCardTestWindow{}
	card := &page{name: "overlay", ready: true}
	card.setWindow(w)
	s := &AppService{overlayWindow: card, overlaySettings: overlay.DefaultSettings()}
	for _, tc := range []struct{ width, height, initial, expanded int }{
		{2560, 1440, 760, 1368},
		{1280, 720, 612, 684},
	} {
		s.overlayScreen = screenOf(tc.width, tc.height, 1, 0)
		s.overlayHeight = overlayHeight
		s.applyOverlayScale()
		if w.height != tc.initial {
			t.Errorf("%dx%d initial height = %d, want %d", tc.width, tc.height, w.height, tc.initial)
		}
		s.FitOverlay(overlaySearchMaxHeight)
		if w.height != tc.expanded {
			t.Errorf("%dx%d expanded height = %d, want %d", tc.width, tc.height, w.height, tc.expanded)
		}
	}
}

func TestMacChatShortcuts(t *testing.T) {
	cfg := overlay.DefaultSettings()
	cfg.ChatEnabled = true
	s := &AppService{overlaySettings: cfg}
	p := macPress{macChatStart, "F5"}
	if cfg.Enabled || s.macShortcutKeys(true)[macChatStart] != "F5" || s.macChatLine(p) != "/hideout" {
		t.Fatal("chat should work independently of price check")
	}
	if s.macShortcutKeys(false) != (macShortcuts{}) {
		t.Fatal("registered outside game")
	}
	s.overlaySettings.Commands[0].Text = "/dnd"
	if s.macChatLine(p) != "/dnd" {
		t.Fatal("stale command text")
	}
	s.macPage.Store(&macPageRequest{page: &page{}})
	if s.macShortcutKeys(true)[macChatStart] != "" || s.macChatLine(p) != "" {
		t.Fatal("command over a tool")
	}
	s.macPage.Store(nil)
	s.hotkeyCapture = true
	if s.macChatLine(p) != "" {
		t.Fatal("command during recording")
	}
	s.hotkeyCapture = false
	s.overlaySettings.Commands[0].Hotkey = "Alt+Back"
	if s.macChatLine(p) != "" || s.macChatLine(macPress{macChatStart, "Alt+Backspace"}) != "/dnd" {
		t.Fatal("rebind")
	}
	s.overlaySettings.Commands[0].Hotkey = "F9"
	if _, err := macBindings(s.overlaySettings); err != overlay.ErrSameHotkey {
		t.Fatal("panel collision")
	}
	s.overlaySettings.Commands[0].Hotkey = "alt+E"
	s.overlaySettings.Enabled = true
	keys, err := macBindings(s.overlaySettings)
	if err != overlay.ErrSameHotkey || keys[macChatStart] != "" || keys[macPrice] != "Alt+E" {
		t.Fatal("price collision")
	}
	s.overlaySettings.ChatEnabled = false
	if s.macChatLine(p) != "" || s.macShortcutKeys(true)[macChatStart] != "" {
		t.Fatal("disabled command")
	}
}

func TestMacChatRejectsUnsafeInput(t *testing.T) {
	s := &AppService{meta: Meta{TestMode: true}}
	if s.macChatTarget() != 0 || s.sendChatCommand("/hideout") {
		t.Fatal("test output must never send a line to the game")
	}
	if s.sendChatCommand("/invite {last}") {
		t.Fatal("no whisper yet")
	}
	for _, line := range []string{"", "  ", "/hideout\n/dnd", "\r/test", "@a\x00b"} {
		if macSingleLine(line) {
			t.Errorf("accepted %q", line)
		}
	}
	if !macSingleLine("@Player Привет!") {
		t.Fatal("valid line")
	}
}

func TestMacScanBindings(t *testing.T) {
	cfg := overlay.DefaultSettings()
	cfg.Enabled = true
	s := &AppService{overlaySettings: cfg}
	keys := s.macShortcutKeys(true)
	if keys[macInventory] != "" || keys[macStash] != "" || keys[macExpedition] != "Alt+Q" || keys[macUndo] != "Alt+Shift+Q" {
		t.Fatal("default scan bindings", keys)
	}
	s.overlaySettings.StashScan = true
	s.overlaySettings.ExpeditionResetHotkey = "Alt+R"
	for _, mode := range []string{overlay.ScanManual, overlay.ScanAuto, overlay.ScanArea} {
		s.overlaySettings.InventoryScan = mode
		keys = s.macShortcutKeys(true)
		if keys[macInventory] != "Alt+I" || keys[macStash] != "Alt+U" || keys[macReset] != "Alt+R" {
			t.Fatal(mode, keys)
		}
	}
	checkOff := func(active bool) {
		t.Helper()
		bindings := s.macShortcutKeys(active)
		for _, k := range bindings[macInventory:macChatStart] {
			if k != "" {
				t.Fatalf("unexpected scan binding %q", k)
			}
		}
	}
	checkOff(false)
	s.macPage.Store(&macPageRequest{page: &page{}})
	checkOff(true)
	s.macPage.Store(nil)
	s.meta.TestMode = true
	checkOff(true)
	s.meta.TestMode = false
	s.hotkeyCapture = true
	checkOff(true)
	s.hotkeyCapture = false
	s.overlaySettings.StashScanHotkey = cfg.Hotkey
	if _, err := macBindings(s.overlaySettings); err != overlay.ErrSameHotkey {
		t.Fatalf("price conflict: %v", err)
	}
	s.overlaySettings.Enabled = false
	checkOff(true)
}

func TestMacScanLanguage(t *testing.T) {
	dir := t.TempDir()
	preferences := filepath.Join(dir, "Game", "Preferences")
	filters := filepath.Join(preferences, "ItemFilters")
	if err := os.MkdirAll(filters, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "filter-directory"), []byte(filters), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(preferences, "poe2_production_Config.ini"), []byte("[LANGUAGE]\r\nlanguage=ru\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s := &AppService{meta: Meta{DataDir: dir}}
	if got := s.gameLanguage(); got != "ru" {
		t.Fatalf("configured language = %q", got)
	}
}
