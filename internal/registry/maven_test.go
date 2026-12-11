package registry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

const mavenMeta = `<?xml version="1.0" encoding="UTF-8"?>
<metadata>
  <groupId>org.apache.commons</groupId>
  <artifactId>commons-lang3</artifactId>
  <versioning>
    <latest>3.12.0</latest>
    <release>3.12.0</release>
    <versions>
      <version>3.0</version>
      <version>3.12.0</version>
    </versions>
  </versioning>
</metadata>`

func TestMavenArtifact(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/org/apache/commons/commons-lang3/maven-metadata.xml" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Write([]byte(mavenMeta))
	}))
	defer srv.Close()
	c := New()
	c.Maven = srv.URL

	a, err := c.MavenArtifact(context.Background(), "org.apache.commons:commons-lang3")
	if err != nil {
		t.Fatalf("MavenArtifact: %v", err)
	}
	if a.Latest != "3.12.0" {
		t.Errorf("Latest = %q", a.Latest)
	}
}

func TestMavenArtifactNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()
	c := New()
	c.Maven = srv.URL

	if _, err := c.MavenArtifact(context.Background(), "com.nope:missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
