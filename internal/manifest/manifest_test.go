package manifest

import (
	"bytes"
	"math"
	"testing"
)

// invented builds a small manifest: <manifest><application><meta-data/>
// <activity/></application></manifest>.
func invented(setting string) []byte {
	texts := []string{"manifest", "application", "meta-data", "activity", "name", "value", setting, "on"}
	var offsets, body []byte
	for _, t := range texts {
		offsets = le.AppendUint32(offsets, uint32(len(body)))
		body = le.AppendUint16(body, uint16(len(t)))
		for _, c := range t + "\x00" {
			body = le.AppendUint16(body, uint16(c))
		}
	}
	for len(body)%4 != 0 {
		body = append(body, 0)
	}
	block := func(kind, header uint16, content []byte) []byte {
		b := le.AppendUint16(nil, kind)
		b = le.AppendUint16(b, header)
		b = le.AppendUint32(b, uint32(8+len(content)))
		return append(b, content...)
	}
	words := func(list ...uint32) (b []byte) {
		for _, w := range list {
			b = le.AppendUint32(b, w)
		}
		return b
	}
	pool := words(uint32(len(texts)), 0, sortedTexts, uint32(28+len(offsets)), 0)
	out := block(chunkTexts, 28, append(append(pool, offsets...), body...))
	start := func(name uint32, attrs ...uint32) {
		n := uint32(len(attrs) / 5)
		out = append(out, block(chunkStart, 16, words(append([]uint32{1, none, none, name, 20<<16 | 20, n, 0}, attrs...)...))...)
	}
	end := func(name uint32) { out = append(out, block(chunkEnd, 16, words(1, none, none, name))...) }
	start(0)
	start(1)
	start(2, none, 4, 6, typeText, 6, none, 5, 7, typeText, 7)
	end(2)
	start(3)
	end(3)
	end(1)
	end(0)
	return block(chunkFile, 8, out)
}

func TestFillScreen(t *testing.T) {
	in := invented("my.setting")
	before := bytes.Clone(in)
	out, err := FillScreen(in, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(in, before) {
		t.Fatal("the original must not change")
	}
	if int(le.Uint32(out[4:])) != len(out) {
		t.Fatal("file size")
	}
	pool, rest, err := chunk(out[8:])
	if err != nil {
		t.Fatal(err)
	}
	texts, _, err := addText(pool, "x")
	if err != nil || texts[len(texts)-1] != aspectName || texts[6] != "my.setting" {
		t.Fatalf("%q %v", texts, err)
	}
	var names []string
	for len(rest) > 0 {
		var c []byte
		if c, rest, err = chunk(rest); err != nil {
			t.Fatal(err)
		}
		n := texts[le.Uint32(c[20:])]
		if le.Uint16(c) == chunkEnd {
			n = "/" + n
		}
		if len(names) == 2 && (texts[le.Uint32(c[36+16:])] != aspectName || math.Float32frombits(le.Uint32(c[56+16:])) != 3) {
			t.Fatal("the new setting comes first in the application")
		}
		names = append(names, n)
	}
	want := []string{"manifest", "application", "meta-data", "/meta-data", "meta-data", "/meta-data", "activity", "/activity", "/application", "/manifest"}
	if len(names) != len(want) {
		t.Fatalf("got %v", names)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("got %v", names)
		}
	}
	if _, err := FillScreen(out, 3); err == nil {
		t.Fatal("a second time must be refused")
	}
	for n := 0; n < len(in); n += 3 { // cut or damaged files give an error, never a crash
		FillScreen(in[:n], 3)
		bad := bytes.Clone(in)
		bad[n] ^= 0xff
		FillScreen(bad, 3)
	}
}

func TestRename(t *testing.T) {
	// The invented manifest with its setting's "name" read as a label: the
	// application has none, so the change is refused.
	if _, err := Rename(invented("my.setting"), "New name"); err == nil {
		t.Error("renamed an app without a name")
	}
}
