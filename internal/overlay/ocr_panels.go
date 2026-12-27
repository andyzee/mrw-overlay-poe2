//go:build windows || darwin

package overlay

import (
	"image"
	"slices"
)

// recognizeRGBA reads text off a picture.
func recognizeRGBA(img *image.RGBA) ([]OcrLine, error) {
	b := img.Bounds()
	if b.Empty() {
		return nil, nil
	}
	return recognizeLines(bgraPixels(img), b.Dx(), b.Dy())
}

func bgraPixels(img *image.RGBA) []byte {
	b := img.Bounds()
	pixels := make([]byte, b.Dx()*b.Dy()*4)
	for y := 0; y < b.Dy(); y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+b.Dx()*4]
		out := pixels[y*b.Dx()*4:]
		for i := 0; i+3 < len(row); i += 4 {
			out[i], out[i+1], out[i+2], out[i+3] = row[i+2], row[i+1], row[i], 255
		}
	}
	return pixels
}

// runePanelWidths are the shares of the game's width read for the Runeshape
// panel, which keeps to the left (at 4K its rows end at 28%). The recognizer
// is not steady: it now and then returns nothing at all for an image it
// reads at a slightly different size, or drops a row, so several widths are
// read and their rows merged (two were not always enough for Japanese).
var runePanelWidths = []float64{0.5, 0.6, 0.7}

func readGamePanels(pixels []byte, captured, w, h int, currencyNames []string) (GamePanels, error) {
	widest, err := recognizeLines(pixels, captured, h)
	if err != nil {
		return GamePanels{}, err
	}
	well, ok := FindWellOfSouls(widest, float64(w))
	if !ok {
		// The title without its button: the button's bold text is not read
		// at every size (Traditional Chinese at 4K), so it is looked for
		// again in the window alone, smaller and larger.
		if title, found := wellTitle(widest); found {
			button, found := readWellButton(pixels, captured, h, title, float64(w))
			if !found {
				button, found = wellButtonAt(widest, title, float64(w), float64(h))
			}
			if found {
				widest = append(slices.Clone(widest), button)
				well, ok = FindWellOfSouls(widest, float64(w))
			}
		}
	}
	if ok {
		if ocrTag() != "en-US" && len(well.Options) > 0 {
			well = rereadWell(pixels, captured, h, well, widest, float64(w))
		}
		return GamePanels{Well: well, IsWell: true}, nil
	}
	rows, err := readRunePanelWith(pixels, captured, w, h, currencyNames, widest)
	return GamePanels{Runes: rows, Lines: widest}, err
}

// wellWindowDown is how far the window's button is below its title, in
// heights of the game's picture (0.5 measured), with room to spare.
const wellWindowDown = 0.58

// readWellButton looks for the window's button under its title in the
// window's own part of the picture, read smaller and larger.
func readWellButton(pixels []byte, captured, h int, title OcrLine, width float64) (OcrLine, bool) {
	cx := title.X + title.W/2
	x0, x1 := max(0, int(cx-0.2*width)), min(captured, int(cx+0.2*width))
	y0, y1 := max(0, int(title.Y+title.H)), min(h, int(title.Y+wellWindowDown*float64(h)))
	if x1-x0 < 16 || y1-y0 < 16 {
		return OcrLine{}, false
	}
	crop := cropPixels(pixels, captured, x0, y0, x1, y1)
	for _, scale := range []float64{0.75, 1.5} {
		scaled, sw, sh := scaleBGRA(crop, x1-x0, scale)
		if scaled == nil {
			continue
		}
		lines, err := recognizeLines(scaled, sw, sh)
		if err != nil {
			continue
		}
		for _, l := range lines {
			if isWellButton(l.Text) {
				l.X, l.Y, l.W, l.H = l.X/scale+float64(x0), l.Y/scale+float64(y0), l.W/scale, l.H/scale
				return l, true
			}
		}
	}
	return OcrLine{}, false
}

// wellRereadScales are the sizes the modifiers are read at again. One read
// is not enough outside English: at 4K the French recognizer drops a line's
// number at one size and place and reads it at another, and the Korean one
// reads "17%" as "170%" now and then.
var wellRereadScales = []float64{1.5, 2, 1.25}

