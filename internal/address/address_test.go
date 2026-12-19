package address

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestParse(t *testing.T) {
	for in, want := range map[string][2]string{
		"http://192.168.0.20:18080":         {"192.168.0.20", "18080"},
		"http://10.0.0.2":                   {"10.0.0.2", "80"},
		"http://my-computer.local:18080/":   {"my-computer.local", "18080"},
		"http://a-rather-long-name.example": {"a-rather-long-name.example", "80"},
	} {
		host, port, err := Parse(in)
		if err != nil || host != want[0] || port != want[1] {
			t.Errorf("%s: got %q %q %v", in, host, port, err)
		}
	}
	for _, bad := range []string{"", "192.168.0.20:18080", "https://192.168.0.20", "http://", "http://a/b", "http://a?x=1",
		"http://a#b", "http://me@a", "http://a:0", "http://a:70000", "http://a_b", "ftp://a"} {
		if _, _, err := Parse(bad); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}

func TestLocate(t *testing.T) {
	const address = "http://old.example.test"
	sum := sha256.Sum256([]byte(address))
	print := hex.EncodeToString(sum[:])
	data := []byte("\x00http://other.example.te\x00x" + address + "\x00\x00" + address + "\x00" + address + "/more\x00")
	if got := Locate(data, len(address), print); len(got) != 1 || got[0] != address {
		t.Fatalf("got %q", got)
	}
	if got := Locate([]byte("x"+address+"\x00"), len(address), print); len(got) != 0 {
		t.Fatalf("the end of a longer text must not count: %q", got)
	}
}
