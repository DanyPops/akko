// Package bell is the Church Bell Status Bar Operator.
// It rasterises the actual IosevkaTermSlab TTF into Braille Unicode art
// and blinks it N times in a floating Alacritty window, where N equals
// the number of 5-minute intervals elapsed in the current hour.
//
// Pipeline:
//
//	IosevkaTermSlab.ttf
//	  → opentype.NewFace (48pt, 72 DPI)
//	  → font.Drawer → image.Gray bitmap
//	  → threshold → 1-bit monochrome
//	  → 2×4 Braille grid → U+2800 codepoints
//	  → ANSI blossom colour on lit cells
//	  → stdout inside Alacritty
package bell

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	fontPtSize = 48.0
	fontDPI    = 72.0
	threshold  = 128 // pixel luminance above this = lit
)

// fontPaths lists candidates in priority order.
// RunDiscovery picks the first one that exists.
var fontPaths = []string{
	"/usr/share/fonts/iosevka-nerd-fonts/IosevkaTermSlabNerdFontMono-Regular.ttf",
	"/usr/share/fonts/iosevka-nerd-fonts/IosevkaTermSlabNerdFont-Regular.ttf",
}

// AlacrittyConfigPath returns the path to the bell-specific Alacritty config.
func AlacrittyConfigPath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "alacritty", "bell.toml")
}

// loadFace opens the first available Iosevka TTF and returns a
// font.Face at the configured size.
func loadFace() (font.Face, error) {
	for _, p := range fontPaths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		f, err := opentype.Parse(data)
		if err != nil {
			return nil, err
		}
		return opentype.NewFace(f, &opentype.FaceOptions{
			Size: fontPtSize,
			DPI:  fontDPI,
		})
	}
	return nil, os.ErrNotExist
}

// RasteriseTime renders text (e.g. "20:30") using the system Iosevka
// font into a 1-bit monochrome image, returned as *image.Gray.
// The caller owns the image.
func RasteriseTime(text string) (*image.Gray, error) {
	face, err := loadFace()
	if err != nil {
		return nil, err
	}
	defer face.Close()

	metrics := face.Metrics()
	ascent := metrics.Ascent.Ceil()
	descent := metrics.Descent.Ceil()
	height := ascent + descent

	// Measure width so the image is exactly the right size.
	adv := font.MeasureString(face, text)
	width := adv.Ceil()

	img := image.NewGray(image.Rect(0, 0, width, height))

	// White background.
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)

	d := &font.Drawer{
		Dst:  img,
		Src:  image.Black,
		Face: face,
		Dot:  fixed.P(0, ascent),
	}
	d.DrawString(text)

	return img, nil
}

// bitmapRow returns a slice of bools (true = lit) for row y of img.
func bitmapRow(img *image.Gray, y int) []bool {
	b := img.Bounds()
	row := make([]bool, b.Max.X-b.Min.X)
	for x := b.Min.X; x < b.Max.X; x++ {
		c := img.At(x, y).(color.Gray)
		// Black text on white background: low luminance = lit pixel.
		row[x-b.Min.X] = c.Y < threshold
	}
	return row
}
