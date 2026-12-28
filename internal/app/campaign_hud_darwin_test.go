package app

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"poe2filter/internal/engine"
	"poe2filter/internal/overlay"
	"poe2filter/internal/trade"
	"poe2filter/internal/tradehistory"
)

func TestMacHUDGameLog(t *testing.T) {
	data, support, other := t.TempDir(), t.TempDir(), t.TempDir()
	logPath := func(root string) string {
		p := filepath.Join(root, "Cache", "Logs", "Client.txt")
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	check := func(want string) {
		t.Helper()
		if got := macGameLogPath(data, support); got != want {
			t.Fatalf("log = %q, want %q", got, want)
		}
	}
	check("")
	steam := logPath(filepath.Join(support, "Steam", "steamapps", "common", "Path of Exile 2"))
	check(steam)
	dir := filepath.Join(other, "Preferences", "ItemFilters")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "filter-directory"), []byte(dir), 0600); err != nil {
		t.Fatal(err)
	}
	check(steam)
	check(logPath(other))
	custom := filepath.Join(other, "offline", "Client.txt")
	if err := os.WriteFile(filepath.Join(data, "game-log-path"), []byte(custom), 0600); err != nil {
		t.Fatal(err)
	}
	check(custom)
}

func TestMacHUDPlacement(t *testing.T) {
	client := image.Rect(-920, 120, -140, 680)
	for _, width := range []int{265, campaignBoxWidth} {
		r := image.Rect(125, 105, 125+width, 215).Add(client.Min)
		if got := clampMacHUD(r, client); got != r {
			t.Fatalf("in-bounds drag moved: %v -> %v", r, got)
		}
		if got := clampMacHUD(r.Add(image.Pt(1000, -1000)), client); got.Min.Y != client.Min.Y || got.Max.X != client.Max.X {
			t.Fatalf("outside drag: %v", got)
		}
	}
	s := &AppService{}
	cfg := overlay.DefaultSettings()
	cfg.CampaignCorner, cfg.SpeedrunCorner, cfg.EarningsCorner = "top-left", "bottom-right", "top-center"
	if r := s.macHUDRect("campaign", client, cfg); r.Min != client.Min.Add(image.Pt(10, 10)) {
		t.Fatalf("campaign: %v", r)
	}
	if r := s.macHUDRect("speedrun", client, cfg); r.Max != client.Max.Sub(image.Pt(10, 10)) {
		t.Fatalf("timer: %v", r)
	}
	if r := s.macHUDRect("earnings", client, cfg); r.Min.Y != client.Min.Y+10 || r.Min.X != client.Min.X+(client.Dx()-earningsWidth)/2 {
		t.Fatalf("earnings: %v", r)
	}
}

func TestMacGripRect(t *testing.T) {
	client := image.Rect(-1024, 56, 0, 824)
	for _, tc := range []struct {
		box, grip image.Rectangle
	}{
		{image.Rect(100, 110, 340, 210), image.Rect(316, 90, 340, 108)},
		{image.Rect(10, 10, 250, 110), image.Rect(252, 10, 276, 28)},
		{image.Rect(774, 10, 1014, 110), image.Rect(748, 10, 772, 28)},
	} {
		r := tc.box.Add(client.Min)
		if got := macGripRect(client, r); got != tc.grip.Add(client.Min) || got.Overlaps(r) || !got.In(client) {
			t.Errorf("grip for %v: %v", r, got)
		}
	}
	if got := gripRect(client, image.Rect(100, 110, 340, 210).Add(client.Min), 1); got != image.Rect(326, 97, 340, 108).Add(client.Min) {
		t.Errorf("Windows grip changed: %v", got)
	}
}

func TestMacGripPositions(t *testing.T) {
	dir := t.TempDir()
	s := &AppService{
		eng: &engine.Engine{}, overlayClient: trade.NewInteractiveClient("Standard", 1),
		history:         tradeHistoryState{store: tradehistory.New(dir)},
		overlaySettings: overlay.DefaultSettings(), overlaySettingsPath: filepath.Join(dir, "overlay.json"),
	}
	client := image.Rect(-1600, 80, 0, 1104)
	for i, box := range macBoxes {
		r := image.Rect(0, 0, 150, 90).Add(client.Min).Add(image.Pt(100*(i+1), 256))
		s.saveBoxPosition(box, r, client)
	}
	reloaded := overlay.LoadSettings(s.overlaySettingsPath)
	for i, box := range macBoxes {
		got := s.macHUDRect(box, client, reloaded)
		if want := client.Min.Add(image.Pt(100*(i+1), 256)); got.Min != want {
			t.Errorf("%s reloaded at %v, want %v", box, got.Min, want)
		}
	}
}
