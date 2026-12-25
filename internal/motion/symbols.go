package motion

import (
	"bytes"
	"embed"
	"image"
	"image/draw"
	"image/png"
	"math/rand/v2"
	"slices"
)

// SequenceLength is the number of symbols in one clip.
const SequenceLength = 3

//go:embed symbols/*.png
var icons embed.FS

type Symbol struct {
	ID    string
	Label string
	Icon  []byte
	mask  *image.Alpha
}

var symbols = [...]Symbol{
	{ID: "triangle", Label: "Треугольник"},
	{ID: "ring", Label: "Кольцо"},
	{ID: "giraffe", Label: "Жираф"},
	{ID: "fish", Label: "Рыба"},
	{ID: "seven", Label: "7"},
	{ID: "three", Label: "3"},
}

func init() {
	for i := range symbols {
		s := &symbols[i]

		icon, err := icons.ReadFile("symbols/" + s.ID + ".png")
		if err != nil {
			panic(err)
		}

		img, err := png.Decode(bytes.NewReader(icon))
		if err != nil {
			panic(err)
		}

		s.Icon = icon
		s.mask = image.NewAlpha(img.Bounds())
		draw.Draw(s.mask, s.mask.Bounds(), img, image.Point{}, draw.Src)
	}
}

func Symbols() []Symbol {
	return symbols[:]
}

// chooseSymbols draws a fresh set while allowing any ordering within that set.
func chooseSymbols(previous [SequenceLength]string) [SequenceLength]int {
	for {
		indices := [SequenceLength]int(rand.Perm(len(symbols))[:SequenceLength])
		for _, i := range indices {
			if !slices.Contains(previous[:], symbols[i].ID) {
				return indices
			}
		}
	}
}
