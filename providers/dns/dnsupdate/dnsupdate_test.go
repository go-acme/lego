package dnsupdate

import (
	"bytes"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/internal/tester"
	"github.com/go-acme/lego/v5/internal/tester/dnsmock"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	fakeDomain     = "123456789.www.example.com"
	fakeKeyAuth    = "123d=="
	fakeValue      = "ADw2sEd82DUgXcQ9hNBZThJs7zVJkR5v9JeSbAb9mZY"
	fakeFqdn       = "_acme-challenge.123456789.www.example.com."
	fakeZone       = "example.com."
	fakeTTL        = 120
	fakeTsigKey    = "example.com."
	fakeTsigSecret = "IwBTJx9wrDp4Y1RyC3H0gA=="
)

const envDomain = envNamespace + "DOMAIN"

var envTest = tester.NewEnvTest(
	EnvTSIGFile,
	EnvTSIGKey,
	EnvTSIGSecret,
	EnvTSIGAlgorithm,
	EnvTSIGGSSRealm,
	EnvTSIGGSSUsername,
	EnvTSIGGSSPassword,
	EnvTSIGGSSKeytabFile,
	EnvNameserver,
	EnvDNSTimeout,
).WithDomain(envDomain)

func TestNewDNSProvider(t *testing.T) {
	testCases := []struct {
		desc     string
		envVars  map[string]string
		expected string
	}{
		{
			desc: "success",
			envVars: map[string]string{
				EnvNameserver: "example.com",
			},
		},
		{
			desc: "missing nameserver",
			envVars: map[string]string{
				EnvNameserver: "",
			},
			expected: "dnsupdate: some credentials information are missing: DNSUPDATE_NAMESERVER",
		},
		{
			desc: "invalid algorithm",
			envVars: map[string]string{
				EnvNameserver:    "example.com",
				EnvTSIGKey:       "",
				EnvTSIGSecret:    "",
				EnvTSIGAlgorithm: "foo",
			},
			expected: "dnsupdate: unsupported TSIG algorithm: foo.",
		},
		{
			desc: "valid TSIG file",
			envVars: map[string]string{
				EnvNameserver: "example.com",
				EnvTSIGFile:   "./internal/fixtures/sample.conf",
			},
		},
		{
			desc: "invalid TSIG file",
			envVars: map[string]string{
				EnvNameserver: "example.com",
				EnvTSIGFile:   "./internal/fixtures/invalid_key.conf",
			},
			expected: "dnsupdate: read TSIG file ./internal/fixtures/invalid_key.conf: invalid key line: key {",
		},
		{
			desc: "TSIG GSS: password and keytab are mutually exclusive",
			envVars: map[string]string{
				EnvNameserver:        "example.com",
				EnvTSIGAlgorithm:     "gss-tsig.",
				EnvTSIGGSSRealm:      "example.org",
				EnvTSIGGSSUsername:   "user",
				EnvTSIGGSSPassword:   "secret",
				EnvTSIGGSSKeytabFile: "/path/to/my.keytab",
			},
			expected: "dnsupdate: TSIG GSS: only one of the password and keytab paths can be set",
		},
		{
			desc: "TSIG GSS: success with password",
			envVars: map[string]string{
				EnvNameserver:      "example.com",
				EnvTSIGAlgorithm:   "gss-tsig.",
				EnvTSIGGSSRealm:    "example.org",
				EnvTSIGGSSUsername: "user",
				EnvTSIGGSSPassword: "secret",
			},
		},
		{
			desc: "TSIG GSS: success with keytab",
			envVars: map[string]string{
				EnvNameserver:        "example.com",
				EnvTSIGAlgorithm:     "gss-tsig.",
				EnvTSIGGSSRealm:      "example.org",
				EnvTSIGGSSUsername:   "user",
				EnvTSIGGSSKeytabFile: "/path/to/my.keytab",
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			defer envTest.RestoreEnv()

			envTest.ClearEnv()

			envTest.Apply(test.envVars)

			p, err := NewDNSProvider()

			if test.expected == "" {
				require.NoError(t, err)
				require.IsType(t, &DNSProvider{}, p)
				require.NotNil(t, p.(*DNSProvider).config)
			} else {
				require.EqualError(t, err, test.expected)
			}
		})
	}
}

