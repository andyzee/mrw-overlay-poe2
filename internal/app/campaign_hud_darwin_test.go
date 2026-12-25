package app

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"poe2filter/internal/overlay"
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
