package registry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoModule(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/github.com/!azure/azure-sdk/@latest":
			w.Write([]byte(`{"Version":"v2.0.0","Time":"2024-01-01T00:00:00Z"}`))
		case "/github.com/!azure/azure-sdk/@v/list":
			w.Write([]byte("v1.0.0\nv2.0.0\n"))
		case "/github.com/!azure/azure-sdk/@v/v1.0.0.info":
			w.Write([]byte(`{"Version":"v1.0.0","Time":"2019-01-01T00:00:00Z"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := New()
	c.GoProxy = srv.URL

	m, err := c.GoModule(context.Background(), "github.com/Azure/azure-sdk")
	if err != nil {
		t.Fatalf("GoModule: %v", err)
	}
	if m.Latest != "v2.0.0" {
		t.Errorf("Latest = %q", m.Latest)
	}
	if m.Created.Year() != 2019 {
		t.Errorf("Created = %v", m.Created)
	}
}

func TestGoModuleNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()
	c := New()
	c.GoProxy = srv.URL

	if _, err := c.GoModule(context.Background(), "example.com/nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
