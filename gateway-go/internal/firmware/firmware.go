package firmware

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
)

func Verify(firmwarePath, signaturePath, publicKeyPath string) error {
	fw, err := os.ReadFile(firmwarePath)
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(signaturePath)
	if err != nil {
		return err
	}
	pubPEM, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return err
	}
	block, _ := pem.Decode(pubPEM)
	if block == nil {
		return errors.New("invalid public key PEM")
	}
	pubAny, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return err
	}
	pub, ok := pubAny.(*rsa.PublicKey)
	if !ok {
		return errors.New("public key is not RSA")
	}
	digest := sha256.Sum256(fw)
	return rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest[:], sig)
}
