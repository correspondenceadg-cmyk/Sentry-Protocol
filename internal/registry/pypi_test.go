package registry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

const pypiJSON = `{
  "info": {
    "name": "flask",
    "version": "3.0.0",
    "home_page": "",
    "project_urls": {"Source": "https://github.com/pallets/flask"}
  },
  "releases": {
    "0.1": [{"upload_time_iso_8601": "2010-04-06T00:00:00Z"}],
    "3.0.0": [{"upload_time_iso_8601": "2024-01-01T00:00:00Z"}]
  }
}`

func TestPypiPackage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(pypiJSON))
	}))
	defer srv.Close()
	c := New()
	c.Pypi = srv.URL

	p, err := c.PypiPackage(context.Background(), "flask")
	if err != nil {
		t.Fatalf("PypiPackage: %v", err)
	}
	if p.Latest != "3.0.0" {
		t.Errorf("Latest = %q", p.Latest)
	}
	if p.Created.Year() != 2010 {
		t.Errorf("Created = %v", p.Created)
	}
	if p.Repository != "https://github.com/pallets/flask" {
		t.Errorf("Repository = %q", p.Repository)
	}
}

func TestPypiPackageNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotFound)
	}))
	defer srv.Close()
	c := New()
	c.Pypi = srv.URL

	if _, err := c.PypiPackage(context.Background(), "definitely-not-real"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
