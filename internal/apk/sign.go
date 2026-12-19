package apk

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"errors"
)

// The APK Signature Scheme v2, which Android checks from version 7 on.
// The signature block goes between the entries and the central directory;
// it signs a digest of everything else in the file.
const (
	v2BlockID      = 0x7109871a
	rsaPKCS1SHA256 = 0x0103
	chunkSize      = 1 << 20
	eocdSize       = 22
)

var blockMagic = []byte("APK Sig Block 42")

// Signer is the key and certificate an app is signed with.
type Signer struct {
	Key  *rsa.PrivateKey
	Cert []byte // X.509, DER
}

// Sign adds a v2 signature to an unsigned app file.
func Sign(app []byte, s *Signer) ([]byte, error) {
	cdOffset, eocd, err := centralDirectory(app)
	if err != nil {
		return nil, err
	}
	entries, cd, end := app[:cdOffset], app[cdOffset:eocd], append([]byte(nil), app[eocd:]...)
	digest := contentDigest(entries, cd, end)

	digests := lp(lp(append(u32(rsaPKCS1SHA256), lp(digest)...)))
	signedData := append(digests, lp(lp(s.Cert))...) // certificates
	signedData = append(signedData, lp(nil)...)      // additional attributes
	sum := sha256.Sum256(signedData)
	sig, err := rsa.SignPKCS1v15(rand.Reader, s.Key, crypto.SHA256, sum[:])
	if err != nil {
		return nil, err
	}
	pub, err := x509.MarshalPKIXPublicKey(&s.Key.PublicKey)
	if err != nil {
		return nil, err
	}
	signer := append(lp(signedData), lp(lp(append(u32(rsaPKCS1SHA256), lp(sig)...)))...)
	signer = append(signer, lp(pub)...)
	value := lp(lp(signer)) // the sequence of signers

	pair := append(u64(uint64(4+len(value))), u32(v2BlockID)...)
	pair = append(pair, value...)
	size := uint64(len(pair) + 8 + len(blockMagic)) // everything after the first size field
	block := append(u64(size), pair...)
	block = append(block, u64(size)...)
	block = append(block, blockMagic...)

	binary.LittleEndian.PutUint32(end[16:], uint32(cdOffset+len(block)))
	out := make([]byte, 0, len(app)+len(block))
	out = append(out, entries...)
	out = append(out, block...)
	out = append(out, cd...)
	return append(out, end...), nil
}

// contentDigest is the v2 digest: each section cut in 1 MiB chunks, each
// chunk hashed, then the chunk hashes hashed together. In the end record,
// the central directory offset is the one before the block is inserted.
func contentDigest(sections ...[]byte) []byte {
	var chunks [][]byte
	for _, s := range sections {
		for len(s) > 0 {
			n := min(chunkSize, len(s))
			h := sha256.New()
			h.Write([]byte{0xa5})
			h.Write(u32(uint32(n)))
			h.Write(s[:n])
			chunks = append(chunks, h.Sum(nil))
			s = s[n:]
		}
	}
	h := sha256.New()
	h.Write([]byte{0x5a})
	h.Write(u32(uint32(len(chunks))))
	for _, c := range chunks {
		h.Write(c)
	}
	return h.Sum(nil)
}

// centralDirectory finds where the central directory starts and where the
// end record is. The rebuilt file has no comment, so the end record is the
// last 22 bytes.
func centralDirectory(app []byte) (cdOffset, eocd int, err error) {
	eocd = len(app) - eocdSize
	if eocd < 0 || !bytes.Equal(app[eocd:eocd+4], []byte{0x50, 0x4b, 0x05, 0x06}) {
		return 0, 0, errors.New("the rebuilt app has no zip end record where expected")
	}
	cdOffset = int(binary.LittleEndian.Uint32(app[eocd+16:]))
	cdSize := int(binary.LittleEndian.Uint32(app[eocd+12:]))
	if cdOffset+cdSize != eocd {
		return 0, 0, errors.New("the rebuilt app's central directory is not right before its end record")
	}
	return cdOffset, eocd, nil
}

func u32(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }
func u64(v uint64) []byte { return binary.LittleEndian.AppendUint64(nil, v) }

// lp prefixes b with its length (32 bits).
func lp(b []byte) []byte { return append(u32(uint32(len(b))), b...) }
