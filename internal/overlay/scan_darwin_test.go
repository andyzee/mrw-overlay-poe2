package overlay

import (
	"image"
	"image/draw"
	"image/jpeg"
	"os"
	"testing"
)

func TestMacOCRRejectsInvalidPixels(t *testing.T) {
	for _, dims := range [][2]int{{0, 1}, {1, -1}, {2, 2}} {
		if _, err := recognizeLines(make([]byte, 4), dims[0], dims[1]); err == nil {
			t.Errorf("accepted %v", dims)
		}
	}
}

func TestMacBGRACrop(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 3, 2))
	copy(im.Pix[4:8], []byte{1, 2, 3, 255})
	copy(im.Pix[16:20], []byte{4, 5, 6, 255})
	got := bgraPixels(im.SubImage(image.Rect(1, 0, 2, 2)).(*image.RGBA))
	if string(got) != string([]byte{3, 2, 1, 255, 6, 5, 4, 255}) {
		t.Fatal(got)
	}
}

// Opt in on a Mac with Vision available. Use only checked-in UI examples.
func TestMacVisionSamples(t *testing.T) {
	if os.Getenv("MRW_TEST_VISION") == "" {
		t.Skip("set MRW_TEST_VISION=1 for native OCR")
	}
	for _, name := range []string{"expedition", "well"} {
		t.Run(name, func(t *testing.T) {
			f, err := os.Open("../../frontend/public/hotkeys/" + name + ".jpg")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			img, err := jpeg.Decode(f)
			if err != nil {
				t.Fatal(err)
			}
			rgba := image.NewRGBA(img.Bounds())
			draw.Draw(rgba, rgba.Bounds(), img, image.Point{}, draw.Src)
			lines, err := recognizeRGBA(rgba)
			if err != nil || len(lines) == 0 {
				t.Fatalf("no text: %v", err)
			}
			var names []string
			for _, r := range runeRecipes() {
				names = append(names, r.Reward)
			}
			panels, err := readGamePanels(bgraPixels(rgba), rgba.Bounds().Dx(), 960, rgba.Bounds().Dy(), names)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%d lines, %d runes, well=%t, %d options", len(lines), len(panels.Runes), panels.IsWell, len(panels.Well.Options))
			if name == "expedition" && len(panels.Runes) == 0 || name == "well" && (!panels.IsWell || len(panels.Well.Options) == 0) {
				t.Errorf("panel not recognized: %v", lines)
			}
			for _, l := range lines {
				if l.W <= 0 || l.H <= 0 || l.Text == "" || l.X < -1 || l.Y < -1 || l.X+l.W > float64(img.Bounds().Dx()+1) || l.Y+l.H > float64(img.Bounds().Dy()+1) {
					t.Fatalf("invalid box: %+v", l)
				}
			}
		})
	}
}
