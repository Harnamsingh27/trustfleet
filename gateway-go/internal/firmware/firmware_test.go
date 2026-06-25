package firmware

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyFirmwareSignature(t *testing.T) {
	dir := t.TempDir()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	publicDER, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(dir, "firmware_public.pem")
	if err := os.WriteFile(pubPath, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER}), 0600); err != nil {
		t.Fatal(err)
	}
	fwPath := filepath.Join(dir, "firmware.bin")
	if err := os.WriteFile(fwPath, []byte("trusted firmware"), 0600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("trusted firmware"))
	sig, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	sigPath := filepath.Join(dir, "firmware.sig")
	if err := os.WriteFile(sigPath, sig, 0600); err != nil {
		t.Fatal(err)
	}

	if err := Verify(fwPath, sigPath, pubPath); err != nil {
		t.Fatalf("expected valid firmware signature: %v", err)
	}
	if err := os.WriteFile(fwPath, []byte("tampered firmware"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(fwPath, sigPath, pubPath); err == nil {
		t.Fatal("expected tampered firmware verification to fail")
	}
}
