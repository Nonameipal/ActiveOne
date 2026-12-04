package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePrivate(t *testing.T, dir, kid string) ed25519.PublicKey {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	data := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	if err := os.WriteFile(filepath.Join(dir, kid+".pem"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	return pub
}

func writePublic(t *testing.T, dir, kid string) ed25519.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	data := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	if err := os.WriteFile(filepath.Join(dir, kid+".pub.pem"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	return pub
}

func TestLoadKeys_ActiveAndRetired(t *testing.T) {
	dir := t.TempDir()
	activePub := writePrivate(t, dir, "2026-12-key2")
	writePublic(t, dir, "2026-06-key1")
	_ = os.WriteFile(filepath.Join(dir, "README.txt"), []byte("ignored"), 0o644)

	set, err := LoadKeys(dir, "2026-12-key2")
	if err != nil {
		t.Fatalf("LoadKeys: %v", err)
	}
	if set.ActiveKey().KID != "2026-12-key2" || set.ActiveKey().Private == nil {
		t.Fatalf("unexpected active key: %+v", set.ActiveKey().KID)
	}

	msg := []byte("hello")
	sig := ed25519.Sign(set.ActiveKey().Private, msg)
	if !ed25519.Verify(activePub, msg, sig) {
		t.Fatal("active private key does not match its public key")
	}

	jwks := set.JWKS()
	if len(jwks.Keys) != 2 {
		t.Fatalf("expected 2 keys in JWKS, got %d", len(jwks.Keys))
	}
	first := jwks.Keys[0]
	if first.Kid != "2026-12-key2" || first.Kty != "OKP" || first.Crv != "Ed25519" || first.Alg != "EdDSA" {
		t.Fatalf("unexpected first JWK: %+v", first)
	}
	x, err := base64.RawURLEncoding.DecodeString(first.X)
	if err != nil || len(x) != ed25519.PublicKeySize {
		t.Fatalf("bad x: %v len=%d", err, len(x))
	}
	if _, ok := set.PublicKey("2026-06-key1"); !ok {
		t.Fatal("retired key must still be available for verification")
	}
}

func TestLoadKeys_Errors(t *testing.T) {
	t.Run("missing dir", func(t *testing.T) {
		_, err := LoadKeys(filepath.Join(t.TempDir(), "nope"), "k")
		assertErrContains(t, err, "read keys dir")
	})
	t.Run("empty dir", func(t *testing.T) {
		_, err := LoadKeys(t.TempDir(), "k")
		assertErrContains(t, err, "no keys found")
	})
	t.Run("active not found", func(t *testing.T) {
		dir := t.TempDir()
		writePrivate(t, dir, "a")
		_, err := LoadKeys(dir, "b")
		assertErrContains(t, err, `active key "b" not found`)
	})
	t.Run("active is public only", func(t *testing.T) {
		dir := t.TempDir()
		writePublic(t, dir, "a")
		_, err := LoadKeys(dir, "a")
		assertErrContains(t, err, "has no private part")
	})
	t.Run("duplicate kid", func(t *testing.T) {
		dir := t.TempDir()
		writePrivate(t, dir, "a")
		writePublic(t, dir, "a")
		_, err := LoadKeys(dir, "a")
		assertErrContains(t, err, "defined twice")
	})
	t.Run("garbage file", func(t *testing.T) {
		dir := t.TempDir()
		_ = os.WriteFile(filepath.Join(dir, "a.pem"), []byte("not a key"), 0o600)
		_, err := LoadKeys(dir, "a")
		assertErrContains(t, err, "PRIVATE KEY")
	})
}

func assertErrContains(t *testing.T, err error, sub string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), sub) {
		t.Fatalf("expected error containing %q, got %v", sub, err)
	}
}
