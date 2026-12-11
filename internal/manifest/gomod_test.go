package manifest

import (
	"strings"
	"testing"
)

func TestParseGoMod(t *testing.T) {
	const doc = `module example.com/app

go 1.22

require (
	github.com/pkg/errors v0.9.1
	golang.org/x/text v0.3.0 // indirect
)

require github.com/gin-gonic/gin v1.9.0

replace example.com/old => example.com/new v1.0.0
`
	m, err := ParseGoMod(strings.NewReader(doc), "go.mod")
	if err != nil {
		t.Fatalf("ParseGoMod: %v", err)
	}
	if m.Ecosystem != Go {
		t.Fatalf("Ecosystem = %s, want go", m.Ecosystem)
	}
	if len(m.Deps) != 3 {
		t.Fatalf("deps = %+v, want 3", m.Deps)
	}
	for _, want := range []string{"github.com/pkg/errors", "golang.org/x/text", "github.com/gin-gonic/gin"} {
		if _, ok := m.Get(want, KindGoMod); !ok {
			t.Fatalf("%s not found", want)
		}
	}
	if _, ok := m.Get("example.com/new", KindGoMod); ok {
		t.Fatal("replace target leaked into deps")
	}
}
