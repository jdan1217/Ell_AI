package cert

import (
	"crypto/rand"
	"crypto/x509"
	"net"
	"testing"
)

func TestGenerateHostCertificate(t *testing.T) {
	// Initialize the root CA.
	authority := &Authority{}
	err := authority.GenerateRootCA(rand.Reader)
	if err != nil {
		t.Fatalf("Failed to generate root CA: %v", err)
	}

	tests := []struct {
		name    string
		host    string
		wantDNS string
		wantIP  string
	}{
		{
			name:    "DNS hostname",
			host:    "example.com",
			wantDNS: "example.com",
		},
		{
			name:   "IP address",
			host:   "127.0.0.1",
			wantIP: "127.0.0.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Generate the host certificate.
			cert, err := authority.GenerateHostCertificate(tt.host)
			if err != nil {
				t.Fatalf("Failed to generate host certificate: %v", err)
			}

			if cert == nil {
				t.Fatal("Generated certificate is nil")
			}

			if cert.Leaf == nil {
				t.Fatal("Parsed leaf certificate is nil")
			}

			// Verify the certificate contains the expected SAN.
			if tt.wantDNS != "" {
				if len(cert.Leaf.DNSNames) != 1 ||
					cert.Leaf.DNSNames[0] != tt.wantDNS {
					t.Fatalf("Unexpected DNS SAN: %v", cert.Leaf.DNSNames)
				}
			}

			if tt.wantIP != "" {
				expectedIP := net.ParseIP(tt.wantIP)
				if len(cert.Leaf.IPAddresses) != 1 ||
					!cert.Leaf.IPAddresses[0].Equal(expectedIP) {
					t.Fatalf("Unexpected IP SAN: %v", cert.Leaf.IPAddresses)
				}
			}

			// Verify the host certificate against the root CA.
			rootPool := x509.NewCertPool()
			rootPool.AddCert(authority.Certificate)

			_, err = cert.Leaf.Verify(x509.VerifyOptions{
				Roots:     rootPool,
				DNSName:   tt.host,
				KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
			})
			if err != nil {
				t.Fatalf("Host certificate verification failed: %v", err)
			}
		})
	}
}
