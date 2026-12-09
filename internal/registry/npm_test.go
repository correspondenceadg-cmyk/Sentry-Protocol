package registry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

const pkgJSON = `{
  "name": "lodash",
  "dist-tags": {"latest": "4.17.21"},
  "time": {"created": "2011-04-07T00:00:00.000Z", "modified": "2021-02-20T00:00:00.000Z"},
  "repository": {"url": "git+https://github.com/lodash/lodash.git"},
  "maintainers": [{"name": "a"}, {"name": "b"}],
  "versions": {"4.17.21": {"scripts": {"postinstall": "x", "test": "y"}}}
}`

func serve(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := New()
	c.Registry = srv.URL
	c.Downloads = srv.URL
	return c
}

func TestPackage(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if ua := r.Header.Get("User-Agent"); ua != "sentry-protocol-guard" {
			t.Errorf("user agent = %q", ua)
		}
		w.Write([]byte(pkgJSON))
	})
	p, err := c.Package(context.Background(), "lodash")
	if err != nil {
		t.Fatalf("Package: %v", err)
	}
	if p.Latest != "4.17.21" {
		t.Errorf("Latest = %q", p.Latest)
	}
	if p.Created.Year() != 2011 {
		t.Errorf("Created = %v", p.Created)
	}
	if p.Maintainers != 2 {
		t.Errorf("Maintainers = %d", p.Maintainers)
	}
	if p.Repository != "git+https://github.com/lodash/lodash.git" {
		t.Errorf("Repository = %q", p.Repository)
	}
	if len(p.Scripts) != 1 || p.Scripts[0] != "postinstall" {
		t.Errorf("Scripts = %v", p.Scripts)
	}
}

func TestPackageNotFound(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	})
	_, err := c.Package(context.Background(), "no-such-thing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestPackageRetriesThenSucceeds(t *testing.T) {
	var n int
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		n++
		if n == 1 {
			http.Error(w, "slow down", http.StatusTooManyRequests)
			return
		}
		w.Write([]byte(pkgJSON))
	})
	if _, err := c.Package(context.Background(), "lodash"); err != nil {
		t.Fatalf("Package: %v", err)
	}
	if n != 2 {
		t.Errorf("attempts = %d, want 2", n)
	}
}

func TestWeeklyDownloads(t *testing.T) {
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"downloads": 421337}`))
	})
	got, err := c.WeeklyDownloads(context.Background(), "lodash")
	if err != nil {
		t.Fatalf("WeeklyDownloads: %v", err)
	}
	if got != 421337 {
		t.Errorf("downloads = %d", got)
	}
}
