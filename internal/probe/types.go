package probe

import (
	"context"
	"crypto/x509"
	"net/netip"
	"time"
)

const (
	OK     = "ok"
	Fail   = "fail"
	Notice = "notice"
	Skip   = "skip"
)

// Stage contains only stable codes. Messages derived from the network may contain secrets.
type Stage struct {
	State string `json:"state"`
	Code  string `json:"code,omitempty"`
	MS    int64  `json:"ms,omitempty"`
	HTTP  int    `json:"http,omitempty"`
}

type Result struct {
	Name string `json:"name"` // direct, env, git, claude or system
	DNS  Stage  `json:"dns"`
	// For SOCKS only: DNS is still the proxy endpoint's resolution.
	DNSMode   string `json:"dnsMode,omitempty"`
	TargetDNS *Stage `json:"targetDNS,omitempty"`
	TCP       Stage  `json:"tcp"`
	Proxy     Stage  `json:"proxy"`
	TLS       Stage  `json:"tls"`
	HTTP      Stage  `json:"http"`
	WS        Stage  `json:"ws"`
	IPv4      string `json:"ipv4,omitempty"`
	IPv6      string `json:"ipv6,omitempty"`
	Loopback  bool   `json:"loopback,omitempty"`
	Bypassed  bool   `json:"bypassed,omitempty"`
	// Only used locally, in memory, to correlate the sampled TCP table.
	Peers []netip.AddrPort `json:"-"`
}

func (r Result) Reached() bool {
	return r.HTTP.HTTP >= 200 && r.HTTP.HTTP <= 599 && r.HTTP.HTTP != 407 && r.HTTP.State != Fail
}

func (r Result) Stages() []Stage {
	stages := []Stage{r.DNS}
	if r.TargetDNS != nil {
		stages = append(stages, *r.TargetDNS)
	}
	return append(stages, r.TCP, r.Proxy, r.TLS, r.HTTP, r.WS)
}

type Resolver interface {
	LookupNetIP(context.Context, string, string) ([]netip.Addr, error)
}

type Client struct {
	Timeout  time.Duration
	Resolver Resolver
	Roots    *x509.CertPool // nil = system trust store
}

type Route struct {
	Name string
	// Proxy never appears in serialized routes. It may contain credentials.
	Proxy    string `json:"-"`
	Bypassed bool
}
