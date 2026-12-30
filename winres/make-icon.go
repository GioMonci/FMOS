//go:build ignore

// make-icon draws the FMOS icon, "FMOS" stacked in cyan block letters on a
// dark tile, in every size Windows uses. Run it from the repository root
// after changing the art, then rebuild the Windows resource files (see "Icon
// and file details" in .claude/docs/releases.md):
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

// letters is the word, one character per pixel. The letters are the intro
// animation's, with F, O, and S one pixel narrower.
var letters = []string{
	"####.#...#",
	"#....##.##",
	"###..#.#.#",
	"#....#...#",
	"#....#...#",
	"..........",
	".##...####",
	"#..#.#....",
	"#..#..###.",
	"#..#.....#",
	".##..####.",
}

var (
	cyan = color.NRGBA{0x4f, 0xd1, 0xe0, 0xff}
	dark = color.NRGBA{0x0d, 0x11, 0x17, 0xff}
)

func main() {
	for _, size := range []int{16, 32, 48, 64, 72, 96, 128, 256} {
		if err := save(size); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func save(size int) error {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	drawTile(img, size)

	// Every letter pixel is a whole number of icon pixels, so it stays sharp.
	scale := size / 16
	left := (size - len(letters[0])*scale) / 2
	top := (size - len(letters)*scale) / 2
	for y := 0; y < len(letters)*scale; y++ {
		for x := 0; x < len(letters[0])*scale; x++ {
			if letters[y/scale][x/scale] == '#' {
				img.SetNRGBA(left+x, top+y, cyan)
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

// drawTile fills the icon with the dark tile and its cyan border. Steps cut
// from the corners make it look rounded.
func drawTile(img *image.NRGBA, size int) {
	step := max(1, size/24)
	border := max(1, step/2)
	inside := func(x, y, inset int) bool {
		fromSide := min(x, size-1-x) - inset
		fromEnd := min(y, size-1-y) - inset
		return fromSide >= 0 && fromEnd >= 0 && fromSide/step+fromEnd/step >= 2
	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if inside(x, y, border) {
				img.SetNRGBA(x, y, dark)
			} else if inside(x, y, 0) {
				img.SetNRGBA(x, y, cyan)
			}
		}
	}
}
