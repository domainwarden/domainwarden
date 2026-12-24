// Package recorder reads the public records of a domain. It only reads what
// anyone can read: it never scans, logs in or sends anything.
package recorder

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/domainwarden/domainwarden/internal/snapshot"
)

// maxTOML is the size limit that SEP-1 sets for a stellar.toml file.
const maxTOML = 100 << 10

// Resolver looks up names. *net.Resolver has these methods.
type Resolver interface {
	LookupNS(ctx context.Context, name string) ([]*net.NS, error)
	LookupHost(ctx context.Context, name string) ([]string, error)
}

// Recorder takes snapshots.
type Recorder struct {
	// Resolvers are all asked, and their answers are joined. Large sites give
	// different answers in different places, and one view would look like a
	// change whenever it moved.
	Resolvers []Resolver
	HTTP      *http.Client
	Now       func() time.Time
}

// PublicResolvers asks name servers run by two different companies.
func PublicResolvers() []Resolver {
	var out []Resolver
	for _, server := range []string{"1.1.1.1:53", "8.8.8.8:53"} {
		out = append(out, &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				d := net.Dialer{Timeout: 5 * time.Second}
				return d.DialContext(ctx, network, server)
			},
		})
	}
	return out
}

// Take reads every record of a domain. One failed record does not stop the
// others; it is kept as an error.
func (r Recorder) Take(ctx context.Context, domain string) snapshot.Snapshot {
	return snapshot.Snapshot{
		Domain:  domain,
		TakenAt: r.Now().UTC().Truncate(time.Second),
		Records: map[snapshot.Kind]snapshot.Record{
			snapshot.NameServers: record(r.nameServers(ctx, domain)),
			snapshot.Addresses:   record(r.addresses(ctx, domain)),
			snapshot.StellarTOML: record(r.stellarTOML(ctx, domain)),
		},
	}
}

func record(values []string, err error) snapshot.Record {
	if err != nil {
		return snapshot.Record{Error: err.Error()}
	}
	slices.Sort(values)
	return snapshot.Record{Values: slices.Compact(values)}
}

// nameServers finds who controls the domain. A name such as app.example.org
// usually has no name servers of its own, so the parent is asked next.
func (r Recorder) nameServers(ctx context.Context, domain string) ([]string, error) {
	for name := domain; strings.Contains(name, "."); _, name, _ = strings.Cut(name, ".") {
		values, err := r.ask(func(res Resolver) ([]string, error) {
			servers, err := res.LookupNS(ctx, name)
			var out []string
			for _, s := range servers {
				out = append(out, strings.ToLower(strings.TrimSuffix(s.Host, ".")))
			}
			return out, err
		})
		if err != nil || len(values) > 0 {
			return values, err
		}
	}
	return nil, errors.New("no name servers were found")
}

func (r Recorder) addresses(ctx context.Context, domain string) ([]string, error) {
	return r.ask(func(res Resolver) ([]string, error) { return res.LookupHost(ctx, domain) })
}

// ask joins the answers of all resolvers. One answer is enough; if none
// answers, the lookup failed. "No such name" is an answer.
func (r Recorder) ask(look func(Resolver) ([]string, error)) ([]string, error) {
	var out []string
	var failed error
	answered := false
	for _, res := range r.Resolvers {
		values, err := look(res)
		var dns *net.DNSError
		if err != nil && !(errors.As(err, &dns) && dns.IsNotFound) {
			failed = err
			continue
		}
		answered = true
		out = append(out, values...)
	}
	if !answered {
		if failed == nil {
			failed = errors.New("no resolver is set")
		}
		return nil, failed
	}
	return out, nil
}

// stellarTOML returns the fingerprint of the file that tells wallets which
// accounts belong to the project. No file gives no values.
func (r Recorder) stellarTOML(ctx context.Context, domain string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+domain+"/.well-known/stellar.toml", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "domainwarden (+https://github.com/domainwarden/domainwarden)")
	resp, err := r.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound, http.StatusGone:
		return nil, nil
	default:
		return nil, fmt.Errorf("the site answered %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxTOML+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxTOML {
		return nil, errors.New("the file is larger than the 100 KB that SEP-1 allows")
	}
	sum := sha256.Sum256(body)
	return []string{"sha256:" + hex.EncodeToString(sum[:])}, nil
}
