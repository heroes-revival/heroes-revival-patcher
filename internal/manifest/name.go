package manifest

// Rename changes the name shown under the app's icon. Every screen that
// shows the app's own name gets the new one; other names stay.
func Rename(data []byte, label string) ([]byte, error) {
	if len(data) < 8 || le.Uint16(data) != chunkFile || int(le.Uint32(data[4:])) != len(data) {
		return nil, errShape
	}
	pool, rest, err := chunk(data[8:])
	if err != nil || le.Uint16(pool) != chunkTexts || len(pool) < 28 {
		return nil, errShape
	}
	texts, newPool, err := addText(pool, label)
	if err != nil {
		return nil, err
	}
	name := func(i uint32) string {
		if int(i) < len(texts) {
			return texts[i]
		}
		return ""
	}
	rest = append([]byte(nil), rest...)
	var labels [][]byte // the value of every label
	var own uint64      // the one of the app itself
	for at := 0; at < len(rest); {
		c, _, err := chunk(rest[at:])
		if err != nil {
			return nil, err
		}
		at += len(c)
		if le.Uint16(c) != chunkStart {
			continue
		}
		if len(c) < 36 || len(c) < 36+20*int(le.Uint16(c[28:])) {
			return nil, errShape
		}
		for i := 0; i < int(le.Uint16(c[28:])); i++ {
			attr := c[36+20*i : 56+20*i]
			if name(le.Uint32(attr[4:])) != "label" {
				continue
			}
			labels = append(labels, attr[8:])
			if name(le.Uint32(c[20:])) == "application" {
				own = le.Uint64(attr[12:])
			}
		}
	}
	if own == 0 {
		return nil, errShape
	}
	for _, l := range labels {
		if le.Uint64(l[4:]) == own {
			le.PutUint32(l, uint32(len(texts)))
			le.PutUint32(l[4:], typeText)
			le.PutUint32(l[8:], uint32(len(texts)))
		}
	}
	out := append([]byte(nil), data[:8]...)
	out = append(out, newPool...)
	out = append(out, rest...)
	le.PutUint32(out[4:], uint32(len(out)))
	return out, nil
}
