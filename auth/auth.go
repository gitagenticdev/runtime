// Package auth provides DID + UCAN identity for the runtime.
//
// Identities are Ed25519 keypairs encoded as `did:key:z6Mk...` per the
// DID-Key spec (multibase base58btc + multicodec 0xed01 prefix).
package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
)

// DID is an Ed25519-backed decentralized identifier.
type DID struct {
	Method     string             `json:"method"`
	Multibase  string             `json:"multibase"`
	PublicKey  ed25519.PublicKey  `json:"publicKey"`
	PrivateKey ed25519.PrivateKey `json:"privateKey"`
}

// String returns "did:key:z6Mk...".
func (d *DID) String() string { return "did:" + d.Method + ":" + d.Multibase }

// Sign signs a message with the DID's private key.
func (d *DID) Sign(msg []byte) []byte {
	return ed25519.Sign(d.PrivateKey, msg)
}

// Generate creates a fresh Ed25519 DID.
func Generate() (*DID, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &DID{
		Method:     "key",
		Multibase:  encodeMultibase(pub),
		PublicKey:  pub,
		PrivateKey: priv,
	}, nil
}

// Parse parses a `did:key:z...` string and returns the public key.
// (Cannot recover the private key — that remains in the keystore.)
func Parse(did string) (ed25519.PublicKey, error) {
	if !strings.HasPrefix(did, "did:key:z") {
		return nil, errors.New("not a did:key with multibase z prefix")
	}
	mb := strings.TrimPrefix(did, "did:key:z")
	mc, err := base58Decode(mb)
	if err != nil {
		return nil, fmt.Errorf("base58: %w", err)
	}
	if len(mc) < 2+ed25519.PublicKeySize {
		return nil, errors.New("multicodec payload too short")
	}
	if mc[0] != 0xed || mc[1] != 0x01 {
		return nil, errors.New("not ed25519-pub multicodec")
	}
	return ed25519.PublicKey(mc[2 : 2+ed25519.PublicKeySize]), nil
}

func encodeMultibase(pub ed25519.PublicKey) string {
	mc := append([]byte{0xed, 0x01}, pub...)
	return "z" + base58Encode(mc)
}

// ─── Keystore ─────────────────────────────────────────────────────────────

// keystoreFile is the on-disk format for a saved DID.
type keystoreFile struct {
	DID        string `json:"did"`
	Multibase  string `json:"multibase"`
	PublicKey  string `json:"publicKey"`  // hex
	PrivateKey string `json:"privateKey"` // hex (Ed25519 64-byte private)
	CreatedAt  string `json:"createdAt"`
}

// DefaultKeystorePath returns ~/.gitagentic/keystore.json
func DefaultKeystorePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".gitagentic", "keystore.json")
}

// Load loads the DID from disk, or generates+saves a new one.
func Load(path string) (*DID, error) {
	if path == "" {
		path = DefaultKeystorePath()
	}
	if d, err := readKeystore(path); err == nil {
		return d, nil
	}
	d, err := Generate()
	if err != nil {
		return nil, err
	}
	if err := writeKeystore(path, d); err != nil {
		return nil, err
	}
	return d, nil
}

func readKeystore(path string) (*DID, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var k keystoreFile
	if err := json.Unmarshal(b, &k); err != nil {
		return nil, err
	}
	priv, err := hexToBytes(k.PrivateKey)
	if err != nil || len(priv) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid private key in keystore")
	}
	pub, err := hexToBytes(k.PublicKey)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("invalid public key in keystore")
	}
	return &DID{
		Method:     "key",
		Multibase:  k.Multibase,
		PublicKey:  ed25519.PublicKey(pub),
		PrivateKey: ed25519.PrivateKey(priv),
	}, nil
}

func writeKeystore(path string, d *DID) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	k := keystoreFile{
		DID:        d.String(),
		Multibase:  d.Multibase,
		PublicKey:  bytesToHex(d.PublicKey),
		PrivateKey: bytesToHex(d.PrivateKey),
		CreatedAt:  nowISO(),
	}
	b, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// ─── Helpers ──────────────────────────────────────────────────────────────

func bytesToHex(b []byte) string {
	const hexChars = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = hexChars[v>>4]
		out[i*2+1] = hexChars[v&0x0f]
	}
	return string(out)
}

func hexToBytes(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, errors.New("odd-length hex")
	}
	out := make([]byte, len(s)/2)
	for i := 0; i < len(out); i++ {
		hi, err := hexNibble(s[i*2])
		if err != nil {
			return nil, err
		}
		lo, err := hexNibble(s[i*2+1])
		if err != nil {
			return nil, err
		}
		out[i] = hi<<4 | lo
	}
	return out, nil
}

func hexNibble(c byte) (byte, error) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', nil
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, nil
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, nil
	}
	return 0, fmt.Errorf("invalid hex char %q", c)
}

func nowISO() string {
	const layout = "2006-01-02T15:04:05Z07:00"
	return timeNow().UTC().Format(layout)
}

// ─── base58btc (matches backend) ──────────────────────────────────────────

const b58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

func base58Encode(input []byte) string {
	if len(input) == 0 {
		return ""
	}
	var result []byte
	x := new(big.Int).SetBytes(input)
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := new(big.Int)
	for x.Cmp(zero) != 0 {
		x.DivMod(x, base, mod)
		result = append(result, b58Alphabet[mod.Int64()])
	}
	for _, b := range input {
		if b != 0 {
			break
		}
		result = append(result, b58Alphabet[0])
	}
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return string(result)
}

func base58Decode(input string) ([]byte, error) {
	x := new(big.Int)
	base := big.NewInt(58)
	for _, c := range input {
		idx := strings.IndexRune(b58Alphabet, c)
		if idx < 0 {
			return nil, fmt.Errorf("invalid base58 char: %q", c)
		}
		x.Mul(x, base)
		x.Add(x, big.NewInt(int64(idx)))
	}
	out := x.Bytes()
	leading := 0
	for _, c := range input {
		if c != rune(b58Alphabet[0]) {
			break
		}
		leading++
	}
	if leading > 0 {
		out = append(make([]byte, leading), out...)
	}
	return out, nil
}
