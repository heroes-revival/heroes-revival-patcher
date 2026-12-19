package redirect

import (
	"bytes"
	"debug/elf"
	"slices"
	"strings"
	"testing"
)

func TestLibrary(t *testing.T) {
	lib, err := Library("libNwIAP.so", "libNwIAQ.so", "old.example.test", "192.168.0.20", "18080", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(lib) != len(library) || !bytes.Contains(lib, []byte("old.example.test\x00")) ||
		!bytes.Contains(lib, []byte("192.168.0.20\x00")) || !bytes.Contains(lib, []byte("18080\x00")) {
		t.Fatal("the addresses are written in place")
	}
	if bytes.Contains(library, []byte("192.168")) {
		t.Fatal("the built-in copy must stay clean")
	}
	f, err := elf.NewFile(bytes.NewReader(lib))
	if err != nil {
		t.Fatal(err)
	}
	if f.Machine != elf.EM_ARM || f.Class != elf.ELFCLASS32 {
		t.Fatalf("wrong kind of library: %v %v", f.Machine, f.Class)
	}
	needed, _ := f.ImportedLibraries()
	if !slices.Contains(needed, "libNwIAQ.so") {
		t.Fatalf("must load the moved library, loads %v", needed)
	}
	symbols, _ := f.DynamicSymbols()
	for _, name := range []string{"getaddrinfo", "glActiveTexture", "glBindTexture", "glClientActiveTexture", "glDeleteTextures",
		"glDisable", "glDisableClientState", "glDrawArrays", "glEnable", "glEnableClientState", "glIsEnabled", "glGenTextures", "glPixelStorei", "glTexCoordPointer", "glTexEnvf", "glTexEnvi", "glTexImage2D", "glTexSubImage2D"} {
		if !slices.ContainsFunc(symbols, func(s elf.Symbol) bool { return s.Name == name && s.Section != elf.SHN_UNDEF }) {
			t.Errorf("%s is not offered", name)
		}
	}
	for _, bad := range [][5]string{
		{"libother.so", "libNwIAQ.so", "a", "b", "1"},
		{"libNwIAP.so", "libNwIAP.so", "a", "b", "1"},
		{"libNwIAP.so", "libNwIAQ.so", "", "b", "1"},
		{"libNwIAP.so", "libNwIAQ.so", "a", strings.Repeat("b", 64), "1"},
	} {
		if _, err := Library(bad[0], bad[1], bad[2], bad[3], bad[4], false); err == nil {
			t.Errorf("%v should be refused", bad)
		}
	}
}

func TestRename(t *testing.T) {
	got, err := Rename([]byte("x\x00liba.so\x00y"), "liba.so", "libb.so")
	if err != nil || string(got) != "x\x00libb.so\x00y" {
		t.Fatalf("%q %v", got, err)
	}
	for _, bad := range []string{"x", "\x00liba.so\x00\x00liba.so\x00"} {
		if _, err := Rename([]byte(bad), "liba.so", "libb.so"); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}
