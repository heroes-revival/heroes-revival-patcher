package pictures

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestClear(t *testing.T) {
	pic := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	half := color.NRGBA{200, 3, 77, 5}
	for i := 0; i < 64; i++ {
		pic.SetNRGBA(i%8, i/8, half)
	}
	var in bytes.Buffer
	png.Encode(&in, pic)
	out, err := Clear(in.Bytes(), [][4]int{{2, 3, 4, 2}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			want := half
			if x >= 2 && x < 6 && y >= 3 && y < 5 {
				want = color.NRGBA{}
			}
			if c := got.(*image.NRGBA).NRGBAAt(x, y); c != want {
				t.Fatalf("%d,%d is %v", x, y, c)
			}
		}
	}
	if _, err := Clear(in.Bytes(), [][4]int{{6, 0, 3, 1}}); err == nil {
		t.Fatal("outside the picture must fail")
	}
}
