package scaffold

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
)

func BootstrapProject(projectDir string) error {
	if err := ensureEnvFile(projectDir); err != nil {
		return err
	}
	return EnsureJWTKeys(projectDir)
}

func ensureEnvFile(projectDir string) error {
	envPath := filepath.Join(projectDir, ".env")
	if _, err := os.Stat(envPath); err == nil {
		return nil
	}

	examplePath := filepath.Join(projectDir, ".env.example")
	content, err := os.ReadFile(examplePath)
	if err != nil {
		return fmt.Errorf("read .env.example: %w", err)
	}

	if err := os.WriteFile(envPath, content, 0o644); err != nil {
		return fmt.Errorf("write .env: %w", err)
	}

	return nil
}

func EnsureJWTKeys(projectDir string) error {
	certsDir := filepath.Join(projectDir, "certs")
	if err := os.MkdirAll(certsDir, 0o755); err != nil {
		return err
	}

	privateKeyPath := filepath.Join(certsDir, "private.pem")
	publicKeyPath := filepath.Join(certsDir, "public.pem")
	if fileExists(privateKeyPath) && fileExists(publicKeyPath) {
		return nil
	}

	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		return fmt.Errorf("generate ed25519 keys: %w", err)
	}

	privateKeyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return fmt.Errorf("marshal private key: %w", err)
	}
	privatePEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateKeyBytes})
	if err := os.WriteFile(privateKeyPath, privatePEM, 0o600); err != nil {
		return fmt.Errorf("write private key: %w", err)
	}

	publicKeyBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return fmt.Errorf("marshal public key: %w", err)
	}
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicKeyBytes})
	if err := os.WriteFile(publicKeyPath, publicPEM, 0o644); err != nil {
		return fmt.Errorf("write public key: %w", err)
	}

	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
