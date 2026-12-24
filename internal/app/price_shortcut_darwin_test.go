package app

import (
	"os"
	"path/filepath"
	"testing"

	"poe2filter/internal/i18n"
	"poe2filter/internal/overlay"
	"poe2filter/internal/trade"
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
	if got := s.macPriceSnapshot(t.Context(), " "); got.Error != i18n.T("overlay.noCopy") || got.Item != nil {
		t.Fatalf("empty copy: %+v", got)
	}
	if got := s.macPriceSnapshot(t.Context(), "ordinary clipboard text"); got.Error != i18n.T("overlay.notAnItem") || got.Item != nil {
		t.Fatalf("non-item copy: %+v", got)
	}
	got := s.macPriceSnapshot(t.Context(), "Item Class: Rings\nRarity: Rare\nStorm Band\nRuby Ring\n--------\nItem Level: 80\n--------\n+45 to maximum Life")
	if got.Error != "" || got.Item == nil || got.Item.BaseType != "Ruby Ring" || got.Item.ItemLevel != 80 {
		t.Fatalf("copied rare item: %+v", got)
	}
}
