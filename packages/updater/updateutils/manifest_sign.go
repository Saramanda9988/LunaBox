package updateutils

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

const ManifestSignatureDomain = "lunabox-update-manifest-v1"

// GenerateSigningKeyPair generates an Ed25519 key pair encoded as standard
// base64. The private key is encoded as its 32-byte seed.
func GenerateSigningKeyPair() (publicKeyBase64 string, privateKeyBase64 string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("generate Ed25519 key pair: %w", err)
	}
	return base64.StdEncoding.EncodeToString(pub), base64.StdEncoding.EncodeToString(priv.Seed()), nil
}

// ParseSigningPrivateKey accepts a base64-encoded 32-byte Ed25519 seed or a
// 64-byte Ed25519 private key.
func ParseSigningPrivateKey(privateKeyBase64 string) (ed25519.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(privateKeyBase64))
	if err != nil {
		return nil, fmt.Errorf("decode signing private key: %w", err)
	}
	switch len(raw) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(raw), nil
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(raw), nil
	default:
		return nil, fmt.Errorf("unexpected signing private key length: %d", len(raw))
	}
}

// ParseSigningPublicKey decodes a base64-encoded 32-byte Ed25519 public key.
func ParseSigningPublicKey(publicKeyBase64 string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(publicKeyBase64))
	if err != nil {
		return nil, fmt.Errorf("decode signing public key: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("unexpected signing public key length: %d", len(raw))
	}
	return ed25519.PublicKey(raw), nil
}

// CanonicalManifestPayload produces the domain-separated byte string covered by
// ReleaseManifest.Signature. Go's encoding/json serializes struct fields in
// declaration order and map keys in lexicographical order.
func CanonicalManifestPayload(manifest *ReleaseManifest) ([]byte, error) {
	if manifest == nil {
		return nil, fmt.Errorf("update manifest is nil")
	}
	unsigned := *manifest
	unsigned.Signature = ""
	body, err := json.Marshal(unsigned)
	if err != nil {
		return nil, fmt.Errorf("marshal canonical update manifest: %w", err)
	}
	payload := make([]byte, 0, len(ManifestSignatureDomain)+1+len(body))
	payload = append(payload, ManifestSignatureDomain...)
	payload = append(payload, '\n')
	payload = append(payload, body...)
	return payload, nil
}

// SignManifest computes the Ed25519 signature for manifest (ignoring any
// existing Signature value) and returns it as standard base64.
func SignManifest(manifest *ReleaseManifest, privateKeyBase64 string) (string, error) {
	privateKey, err := ParseSigningPrivateKey(privateKeyBase64)
	if err != nil {
		return "", err
	}
	payload, err := CanonicalManifestPayload(manifest)
	if err != nil {
		return "", err
	}
	sig := ed25519.Sign(privateKey, payload)
	return base64.StdEncoding.EncodeToString(sig), nil
}

// VerifyManifestSignature verifies manifest.Signature against publicKeyBase64.
func VerifyManifestSignature(manifest *ReleaseManifest, publicKeyBase64 string) error {
	if manifest == nil {
		return withFailureKind(FailureKindSignature, fmt.Errorf("update manifest is nil"))
	}
	publicKey, err := ParseSigningPublicKey(publicKeyBase64)
	if err != nil {
		return withFailureKind(FailureKindSignature, err)
	}
	sigText := strings.TrimSpace(manifest.Signature)
	if sigText == "" {
		return withFailureKind(FailureKindSignature, fmt.Errorf("update manifest signature is missing"))
	}
	sig, err := base64.StdEncoding.DecodeString(sigText)
	if err != nil {
		return withFailureKind(FailureKindSignature, fmt.Errorf("decode update manifest signature: %w", err))
	}
	if len(sig) != ed25519.SignatureSize {
		return withFailureKind(FailureKindSignature, fmt.Errorf("unexpected update manifest signature length: %d", len(sig)))
	}
	payload, err := CanonicalManifestPayload(manifest)
	if err != nil {
		return withFailureKind(FailureKindSignature, err)
	}
	if !ed25519.Verify(publicKey, payload, sig) {
		return withFailureKind(FailureKindSignature, fmt.Errorf("update manifest Ed25519 signature verification failed"))
	}
	return nil
}
