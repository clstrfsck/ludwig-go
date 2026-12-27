//go:build !darwin

package window

import (
	"bytes"
	"image"
	"image/png"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/draw"
)

func setIcon() {
	// The window is as useful without one.
	if icons, err := windowIcons(); err == nil {
		ebiten.SetWindowIcon(icons)
	}
}

// windowIcons returns the icon at the sizes that window managers use, as they
// shrink a large one badly.
func windowIcons() ([]image.Image, error) {
	icon, err := png.Decode(bytes.NewReader(iconPNG))
	if err != nil {
		return nil, err
	}
	var icons []image.Image
	for _, size := range []int{16, 32, 48, 64, 128} {
		small := image.NewRGBA(image.Rect(0, 0, size, size))
		draw.CatmullRom.Scale(small, small.Bounds(), icon, icon.Bounds(), draw.Src, nil)
		icons = append(icons, small)
	}
	return icons, nil
}
