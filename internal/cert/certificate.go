package cert

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

func (a *Authority) GenerateHostCertificate(host string) (*tls.Certificate, error) {
	if a.Certificate == nil || a.PrivateKey == nil {
		return nil, fmt.Errorf("CA has not been initialized")
	}
	c := elliptic.P256()
	key, err := ecdsa.GenerateKey(c, rand.Reader)
	if err != nil {
		return nil, err
	}
	limit := new(big.Int).Lsh(big.NewInt(1), 159)
	serialNumber, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName: host,
		},
		NotBefore: now,
		NotAfter:  now.AddDate(1, 0, 0),
		KeyUsage:  x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{
			x509.ExtKeyUsageServerAuth,
		},
		BasicConstraintsValid: true,
	}
	if ip := net.ParseIP(host); ip != nil {
		template.IPAddresses = []net.IP{ip}
	} else {
		template.DNSNames = []string{host}
	}
	certificateDER, err := x509.CreateCertificate(
		rand.Reader,
		&template,
		a.Certificate,
		&key.PublicKey,
		a.PrivateKey,
	)
	if err != nil {
		return nil, err
	}
	parsedCert, err := x509.ParseCertificate(certificateDER)
	if err != nil {
		return nil, err
	}
	finalcert := tls.Certificate{
		Certificate: [][]byte{certificateDER},
		PrivateKey:  key,
		Leaf:        parsedCert,
	}
	return &finalcert, nil
}

func LoadOrCreateAuthority(certPath string, keyPath string) (*Authority, error) {
	auth := Authority{}
	err := auth.LoadFromDisk(certPath, keyPath)
	if os.IsNotExist(err) {
		err = auth.GenerateRootCA(rand.Reader)
		if err != nil {
			return nil, err
		}
		err := os.MkdirAll(filepath.Dir(certPath), 0700)
		if err != nil {
			return nil, err
		}
		err = auth.SaveToDisk(certPath, keyPath)
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	return &auth, nil
}
