package configuration

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func nodesTestConfig() *Configuration {
	return &Configuration{
		Servers: map[string]*Server{
			"srv": {URL: "https://example.com/dir"},
		},
		Accounts: map[string]*Account{
			"acc1": {ID: "acc1", Server: "srv", Email: "acc1@example.com"},
			"acc2": {ID: "acc2", Server: "srv", Email: "acc2@example.com"},
		},
		Challenges: map[string]*Challenge{
			"chlg1": {ID: "chlg1", HTTP: &HTTPChallenge{Webroot: "/tmp/www"}},
			"chlg2": {ID: "chlg2", DNS: &DNSChallenge{Provider: "manual"}},
		},
		Certificates: map[string]*Certificate{
			"cert1": {ID: "cert1", Account: "acc1", Challenge: "chlg1", Domains: []string{"one.example.com"}},
			"cert2": {ID: "cert2", Account: "acc1", Challenge: "chlg1", Domains: []string{"two.example.com"}},
			"cert3": {ID: "cert3", Account: "acc1", Challenge: "chlg2", Domains: []string{"three.example.com"}},
			"cert4": {ID: "cert4", Account: "acc2", Challenge: "chlg2", Domains: []string{"four.example.com"}},
		},
	}
}

func TestLookupCertificates(t *testing.T) {
	testCases := []struct {
		desc    string
		certIDs []string
	}{
		{desc: "no_ids"},
		{desc: "unknown_ids", certIDs: []string{"unknown"}},
		{desc: "grouped_by_account", certIDs: []string{"cert1", "cert4", "cert2", "unknown"}},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			nodes := LookupCertificates(nodesTestConfig(), test.certIDs)

			// The order of the accounts is not deterministic.
			slices.SortFunc(nodes, func(a, b *AccountNode[*Certificate]) int {
				return strings.Compare(a.ID, b.ID)
			})

			if nodes == nil {
				nodes = []*AccountNode[*Certificate]{}
			}

			assertYAMLFile(t, filepath.Join("testdata", "lookup_certificates", test.desc+".yml"), nodes)
		})
	}
}

func TestLookupChallenges(t *testing.T) {
	testCases := []struct {
		desc   string
		filter *Filter
	}{
		{desc: "nil_filter"},
		{desc: "empty_filter", filter: &Filter{}},
		{desc: "filter_by_certificate", filter: &Filter{CertificateIDs: []string{"cert2", "cert4"}}},
		{desc: "filter_by_account", filter: &Filter{AccountIDs: []string{"acc1"}}},
		{desc: "filter_by_account_and_certificate", filter: &Filter{AccountIDs: []string{"acc2"}, CertificateIDs: []string{"cert1", "cert4"}}},
		{desc: "no_match", filter: &Filter{AccountIDs: []string{"acc2"}, CertificateIDs: []string{"cert1"}}},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			nodes := LookupChallenges(nodesTestConfig(), test.filter)

			// The order of the accounts, challenges, and certificates is not deterministic.
			slices.SortFunc(nodes, func(a, b *AccountNode[*ChallengeNode]) int {
				return strings.Compare(a.ID, b.ID)
			})

			for _, node := range nodes {
				slices.SortFunc(node.Children, func(a, b *ChallengeNode) int {
					return strings.Compare(a.ID, b.ID)
				})

				for _, child := range node.Children {
					slices.SortFunc(child.Certificates, func(a, b *Certificate) int {
						return strings.Compare(a.ID, b.ID)
					})
				}
			}

			if nodes == nil {
				nodes = []*AccountNode[*ChallengeNode]{}
			}

			assertYAMLFile(t, filepath.Join("testdata", "lookup_challenges", test.desc+".yml"), nodes)
		})
	}
}

func assertYAMLFile(t *testing.T, filename string, actual any) {
	t.Helper()

	got, err := yaml.Marshal(actual)
	require.NoError(t, err)

	expected, err := os.ReadFile(filename)
	require.NoError(t, err)

	assert.YAMLEq(t, string(expected), string(got))
}
