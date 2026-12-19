package apk

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"time"
)

// LoadOrCreateSigner reads the signing key and certificate from path, or
// makes new ones there the first time. The same key must sign every later
// version, or Android refuses the update.
func LoadOrCreateSigner(path string) (s *Signer, created bool, err error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		s, err := NewSigner()
		if err != nil {
			return nil, false, err
		}
		if err := os.WriteFile(path, s.PEM(), 0o600); err != nil {
			return nil, false, fmt.Errorf("cannot save the signing key: %w", err)
		}
		return s, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	s = &Signer{}
	for {
		var b *pem.Block
		b, data = pem.Decode(data)
		if b == nil {
			break
		}
		switch b.Type {
		case "PRIVATE KEY":
			k, err := x509.ParsePKCS8PrivateKey(b.Bytes)
			if err != nil {
				return nil, false, fmt.Errorf("%s: %w", path, err)
			}
			rk, ok := k.(*rsa.PrivateKey)
			if !ok {
				return nil, false, fmt.Errorf("%s: the key is not an RSA key", path)
			}
			s.Key = rk
		case "CERTIFICATE":
			s.Cert = b.Bytes
		}
	}
	if s.Key == nil || s.Cert == nil {
		return nil, false, fmt.Errorf("%s does not hold a key and a certificate", path)
	}
	return s, false, nil
}

// NewSigner makes a 2048-bit RSA key with a self-signed certificate valid
// for 100 years.
func NewSigner() (*Signer, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 62))
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "Heroes Revival player"},
		NotBefore:    now.Add(-24 * time.Hour),
		NotAfter:     now.AddDate(100, 0, 0),
	}
	cert, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	return &Signer{Key: key, Cert: cert}, nil
}

// PEM encodes the key and certificate.
func (s *Signer) PEM() []byte {
	k, _ := x509.MarshalPKCS8PrivateKey(s.Key)
	out := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: k})
	return append(out, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Cert})...)
}
