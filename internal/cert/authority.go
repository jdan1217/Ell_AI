package cert

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"math/big"
	"time"
)

type Authority struct {
	PrivateKey  *ecdsa.PrivateKey
	Certificate *x509.Certificate
}

func (a *Authority) GenerateRootCA(r io.Reader) error {
	c := elliptic.P256()
	var err error
	a.PrivateKey, err = ecdsa.GenerateKey(c, r)
	if err != nil {
		return err
	}
	limit := new(big.Int).Lsh(big.NewInt(1), 159)
	serialNumber, err := rand.Int(r, limit)
	if err != nil {
		return err
	}
	template := x509.Certificate{
		SerialNumber:          serialNumber,
		Subject:               pkix.Name{CommonName: "Ell_AI Root CA"},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	certificate, err := x509.CreateCertificate(r, &template, &template, &a.PrivateKey.PublicKey, a.PrivateKey)
	if err != nil {
		return err
	}
	parsedCert, err := x509.ParseCertificate(certificate)
	if err != nil {
		return err
	}
	a.Certificate = parsedCert
	return nil
}
