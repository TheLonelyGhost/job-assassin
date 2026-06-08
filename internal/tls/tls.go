package tls

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"log/slog"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

const (
	rootCAValidity     = 10 * 365 * 24 * time.Hour
	serverCertValidity = 45 * 24 * time.Hour
	rsaBits            = 2048
)

// EnsureTLS checks for TLS credentials and generates self-signed ones if missing.
func EnsureTLS(configDir string, logger *slog.Logger) error {
	tlsDir := filepath.Join(configDir, "tls")
	bundlePath := filepath.Join(tlsDir, "server.bundle.crt")
	serverKeyPath := filepath.Join(tlsDir, "server.pem")

	bundleExists := fileExists(bundlePath)
	serverKeyExists := fileExists(serverKeyPath)

	if bundleExists && serverKeyExists {
		return nil
	}

	logger.Warn("generating insecure self-signed TLS credentials; these are NOT suitable for production use",
		"tls_dir", tlsDir,
	)

	return generate(tlsDir)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, os.ErrNotExist)
}

func generate(tlsDir string) error {
	if err := os.MkdirAll(tlsDir, 0o750); err != nil {
		return err
	}

	rootKey, err := rsa.GenerateKey(rand.Reader, rsaBits)
	if err != nil {
		return err
	}

	now := time.Now()
	rootSerial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return err
	}
	rootTemplate := &x509.Certificate{
		SerialNumber: rootSerial,
		Subject: pkix.Name{
			CommonName: "job-assassin Root CA",
		},
		NotBefore:             now,
		NotAfter:              now.Add(rootCAValidity),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
	}
	rootCertDER, err := x509.CreateCertificate(rand.Reader, rootTemplate, rootTemplate, &rootKey.PublicKey, rootKey)
	if err != nil {
		return err
	}
	rootCert, err := x509.ParseCertificate(rootCertDER)
	if err != nil {
		return err
	}

	serverKey, err := rsa.GenerateKey(rand.Reader, rsaBits)
	if err != nil {
		return err
	}

	serverSerial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return err
	}
	serverTemplate := &x509.Certificate{
		SerialNumber: serverSerial,
		Subject: pkix.Name{
			CommonName: "localhost",
		},
		NotBefore:   now,
		NotAfter:    now.Add(serverCertValidity),
		KeyUsage:    x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses: []net.IP{
			net.ParseIP("127.0.0.1"),
			net.ParseIP("::1"),
		},
		DNSNames: []string{"localhost", "*.localhost"},
	}
	serverCertDER, err := x509.CreateCertificate(rand.Reader, serverTemplate, rootCert, &serverKey.PublicKey, rootKey)
	if err != nil {
		return err
	}

	if err := writePrivateKey(filepath.Join(tlsDir, "root.pem"), rootKey); err != nil {
		return err
	}
	if err := writeCert(filepath.Join(tlsDir, "root.crt"), rootCertDER); err != nil {
		return err
	}
	if err := writePrivateKey(filepath.Join(tlsDir, "server.pem"), serverKey); err != nil {
		return err
	}
	if err := writeCert(filepath.Join(tlsDir, "server.crt"), serverCertDER); err != nil {
		return err
	}

	bundle := append(pemEncodeCert(serverCertDER), pemEncodeCert(rootCertDER)...)
	if err := os.WriteFile(filepath.Join(tlsDir, "server.bundle.crt"), bundle, 0o600); err != nil {
		return err
	}

	return nil
}

func writePrivateKey(path string, key *rsa.PrivateKey) error {
	block := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	}
	return os.WriteFile(path, pem.EncodeToMemory(block), 0o600)
}

func writeCert(path string, derBytes []byte) error {
	return os.WriteFile(path, pemEncodeCert(derBytes), 0o600)
}

func pemEncodeCert(derBytes []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: derBytes,
	})
}
