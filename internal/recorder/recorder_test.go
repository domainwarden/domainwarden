package recorder

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/domainwarden/domainwarden/internal/snapshot"
)

type fake struct {
	ns, hosts map[string][]string
	err       error
}

func (f fake) LookupNS(_ context.Context, name string) ([]*net.NS, error) {
	if f.err != nil {
		return nil, f.err
	}
	if len(f.ns[name]) == 0 {
		return nil, &net.DNSError{IsNotFound: true}
	}
	var out []*net.NS
	for _, h := range f.ns[name] {
		out = append(out, &net.NS{Host: h})
	}
	return out, nil
}

func (f fake) LookupHost(_ context.Context, name string) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	if len(f.hosts[name]) == 0 {
		return nil, &net.DNSError{IsNotFound: true}
	}
	return f.hosts[name], nil
}

// site answers every request, whatever the domain, with a fixed page.
func site(t *testing.T, status int, body string) *http.Client {
	t.Helper()
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/stellar.toml" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	c := s.Client()
	tr := c.Transport.(*http.Transport)
	tr.TLSClientConfig.InsecureSkipVerify = true // the test server is not really example.org
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, s.Listener.Addr().String())
	}
	return c
}

func take(t *testing.T, domain string, c *http.Client, rs ...Resolver) map[snapshot.Kind]snapshot.Record {
	t.Helper()
	return Recorder{Resolvers: rs, HTTP: c, Now: time.Now}.Take(context.Background(), domain).Records
}

func TestTakeJoinsResolvers(t *testing.T) {
	a := fake{ns: map[string][]string{"example.org": {"NS2.host.net.", "ns1.host.net."}}, hosts: map[string][]string{"app.example.org": {"192.0.2.2"}}}
	b := fake{ns: a.ns, hosts: map[string][]string{"app.example.org": {"192.0.2.1", "192.0.2.2"}}}
	got := take(t, "app.example.org", site(t, 200, "X=1"), a, b)

	if v := got[snapshot.NameServers].Values; !slices.Equal(v, []string{"ns1.host.net", "ns2.host.net"}) {
		t.Errorf("name servers = %v (should come from the parent domain)", v)
	}
	if v := got[snapshot.Addresses].Values; !slices.Equal(v, []string{"192.0.2.1", "192.0.2.2"}) {
		t.Errorf("addresses = %v", v)
	}
	if v := got[snapshot.StellarTOML].Values; len(v) != 1 || !strings.HasPrefix(v[0], "sha256:") {
		t.Errorf("stellar.toml = %v", v)
	}
}

func TestFailuresAreErrorsNotEmptyAnswers(t *testing.T) {
	down := fake{err: errors.New("timeout")}
	up := fake{hosts: map[string][]string{"example.org": {"192.0.2.1"}}, ns: map[string][]string{"example.org": {"ns1.host.net"}}}

	got := take(t, "example.org", site(t, 503, ""), down)
	for kind, rec := range got {
		if rec.Error == "" {
			t.Errorf("%s: a failure was reported as %v", kind, rec.Values)
		}
	}
	if rec := take(t, "example.org", site(t, 200, ""), down, up)[snapshot.Addresses]; rec.Error != "" || len(rec.Values) != 1 {
		t.Errorf("one working resolver should be enough: %+v", rec)
	}
}

func TestStellarTOML(t *testing.T) {
	up := fake{}
	for _, tt := range []struct {
		name   string
		status int
		body   string
		values int
		failed bool
	}{
		{"present", 200, "X=1", 1, false},
		{"no file is an answer", 404, "", 0, false},
		{"blocked", 403, "", 0, true},
		{"too large", 200, strings.Repeat("x", maxTOML+1), 0, true},
	} {
		rec := take(t, "example.org", site(t, tt.status, tt.body), up)[snapshot.StellarTOML]
		if len(rec.Values) != tt.values || (rec.Error != "") != tt.failed {
			t.Errorf("%s: %+v", tt.name, rec)
		}
	}
}
