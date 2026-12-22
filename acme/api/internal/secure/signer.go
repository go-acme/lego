package secure

import (
	"crypto"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-jose/go-jose/v4"
)

// Signer Represents a Signer.
type Signer struct {
	privKey crypto.Signer
	kid     string // Key identifier
}

// NewSigner Create a new Signer.
func NewSigner(privateKey crypto.Signer, kid string) *Signer {
	return &Signer{
		privKey: privateKey,
		kid:     kid,
	}
}

// SignContent Signs a content with the Signer.
func (j *Signer) SignContent(ns jose.NonceSource, url string, content []byte) (*jose.JSONWebSignature, error) {
	signKey := jose.SigningKey{
		Algorithm: signatureAlgorithm(j.privKey),
		Key: jose.JSONWebKey{
			Key:   j.privKey,
			KeyID: j.kid,
		},
	}

	options := &jose.SignerOptions{
		NonceSource: ns,
		ExtraHeaders: map[jose.HeaderKey]any{
			"url": url,
		},
		EmbedJWK: j.kid == "",
	}

	return sign(content, signKey, options)
}

// SignEAB Signs an external account binding with the Signer.
func (j *Signer) SignEAB(url, kid string, hmac []byte) (*jose.JSONWebSignature, error) {
	jwk := jose.JSONWebKey{Key: j.privKey}

	jwkJSON, err := jwk.Public().MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("acme: error encoding eab jwk key: %w", err)
	}

	signKey := jose.SigningKey{
		Algorithm: jose.HS256,
		Key:       hmac,
	}

	options := &jose.SignerOptions{
		EmbedJWK: false,
		ExtraHeaders: map[jose.HeaderKey]any{
			"kid": kid,
			"url": url,
		},
	}

	signed, err := sign(jwkJSON, signKey, options)
	if err != nil {
		return nil, fmt.Errorf("EAB: %w", err)
	}

	return signed, nil
}

// Thumbprint computes the SHA-256 JWK thumbprint of the public key.
// - https://www.rfc-editor.org/info/rfc7638/
// - https://www.rfc-editor.org/info/rfc8555/#section-8.1
func (j *Signer) Thumbprint() ([]byte, error) {
	jwk := &jose.JSONWebKey{Key: j.privKey.Public()}

	return jwk.Thumbprint(crypto.SHA256)
}

func (j *Signer) SignKeyChange(url string, newKey crypto.Signer) (*jose.JSONWebSignature, error) {
	if j.kid == "" {
		return nil, errors.New("missing kid")
	}

	oldKeyJWS := jose.JSONWebKey{Key: j.privKey}

	oldKeyJSON, err := oldKeyJWS.Public().MarshalJSON()
	if err != nil {
		return nil, err
	}

	kc := acme.KeyChange{
		Account: j.kid,
		OldKey:  oldKeyJSON,
	}

	signKey := jose.SigningKey{
		Algorithm: signatureAlgorithm(newKey),
		Key:       newKey,
	}

	options := &jose.SignerOptions{
		EmbedJWK: true,
		ExtraHeaders: map[jose.HeaderKey]any{
			"url": url,
		},
	}

	kcJSON, err := json.Marshal(kc)
	if err != nil {
		return nil, err
	}

	return sign(kcJSON, signKey, options)
}

func sign(content []byte, signKey jose.SigningKey, options *jose.SignerOptions) (*jose.JSONWebSignature, error) {
	signer, err := jose.NewSigner(signKey, options)
	if err != nil {
		return nil, fmt.Errorf("new jose signer: %w", err)
	}

	signed, err := signer.Sign(content)
	if err != nil {
		return nil, fmt.Errorf("sign content: %w", err)
	}

	return signed, nil
}
