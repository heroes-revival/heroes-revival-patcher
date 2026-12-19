// Package pictures clears parts of the game's pictures.
package pictures

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/png"
)

// Clear makes the given areas (left, top, width, height) of a PNG see-through.
func Clear(data []byte, areas [][4]int) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	pic := image.NewNRGBA(src.Bounds())
	if same, ok := src.(*image.NRGBA); ok {
		copy(pic.Pix, same.Pix) // no rounding of half-clear pixels
	} else {
		draw.Draw(pic, pic.Bounds(), src, src.Bounds().Min, draw.Src)
	}
	for _, a := range areas {
		r := image.Rect(a[0], a[1], a[0]+a[2], a[1]+a[3])
		if a[2] <= 0 || a[3] <= 0 || !r.In(pic.Bounds()) {
			return nil, errors.New("the area is outside the picture")
		}
		draw.Draw(pic, r, image.Transparent, image.Point{}, draw.Src)
	}
	var out bytes.Buffer
	err = png.Encode(&out, pic)
	return out.Bytes(), err
}
