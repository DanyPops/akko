package bell

import (
	"image"
	"strings"
)

// Braille Unicode block starts at U+2800.
// Each cell is 2 columns wide × 4 rows tall = 8 bits.
//
// Dot layout within one terminal cell:
//
//	col0  col1
//	 1     4    ← pixel row 0
//	 2     5    ← pixel row 1
//	 3     6    ← pixel row 2
//	 7     8    ← pixel row 3
//
// Bit weights: dot1=0x01 dot2=0x02 dot3=0x04 dot4=0x08
//
//	dot5=0x10 dot6=0x20 dot7=0x40 dot8=0x80
var brailleBits = [4][2]byte{
	{0x01, 0x08}, // row 0: dot1, dot4
	{0x02, 0x10}, // row 1: dot2, dot5
	{0x04, 0x20}, // row 2: dot3, dot6
	{0x40, 0x80}, // row 3: dot7, dot8
}

// ImageToBraille converts a 1-bit monochrome image into Braille Unicode
// art. Each terminal character encodes a 2×4 pixel region.
//
// lit pixels → Braille dot set (ANSI fgColour applied)
// empty cell → space (no colour)
func ImageToBraille(img *image.Gray, fgColour string) string {
	bounds := img.Bounds()
	W := bounds.Max.X - bounds.Min.X
	H := bounds.Max.Y - bounds.Min.Y

	// Pre-build the full 1-bit pixel map.
	pixels := make([][]bool, H)
	for y := 0; y < H; y++ {
		pixels[y] = bitmapRow(img, bounds.Min.Y+y)
	}

	const (
		reset = "\033[0m"
		bold  = "\033[1m"
	)

	var sb strings.Builder

	// Step through the image in 2×4 cell blocks.
	for cellY := 0; cellY*4 < H; cellY++ {
		for cellX := 0; cellX*2 < W; cellX++ {
			var mask byte
			anyLit := false

			for dotRow := 0; dotRow < 4; dotRow++ {
				py := cellY*4 + dotRow
				if py >= H {
					break
				}
				for dotCol := 0; dotCol < 2; dotCol++ {
					px := cellX*2 + dotCol
					if px >= W {
						break
					}
					if pixels[py][px] {
						mask |= brailleBits[dotRow][dotCol]
						anyLit = true
					}
				}
			}

			if !anyLit {
				sb.WriteString("  ") // two spaces for blank cell width
				continue
			}

			// U+2800 + mask = the Braille codepoint.
			ch := rune(0x2800) | rune(mask)
			sb.WriteString(bold + fgColour)
			sb.WriteRune(ch)
			// Braille is one terminal column wide but our cells are 2px wide.
			// Add a zero-width space so layout matches half-block grid.
			sb.WriteRune(ch) // duplicate for visual width balance
			sb.WriteString(reset)
		}
		sb.WriteByte('\n')
	}

	return sb.String()
}
