package validation

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nettrace/internal/adapter"
	"nettrace/internal/engine"
	"nettrace/internal/model"
	"nettrace/internal/probe"
)

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type authority struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

func issue(t testing.TB, parent *authority, ca bool, host string, expired bool) authority {
	t.Helper()
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(t, e)
	serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	must(t, e)
	cert := &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: host},
		NotBefore: time.Now().Add(-time.Hour * 24 * 2), NotAfter: time.Now().Add(24 * time.Hour),
		BasicConstraintsValid: true, IsCA: ca, KeyUsage: x509.KeyUsageDigitalSignature,
	}
	if expired {
		cert.NotAfter = time.Now().Add(-time.Hour)
	}
	if ca {
		cert.KeyUsage |= x509.KeyUsageCertSign
	} else {
		cert.DNSNames = []string{host}
		cert.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
		if host == "local.test" {
			cert.IPAddresses = []net.IP{net.IPv4(127, 0, 0, 1)}
		}
	}
	if parent == nil {
		parent = &authority{cert, key}
	}
	raw, e := x509.CreateCertificate(rand.Reader, cert, parent.cert, &key.PublicKey, parent.key)
	must(t, e)
	x, e := x509.ParseCertificate(raw)
	must(t, e)
	return authority{x, key}
}

type lab struct {
	root   authority
	roots  *x509.CertPool
	caPath string
	cert   atomic.Pointer[tls.Certificate]
}

func setup(t *testing.T) *lab {
	t.Helper()
	l := &lab{root: issue(t, nil, true, "NetTrace temporary test CA", false), roots: x509.NewCertPool(), caPath: filepath.Join(t.TempDir(), "root.pem")}
	l.roots.AddCert(l.root.cert)
	must(t, os.WriteFile(l.caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: l.root.cert.Raw}), 0600))
	l.cert.Store(l.chain(t, "local.test", false))
	return l
}

func (l *lab) chain(t testing.TB, name string, expired bool) *tls.Certificate {
	middle := issue(t, &l.root, true, "Temporary intermediate", expired)
	leaf := issue(t, &middle, false, name, false)
	return &tls.Certificate{Certificate: [][]byte{leaf.cert.Raw, middle.cert.Raw}, PrivateKey: leaf.key}
}

func (l *lab) serve(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	if h == nil {
		h = func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "ok") }
	}
	server := httptest.NewUnstartedServer(h)
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.TLS = &tls.Config{GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return l.cert.Load(), nil }, MinVersion: tls.VersionTLS12}
	// Use tls.NewListener directly so a test may swap the served chain without changing ports.
	server.Listener = tls.NewListener(server.Listener, server.TLS)
	server.Start()
	t.Cleanup(server.Close)
	return strings.Replace(server.URL, "http://", "https://", 1)
}

func httpServer(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	s := httptest.NewUnstartedServer(h)
	s.Config.ErrorLog = log.New(io.Discard, "", 0)
	s.Start()
	t.Cleanup(s.Close)
	return s.URL
}

// Only forwards to the single fixed loopback fixture. No user-specified destination.
func tunnel(t *testing.T, origin string, status int) string {
	t.Helper()
	ep, err := probe.ParseTarget(origin)
	must(t, err)
	if !netip.MustParseAddr(ep.Host).IsLoopback() {
		t.Fatal("test proxy must only use loopback")
	}
	return httpServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "CONNECT" || r.Host != ep.Authority() || r.Header.Get("Proxy-Authorization") != "" {
			w.WriteHeader(400)
			return
		}
		if status != 200 {
			w.WriteHeader(status)
			return
		}
		remote, e := net.DialTimeout("tcp", ep.Authority(), time.Second)
		if e != nil {
			w.WriteHeader(502)
			return
		}
		defer remote.Close()
		conn, rw, e := w.(http.Hijacker).Hijack()
		if e != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(5 * time.Second))
		remote.SetDeadline(time.Now().Add(5 * time.Second))
		fmt.Fprint(rw, "HTTP/1.1 200 Connection Established\r\n\r\n")
		rw.Flush()
		go io.Copy(remote, conn)
		io.Copy(conn, remote)
	})
}

type resolver struct {
	ips []netip.Addr
	err error
}

func (r resolver) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	return r.ips, r.err
}

func job(t *testing.T, origin, ws string) model.Job {
	t.Helper()
	j, e := (model.Request{App: "custom", Target: origin, Timeout: 3, WSPath: ws}).Validate()
	must(t, e)
	return j
}

func run(j model.Job, l *lab, cfg adapter.Snapshot, kind string, res probe.Resolver) model.Environment {
	return engine.RunRoutes(context.Background(), j, kind, cfg, probe.Client{Timeout: 3 * time.Second, Roots: l.roots, Resolver: res})
}

func check(t *testing.T, code string, environments ...model.Environment) {
	t.Helper()
	findings := engine.Analyze(model.Report{Environments: environments})
	if len(findings) == 0 || findings[0].Code != code || len(findings[0].Steps) == 0 {
		t.Fatalf("want primary %s, got %+v for %+v", code, findings, environments)
	}
}

func proxyConfig(raw string) adapter.Snapshot {
	return adapter.Snapshot{Candidates: []probe.Route{{Name: "env", Proxy: raw}}}
}

func unused(t *testing.T) string {
	t.Helper()
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	must(t, e)
	addr := ln.Addr().String()
	must(t, ln.Close())
	return "http://" + addr
}
