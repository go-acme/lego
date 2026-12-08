package pdns

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/go-acme/lego/v5/log"
)

const suffixSeparator = "_"

type envNames struct {
	suffix string

	host    string
	key     string
	server  string
	version string
}

func (e *envNames) Host() string {
	if e.host == "" {
		return EnvAPIURL + suffixSeparator + e.suffix
	}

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

func (e *envNames) Set(baseName, effectiveName string) {
	switch baseName {
	case EnvAPIURL:
		e.host = effectiveName
	case EnvAPIKey:
		e.key = effectiveName
	case EnvServerName:
		e.server = effectiveName
	case EnvAPIVersion:
		e.version = effectiveName
	}
}

func parseEnvMapping(environ []string) (map[string]*envNames, error) {
	envs := []string{
		EnvAPIURL,
		EnvAPIKey,
		EnvServerName,
		EnvAPIVersion,
	}

	mapping := map[string]*envNames{}

	for _, s := range environ {
		for _, envName := range envs {
			prefix := envName + suffixSeparator

			if !strings.HasPrefix(s, prefix) {
				continue
			}

			effectiveName, _, found := strings.Cut(s, "=")
			if !found {
				continue
			}

			// The "_FILE" variant is resolved by env.GetOrFile from the base name.
			baseName := strings.TrimSuffix(effectiveName, "_FILE")

			suffix, ok := strings.CutPrefix(baseName, prefix)
			if !ok {
				continue
			}

			name := normalizeName(suffix)

			if name == "" {
				continue
			}

			if _, ok := mapping[name]; !ok {
				mapping[name] = newEnvNames(suffix)
			}

			names := mapping[name]

			if names.suffix != suffix {
				return nil, fmt.Errorf(
					"environment variable names inconsistency: the suffixes %q and %q produce the same name %q",
					names.suffix, suffix, name,
				)
			}

			names.Set(envName, baseName)
		}
	}

	return mapping, nil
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
