package gransy

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/platform/env"
)

const (
	urlTypeSOAP = "soap"
	urlTypeREST = "rest"
)

const (
	ProviderCodeSubreg     = "subreg"
	ProviderCodeRegtons    = "regtons"
	ProviderCodeDemoreg    = "demoreg"
	ProviderCodeRegnames   = "regnames"
	ProviderCodeDomainMR   = "domainmr"
	ProviderCodeGHostingRS = "ghostingrs"
	ProviderCodeGHostingCZ = "ghostingcz"
	ProviderCodeStationCZ  = "stationcz"
	ProviderCodeTLDSAfrica = "tldsafrica"
)

type Config struct {
	// SOAP

	Login    string
	Password string

	// REST

	Token string

	// Common

	PropagationTimeout time.Duration
	PollingInterval    time.Duration
	TTL                int
	HTTPClient         *http.Client
}

// NewDNSProviderConfig return a DNSProvider instance configured for Gransy.
func NewDNSProviderConfig(config *Config, code string) (challenge.ProviderTimeout, error) {
	if config.Token != "" {
		bu, err := getBaseURL(code, urlTypeREST)
		if err != nil {
			return nil, err
		}

		return newRESTProviderConfig(config, bu)
	}

	bu, err := getBaseURL(code, urlTypeSOAP)
	if err != nil {
		return nil, err
	}

	return newSOAPProviderConfig(config, bu)
}

func LoadCredentials(config *Config, envTokenName, envLoginName, envPasswordName string) error {
	token := env.GetOrFile(envTokenName)
	login := env.GetOrFile(envLoginName)
	password := env.GetOrFile(envPasswordName)

	if token == "" && login == "" && password == "" {
		return fmt.Errorf("some credentials information are missing: %s or %s and %s", envTokenName, envLoginName, envPasswordName)
	}

	if token != "" && login != "" && password != "" {
		return fmt.Errorf("%s or %s and %s are mutually exclusive", envTokenName, envLoginName, envPasswordName)
	}

	if login != "" || password != "" {
		return LoadSOAPCredentials(config, envLoginName, envPasswordName)
	}

	return loadRESTCredentials(config, envTokenName)
}

func LoadSOAPCredentials(config *Config, envLoginName, envPasswordName string) error {
	values, err := env.Get(envLoginName, envPasswordName)
	if err != nil {
		return err
	}

	config.Login = values[envLoginName]
	config.Password = values[envPasswordName]

	return nil
}

func loadRESTCredentials(config *Config, envTokenName string) error {
	values, err := env.Get(envTokenName)
	if err != nil {
		return err
	}

	config.Token = values[envTokenName]

	return nil
}

func getBaseURL(code, urlType string) (string, error) {
	m := map[string]map[string]string{
		ProviderCodeSubreg: {
			urlTypeSOAP: "https://subreg.cz/soap/cmd.php",
			urlTypeREST: "https://api.subreg.cz",
		},
		ProviderCodeRegtons: {
			urlTypeSOAP: "https://regtons.com/soap/cmd.php",
			urlTypeREST: "https://api.regtons.com",
		},
		ProviderCodeDemoreg: {
			urlTypeSOAP: "https://demoreg.net/soap/cmd.php",
			urlTypeREST: "https://api.demoreg.net",
		},
		ProviderCodeRegnames: {
			urlTypeSOAP: "https://regnames.eu/soap/cmd.php",
		},
		ProviderCodeDomainMR: {
			urlTypeSOAP: "https://domain.mr/soap/cmd.php",
		},
		ProviderCodeGHostingRS: {
			urlTypeSOAP: "https://g-hosting.rs/soap/cmd.php",
		},
		ProviderCodeGHostingCZ: {
			urlTypeSOAP: "https://g-hosting.cz/soap/cmd.php",
		},
		ProviderCodeStationCZ: {
			urlTypeSOAP: "https://station.cz/soap/cmd.php",
		},
		ProviderCodeTLDSAfrica: {
			urlTypeSOAP: "https://tlds.africa/soap/cmd.php",
		},
	}

	mu, ok := m[code]
	if !ok {
		return "", fmt.Errorf("unknown provider code: %s", code)
	}

	u, ok := mu[urlType]
	if !ok {
		return "", fmt.Errorf("unknown provider url type: %s", urlType)
	}

	return u, nil
}
