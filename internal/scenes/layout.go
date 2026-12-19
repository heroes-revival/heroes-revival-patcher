// Package scenes puts the story scenes in the middle of the screen.
//
// The game draws a scene around the middle of the screen. Some scenes were
// made that way; others count from their top left corner, so the game shows
// them half a screen too far right and down, and cut. Centre moves those.
package scenes

import (
	"encoding/binary"
	"errors"
	"math"
)

var le = binary.LittleEndian

var errLayout = errors.New("not a scene layout this program knows")

const (
	headerSize = 32
	movieSize  = 128
)

// layout is a scene file cut into its tables. The file holds only counts, no
// positions: the game finds each table by adding up the ones before it, each
// starting at a multiple of 16. So a table can grow if its count does too.
type layout struct {
	head   []byte // file header and movie headers
	movies []*movie
}

type movie struct {
	head    []byte // part of layout.head
	objects []byte
	// What belongs to the objects, in file order.
	parts     [][]byte
	positions []int // parts that move something: records of 32 bytes
	uses      []int // movies drawn inside this one
	bars      []blackBar
	// Shared tables: states, points, sizes, turns, colours, two others, names.
	tables [len(tableFields)][]byte
}

// blackBar is an object that is only a plain area across the screen.
type blackBar struct{ spans, drawing []byte }

// tableFields gives, for each shared table, where its count is in the movie
// header and how long a record is.
var tableFields = [...]struct{ count, size int }{
	{0x0c, 32}, {0x14, 8}, {0x1c, 8}, {0x24, 16}, {0x2c, 16}, {0x34, 64}, {0x74, 8}, {0x64, 1},
}

const (
	states = iota
	points
	sizes
	turns
	colours
	_
	_
	names
)

// reader takes tables one after the other. After a failure it returns
// nothing more, so the caller checks once.
type reader struct {
	data []byte
	at   int
	bad  bool
}

func (r *reader) table(count uint32, size int) []byte {
	start := (r.at + 15) &^ 15
	end := int64(start) + int64(count)*int64(size)
	if r.bad || (count > 0 && end > int64(len(r.data))) {
		r.bad = true
		return nil
	}
	r.at = int(end)
	if count == 0 {
		return nil
	}
	return append([]byte(nil), r.data[start:end]...)
}

func parse(data []byte) (*layout, error) {
	if len(data) < headerSize || string(data[:4]) != "AGS\x00" || le.Uint16(data[4:]) != 1 || le.Uint16(data[6:]) != 5 {
		return nil, errLayout
	}
	count := int64(le.Uint32(data[12:]))
	end := headerSize + count*movieSize
	if end > int64(len(data)) {
		return nil, errLayout
	}
	l := &layout{head: append([]byte(nil), data[:end]...)}
	r := &reader{data: data, at: int(end)}
	for i := headerSize; i < int(end); i += movieSize {
		m := &movie{head: l.head[i : i+movieSize]}
		m.read(r)
		if r.bad {
			return nil, errLayout
		}
		l.movies = append(l.movies, m)
	}
	if r.at < len(data) {
		return nil, errLayout
	}
	return l, nil
}

func (m *movie) read(r *reader) {
	part := func(count uint32, size int) []byte {
		t := r.table(count, size)
		m.parts = append(m.parts, t)
		return t
	}
	m.objects = r.table(le.Uint32(m.head[4:]), 64)
	for o := m.objects; len(o) > 0; o = o[64:] {
		spans := part(uint32(le.Uint16(o[0x14:])), 32)
		for s := spans; len(s) > 0; s = s[32:] {
			for c := part(le.Uint32(s[8:]), 64); len(c) > 0; c = c[64:] {
				m.positions = append(m.positions, len(m.parts))
				for _, f := range []int{4, 12, 20, 28, 36} {
					part(le.Uint32(c[f:]), 32)
				}
			}
		}
		drawings := part(le.Uint32(o[0x1c:]), 48)
		if len(drawings) == 48 && string(drawings[:8]) == "GHR\x10\xff\xff\xff\xff" &&
			le.Uint16(drawings[8:]) >= width && le.Uint16(drawings[10:]) == bar {
			m.bars = append(m.bars, blackBar{spans, drawings})
		}
		for d := drawings; len(d) > 0; d = d[48:] {
			if string(d[:4]) == "SGA\x10" {
				m.uses = append(m.uses, int(le.Uint32(d[4:])))
			}
			for a := part(le.Uint32(d[0x1c:]), 36); len(a) > 0; a = a[36:] {
				for b := part(le.Uint32(a[4:]), 32); len(b) > 0; b = b[32:] {
					part(le.Uint32(b[8:]), 32)
				}
				part(le.Uint32(a[16:]), 32)
			}
		}
		part(le.Uint32(o[0x3c:]), 8)
	}
	for i, f := range tableFields {
		m.tables[i] = r.table(le.Uint32(m.head[f.count:]), f.size)
	}
}

func (l *layout) bytes() []byte {
	for _, m := range l.movies {
		le.PutUint32(m.head[4:], uint32(len(m.objects)/64))
		for i, f := range tableFields {
			le.PutUint32(m.head[f.count:], uint32(len(m.tables[i])/f.size))
		}
	}
	out := append([]byte(nil), l.head...)
	table := func(t []byte) {
		for len(out)%16 != 0 {
			out = append(out, 0)
		}
		out = append(out, t...)
	}
	for _, m := range l.movies {
		table(m.objects)
		for _, p := range m.parts {
			table(p)
		}
		for _, t := range m.tables {
			table(t)
		}
	}
	return out
}

// add puts a record at the end of a shared table and returns its number.
func (m *movie) add(table int, record []byte) uint32 {
	n := len(m.tables[table]) / tableFields[table].size
	m.tables[table] = append(m.tables[table], record...)
	return uint32(n)
}

func floats(v ...float32) (b []byte) {
	for _, f := range v {
		b = le.AppendUint32(b, math.Float32bits(f))
	}
	return b
}

func float(b []byte) float32 { return math.Float32frombits(le.Uint32(b)) }
