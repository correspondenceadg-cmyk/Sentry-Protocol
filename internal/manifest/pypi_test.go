package manifest

import (
	"strings"
	"testing"
)

func TestParseRequirementsTxt(t *testing.T) {
	const doc = `# comment
flask>=2.0
requests[socks]==2.31.0 ; python_version < "3.11"
-e ./local
git+https://github.com/x/y.git
pandas
`
	m, err := ParseRequirementsTxt(strings.NewReader(doc), "requirements.txt")
	if err != nil {
		t.Fatalf("ParseRequirementsTxt: %v", err)
	}
	if m.Ecosystem != Pypi {
		t.Fatalf("Ecosystem = %s, want pypi", m.Ecosystem)
	}
	if len(m.Deps) != 3 {
		t.Fatalf("deps = %+v, want 3", m.Deps)
	}
	for _, name := range []string{"flask", "requests", "pandas"} {
		d, ok := m.Get(name, KindRequirements)
		if !ok {
			t.Fatalf("%s not found", name)
		}
		if !d.Resolvable {
			t.Errorf("%s not resolvable", name)
		}
	}
}

func TestParsePyprojectTomlInline(t *testing.T) {
	const doc = `[project]
name = "myapp"
dependencies = ["flask>=2.0", "requests"]
`
	m, err := ParsePyprojectToml(strings.NewReader(doc), "pyproject.toml")
	if err != nil {
		t.Fatalf("ParsePyprojectToml: %v", err)
	}
	if len(m.Deps) != 2 {
		t.Fatalf("deps = %+v, want 2", m.Deps)
	}
	if _, ok := m.Get("myapp", KindPyproject); ok {
		t.Fatal("project name leaked into deps")
	}
}

func TestParsePyprojectTomlMultiline(t *testing.T) {
	const doc = `[project]
dependencies = [
  "flask>=2.0",
  "requests[socks]",
]
`
	m, err := ParsePyprojectToml(strings.NewReader(doc), "pyproject.toml")
	if err != nil {
		t.Fatalf("ParsePyprojectToml: %v", err)
	}
	if len(m.Deps) != 2 {
		t.Fatalf("deps = %+v, want 2", m.Deps)
	}
}

func TestDiffCarriesEcosystem(t *testing.T) {
	m, err := ParsePyprojectToml(strings.NewReader("[project]\ndependencies = [\"flask\"]\n"), "pyproject.toml")
	if err != nil {
		t.Fatal(err)
	}
	changes := Diff(nil, m)
	if len(changes) != 1 || changes[0].Ecosystem != Pypi {
		t.Fatalf("changes = %+v", changes)
	}
}
