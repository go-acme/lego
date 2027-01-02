package root

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/go-acme/lego/v5/acme/api"
	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/cmd/internal/clock"
	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/go-acme/lego/v5/cmd/internal/hook"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/go-acme/lego/v5/internal"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/log"
)

type lzSetUp func() (*lego.Client, error)

type renewProcessor struct {
	certConfig *configuration.Certificate

	lazyClient lzSetUp

	certsStorage *storage.CertificatesStorage
	hookManager  *hook.Manager

	renewClock *clock.RenewClock

	// force the renewal even if the certificate is not due for renewal yet.
	force bool
}

func (p *renewProcessor) renew(ctx context.Context, certID string, resource *storage.Certificate) error {
	changed := hasChanged(resource, p.certConfig)

	if p.certConfig.CSR != "" {
		return p.renewForCSR(ctx, certID, changed)
	}

	return p.renewForDomains(ctx, certID, changed)
}

func (p *renewProcessor) renewForDomains(ctx context.Context, certID string, changed bool) error {
	certificates, err := p.certsStorage.ReadCertificate(certID)
	if err != nil {
		return fmt.Errorf("error while reading the certificate for %q: %w", certID, err)
	}

	cert := certificates[0]

	if cert.IsCA {
		return fmt.Errorf("certificate bundle for %q starts with a CA certificate", certID)
	}

	certDomains := certcrypto.ExtractDomains(cert)

	renewalDomains := internal.PunycodeDomains(p.certConfig.Domains)

	var replacesCertID string

	// If the domains are different, this must create a new certificate, then the renewal constraints must be skipped.
	if !changed && sameDomains(certDomains, renewalDomains) {
		var ok bool

		ok, replacesCertID, err = p.shouldRenew(ctx, certID, cert)
		if err != nil {
			return err
		}

		if !ok {
			return nil
		}
	} else {
		log.Info("Changes detected in the certificate configuration.")
	}

	// This is just meant to be informal for the user.
	log.Info("Trying renewal.",
		log.CertNameAttr(certID),
		log.DurationAttr("time-remaining", cert.NotAfter.Sub(time.Now().UTC())),
	)

	request := newObtainRequest(p.certConfig, renewalDomains)

	if p.certConfig.PrivateKey != "" {
		request.PrivateKey, err = storage.ReadPrivateKeyFile(p.certConfig.PrivateKey)
		if err != nil {
			return fmt.Errorf("load private key: %w", err)
		}
	} else if p.certConfig.Renew != nil && p.certConfig.Renew.ReuseKey {
		request.PrivateKey, err = p.certsStorage.ReadPrivateKey(certID)
		if err != nil {
			return err
		}
	}

	if replacesCertID != "" {
		request.ReplacesCertID = replacesCertID
	}

	err = p.hookManager.PreForDomains(ctx, certID, request)
	if err != nil {
		return fmt.Errorf("pre-renew hook: %w", err)
	}

	defer func() { _ = p.hookManager.Post(ctx) }()

	client, err := p.lazyClient()
	if err != nil {
		return fmt.Errorf("set up client: %w", err)
	}

	// If the domains are different, this must create a new certificate, then the renewal constraints must be skipped.
	// A forced renewal is a manual action, so the random sleep is skipped.
	if !p.force && !changed && sameDomains(certDomains, renewalDomains) && (p.certConfig.Renew == nil || !p.certConfig.Renew.DisableRandomSleep) {
		clock.RandomSleep()
	}

	certRes, err := client.Certificate.Obtain(ctx, request)
	if err != nil {
		return fmt.Errorf("could not obtain the certificate for %q: %w", certID, err)
	}

	certRes.ID = certID

	options := newSaveOptions(p.certConfig)

	err = p.certsStorage.Save(
		&storage.Certificate{
			Resource: certRes,
			Origin:   storage.OriginConfiguration,
		},
		options,
	)
	if err != nil {
		return fmt.Errorf("could not save the resource: %w", err)
	}

	return p.hookManager.Deploy(ctx, certRes, options)
}

func (p *renewProcessor) renewForCSR(ctx context.Context, certID string, changed bool) error {
	csr, err := storage.ReadCSRFile(p.certConfig.CSR)
	if err != nil {
		return fmt.Errorf("CSR: could not read file %q: %w", p.certConfig.CSR, err)
	}

	certificates, err := p.certsStorage.ReadCertificate(certID)
	if err != nil {
		return fmt.Errorf("CSR: error while reading the certificate for domains %q: %w",
			strings.Join(certcrypto.ExtractDomainsCSR(csr), ","), err)
	}

	cert := certificates[0]

	if cert.IsCA {
		return fmt.Errorf("CSR: certificate bundle for %q starts with a CA certificate", certID)
	}

	var replacesCertID string

	// If the domains are different, this must create a new certificate, then the renewal constraints must be skipped.
	if !changed && sameDomainsCertificate(cert, csr) {
		var ok bool

		ok, replacesCertID, err = p.shouldRenew(ctx, certID, cert)
		if err != nil {
			return fmt.Errorf("CSR: %w", err)
		}

		if !ok {
			return nil
		}
	} else {
		log.Info("Changes detected in the certificate configuration.")
	}

	// This is just meant to be informal for the user.
	log.Info("Trying renewal.",
		log.CertNameAttr(certID),
		log.DurationAttr("time-remaining", cert.NotAfter.Sub(time.Now().UTC())),
	)

	request := newObtainForCSRRequest(p.certConfig, csr)

	if p.certConfig.PrivateKey != "" {
		request.PrivateKey, err = storage.ReadPrivateKeyFile(p.certConfig.PrivateKey)
		if err != nil {
			return fmt.Errorf("load private key: %w", err)
		}
	}

	if replacesCertID != "" {
		request.ReplacesCertID = replacesCertID
	}

	err = p.hookManager.PreForCSR(ctx, certID, request)
	if err != nil {
		return fmt.Errorf("CSR: pre-renew hook: %w", err)
	}

	defer func() { _ = p.hookManager.Post(ctx) }()

	client, err := p.lazyClient()
	if err != nil {
		return fmt.Errorf("CSR: set up client: %w", err)
	}

	certRes, err := client.Certificate.ObtainForCSR(ctx, request)
	if err != nil {
		return fmt.Errorf("CSR: could not obtain the certificate: %w", err)
	}

	certRes.ID = certID

	options := newSaveOptions(p.certConfig)

	// Force to disable PEM with CSR because we don't have the private key.
	options.PEM = false

	err = p.certsStorage.Save(
		&storage.Certificate{
			Resource: certRes,
			Origin:   storage.OriginConfiguration,
		},
		options,
	)
	if err != nil {
		return fmt.Errorf("CSR: could not save the resource: %w", err)
	}

	return p.hookManager.Deploy(ctx, certRes, options)
}

