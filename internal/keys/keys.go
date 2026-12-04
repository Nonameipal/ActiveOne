package keys

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var kidPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

type Key struct {
	KID     string
	Public  ed25519.PublicKey
	Private ed25519.PrivateKey
}

type KeySet struct {
	active Key
	keys   []Key 
}

func (s *KeySet) ActiveKey() Key { return s.active }

func (s *KeySet) AllKeys() []Key {
	out := make([]Key, len(s.keys))
	copy(out, s.keys)
	return out
}

func (s *KeySet) PublicKey(kid string) (ed25519.PublicKey, bool) {
	for _, k := range s.keys {
		if k.KID == kid {
			return k.Public, true
		}
	}
	return nil, false
}

type JWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	X   string `json:"x"`
}

type JWKS struct {
	Keys []JWK `json:"keys"`
}

func (s *KeySet) JWKS() JWKS {
	out := JWKS{Keys: make([]JWK, 0, len(s.keys))}
	for _, k := range s.keys {
		out.Keys = append(out.Keys, JWK{
			Kty: "OKP",
			Crv: "Ed25519",
			Kid: k.KID,
			Use: "sig",
			Alg: "EdDSA",
			X:   base64.RawURLEncoding.EncodeToString(k.Public),
		})
	}
	return out
}

func LoadKeys(dir, activeKID string) (*KeySet, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read keys dir %q: %w", dir, err)
	}

	byKID := map[string]Key{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		var kid string
		var isPublic bool
		switch {
		case strings.HasSuffix(name, ".pub.pem"):
			kid, isPublic = strings.TrimSuffix(name, ".pub.pem"), true
		case strings.HasSuffix(name, ".pem"):
			kid = strings.TrimSuffix(name, ".pem")
		default:
			continue
		}
		if !kidPattern.MatchString(kid) {
			return nil, fmt.Errorf("key file %q: invalid kid %q", name, kid)
		}
		if _, dup := byKID[kid]; dup {
			return nil, fmt.Errorf("key %q is defined twice (both %s.pem and %s.pub.pem?)", kid, kid, kid)
		}

		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("read key file %q: %w", name, err)
		}
		var k Key
		if isPublic {
			k, err = parsePublic(kid, data)
		} else {
			k, err = parsePrivate(kid, data)
		}
		if err != nil {
			return nil, fmt.Errorf("key file %q: %w", name, err)
		}
		byKID[kid] = k
	}

	if len(byKID) == 0 {
		return nil, fmt.Errorf("no keys found in %q (expected <kid>.pem)", dir)
	}
	active, ok := byKID[activeKID]
	if !ok {
		return nil, fmt.Errorf("active key %q not found in %q", activeKID, dir)
	}
	if active.Private == nil {
		return nil, fmt.Errorf("active key %q has no private part (%s.pub.pem cannot sign)", activeKID, activeKID)
	}

	set := &KeySet{active: active, keys: []Key{active}}
	others := make([]string, 0, len(byKID)-1)
	for kid := range byKID {
		if kid != activeKID {
			others = append(others, kid)
		}
	}
	sort.Strings(others)
	for _, kid := range others {
		set.keys = append(set.keys, byKID[kid])
	}
	return set, nil
}

func parsePrivate(kid string, data []byte) (Key, error) {
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "PRIVATE KEY" {
		return Key{}, errors.New(`expected PEM block "PRIVATE KEY" (PKCS#8)`)
	}
	raw, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return Key{}, fmt.Errorf("parse private key: %w", err)
	}
	priv, ok := raw.(ed25519.PrivateKey)
	if !ok {
		return Key{}, fmt.Errorf("expected Ed25519 private key, got %T", raw)
	}
	return Key{KID: kid, Private: priv, Public: priv.Public().(ed25519.PublicKey)}, nil
}

func parsePublic(kid string, data []byte) (Key, error) {
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "PUBLIC KEY" {
		return Key{}, errors.New(`expected PEM block "PUBLIC KEY"`)
	}
	raw, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return Key{}, fmt.Errorf("parse public key: %w", err)
	}
	pub, ok := raw.(ed25519.PublicKey)
	if !ok {
		return Key{}, fmt.Errorf("expected Ed25519 public key, got %T", raw)
	}
	return Key{KID: kid, Public: pub}, nil
}
