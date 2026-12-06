//go:build ignore

// make-icon draws the FMOS icon, a pixel-art skull, from the map below and
// saves it as PNG files in every size Windows uses. Run it from the
// repository root after changing the map, then rebuild the Windows resource
// files (see winres/README.md):
//
//	go run winres/make-icon.go
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

// skull is the icon, one character per pixel:
// . clear, K outline, W bone, G bone in shadow, R glowing eye.
var skull = []string{
	"................",
	"....KKKKKKKK....",
	"..KKWWWWWWWWKK..",
	".KWWWWWWWWWWWWK.",
	"KWWWWWWWWWWWWWGK",
	"KWWWWWWWWWWWWWGK",
	"KWKKKKWWWWKKKKGK",
	"KWKRRKWWWWKRRKGK",
	"KWKKKKWWWWKKKKGK",
	"KWWWWWWKKWWWWWGK",
	".KWWWWKWWKWWWGK.",
	"..KWWWWWWWWWGK..",
	"...KWWKWWKWWK...",
	"...KWWKWWKGGK...",
	"....KKKKKKKK....",
	"................",
}

var palette = map[byte]color.NRGBA{
	'.': {0, 0, 0, 0},
	'K': {0x1e, 0x1e, 0x1e, 0xff},
	'W': {0xf2, 0xf2, 0xf2, 0xff},
	'G': {0xb4, 0xb4, 0xb4, 0xff},
	'R': {0xe7, 0x48, 0x56, 0xff},
}

func main() {
	// Each size is the map scaled by a whole number, so every pixel stays sharp.
	for _, size := range []int{16, 32, 48, 64, 128, 256} {
		if err := save(size); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func save(size int) error {
	scale := size / len(skull)
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y, row := range skull {
		for x := 0; x < len(row); x++ {
			c, ok := palette[row[x]]
			if !ok {
				return fmt.Errorf("unknown pixel %q in row %d", row[x], y)
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetNRGBA(x*scale+dx, y*scale+dy, c)
				}
			}
		}
	}
	file, err := os.Create(filepath.Join("winres", fmt.Sprintf("icon%d.png", size)))
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}
