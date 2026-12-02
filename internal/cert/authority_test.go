package cert

import (
	"crypto/ecdsa"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestAuthorityPersistence(t *testing.T) {
	tempDir := t.TempDir()

	certPath := filepath.Join(tempDir, "ca.crt")
	keyPath := filepath.Join(tempDir, "ca.key")

	original := &Authority{}

	// Generate CA
	err := original.GenerateRootCA(rand.Reader)
	if err != nil {
		t.Fatalf("Failed to generate CA: %v", err)
	}

	// Save CA
	err = original.SaveToDisk(certPath, keyPath)
	if err != nil {
		t.Fatalf("Failed to save CA: %v", err)
	}

	// Verify files exist
	if _, err := os.Stat(certPath); err != nil {
		t.Fatalf("Certificate file was not created: %v", err)
	}

	if _, err := os.Stat(keyPath); err != nil {
		t.Fatalf("Private key file was not created: %v", err)
	}
	// Load CA into a new Authority
	loaded := &Authority{}

	err = loaded.LoadFromDisk(certPath, keyPath)
	if err != nil {
		t.Fatalf("Failed to load CA: %v", err)
	}

	// Verify certificate public keys match
	originalPublicKey := original.Certificate.PublicKey.(*ecdsa.PublicKey)
	loadedPublicKey := loaded.Certificate.PublicKey.(*ecdsa.PublicKey)

	if !originalPublicKey.Equal(loadedPublicKey) {
		t.Fatal("Loaded certificate does not match original certificate")
	}

	// Verify private keys match
	if !original.PrivateKey.Equal(loaded.PrivateKey) {
		t.Fatal("Loaded private key does not match original private key")
	}
}
