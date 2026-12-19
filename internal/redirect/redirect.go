// Package redirect prepares the small library that sends the game's calls to
// the player's server, without changing the game's own program library.
package redirect

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
)

//go:embed redirect.bin
var library []byte

// mark starts the block the addresses are written in; see src/redirect.c.
var mark = []byte("HEROES-REVIVAL:\x00")

const nameSize, hostSize, portSize = 64, 64, 8

// Library returns the library set to answer lookups of name with host and
// port. It is built to take the place of the library file standIn and to load
// that one as moved; other names are refused. With own it first starts the
// server inside the app.
func Library(standIn, moved, name, host, port string, own bool) ([]byte, error) {
	if len(standIn) != len(moved) || standIn == moved {
		return nil, errors.New("the moved library needs a different name of the same length")
	}
	for _, n := range []string{standIn, moved} {
		if bytes.Count(library, append([]byte("\x00"+n), 0)) != 1 {
			return nil, fmt.Errorf("the redirect library was not built for %s", n)
		}
	}
	if bytes.Count(library, mark) != 1 {
		return nil, errors.New("the redirect library is damaged")
	}
	if name == "" || host == "" || port == "" || len(name) >= nameSize || len(host) >= hostSize || len(port) >= portSize {
		return nil, fmt.Errorf("the address %s:%s is too long (up to %d characters)", host, port, hostSize-1)
	}
	out := bytes.Clone(library)
	at := bytes.Index(out, mark) + len(mark)
	copy(out[at:], name)
	copy(out[at+nameSize:], host)
	copy(out[at+nameSize+hostSize:], port)
	if own {
		out[at+nameSize+hostSize+portSize] = 1
	}
	return out, nil
}

// Rename gives the library that makes room its new name, inside the file too.
func Rename(data []byte, standIn, moved string) ([]byte, error) {
	old := append([]byte("\x00"+standIn), 0)
	if len(standIn) != len(moved) || bytes.Count(data, old) != 1 {
		return nil, fmt.Errorf("%s does not hold its own name exactly once", standIn)
	}
	return bytes.Replace(data, old, append([]byte("\x00"+moved), 0), 1), nil
}
