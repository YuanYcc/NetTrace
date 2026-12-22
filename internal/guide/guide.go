// Package guide defines a small optional knowledge service boundary.
// Desktop and CLI construct Local only. No server is configured by this package.
package guide

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"nettrace/internal/adapter"
	"nettrace/internal/probe"
)

const Schema = "nettrace.guides/v1"
const Path = "/v1/guides/lookup"
const maxResponse = 128 << 10

var (
	ErrInvalid     = errors.New("攻略查询格式无效")
	ErrConsent     = errors.New("未授权本次在线攻略查询")
	ErrUnavailable = errors.New("在线攻略暂不可用，已保留本地内容")
	identifier     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,47}$`)
)

type Query struct {
	Site  string `json:"site,omitempty"`
	App   string `json:"app,omitempty"`
	Topic string `json:"topic,omitempty"`
}
type Article struct {
	ID      string   `json:"id"`
	Topic   string   `json:"topic"`
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Steps   []string `json:"steps"`
	Tags    []string `json:"tags"`
	Apps    []string `json:"apps,omitempty"`
	Sites   []string `json:"sites,omitempty"`
}

type Provider interface {
	Lookup(context.Context, Query) ([]Article, error)
}

//go:embed articles.json
var content []byte

type Local struct{}

func siteValid(site string) bool {
	t, e := probe.ParseTarget(site)
	return e == nil && t.Host == site && len(site) < 254
}

func validQuery(q Query) bool {
	if q.App != "" {
		if _, ok := adapter.Find(q.App); !ok {
			return false
		}
	}
	if q.Site != "" && !siteValid(q.Site) {
		return false
	}
	return q.Topic == "" || member(q.Topic, "app", "proxy", "tls", "ws", "wsl", "dns", "tcp", "http")
}

func member(s string, options ...string) bool { return slices.Contains(options, s) }

func (Local) Lookup(_ context.Context, q Query) ([]Article, error) {
	if !validQuery(q) {
		return nil, ErrInvalid
	}
	var all []Article
	if json.Unmarshal(content, &all) != nil {
		return nil, ErrInvalid
	}
	out := make([]Article, 0, len(all))
	for _, a := range all {
		if q.Topic != "" && q.Topic != a.Topic {
			continue
		}
		if q.App != "" && len(a.Apps) > 0 && !slices.Contains(a.Apps, q.App) {
			continue
		}
		if q.Site != "" && len(a.Sites) > 0 && !slices.ContainsFunc(a.Sites, func(s string) bool { return s == q.Site || strings.HasSuffix(q.Site, "."+s) }) {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}

type Remote struct {
	endpoint string
	client   *http.Client
	// The caller must confirm the exact query for each transfer, including any site.
	confirm func(Query) bool
}

// NewRemote is an integration point for a future release. base is an HTTPS origin.
// Callers cannot supply a custom path, credentials, query, user-specific headers or cookies.
func NewRemote(base string, confirm func(Query) bool) (*Remote, error) {
	u, e := url.Parse(base)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || (u.Path != "" && u.Path != "/") || u.Fragment != "" || u.RawQuery != "" || u.ForceQuery {
		return nil, ErrInvalid
	}
	t, e := probe.ParseTarget(base)
	if e != nil {
		return nil, ErrInvalid
	}
	return &Remote{
		endpoint: t.Origin() + Path, confirm: confirm,
		client: &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

func safeText(s string, limit int) bool {
	return len(s) > 0 && len(s) <= limit && !strings.ContainsAny(s, "<>") && strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0
}
func validArticle(a Article) bool {
	if !identifier.MatchString(a.ID) || a.Topic == "" || !validQuery(Query{Topic: a.Topic}) || !safeText(a.Title, 180) || !safeText(a.Summary, 640) || len(a.Steps) < 1 || len(a.Steps) > 12 || len(a.Tags) > 10 || len(a.Sites) > 10 || len(a.Apps) > 8 {
		return false
	}
	for _, s := range a.Steps {
		if !safeText(s, 900) {
			return false
		}
	}
	for _, s := range a.Tags {
		if !safeText(s, 80) {
			return false
		}
	}
	for _, s := range a.Sites {
		if !siteValid(s) {
			return false
		}
	}
	for _, s := range a.Apps {
		if _, ok := adapter.Find(s); !ok {
			return false
		}
	}
	return true
}

type request struct {
	Schema string `json:"schema"`
	Locale string `json:"locale"`
	Query
}
type response struct {
	Schema   string    `json:"schema"`
	Articles []Article `json:"articles"`
}

func (r *Remote) Lookup(ctx context.Context, q Query) ([]Article, error) {
	if !validQuery(q) {
		return nil, ErrInvalid
	}
	if q.Site != "" {
		if _, err := netip.ParseAddr(q.Site); err == nil || !strings.Contains(q.Site, ".") || strings.HasSuffix(q.Site, ".local") || strings.HasSuffix(q.Site, ".localhost") || strings.HasSuffix(q.Site, ".internal") {
			return nil, ErrInvalid
		}
	}
	if r == nil || r.client == nil || r.confirm == nil || !r.confirm(q) {
		return nil, ErrConsent
	}
	body, _ := json.Marshal(request{Schema: Schema, Locale: "zh-CN", Query: q})
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, r.endpoint, bytes.NewReader(body))
	if e != nil {
		return nil, ErrInvalid
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	res, e := r.client.Do(req)
	if e != nil {
		return nil, ErrUnavailable
	}
	defer res.Body.Close()
	mime, _, _ := strings.Cut(res.Header.Get("Content-Type"), ";")
	if res.StatusCode != http.StatusOK || !strings.EqualFold(strings.TrimSpace(mime), "application/json") {
		return nil, ErrUnavailable
	}
	raw, e := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if e != nil || len(raw) > maxResponse {
		return nil, ErrUnavailable
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var parsed response
	if dec.Decode(&parsed) != nil || dec.Decode(new(any)) != io.EOF || parsed.Schema != Schema || parsed.Articles == nil || len(parsed.Articles) > 12 {
		return nil, ErrUnavailable
	}
	seen := map[string]bool{}
	for _, a := range parsed.Articles {
		if !validArticle(a) || seen[a.ID] {
			return nil, ErrUnavailable
		}
		seen[a.ID] = true
	}
	return parsed.Articles, nil
}

// Library never replaces local guidance if an optional lookup fails.
type Library struct{ Online Provider }

func (s Library) Lookup(ctx context.Context, q Query) ([]Article, error) {
	items, err := (Local{}).Lookup(ctx, q)
	if err != nil || s.Online == nil {
		return items, err
	}
	extra, err := s.Online.Lookup(ctx, q)
	if err != nil {
		return items, err
	}
	ids := map[string]bool{}
	for _, a := range items {
		ids[a.ID] = true
	}
	for _, a := range extra {
		if !ids[a.ID] {
			items = append(items, a)
			ids[a.ID] = true
		}
	}
	return items, nil
}
