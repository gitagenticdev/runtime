// Package auth provides DID + UCAN identity and authorization for the runtime.
//
// Identities are Ed25519 keypairs encoded as `did:key:z6Mk...`. UCAN tokens
// delegate scoped capabilities (push, pr-create, review, …) without a central
// authority.
package auth

import (
	"crypto/ed25519"
	"crypto/rand"
)

// DID represents a decentralized identifier.
type DID struct {
	Method     string // e.g. "key"
	Multibase  string // base58btc-encoded multicodec public key
	PublicKey  ed25519.PublicKey
	PrivateKey ed25519.PrivateKey
}

// String returns the canonical DID string, e.g. "did:key:z6Mk...".
func (d *DID) String() string {
	return "did:" + d.Method + ":" + d.Multibase
}

// Generate creates a new Ed25519 DID.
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

// encodeMultibase prefixes the Ed25519 multicodec (0xed01) and base58btc-encodes.
// TODO: real base58 encoding — placeholder for skeleton.
func encodeMultibase(pub ed25519.PublicKey) string {
	_ = pub
	return "z6MkPlaceholder"
}