func TestNewDNSProviderConfig(t *testing.T) {
	testCases := []struct {
		desc       string
		expected   string
		nameserver string

		tsigFile      string
		tsigAlgorithm string
		tsigKey       string
		tsigSecret    string

		tsigGSSRealm      string
		tsigGSSUsername   string
		tsigGSSPassword   string
		tsigGSSKeytabPath string
	}{
		{
			desc:       "success",
			nameserver: "example.com",
		},
		{
			desc:     "missing nameserver",
			expected: "dnsupdate: nameserver missing",
		},
		{
			desc:          "invalid algorithm",
			nameserver:    "example.com",
			tsigAlgorithm: "foo",
			expected:      "dnsupdate: unsupported TSIG algorithm: foo.",
		},
		{
			desc:       "valid TSIG file",
			nameserver: "example.com",
			tsigFile:   "./internal/fixtures/sample.conf",
		},
		{
			desc:       "invalid TSIG file",
			nameserver: "example.com",
			tsigFile:   "./internal/fixtures/invalid_key.conf",
			expected:   "dnsupdate: read TSIG file ./internal/fixtures/invalid_key.conf: invalid key line: key {",
		},
		{
			desc:              "TSIG GSS: password and keytab are mutually exclusive",
			nameserver:        "example.com",
			tsigAlgorithm:     "gss-tsig.",
			tsigGSSRealm:      "example.org",
			tsigGSSUsername:   "user",
			tsigGSSPassword:   "secret",
			tsigGSSKeytabPath: "/path/to/my.keytab",
			expected:          "dnsupdate: TSIG GSS: only one of the password and keytab paths can be set",
		},
		{
			desc:            "TSIG GSS: success with password",
			nameserver:      "example.com",
			tsigAlgorithm:   "gss-tsig.",
			tsigGSSRealm:    "example.org",
			tsigGSSUsername: "user",
			tsigGSSPassword: "secret",
		},
		{
			desc:              "TSIG GSS: success with keytab",
			nameserver:        "example.com",
			tsigAlgorithm:     "gss-tsig.",
			tsigGSSRealm:      "example.org",
			tsigGSSUsername:   "user",
			tsigGSSKeytabPath: "/path/to/my.keytab",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			config := NewDefaultConfig()
			config.Nameserver = test.nameserver

			config.TSIGFile = test.tsigFile
			config.TSIGAlgorithm = test.tsigAlgorithm
			config.TSIGKey = test.tsigKey
			config.TSIGSecret = test.tsigSecret

			config.TSIGGSSRealm = test.tsigGSSRealm
			config.TSIGGSSUsername = test.tsigGSSUsername
			config.TSIGGSSPassword = test.tsigGSSPassword
			config.TSIGGSSKeytabFile = test.tsigGSSKeytabPath

			p, err := NewDNSProviderConfig(config)

			if test.expected == "" {
				require.NoError(t, err)
				require.IsType(t, &DNSProvider{}, p)
				require.NotNil(t, p.(*DNSProvider).config)
			} else {
				require.EqualError(t, err, test.expected)
			}
		})
	}
}

func TestDNSProvider_Present_success(t *testing.T) {
	dns01.DefaultClient().ClearFqdnCache()

	defer envTest.RestoreEnv()

	envTest.ClearEnv()

	addr := dnsmock.NewServer().
		Query(fakeZone+" SOA", dnsmock.SOA("")).
		Update(fakeZone+" SOA", dnsmock.Noop).
		Build(t)

	config := NewDefaultConfig()
	config.Nameserver = addr.String()

	provider, err := NewDNSProviderConfig(config)
	require.NoError(t, err)

	err = provider.Present(t.Context(), fakeDomain, "", fakeKeyAuth)
	require.NoError(t, err)
}

