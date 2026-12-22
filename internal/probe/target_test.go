package probe

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOrigin(t *testing.T) {
	for _, tc := range []struct{ input, origin string }{
		{"github.com", "https://github.com"}, {"example.test/path?next=https://other.example", "https://example.test"}, {"  https://EXAMPLE.COM.:443/a?x=1#info  ", "https://example.com"},
		{"http://localhost:3000/", "http://localhost:3000"}, {"[::1]:8080", "https://[::1]:8080"}, {"::1", "https://[::1]"},
		{"例子.测试", "https://xn--fsqu00a.xn--0zwm56d"},
	} {
		u, e := ParseTarget(tc.input)
		if e != nil || u.Origin() != tc.origin {
			t.Errorf("%q %+v %v", tc.input, u, e)
		}
	}
	for _, raw := range []string{"", "ssh://host", "https://test:secret@host", "domain:+1", "https://::1", "example.org:", "a b", "x\n.net", "[host]", "a..b", "a:65536", "-a", "1.1.1.256", "001.2.3.4", "https://[fe80::1%25eth0]", "https://a\\b", "https://a:0"} {
		if u, e := ParseTarget(raw); e == nil {
			t.Errorf("accepted %q: %+v", raw, u)
		}
	}
}
func TestWSPath(t *testing.T) {
	for _, s := range []string{"//remote", "https://remote/path", "/?token=fake", "/../path", "/a#b", "/%0a", "not-a-path"} {
		if CheckWSPath(s) == nil {
			t.Fatal("accepted bad path")
		}
	}
}
func TestProxyNeverSerializes(t *testing.T) {
	route := Route{Name: "env", Proxy: "https://user:secret@server.example:3040"}
	t1, p, e := ProxyEndpoint(route.Proxy)
	if e != nil || t1.Authority() != "server.example:3040" || p != "https" {
		t.Fatal(t1, p, e)
	}
	b, _ := json.Marshal(route)
	if strings.Contains(string(b), "secret") || strings.Contains(string(b), "server") {
		t.Fatal(string(b))
	}
}
