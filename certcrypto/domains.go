package certcrypto

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"net"
	"slices"
)

func GetCertificateMainDomain(cert *x509.Certificate) (string, error) {
	return getMainDomain(cert.Subject, cert.DNSNames, cert.IPAddresses)
}

func GetCSRMainDomain(cert *x509.CertificateRequest) (string, error) {
	return getMainDomain(cert.Subject, cert.DNSNames, cert.IPAddresses)
}

func ExtractDomains(cert *x509.Certificate) []string {
	return extractDomains(cert.Subject, cert.DNSNames, cert.IPAddresses)
}

func ExtractDomainsCSR(csr *x509.CertificateRequest) []string {
	return extractDomains(csr.Subject, csr.DNSNames, csr.IPAddresses)
}

func getMainDomain(subject pkix.Name, dnsNames []string, ips []net.IP) (string, error) {
	if subject.CommonName == "" && len(dnsNames) == 0 && len(ips) == 0 {
		return "", errors.New("missing domain")
	}

	if subject.CommonName != "" {
		return subject.CommonName, nil
	}

	if len(dnsNames) > 0 {
		return dnsNames[0], nil
	}

	return ips[0].String(), nil
}

func extractDomains(subject pkix.Name, dnsNames []string, ips []net.IP) []string {
	var domains []string

	if subject.CommonName != "" {
		domains = append(domains, subject.CommonName)
	}

	for _, name := range dnsNames {
		if slices.Contains(domains, name) {
			// Duplicate; skip this name
			continue
		}

		domains = append(domains, name)
	}

	for _, ip := range ips {
		name := ip.String()

		if slices.Contains(domains, name) {
			// Duplicate; skip this name
			continue
		}

		domains = append(domains, name)
	}

	return domains
}
