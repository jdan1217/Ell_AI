package cert

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"os"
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
	now := time.Now()
	template := x509.Certificate{
		SerialNumber:          serialNumber,
		Subject:               pkix.Name{CommonName: "Ell_AI Root CA"},
		NotBefore:             now,
		NotAfter:              now.AddDate(10, 0, 0),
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

func (a *Authority) SaveToDisk(certPath string, keyPath string) error {
	if a.Certificate == nil {
		return fmt.Errorf("CA certificate has not been generated")
	}
	if a.PrivateKey == nil {
		return fmt.Errorf("Private Key has not been generated")
	}
	certificateFile, err := os.Create(certPath)
	if err != nil {
		return err
	}
	defer certificateFile.Close()
	block := &pem.Block{
		Type:  "CERTIFICATE",
		Bytes: a.Certificate.Raw,
	}
	err = pem.Encode(certificateFile, block)
	if err != nil {
		return err
	}
	keyFile, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer keyFile.Close()
	serializedKey, err := x509.MarshalECPrivateKey(a.PrivateKey)
	if err != nil {
		return err
	}
	block = &pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: serializedKey,
	}
	err = pem.Encode(keyFile, block)
	if err != nil {
		return err
	}
	return nil
}

func (a *Authority) LoadFromDisk(certPath string, keyPath string) error {
	certFile, err := os.ReadFile(certPath)
	if err != nil {
		return err
	}

	certBlock, _ := pem.Decode(certFile)
	if certBlock == nil {
		return fmt.Errorf("Certificate PEM block was not found")
	}
	if certBlock.Type != "CERTIFICATE" {
		return fmt.Errorf("Invalid certificate PEM block type")
	}

	parsedCert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return err
	}

	keyFile, err := os.ReadFile(keyPath)
	if err != nil {
		return err
	}

	keyBlock, _ := pem.Decode(keyFile)
	if keyBlock == nil {
		return fmt.Errorf("Key file PEM block was not found")
	}
	if keyBlock.Type != "EC PRIVATE KEY" {
		return fmt.Errorf("Invalid private key PEM block type")
	}

	parsedKey, err := x509.ParseECPrivateKey(keyBlock.Bytes)
	if err != nil {
		return err
	}

	certPublicKey, ok := parsedCert.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		return fmt.Errorf("Certificate does not contain an ECDSA public key")
	}

	if !certPublicKey.Equal(&parsedKey.PublicKey) {
		return fmt.Errorf("Certificate and private key do not match")
	}

	// Only update Authority after all validation succeeds.
	a.Certificate = parsedCert
	a.PrivateKey = parsedKey

	return nil
}
