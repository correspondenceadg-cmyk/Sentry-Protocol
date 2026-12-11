package manifest

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

type Kind string

const (
	KindProd     Kind = "dependencies"
	KindOptional Kind = "optionalDependencies"
	KindDev      Kind = "devDependencies"
	KindPeer     Kind = "peerDependencies"
)

var sections = [...]Kind{KindProd, KindOptional, KindDev, KindPeer}

type Dep struct {
	Name       string
	Spec       string
	Kind       Kind
	Resolvable bool
	SkipReason string
}

type Manifest struct {
	Path      string
	Name      string
	Ecosystem Ecosystem
	Deps      []Dep
}

func (m *Manifest) Get(name string, kind Kind) (Dep, bool) {
	if m == nil {
		return Dep{}, false
	}
	for _, d := range m.Deps {
		if d.Name == name && d.Kind == kind {
			return d, true
		}
	}
	return Dep{}, false
}

// Parse
func ParsePackageJSON(r io.Reader, path string) (*Manifest, error) {
	var doc struct {
		Name                 string                     `json:"name"`
		Dependencies         map[string]json.RawMessage `json:"dependencies"`
		OptionalDependencies map[string]json.RawMessage `json:"optionalDependencies"`
		DevDependencies      map[string]json.RawMessage `json:"devDependencies"`
		PeerDependencies     map[string]json.RawMessage `json:"peerDependencies"`
	}
	if err := json.NewDecoder(r).Decode(&doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	bySect := map[Kind]map[string]json.RawMessage{
		KindProd:     doc.Dependencies,
		KindOptional: doc.OptionalDependencies,
		KindDev:      doc.DevDependencies,
		KindPeer:     doc.PeerDependencies,
	}
	m := &Manifest{Path: path, Name: doc.Name, Ecosystem: Npm}
	for _, kind := range sections {
		sect := bySect[kind]
		names := make([]string, 0, len(sect))
		for name := range sect {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			spec, ok := decodeSpec(sect[name])
			if !ok {
				m.Deps = append(m.Deps, Dep{Name: name, Kind: kind, SkipReason: "non-string specifier"})
				continue
			}
			d := Dep{Name: name, Spec: spec, Kind: kind}
			d.Resolvable, d.SkipReason = ClassifySpec(spec)
			m.Deps = append(m.Deps, d)
		}
	}
	return m, nil
}

func decodeSpec(raw json.RawMessage) (string, bool) {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, true
	}
	var obj struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil && obj.Version != "" {
		return obj.Version, true
	}
	return "", false
}

var nonRegistry = [...]struct{ prefix, reason string }{
	{"file:", "local path"},
	{"link:", "local path"},
	{"portal:", "local path"},
	{"workspace:", "workspace package"},
	{"git+", "git dependency"},
	{"git:", "git dependency"},
	{"github:", "git dependency"},
	{"gitlab:", "git dependency"},
	{"bitbucket:", "git dependency"},
	{"http://", "URL dependency"},
	{"https://", "URL dependency"},
	{"./", "local path"},
	{"../", "local path"},
	{"/", "local path"},
}

// ClassifySpec("workspace:*") -> false, "workspace package"
// ClassifySpec("^1.2.3")     -> true, ""
func ClassifySpec(spec string) (bool, string) {
	s := strings.TrimSpace(spec)
	if s == "" {
		return false, "empty specifier"
	}
	if strings.HasPrefix(s, "npm:") {
		return false, "npm alias"
	}
	for _, p := range nonRegistry {
		if strings.HasPrefix(s, p.prefix) {
			return false, p.reason
		}
	}
	if strings.Contains(s, "/") && !strings.HasPrefix(s, "@") {
		return false, "git shorthand"
	}
	return true, ""
}

// Diff
type Op string

const (
	OpAdded   Op = "added"
	OpChanged Op = "changed"
)

type Change struct {
	Dep
	Op        Op
	BaseSpec  string
	Ecosystem Ecosystem
}

func Diff(base, head *Manifest) []Change {
	if head == nil {
		return nil
	}
	type key struct {
		name string
		kind Kind
	}
	prev := make(map[key]string, len(head.Deps))
	if base != nil {
		for _, d := range base.Deps {
			prev[key{d.Name, d.Kind}] = d.Spec
		}
	}
	var out []Change
	for _, d := range head.Deps {
		old, existed := prev[key{d.Name, d.Kind}]
		switch {
		case !existed:
			out = append(out, Change{Dep: d, Op: OpAdded, Ecosystem: head.Ecosystem})
		case old != d.Spec:
			out = append(out, Change{Dep: d, Op: OpChanged, BaseSpec: old, Ecosystem: head.Ecosystem})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Kind < out[j].Kind
	})
	return out
}