// shouldRenew checks if the certificate must be renewed,
// and returns the ARI CertID of the certificate to replace (if ARI is enabled).
func (p *renewProcessor) shouldRenew(ctx context.Context, certID string, cert *x509.Certificate) (bool, string, error) {
	if p.force {
		log.Info("Forced renewal.", log.CertNameAttr(certID))

		replacesCertID, err := p.getReplacesCertID(certID, cert)
		if err != nil {
			return false, "", err
		}

		return true, replacesCertID, nil
	}

	ariRenewalTime, replacesCertID, err := p.getARIInfo(ctx, certID, cert)
	if err != nil {
		return false, "", err
	}

	if ariRenewalTime == nil && !p.renewClock.IsInRenewalPeriod(cert, certID, p.certConfig.Renew.Days) {
		return false, "", nil
	}

	return true, replacesCertID, nil
}

func (p *renewProcessor) getARIInfo(ctx context.Context, certID string, cert *x509.Certificate) (*time.Time, string, error) {
	if p.isARIDisabled() {
		return nil, "", nil
	}

	client, err := p.lazyClient()
	if err != nil {
		return nil, "", fmt.Errorf("set up client: %w", err)
	}

	ariRenewalTime := getARIRenewalTime(ctx, p.certConfig.Renew.ARI.WaitToRenewDuration, cert, certID, client)
	if ariRenewalTime != nil {
		clock.ARISleep(certID, ariRenewalTime)
	}

	replacesCertID, err := p.getReplacesCertID(certID, cert)
	if err != nil {
		return nil, "", err
	}

	return ariRenewalTime, replacesCertID, nil
}

func (p *renewProcessor) getReplacesCertID(certID string, cert *x509.Certificate) (string, error) {
	if p.isARIDisabled() {
		return "", nil
	}

	replacesCertID, err := api.MakeARICertID(cert)
	if err != nil {
		return "", fmt.Errorf("error while constructing the ARI CertID for domain %q: %w", certID, err)
	}

	return replacesCertID, nil
}

func (p *renewProcessor) isARIDisabled() bool {
	// renewConfig and renewConfig.ARI cannot be nil: they are always defined in the default.
	return p.certConfig.Renew == nil || p.certConfig.Renew.ARI == nil || p.certConfig.Renew.ARI.Disable
}

// getARIRenewalTime checks if the certificate needs to be renewed using the renewalInfo endpoint.
func getARIRenewalTime(ctx context.Context, willingToSleep time.Duration, cert *x509.Certificate, certID string, client *lego.Client) *time.Time {
	renewalInfo, err := client.Certificate.GetRenewalInfo(ctx, cert)
	if err != nil {
		if errors.Is(err, api.ErrNoARI) {
			log.Warn("The server does not advertise a renewal info endpoint.",
				log.CertNameAttr(certID),
				log.ErrorAttr(err),
			)

			return nil
		}

		log.Warn("Calling renewal info endpoint",
			log.CertNameAttr(certID),
			log.ErrorAttr(err),
		)

		return nil
	}

	now := time.Now().UTC()

	renewalTime := renewalInfo.ShouldRenewAt(now, willingToSleep)
	if renewalTime == nil {
		log.Info("RenewalInfo endpoint indicates that renewal is not needed.", log.CertNameAttr(certID))
		return nil
	}

	log.Info("RenewalInfo endpoint indicates that renewal is needed.", log.CertNameAttr(certID))

	if renewalInfo.ExplanationURL != "" {
		log.Info("RenewalInfo endpoint provided an explanation.",
			log.CertNameAttr(certID),
			slog.String("explanationURL", renewalInfo.ExplanationURL),
		)
	}

	return renewalTime
}

func sameDomainsCertificate(cert *x509.Certificate, csr *x509.CertificateRequest) bool {
	return sameDomains(certcrypto.ExtractDomains(cert), certcrypto.ExtractDomainsCSR(csr))
}

func sameDomains(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	aClone := slices.Clone(a)
	sort.Strings(aClone)

	bClone := slices.Clone(b)
	sort.Strings(bClone)

	return slices.Equal(aClone, bClone)
}

func hasChanged(resource *storage.Certificate, cfg *configuration.Certificate) bool {
	return resource.Profile != cfg.Profile
}