func TestDNSProvider_Present_success_updatePacket_sequential(t *testing.T) {
	dns01.DefaultClient().ClearFqdnCache()

	defer envTest.RestoreEnv()

	envTest.ClearEnv()

	reqChan := make(chan *dns.Msg, 1)

	addr := dnsmock.NewServer().
		Query("_acme-challenge.123456789.www.example.com. SOA", dnsmock.SOA(fakeZone)).
		Update(fakeZone+" SOA", func(w dns.ResponseWriter, req *dns.Msg) {
			dnsmock.Noop(w, req)

			// Only talk back when it is not the SOA RR.
			reqChan <- req
		}).
		Build(t)

	config := NewDefaultConfig()
	config.Nameserver = addr.String()
	config.Sequential = true

	provider, err := NewDNSProviderConfig(config)
	require.NoError(t, err)

	require.IsType(t, &SequentialDNSProvider{}, provider)

	err = provider.Present(t.Context(), fakeDomain, "", fakeKeyAuth)
	require.NoError(t, err)

	select {
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for request")

	case rcvMsg := <-reqChan:
		txtRR := &dns.TXT{
			Hdr: dns.RR_Header{Name: fakeFqdn, Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: fakeTTL},
			Txt: []string{fakeValue},
		}

		m := new(dns.Msg).SetUpdate(fakeZone)

		m.RemoveRRset([]dns.RR{txtRR})
		m.Insert([]dns.RR{txtRR})

		expected, err := m.Pack()
		require.NoError(t, err, "error packing")

		rcvMsg.Id = m.Id

		actual, err := rcvMsg.Pack()
		require.NoError(t, err, "error packing")

		if !bytes.Equal(actual, expected) {
			tmp := new(dns.Msg)
			require.NoError(t, tmp.Unpack(actual))

			t.Errorf("Expected msg:\n%s", m)
			t.Errorf("Actual msg:\n%s", tmp)
		}
	}
}

func TestDNSProvider_Present_success_updatePacket(t *testing.T) {
	dns01.DefaultClient().ClearFqdnCache()

	defer envTest.RestoreEnv()

	envTest.ClearEnv()

	reqChan := make(chan *dns.Msg, 2)

	addr := dnsmock.NewServer().
		Query("_acme-challenge.123456789.www.example.com. SOA", dnsmock.SOA(fakeZone)).
		Update(fakeZone+" SOA", func(w dns.ResponseWriter, req *dns.Msg) {
			dnsmock.Noop(w, req)

			reqChan <- req
		}).
		Build(t)

	config := NewDefaultConfig()
	config.Nameserver = addr.String()

	provider, err := NewDNSProviderConfig(config)
	require.NoError(t, err)

	require.IsType(t, &DNSProvider{}, provider)

	// Two challenges sharing the same record name (ex: wildcard and base domain).
	keyAuths := []string{fakeKeyAuth, "456e=="}

	for _, keyAuth := range keyAuths {
		err = provider.Present(t.Context(), fakeDomain, "", keyAuth)
		require.NoError(t, err)
	}

	for _, keyAuth := range keyAuths {
		info := dns01.GetChallengeInfo(t.Context(), fakeDomain, keyAuth)

		select {
		case <-time.After(time.Second):
			t.Fatal("timeout waiting for request")

		case rcvMsg := <-reqChan:
			txtRR := &dns.TXT{
				Hdr: dns.RR_Header{Name: fakeFqdn, Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: fakeTTL},
				Txt: []string{info.Value},
			}

			m := new(dns.Msg).SetUpdate(fakeZone)
			m.Insert([]dns.RR{txtRR})

			expected, err := m.Pack()
			require.NoError(t, err, "error packing")

			rcvMsg.Id = m.Id

			actual, err := rcvMsg.Pack()
			require.NoError(t, err, "error packing")

			assert.Equal(t, expected, actual)
		}
	}
}

func TestDNSProvider_Present_error(t *testing.T) {
	dns01.DefaultClient().ClearFqdnCache()

	defer envTest.RestoreEnv()

	envTest.ClearEnv()

	addr := dnsmock.NewServer().
		Query(fakeZone+" SOA", dnsmock.Error(dns.RcodeNotZone)).
		Build(t)

	config := NewDefaultConfig()
	config.Nameserver = addr.String()

	provider, err := NewDNSProviderConfig(config)
	require.NoError(t, err)

	err = provider.Present(t.Context(), fakeDomain, "", fakeKeyAuth)
	require.Error(t, err)

	if !strings.Contains(err.Error(), "NOTZONE") {
		t.Errorf("Expected Present() to return an error with the 'NOTZONE' rcode string, but it did not: %v", err)
	}
}

func TestDNSProvider_Present_tsig_success(t *testing.T) {
	dns01.DefaultClient().ClearFqdnCache()

	defer envTest.RestoreEnv()

	envTest.ClearEnv()

	addr := dnsmock.NewServer().
		Query(fakeZone+" SOA", dnsmock.SOA("")).
		Update(fakeZone+" SOA", handleTSIG).
		Build(t, func(server *dns.Server) error {
			server.TsigSecret = map[string]string{fakeTsigKey: fakeTsigSecret}

			return nil
		})

	config := NewDefaultConfig()
	config.Nameserver = addr.String()
	config.TSIGKey = fakeTsigKey
	config.TSIGSecret = fakeTsigSecret

	provider, err := NewDNSProviderConfig(config)
	require.NoError(t, err)

	err = provider.Present(t.Context(), fakeDomain, "", fakeKeyAuth)
	require.NoError(t, err)
}

