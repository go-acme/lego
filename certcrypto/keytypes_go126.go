//go:build !go1.27

package certcrypto

import (
	"crypto/ecdsa"
	"crypto/rsa"
	"fmt"
)

// Constants for all key types we support.
const (
	EC256   = KeyType("EC256")
	EC384   = KeyType("EC384")
	RSA2048 = KeyType("RSA2048")
	RSA3072 = KeyType("RSA3072")
	RSA4096 = KeyType("RSA4096")
	RSA8192 = KeyType("RSA8192")
)

func AllKeyTypes() []KeyType {
	return []KeyType{
		EC256, EC384,
		RSA2048, RSA3072, RSA4096, RSA8192,
	}
}

// GetKeyType gets the key type.
func GetKeyType(key any) (KeyType, error) {
	switch k := key.(type) {
	case *rsa.PublicKey:
		return getRSAKeyType(k.N)

	case *rsa.PrivateKey:
		return getRSAKeyType(k.N)

	case *ecdsa.PublicKey:
		return getECDSAKeyType(k.Curve)

	case *ecdsa.PrivateKey:
		return getECDSAKeyType(k.Curve)

	default:
		return "", fmt.Errorf("unsupported key type: %T", k)
	}
}
