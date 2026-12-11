package manifest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClassifySpec(t *testing.T) {
	tests := []struct {
		spec       string
		resolvable bool
		reason     string
	}{
		{"^1.2.3", true, ""},
		{"1.2.3", true, ""},
		{">=1.0.0 <2.0.0", true, ""},
		{"*", true, ""},
		{"latest", true, ""},
		{"", false, "empty specifier"},
		{"npm:lodash@^4", false, "npm alias"},
		{"file:../lib", false, "local path"},
		{"link:../lib", false, "local path"},
		{"workspace:*", false, "workspace package"},
		{"git+https://github.com/a/b.git", false, "git dependency"},
		{"git://github.com/a/b.git", false, "git dependency"},
		{"github:user/repo", false, "git dependency"},
		{"user/repo#v1", false, "git shorthand"},
		{"https://example.com/x.tgz", false, "URL dependency"},
	}
	for _, tc := range tests {
		got, reason := ClassifySpec(tc.spec)
		if got != tc.resolvable || reason != tc.reason {
			t.Errorf("ClassifySpec(%q) = (%v, %q), want (%v, %q)",
				tc.spec, got, reason, tc.resolvable, tc.reason)
		}
	}
}

func TestParsePackageJSON(t *testing.T) {
	const doc = `{
	  "name": "fixture-app",
	  "dependencies": {
	    "express": "4.18.2",
	    "@types/node": "^20.0.0",
	    "aliased": "npm:lodash@^4",
	    "local-lib": "file:../local-lib",
	    "objform": {"version": "2.0.1"}
	  },
	  "devDependencies": {"vitest": "^1.0.0"}
	}`
	m, err := ParsePackageJSON(strings.NewReader(doc), "package.json")
	if err != nil {
		t.Fatalf("ParsePackageJSON: %v", err)
	}
	if m.Name != "fixture-app" {
		t.Errorf("Name = %q, want fixture-app", m.Name)
	}
	tests := []struct {
		name, kind string
		resolvable bool
		reason     string
	}{
		{"express", "dependencies", true, ""},
		{"@types/node", "dependencies", true, ""},
		{"objform", "dependencies", true, ""},
		{"aliased", "dependencies", false, "npm alias"},
		{"local-lib", "dependencies", false, "local path"},
		{"vitest", "devDependencies", true, ""},
	}
	for _, tc := range tests {
		d, ok := m.Get(tc.name, Kind(tc.kind))
		if !ok {
			t.Errorf("%s not parsed from %s", tc.name, tc.kind)
			continue
		}
		if d.Resolvable != tc.resolvable || d.SkipReason != tc.reason {
			t.Errorf("%s: resolvable=%v reason=%q, want %v %q",
				tc.name, d.Resolvable, d.SkipReason, tc.resolvable, tc.reason)
		}
	}
}

func TestParsePackageJSONInvalid(t *testing.T) {
	if _, err := ParsePackageJSON(strings.NewReader("{not json"), "package.json"); err == nil {
		t.Fatal("want error for invalid JSON")
	}
}

func load(t *testing.T, name string) *Manifest {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "npm", name))
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()
	m, err := ParsePackageJSON(f, name)
	if err != nil {
		t.Fatalf("parse fixture %s: %v", name, err)
	}
	return m
}

func TestDiff(t *testing.T) {
	base := load(t, "base-package.json")
	head := load(t, "head-package.json")

	got := Diff(base, head)
	want := []Change{
		{Dep: Dep{Name: "definitely-a-real-package", Spec: "^1.0.0", Kind: KindDev, Resolvable: true}, Op: OpAdded, Ecosystem: Npm},
		{Dep: Dep{Name: "express", Spec: "^4.19.0", Kind: KindProd, Resolvable: true}, Op: OpChanged, BaseSpec: "4.18.2", Ecosystem: Npm},
		{Dep: Dep{Name: "lodahs", Spec: "^4.17.21", Kind: KindProd, Resolvable: true}, Op: OpAdded, Ecosystem: Npm},
		{Dep: Dep{Name: "reqeusts", Spec: "^2.31.0", Kind: KindProd, Resolvable: true}, Op: OpAdded, Ecosystem: Npm},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d changes, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("change %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestDiffNilBase(t *testing.T) {
	head := load(t, "head-package.json")
	if got, want := len(Diff(nil, head)), len(head.Deps); got != want {
		t.Errorf("Diff(nil, head) = %d changes, want %d", got, want)
	}
	if got := Diff(head, nil); got != nil {
		t.Errorf("Diff(head, nil) = %+v, want nil", got)
	}
}
