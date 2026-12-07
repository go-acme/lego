package pdns

import (
	"strings"
	"unicode"

	"github.com/go-acme/lego/v5/log"
)

type envNames struct {
	suffix string

	host    string
	key     string
	server  string
	version string
}

func (e *envNames) Host() string {
	return e.host
}

func (e *envNames) Key() string {
	if e.key == "" {
		log.Warnf(log.LazySprintf("pdns: env '%[1]s_%s' is missing, falling back to %[1]s", EnvAPIKey, e.suffix))

		return EnvAPIKey
	}

	return e.key
}

func (e *envNames) Server() string {
	if e.server == "" {
		log.Debugf(log.LazySprintf("pdns: env '%[1]s_%s' is missing, falling back to %[1]s", EnvServerName, e.suffix))

		e.server = EnvServerName
	}

	return e.server
}

func (e *envNames) Version() string {
	if e.version == "" {
		log.Debugf(log.LazySprintf("pdns: env '%[1]s_%s' is missing, falling back to %[1]s", EnvAPIVersion, e.suffix))

		e.version = EnvAPIVersion
	}

	return e.version
}

func newEnvNames(suffix string) *envNames {
	return &envNames{suffix: suffix}
}

func (e *envNames) Set(prefix, envName string) {
	switch prefix {
	case EnvAPIURL + "_":
		e.host = envName
	case EnvAPIKey + "_":
		e.key = envName
	case EnvServerName + "_":
		e.server = envName
	case EnvAPIVersion + "_":
		e.version = envName
	}
}

func parseEnvMapping(environ []string) map[string]*envNames {
	prefixes := []string{
		EnvAPIURL + "_",
		EnvAPIKey + "_",
		EnvServerName + "_",
		EnvAPIVersion + "_",
	}

	mapping := map[string]*envNames{}

	for _, s := range environ {
		for _, prefix := range prefixes {
			if !strings.HasPrefix(s, prefix) {
				continue
			}

			envName, _, found := strings.Cut(s, "=")
			if !found {
				continue
			}

			suffix := strings.TrimPrefix(envName, prefix)

			name := normalizeName(suffix)

			if name == "" {
				continue
			}

			if _, ok := mapping[name]; !ok {
				mapping[name] = newEnvNames(suffix)
			}

			names := mapping[name]
			names.Set(prefix, envName)
		}
	}

	return mapping
}

func normalizeName(suffix string) string {
	return strings.ToLower(
		strings.Join(
			strings.FieldsFunc(suffix, func(r rune) bool {
				return !unicode.IsLetter(r) && !unicode.IsNumber(r)
			}),
			""),
	)
}
