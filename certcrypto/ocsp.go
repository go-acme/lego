package certcrypto

import (
	"crypto/x509/pkix"
	"encoding/asn1"

	"golang.org/x/crypto/ocsp"
)

const (
	// OCSPGood means that the certificate is valid.
	OCSPGood = ocsp.Good
	// OCSPRevoked means that the certificate has been deliberately revoked.
	OCSPRevoked = ocsp.Revoked
	// OCSPUnknown means that the OCSP responder doesn't know about the certificate.
	OCSPUnknown = ocsp.Unknown
	// OCSPServerFailed means that the OCSP responder failed to process the request.
	OCSPServerFailed = ocsp.ServerFailed
)

// Constants for OCSP must staple.
var (
	// https://www.rfc-editor.org/info/rfc7633/#section-4
	oidTLSFeatureExtension = asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 1, 24}
	ocspMustStapleFeature  = []byte{0x30, 0x03, 0x02, 0x01, 0x05}
)

func OCSPMustStapleExtension() pkix.Extension {
	return pkix.Extension{
		Id:    oidTLSFeatureExtension,
		Value: ocspMustStapleFeature,
	}
}
