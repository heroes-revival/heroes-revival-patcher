// Package apk rebuilds an Android app file with some entries changed, and
// signs it.
//
// The rebuilt file keeps every other entry byte for byte (still compressed
// the same way), drops the old signature files, and aligns the entries that
// are stored without compression on 4 bytes, as Android's zipalign does.
package apk

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"slices"
	"strings"
	"time"
)

// alignment of uncompressed entries, as zipalign uses by default.
const alignment = 4

// oldSignature reports the files of a previous signature, which no longer
// match once the app changes.
func oldSignature(name string) bool {
	if !strings.HasPrefix(name, "META-INF/") || strings.Count(name, "/") != 1 {
		return false
	}
	upper := strings.ToUpper(name)
	if upper == "META-INF/MANIFEST.MF" {
		return true
	}
	for _, ext := range []string{".SF", ".RSA", ".DSA", ".EC"} {
		if strings.HasSuffix(upper, ext) {
			return true
		}
	}
	return false
}

// countingWriter counts the bytes written through it.
type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// Rebuild copies the app in src to a new, unsigned file, replacing the
// entries named in replace (which must all exist) and adding the ones in add
// (which must not).
func Rebuild(src *zip.Reader, replace, add map[string][]byte) ([]byte, error) {
	var buf bytes.Buffer
	size := 1 << 20
	for _, f := range src.File {
		size += int(f.CompressedSize64) + 256
	}
	for _, data := range add {
		size += len(data) + 256
	}
	buf.Grow(size)
	cw := &countingWriter{w: &buf}
	zw := zip.NewWriter(cw)
	done := map[string]bool{}
	for _, f := range src.File {
		if oldSignature(f.Name) {
			continue
		}
		if done[f.Name] {
			return nil, fmt.Errorf("the app has %s twice", f.Name)
		}
		done[f.Name] = true
		if err := zw.Flush(); err != nil {
			return nil, err
		}
		h := f.FileHeader
		h.Extra = nil
		h.Flags &^= 0x8 // sizes are known: no data descriptor
		// Keep the original MS-DOS time only: a set Modified makes the zip
		// writer add a time field, which would undo the alignment.
		h.Modified = time.Time{}
		if data, ok := replace[f.Name]; ok {
			if err := addChanged(zw, cw.n, h, data); err != nil {
				return nil, err
			}
			continue
		}
		if h.Method == zip.Store {
			h.Extra = padding(cw.n, h.Name)
		}
		w, err := zw.CreateRaw(&h)
		if err != nil {
			return nil, err
		}
		raw, err := f.OpenRaw()
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(w, raw); err != nil {
			return nil, err
		}
	}
	for name := range replace {
		if !done[name] {
			return nil, fmt.Errorf("%s is not in the app", name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(add)) {
		if done[name] {
			return nil, fmt.Errorf("%s is already in the app", name)
		}
		if err := zw.Flush(); err != nil {
			return nil, err
		}
		if err := addChanged(zw, cw.n, zip.FileHeader{Name: name, Method: addMethod(name)}, add[name]); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// addMethod keeps archives and pictures as they are: the app reads them in
// place, and they would hardly get smaller.
func addMethod(name string) uint16 {
	switch path.Ext(name) {
	case ".zip", ".apk", ".png":
		return zip.Store
	}
	return zip.Deflate
}

// addChanged writes a changed entry with the same name, time and method.
func addChanged(zw *zip.Writer, offset int64, h zip.FileHeader, data []byte) error {
	h.CompressedSize64, h.UncompressedSize64, h.CRC32 = 0, 0, 0
	switch h.Method {
	case zip.Store:
		h.Extra = padding(offset, h.Name)
		h.UncompressedSize64 = uint64(len(data))
		h.CompressedSize64 = h.UncompressedSize64
		h.CRC32 = crc(data)
		w, err := zw.CreateRaw(&h)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	case zip.Deflate:
		// Compressed here with sizes known, so no data descriptor follows
		// (one would shift the next entry after its alignment was worked out).
		var packed bytes.Buffer
		fw, err := flate.NewWriter(&packed, flate.BestCompression)
		if err != nil {
			return err
		}
		if _, err := fw.Write(data); err != nil {
			return err
		}
		if err := fw.Close(); err != nil {
			return err
		}
		h.UncompressedSize64, h.CompressedSize64, h.CRC32 = uint64(len(data)), uint64(packed.Len()), crc(data)
		w, err := zw.CreateRaw(&h)
		if err != nil {
			return err
		}
		_, err = w.Write(packed.Bytes())
		return err
	default:
		return errors.New("unknown compression in " + h.Name)
	}
}

// padding is the extra field that puts the entry's data on the alignment.
// The local header is 30 bytes plus the name plus the extra field.
func padding(offset int64, name string) []byte {
	at := offset + 30 + int64(len(name))
	n := (alignment - at%alignment) % alignment
	return make([]byte, n)
}