// rereadWell reads the offered modifiers again, at other sizes and with the
// underlines of their keywords painted over (see eraseUnderlines); English
// reads well as it is. Every read that finds the same number of modifiers
// adds its text of each to the modifier's Reads.
func rereadWell(pixels []byte, captured, h int, well WellPanel, lines []OcrLine, width float64) WellPanel {
	x0, x1 := max(0, int(well.mid-0.2*width)), min(captured, int(well.mid+0.2*width))
	y0, y1 := max(0, int(well.top)), min(h, int(well.bottom))
	if x1-x0 < 16 || y1-y0 < 16 {
		return well
	}
	crop := slices.Clone(cropPixels(pixels, captured, x0, y0, x1, y1))
	var inside []OcrLine
	for _, l := range well.offered(lines, width) {
		l.X, l.Y = l.X-float64(x0), l.Y-float64(y0)
		inside = append(inside, l)
	}
	eraseUnderlines(crop, x1-x0, inside)
	for i := range well.Options {
		well.Options[i].Reads = []string{well.Options[i].Text}
	}
	for _, scale := range wellRereadScales {
		scaled, sw, sh := scaleBGRA(crop, x1-x0, scale)
		if scaled == nil {
			continue
		}
		again, err := recognizeLines(scaled, sw, sh)
		if err != nil {
			continue
		}
		for i, l := range again {
			again[i].X, again[i].Y = l.X/scale+float64(x0), l.Y/scale+float64(y0)
			again[i].W, again[i].H = l.W/scale, l.H/scale
		}
		options := wellOptions(well.offered(again, width))
		if len(options) != len(well.Options) {
			continue
		}
		for i, o := range options {
			first := &well.Options[i]
			first.Reads = append(first.Reads, o.Text)
			// A word the first read dropped makes its box too small.
			right, bottom := max(first.X+first.W, o.X+o.W), max(first.Y+first.H, o.Y+o.H)
			first.X, first.Y = min(first.X, o.X), min(first.Y, o.Y)
			first.W, first.H = right-first.X, bottom-first.Y
			well.Right = max(well.Right, right+first.LineH/2)
		}
	}
	return well
}

// readRunePanel reads the panel off the captured left part of the game
// (captured pixels wide; w×h is the whole client area).
func readRunePanel(pixels []byte, captured, w, h int, currencyNames []string) ([]RuneRow, error) {
	return readRunePanelWith(pixels, captured, w, h, currencyNames, nil)
}

// readRunePanelWith is readRunePanel with the lines of the whole captured
// part already read (nil when not).
func readRunePanelWith(pixels []byte, captured, w, h int, currencyNames []string, widest []OcrLine) ([]RuneRow, error) {
	names := nameKeys(currencyNames)
	var rows []RuneRow
	for _, share := range runePanelWidths {
		width := min(captured, int(float64(w)*share))
		lines := widest
		if width != captured || widest == nil {
			var err error
			if lines, err = recognizeLines(cropPixels(pixels, captured, 0, 0, width, h), width, h); err != nil {
				return nil, err
			}
		}
		if found, ok := FindRunePanel(lines, currencyNames); ok {
			rows = mergeRunePanels(rows, found)
		}
	}
	for i := range rows {
		if rows[i].CountRead && rows[i].Name != "" {
			continue
		}
		for _, b := range recountBoxes(rows[i], rows) {
			x0, y0, x1, y1 := b[0], b[1], min(b[2], captured), min(b[3], h)
			if x1-x0 < 8 || y1-y0 < 8 {
				continue
			}
			if lines, err := recognizeLines(cropPixels(pixels, captured, x0, y0, x1, y1), x1-x0, y1-y0); err == nil {
				if recountFrom(&rows[i], ownLines(lines, float64(y0), i, rows), names); rows[i].CountRead && rows[i].Name != "" {
					break
				}
			}
		}
	}
	return rows, nil
}

// cropPixels copies a rectangle out of top-down BGRA pixels of the given
// width.
func cropPixels(pixels []byte, width, x0, y0, x1, y1 int) []byte {
	if x0 == 0 && y0 == 0 && x1 == width && y1*width*4 == len(pixels) {
		return pixels
	}
	out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
	for y := y0; y < y1; y++ {
		out = append(out, pixels[(y*width+x0)*4:(y*width+x1)*4]...)
	}
	return out
}
