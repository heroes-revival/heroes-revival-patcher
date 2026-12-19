// Package manifest edits the app's AndroidManifest.xml, which Android keeps in
// its own binary form: a list of texts followed by the elements, which refer
// to the texts by number.
package manifest

import (
	"encoding/binary"
	"errors"
	"math"
	"unicode/utf16"
)

const (
	chunkTexts  = 0x0001
	chunkFile   = 0x0003
	chunkStart  = 0x0102
	chunkEnd    = 0x0103
	utf8Texts   = 1 << 8
	sortedTexts = 1
	typeText    = 0x03000008 // an attribute value: text
	typeFloat   = 0x04000008 // an attribute value: decimal number
	none        = 0xffffffff
)

const aspectName = "android.max_aspect"

var le = binary.LittleEndian

var errShape = errors.New("the app manifest is not in the expected form")

// FillScreen lets the app use the whole height of long screens. Android
// limits apps from before 2017 to a ratio of 1.86 unless they carry the
// "android.max_aspect" setting; on a longer screen the bottom of the game
// (and the buttons there) would be cut off. It is added as a copy of one of
// the app's own settings, with the name and value changed.
func FillScreen(data []byte, ratio float32) ([]byte, error) {
	if len(data) < 8 || le.Uint16(data) != chunkFile || int(le.Uint32(data[4:])) != len(data) {
		return nil, errShape
	}
	pool, rest, err := chunk(data[8:])
	if err != nil || le.Uint16(pool) != chunkTexts || len(pool) < 28 {
		return nil, errShape
	}
	texts, newPool, err := addText(pool, aspectName)
	if err != nil {
		return nil, err
	}
	for _, t := range texts {
		if t == aspectName {
			return nil, errors.New("the app manifest already sets its screen ratio")
		}
	}
	name := func(i uint32) string {
		if int(i) < len(texts) {
			return texts[i]
		}
		return ""
	}

	var open []string
	var setting []byte // a <meta-data name=... value=.../> of the app, with its end
	insert := -1
	for at := 0; at < len(rest); {
		c, after, err := chunk(rest[at:])
		if err != nil {
			return nil, err
		}
		switch le.Uint16(c) {
		case chunkStart:
			if len(c) < 36 {
				return nil, errShape
			}
			element := name(le.Uint32(c[20:]))
			if element == "application" && insert < 0 {
				insert = at + len(c)
			}
			if element == "meta-data" && setting == nil && len(open) > 0 && open[len(open)-1] == "application" && le.Uint16(c[28:]) == 2 {
				end, _, err := chunk(after)
				if err != nil || le.Uint16(end) != chunkEnd {
					return nil, errShape
				}
				setting = append(append([]byte(nil), c...), end...)
			}
			open = append(open, element)
		case chunkEnd:
			if len(open) == 0 {
				return nil, errShape
			}
			open = open[:len(open)-1]
		}
		at += len(c)
	}
	if insert < 0 || setting == nil || len(setting) < 36+2*20 {
		return nil, errShape
	}
	for i := 0; i < 2; i++ {
		attr := setting[36+20*i:]
		switch name(le.Uint32(attr[4:])) {
		case "name":
			le.PutUint32(attr[8:], uint32(len(texts)))
			le.PutUint32(attr[12:], typeText)
			le.PutUint32(attr[16:], uint32(len(texts)))
		case "value":
			le.PutUint32(attr[8:], none)
			le.PutUint32(attr[12:], typeFloat)
			le.PutUint32(attr[16:], math.Float32bits(ratio))
		default:
			return nil, errShape
		}
	}
	out := append([]byte(nil), data[:8]...)
	out = append(out, newPool...)
	out = append(out, rest[:insert]...)
	out = append(out, setting...)
	out = append(out, rest[insert:]...)
	le.PutUint32(out[4:], uint32(len(out)))
	return out, nil
}

// chunk splits the first block off data; its size is written in it.
func chunk(data []byte) (first, rest []byte, err error) {
	if len(data) < 8 {
		return nil, nil, errShape
	}
	n := int(le.Uint32(data[4:]))
	if n < 8 || n > len(data) {
		return nil, nil, errShape
	}
	return data[:n], data[n:], nil
}

// addText reads the list of texts and returns it with one more at the end.
// Only the two-byte form is supported, the one the known versions use.
func addText(pool []byte, text string) (texts []string, changed []byte, err error) {
	header := int(le.Uint16(pool[2:]))
	count, styles, flags := int(le.Uint32(pool[8:])), le.Uint32(pool[12:]), le.Uint32(pool[16:])
	start := int(le.Uint32(pool[20:]))
	if header != 28 || styles != 0 || flags&utf8Texts != 0 || count < 0 || count > len(pool)/4 || start < header+4*count || start > len(pool) {
		return nil, nil, errShape
	}
	for i := 0; i < count; i++ {
		at := start + int(le.Uint32(pool[header+4*i:]))
		if at < start || at+2 > len(pool) {
			return nil, nil, errShape
		}
		n := int(le.Uint16(pool[at:]))
		if n >= 0x8000 || at+2+2*n > len(pool) {
			return nil, nil, errShape
		}
		units := make([]uint16, n)
		for k := range units {
			units[k] = le.Uint16(pool[at+2+2*k:])
		}
		texts = append(texts, string(utf16.Decode(units)))
	}
	body := append([]byte(nil), pool[start:]...)
	offset := len(body)
	units := utf16.Encode([]rune(text))
	body = le.AppendUint16(body, uint16(len(units)))
	for _, u := range append(units, 0) {
		body = le.AppendUint16(body, u)
	}
	for len(body)%4 != 0 {
		body = append(body, 0)
	}
	changed = append([]byte(nil), pool[:header+4*count]...)
	changed = le.AppendUint32(changed, uint32(offset))
	le.PutUint32(changed[8:], uint32(count+1))
	le.PutUint32(changed[16:], flags&^sortedTexts)
	le.PutUint32(changed[20:], uint32(len(changed)))
	changed = append(changed, body...)
	le.PutUint32(changed[4:], uint32(len(changed)))
	return texts, changed, nil
}
