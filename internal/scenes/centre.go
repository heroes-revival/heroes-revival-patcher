package scenes

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"fmt"
	"hash/crc32"
	"io"
	"slices"
	"strings"
)

// The size every scene was drawn for.
const width, height = 640, 600

// Scenes have a black bar above and one below, plain areas of this height:
// not enough for long screens, which show what is behind. They grow to longBar.
const bar, longBar = 256, 1200

// frameName is the object the game looks for to know the edges of a scene:
// nothing is drawn outside it.
const frameName = "bound_rectangle"

// CentreArchive centres the scene inside a scene archive of the app.
func CentreArchive(data []byte) ([]byte, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	done := 0
	for _, f := range z.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		if strings.HasSuffix(f.Name, ".AGS") {
			if b, err = Centre(b); err != nil {
				return nil, fmt.Errorf("%s: %w", f.Name, err)
			}
			done++
		}
		if err := put(w, f.FileHeader, b); err != nil {
			return nil, err
		}
	}
	if done != 1 {
		return nil, fmt.Errorf("%d layouts in the archive instead of one", done)
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// put writes a file with its sizes in front of it, as in the game's archives;
// the usual way of this library leaves them for later.
func put(w *zip.Writer, old zip.FileHeader, data []byte) error {
	var packed bytes.Buffer
	c, err := flate.NewWriter(&packed, flate.BestCompression)
	if err != nil {
		return err
	}
	if _, err := c.Write(data); err != nil {
		return err
	}
	if err := c.Close(); err != nil {
		return err
	}
	e, err := w.CreateRaw(&zip.FileHeader{
		Name: old.Name, Method: zip.Deflate,
		ModifiedDate: old.ModifiedDate, ModifiedTime: old.ModifiedTime,
		CRC32:              crc32.ChecksumIEEE(data),
		CompressedSize64:   uint64(packed.Len()),
		UncompressedSize64: uint64(len(data)),
	})
	if err != nil {
		return err
	}
	_, err = e.Write(packed.Bytes())
	return err
}

// Centre makes a scene that counts from its top left corner count from its
// middle, and marks its edges; one made that way already stays where it is. In
// both the black bars are made longer.
func Centre(data []byte) ([]byte, error) {
	l, err := parse(data)
	if err != nil {
		return nil, err
	}
	if len(l.movies) == 0 {
		return nil, errLayout
	}
	// A movie drawn inside another one is placed by it and stays as it is.
	inside := map[int]bool{}
	for _, m := range l.movies {
		for _, n := range m.uses {
			inside[n] = true
		}
	}
	if inside[0] {
		return nil, errLayout
	}
	centred := slices.ContainsFunc(l.movies, func(m *movie) bool {
		return bytes.Contains(m.tables[names], []byte(frameName+"\x00"))
	})
	for i, m := range l.movies {
		if !inside[i] && !centred {
			if err := m.move(-width/2, -height/2); err != nil {
				return nil, err
			}
		}
	}
	if !centred {
		l.movies[0].addFrame()
	}
	for i, m := range l.movies {
		if !inside[i] {
			if err := m.growBars(); err != nil {
				return nil, err
			}
		}
	}
	return l.bytes(), nil
}

// move shifts everything in the movie. The table of points also holds the
// points things turn around, which must not move: so the moved points are
// added after the old ones, and only the positions use them.
func (m *movie) move(dx, dy float32) error {
	old := m.tables[points]
	count := uint32(len(old) / 8)
	for p := old; len(p) > 0; p = p[8:] {
		m.add(points, floats(float(p)+dx, float(p[4:])+dy))
	}
	shift := func(number []byte) error {
		n := le.Uint32(number)
		if n >= count {
			return errLayout
		}
		le.PutUint32(number, n+count)
		return nil
	}
	for s := m.tables[states]; len(s) > 0; s = s[32:] {
		if err := shift(s); err != nil {
			return err
		}
	}
	for _, i := range m.positions {
		for k := m.parts[i]; len(k) > 0; k = k[32:] {
			// From, to, and the two points that bend the way between them.
			for _, f := range []int{0, 4, 20, 24} {
				if err := shift(k[f:]); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// addFrame adds an object nobody sees, as large as the scene and in its
// middle.
func (m *movie) addFrame() {
	length := le.Uint32(m.head[0x38:])
	state := make([]byte, 32)
	le.PutUint32(state, m.add(points, floats(0, 0)))
	le.PutUint32(state[4:], m.add(points, floats(width/2, height/2)))
	le.PutUint32(state[8:], m.add(turns, floats(0, 0, 0, 0)))
	le.PutUint32(state[12:], m.add(colours, floats(1, 1, 1, 0.0001)))
	le.PutUint32(state[16:], m.add(sizes, floats(1, 1)))

	span := make([]byte, 32)
	le.PutUint32(span, m.add(states, state))
	le.PutUint32(span[16:], length)

	drawing := make([]byte, 48)
	copy(drawing, "GHR\x10\xff\xff\xff\xff") // a plain area, no picture
	le.PutUint16(drawing[8:], width)
	le.PutUint16(drawing[10:], height)
	le.PutUint32(drawing[16:], length)

	object := make([]byte, 64)
	le.PutUint32(object[4:], m.add(names, []byte(frameName+"\x00")))
	le.PutUint16(object[0x14:], 1)
	le.PutUint32(object[0x1c:], 1)
	le.PutUint32(object[0x20:], 1)
	le.PutUint32(object[0x28:], length)

	m.objects = append(object, m.objects...)
	m.parts = append([][]byte{span, nil, drawing, nil, nil}, m.parts...)
	m.positions = nil // the numbers are no longer right
}

// growBars makes the black bars above and below the scene reach the edges of
// long screens. Each keeps its side next to the scene where it is.
func (m *movie) growBars() error {
	for _, b := range m.bars {
		le.PutUint16(b.drawing[10:], longBar)
		for s := b.spans; len(s) > 0; s = s[32:] {
			at := int(le.Uint32(s)) * 32
			if at+32 > len(m.tables[states]) {
				return errLayout
			}
			state := bytes.Clone(m.tables[states][at : at+32])
			place, turn := int(le.Uint32(state))*8, int(le.Uint32(state[4:]))*8
			if max(place, turn)+8 > len(m.tables[points]) {
				return errLayout
			}
			y, x, up := float(m.tables[points][place+4:]), float(m.tables[points][turn:]), float(m.tables[points][turn+4:])
			if y-up >= 0 {
				continue // below the scene: it only grows down
			}
			le.PutUint32(state[4:], m.add(points, floats(x, up+longBar-bar)))
			le.PutUint32(s, m.add(states, state))
		}
	}
	return nil
}
