package internal

import (
	"context"
	"errors"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/miekg/dns"
)

type Options struct {
	RecursiveNameservers []string
	Timeout              time.Duration
	TCPOnly              bool
	NetworkStack         challenge.NetworkStack
}

func NewOptions() *Options {
	tcpOnly, _ := strconv.ParseBool(os.Getenv("LEGO_EXPERIMENTAL_DNS_TCP_ONLY"))

	return &Options{TCPOnly: tcpOnly}
}

type Client struct {
	recursiveNameservers []string

	// authoritativeNSPort used by authoritative NS.
	// For testing purposes only.
	authoritativeNSPort string

	tcpClient *dns.Client
	udpClient *dns.Client
	tcpOnly   bool

	fqdnSoaCache   map[string]*soaCacheEntry
	muFqdnSoaCache sync.Mutex
}

func NewClient(opts *Options) *Client {
	if opts == nil {
		opts = NewOptions()
	}

	if len(opts.RecursiveNameservers) == 0 {
		opts.RecursiveNameservers = getNameservers(DefaultResolvConf, opts.NetworkStack)
	}

	if opts.Timeout == 0 {
		opts.Timeout = dnsTimeout
	}

	return &Client{
		recursiveNameservers: parseNameservers(opts.RecursiveNameservers),
		authoritativeNSPort:  "53",
		tcpClient: &dns.Client{
			Net:     opts.NetworkStack.Network("tcp"),
			Timeout: opts.Timeout,
		},
		udpClient: &dns.Client{
			Net:     opts.NetworkStack.Network("udp"),
			Timeout: opts.Timeout,
		},
		tcpOnly:        opts.TCPOnly,
		fqdnSoaCache:   map[string]*soaCacheEntry{},
		muFqdnSoaCache: sync.Mutex{},
	}
}

func (c *Client) SendQuery(ctx context.Context, fqdn string, rtype uint16, recursive bool) (*dns.Msg, error) {
	return c.SendQueryCustom(ctx, fqdn, rtype, c.recursiveNameservers, recursive)
}

func (c *Client) SendQueryCustom(ctx context.Context, fqdn string, rtype uint16, nameservers []string, recursive bool) (*dns.Msg, error) {
	m := createDNSMsg(fqdn, rtype, recursive)

	if len(nameservers) == 0 {
		return nil, &DNSError{Message: "empty list of nameservers"}
	}

	var (
		last     *dns.Msg
		fallback *dns.Msg
		errAll   error
	)

	for _, ns := range nameservers {
		r, err := c.exchange(ctx, m, ns)
		if err != nil {
			errAll = errors.Join(errAll, err)
			continue
		}

		last = r

		if r.Rcode != dns.RcodeSuccess && r.Rcode != dns.RcodeNameError {
			// REFUSED, SERVFAIL, etc. must not override a valid response from another nameserver.
			continue
		}

		if len(r.Answer) > 0 {
			return r, nil
		}

		if fallback == nil {
			fallback = r
		}
	}

	if fallback != nil {
		return fallback, nil
	}

	if last != nil {
		return last, nil
	}

	return nil, errAll
}

func (c *Client) exchange(ctx context.Context, m *dns.Msg, ns string) (*dns.Msg, error) {
	if c.tcpOnly {
		r, _, err := c.tcpClient.ExchangeContext(ctx, m, ns)
		if err != nil {
			return r, &DNSError{Message: "DNS call error", MsgIn: m, NS: ns, Err: err}
		}

		return r, nil
	}

	r, _, err := c.udpClient.ExchangeContext(ctx, m, ns)

	if r != nil && r.Truncated {
		// If the TCP request succeeds, the "err" will reset to nil
		r, _, err = c.tcpClient.ExchangeContext(ctx, m, ns)
	}

	if err != nil {
		return r, &DNSError{Message: "DNS call error", MsgIn: m, NS: ns, Err: err}
	}

	return r, nil
}

func createDNSMsg(fqdn string, rtype uint16, recursive bool) *dns.Msg {
	m := new(dns.Msg)
	m.SetQuestion(fqdn, rtype)
	m.SetEdns0(4096, false)

	if !recursive {
		m.RecursionDesired = false
	}

	return m
}
