// Package motion renders sequences of symbols visible in moving dot patterns.
package motion

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
)

const (
	width  = 112
	height = 82
)

var palette = color.Palette{
	color.RGBA{244, 240, 233, 255},
	color.RGBA{112, 96, 82, 255},
}
var offsets = [...]int{0, 3, 5, 3, 0, -3, -5, -3}

// Render paints eight frames across each row. Each row represents one symbol.
func Render(indices [SequenceLength]int) ([]byte, error) {
	out := image.NewPaletted(image.Rect(0, 0, width*len(offsets), height*len(indices)), palette)
	for row, index := range indices {
		paintRow(out, row, symbols[index].mask)
	}

	var buf bytes.Buffer

	err := png.Encode(&buf, out)

	return buf.Bytes(), err
}

func noise() [width * height]byte {
	var dots [width * height]byte
	for i := range dots {
		if rand.IntN(100) < 14 {
			dots[i] = 1
		}
	}

	return dots
}

func paintRow(out *image.Paletted, row int, mask *image.Alpha) {
	background, foreground := noise(), noise()
	left := (width-mask.Rect.Dx())/2 + rand.IntN(9) - 4
	top := (height-mask.Rect.Dy())/2 + rand.IntN(5) - 2
	vertical := rand.IntN(2) == 0

	for frame, shift := range offsets {
		dx, dy := shift, 0
		if vertical {
			dx, dy = 0, shift
		}

		for y := range height {
			for x := range width {
				value := background[y*width+x]

				sx, sy := x-dx, y-dy
				if mask.AlphaAt(sx-left, sy-top).A >= 128 {
					value = foreground[sy*width+sx]
				}

				out.SetColorIndex(frame*width+x, row*height+y, value)
			}
		}
	}
}
