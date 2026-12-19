package scenes

import (
	"archive/zip"
	"bytes"
	"slices"
	"testing"
)

// sample makes an invented scene of two movies: the first moves a picture and
// draws the second one inside it.
func sample() []byte {
	l := &layout{head: make([]byte, headerSize+2*movieSize)}
	copy(l.head, "AGS\x00\x01\x00\x05\x00")
	le.PutUint32(l.head[12:], 2)
	for i := 0; i < 2; i++ {
		at := headerSize + i*movieSize
		m := &movie{head: l.head[at : at+movieSize]}
		le.PutUint32(m.head[0x38:], 90)
		m.add(points, floats(320, 300))
		m.add(points, floats(100, 50))
		state := make([]byte, 32)
		m.add(states, state) // placed at point 0, turning around point 0
		m.add(names, []byte("thing\x00"))

		object := make([]byte, 64)
		le.PutUint16(object[0x14:], 1)
		le.PutUint32(object[0x1c:], 1)
		span := make([]byte, 32)
		le.PutUint32(span[8:], 1)
		channel := make([]byte, 64)
		le.PutUint32(channel[4:], 1)
		key := make([]byte, 32)
		le.PutUint32(key[4:], 1) // from point 0 to point 1
		drawing := make([]byte, 48)
		copy(drawing, "GHR\x10")
		if i == 0 {
			copy(drawing, "SGA\x10\x01\x00\x00\x00")
		}
		m.objects = object
		m.parts = [][]byte{span, channel, key, nil, nil, nil, nil, drawing, nil, nil}
		l.movies = append(l.movies, m)
	}
	return l.bytes()
}

func point(m *movie, n uint32) [2]float32 {
	p := m.tables[points][n*8:]
	return [2]float32{float(p), float(p[4:])}
}

func TestLayoutIsKept(t *testing.T) {
	data := sample()
	l, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(l.bytes(), data) {
		t.Fatal("reading and writing changed the layout")
	}
	for n := 0; n < len(data); n++ {
		if _, err := parse(data[:n]); err == nil {
			t.Fatalf("a layout cut at %d was accepted", n)
		}
	}
}

func TestCentre(t *testing.T) {
	before, _ := parse(sample())
	data, err := Centre(sample())
	if err != nil {
		t.Fatal(err)
	}
	l, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	m := l.movies[0]
	if len(m.objects) != 2*64 {
		t.Fatal("the frame was not added")
	}
	name := m.tables[names][le.Uint32(m.objects[4:]):]
	if !bytes.HasPrefix(name, []byte(frameName+"\x00")) {
		t.Fatalf("frame name %q", name)
	}
	s := m.tables[states]
	if p := point(m, le.Uint32(s)); p != [2]float32{0, 0} {
		t.Errorf("the picture is at %v", p)
	}
	if p := point(m, le.Uint32(s[4:])); p != [2]float32{320, 300} {
		t.Errorf("the turning point moved to %v", p)
	}
	if len(m.positions) != 1 {
		t.Fatalf("%d moving parts", len(m.positions))
	}
	if p := point(m, le.Uint32(m.parts[m.positions[0]][4:])); p != [2]float32{-220, -250} {
		t.Errorf("the picture moves to %v", p)
	}
	if !bytes.Equal(l.movies[1].tables[points], before.movies[1].tables[points]) {
		t.Error("the inner movie was moved")
	}
	if again, err := Centre(data); err != nil || !bytes.Equal(again, data) {
		t.Error("a centred scene was changed again", err)
	}
}

func TestBarsGrow(t *testing.T) {
	l, _ := parse(sample())
	m := l.movies[0]
	for _, y := range []float32{-128, 728} { // above and below a scene of 600
		state := make([]byte, 32)
		le.PutUint32(state, m.add(points, floats(320, y)))
		le.PutUint32(state[4:], m.add(points, floats(325, 128)))
		span := make([]byte, 32)
		le.PutUint32(span, m.add(states, state))
		drawing := make([]byte, 48)
		copy(drawing, "GHR\x10\xff\xff\xff\xff")
		le.PutUint16(drawing[8:], 650)
		le.PutUint16(drawing[10:], bar)
		object := make([]byte, 64)
		le.PutUint16(object[0x14:], 1)
		le.PutUint32(object[0x1c:], 1)
		m.objects = append(m.objects, object...)
		m.parts = append(m.parts, span, nil, drawing, nil, nil)
	}
	data, err := Centre(l.bytes())
	if err != nil {
		t.Fatal(err)
	}
	if l, err = parse(data); err != nil {
		t.Fatal(err)
	}
	m = l.movies[0]
	var edges []float32
	for o := 2; o < 4; o++ { // after the frame and the picture
		at := len(m.parts) - 10 + (o-2)*5
		s := m.tables[states][le.Uint32(m.parts[at])*32:]
		top := point(m, le.Uint32(s))[1] - point(m, le.Uint32(s[4:]))[1]
		edges = append(edges, top, top+float32(le.Uint16(m.parts[at+2][10:])))
	}
	if want := []float32{-300 - longBar, -300, 300, 300 + longBar}; !slices.Equal(edges, want) {
		t.Errorf("the bars go from %v", edges)
	}
}

func TestCentreArchive(t *testing.T) {
	var in bytes.Buffer
	w := zip.NewWriter(&in)
	for name, data := range map[string][]byte{"a.AGS": sample(), "a.RHG": []byte("pictures")} {
		e, _ := w.Create(name)
		e.Write(data)
	}
	w.Close()
	out, err := CentreArchive(in.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil || len(z.File) != 2 {
		t.Fatal(err, len(z.File))
	}
	if le.Uint16(out[6:])&8 != 0 || le.Uint32(out[22:]) == 0 {
		t.Error("the sizes are not in front of the file")
	}
}