func TestDNSProvider_Present_tsig_error(t *testing.T) {
	dns01.DefaultClient().ClearFqdnCache()

	defer envTest.RestoreEnv()

	envTest.ClearEnv()

	addr := dnsmock.NewServer().
		Query(fakeZone+" SOA", dnsmock.SOA("")).
		Update(fakeZone+" SOA", handleTSIG).
		Build(t, func(server *dns.Server) error {
			server.TsigSecret = map[string]string{"example.org": fakeTsigSecret}

			return nil
		})

	config := NewDefaultConfig()
	config.Nameserver = addr.String()
	config.TSIGKey = fakeTsigKey
	config.TSIGSecret = fakeTsigSecret

	provider, err := NewDNSProviderConfig(config)
	require.NoError(t, err)

	err = provider.Present(t.Context(), fakeDomain, "", fakeKeyAuth)
	require.Error(t, err)

	require.EqualError(t, err,
		"dnsupdate: failed to insert: DNS update failed: "+
			"server "+addr.String()+" replied NOTZONE for INSERT _acme-challenge.123456789.www.example.com.")
}

func handleTSIG(w dns.ResponseWriter, req *dns.Msg) {
	m := new(dns.Msg)

	tsig := req.IsTsig()
	if tsig == nil {
		_ = w.WriteMsg(m.SetRcode(req, dns.RcodeRefused))
		return
	}

	err := w.TsigStatus()
	if err != nil {
		_ = w.WriteMsg(m.SetRcode(req, dns.RcodeNotZone))

		return
	}

	// Validated
	_ = w.WriteMsg(m.
		SetReply(req).
		SetTsig(tsig.Hdr.Name, tsig.Algorithm, tsig.Fudge, time.Now().Unix()),
	)
}

func TestProvider_findZone(t *testing.T) {
	prov, err := NewDNSProviderConfig(&Config{
		Nameserver: "example.com",
		Zones: []string{
			"example.com", "example.org", "foo.example.com",
		},
	})
	require.NoError(t, err)

	p := prov.(*DNSProvider)

	testCases := []struct {
		desc     string
		fqdn     string
		expected string
	}{
		{
			desc:     "exact match",
			fqdn:     "example.com.",
			expected: "example.com.",
		},
		{
			desc:     "subdomain match",
			fqdn:     "bar.example.com.",
			expected: "example.com.",
		},
		{
			desc:     "subdomain of subdomain match",
			fqdn:     "bar.foo.example.com.",
			expected: "foo.example.com.",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			zone, err := p.findZone(t.Context(), test.fqdn)
			require.NoError(t, err)

			assert.Equal(t, test.expected, zone)
		})
	}
}

func Test_parseNameserver(t *testing.T) {
	testCases := []struct {
		desc     string
		ns       string
		expected string
	}{
		{
			desc:     "domain",
			ns:       "example.com",
			expected: "example.com:53",
		},
		{
			desc:     "IPv4 without port",
			ns:       "127.0.0.1",
			expected: "127.0.0.1:53",
		},
		{
			desc:     "IPv4 with port",
			ns:       "127.0.0.1:53",
			expected: "127.0.0.1:53",
		},
		{
			desc:     "IPv6 without port",
			ns:       "::1",
			expected: "[::1]:53",
		},
		{
			desc:     "IPv6 with port",
			ns:       "[::1]:53",
			expected: "[::1]:53",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			actual, err := parseNameserver(test.ns)
			require.NoError(t, err)

			assert.Equal(t, test.expected, actual)
		})
	}
}

func TestName(t *testing.T) {
	fmt.Println(net.SplitHostPort("[[::1]]:53"))
}

func Test_parseNameserver_error(t *testing.T) {
	testCases := []struct {
		desc     string
		ns       string
		expected string
	}{
		{
			desc:     "wrong ipv6",
			ns:       "[::1]",
			expected: "[::1]",
		},
		{
			desc:     "invalid",
			ns:       "127.0.0.1::80",
			expected: "127.0.0.1::80",
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			actual, err := parseNameserver(test.ns)
			require.Error(t, err)

			assert.Equal(t, test.expected, actual)
		})
	}
}
