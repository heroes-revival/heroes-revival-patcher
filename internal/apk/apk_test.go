package apk

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"io"
	"testing"
)

// invented makes a small app-like zip: stored and compressed entries and an
// old signature.
func invented(t *testing.T) *zip.Reader {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	add := func(name string, method uint16, data []byte) {
		h := &zip.FileHeader{Name: name, Method: method}
		f, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		f.Write(data)
	}
	add("AndroidManifest.xml", zip.Deflate, bytes.Repeat([]byte("manifest "), 50))
	add("a.bin", zip.Store, []byte("odd"))
	add("lib/x/libgame.so", zip.Deflate, append([]byte("\x00http://old.example.test\x00"), make([]byte, 3000)...))
	add("assets/b.png", zip.Store, bytes.Repeat([]byte{7}, 2_500_000))
	add("META-INF/MANIFEST.MF", zip.Deflate, []byte("old"))
	add("META-INF/CERT.SF", zip.Deflate, []byte("old"))
	add("META-INF/CERT.RSA", zip.Deflate, []byte("old"))
	add("META-INF/LICENSE", zip.Deflate, []byte("kept"))
	w.Close()
	z, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	return z
}

func TestRebuildAndSign(t *testing.T) {
	src := invented(t)
	unsigned, err := Rebuild(src, map[string][]byte{"lib/x/libgame.so": []byte("changed")},
		map[string][]byte{"lib/x/libnew.so": []byte("added")})
	if err != nil {
		t.Fatal(err)
	}
	signer, err := NewSigner()
	if err != nil {
		t.Fatal(err)
	}
	app, err := Sign(unsigned, signer)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(app), int64(len(app)))
	if err != nil {
		t.Fatalf("the signed app is still a zip: %v", err)
	}
	names := map[string]string{}
	for _, f := range z.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		names[f.Name] = string(b)
		if f.Method == zip.Store {
			at, err := f.DataOffset()
			if err != nil || at%4 != 0 {
				t.Errorf("%s data at %d is not aligned on 4", f.Name, at)
			}
		}
	}
	if names["lib/x/libgame.so"] != "changed" || names["lib/x/libnew.so"] != "added" || names["META-INF/LICENSE"] != "kept" || len(names["assets/b.png"]) != 2_500_000 {
		t.Fatal("entries are kept or changed as asked")
	}
	for _, old := range []string{"META-INF/MANIFEST.MF", "META-INF/CERT.SF", "META-INF/CERT.RSA"} {
		if _, ok := names[old]; ok {
			t.Errorf("%s should be dropped", old)
		}
	}
	verifyV2(t, app)

	if _, err := Rebuild(invented(t), map[string][]byte{"nothing": nil}, nil); err == nil {
		t.Fatal("replacing a missing entry must fail")
	}
	if _, err := Rebuild(invented(t), nil, map[string][]byte{"a.bin": nil}); err == nil {
		t.Fatal("adding an entry that exists must fail")
	}
}

// verifyV2 checks the signature as Android does: find the block before the
// central directory, recompute the digest and check the RSA signature.
func verifyV2(t *testing.T, app []byte) {
	t.Helper()
	eocd := len(app) - eocdSize
	cd := int(binary.LittleEndian.Uint32(app[eocd+16:]))
	if !bytes.Equal(app[cd-16:cd], blockMagic) {
		t.Fatal("no signing block right before the central directory")
	}
	size := int(binary.LittleEndian.Uint64(app[cd-24:]))
	start := cd - size - 8
	if int(binary.LittleEndian.Uint64(app[start:])) != size {
		t.Fatal("the two block sizes differ")
	}
	pairs := app[start+8 : cd-24]
	var value []byte
	for len(pairs) > 0 {
		n := int(binary.LittleEndian.Uint64(pairs))
		if binary.LittleEndian.Uint32(pairs[8:]) == v2BlockID {
			value = pairs[12 : 8+n]
		}
		pairs = pairs[8+n:]
	}
	if value == nil {
		t.Fatal("no v2 signature in the block")
	}
	read := func(b []byte) ([]byte, []byte) {
		n := binary.LittleEndian.Uint32(b)
		return b[4 : 4+n], b[4+n:]
	}
	signers, _ := read(value)
	signer, _ := read(signers)
	signedData, rest := read(signer)
	sigs, rest := read(rest)
	pubDER, _ := read(rest)
	digests, rest2 := read(signedData)
	certs, _ := read(rest2)
	cert, _ := read(certs)
	if _, err := x509.ParseCertificate(cert); err != nil {
		t.Fatalf("certificate: %v", err)
	}
	digest, _ := read(digests)
	if binary.LittleEndian.Uint32(digest) != rsaPKCS1SHA256 {
		t.Fatal("digest algorithm")
	}
	got, _ := read(digest[4:])
	end := append([]byte(nil), app[eocd:]...)
	binary.LittleEndian.PutUint32(end[16:], uint32(start))
	if want := contentDigest(app[:start], app[cd:eocd], end); !bytes.Equal(got, want) {
		t.Fatal("content digest does not match")
	}
	sig, _ := read(sigs)
	sigBytes, _ := read(sig[4:])
	pub, err := x509.ParsePKIXPublicKey(pubDER)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(signedData)
	if err := rsa.VerifyPKCS1v15(pub.(*rsa.PublicKey), crypto.SHA256, sum[:], sigBytes); err != nil {
		t.Fatalf("signature: %v", err)
	}
}

func TestSignerIsKept(t *testing.T) {
	path := t.TempDir() + "/key.pem"
	a, created, err := LoadOrCreateSigner(path)
	if err != nil || !created {
		t.Fatal(err)
	}
	b, created, err := LoadOrCreateSigner(path)
	if err != nil || created || !bytes.Equal(a.Cert, b.Cert) || !a.Key.Equal(b.Key) {
		t.Fatal("the saved key is read back the same")
	}
}
