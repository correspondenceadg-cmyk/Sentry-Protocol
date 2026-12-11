package manifest

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

type Ecosystem string

const (
	Npm   Ecosystem = "npm"
	Pypi  Ecosystem = "pypi"
	Go    Ecosystem = "go"
	Maven Ecosystem = "maven"
)

const (
	KindRequirements Kind = "requirements.txt"
	KindPyproject   Kind = "pyproject.toml"
)

var pypiNameRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9._-]*[a-z0-9])?$`)

func ParseRequirementsTxt(r io.Reader, path string) (*Manifest, error) {
	m := &Manifest{Path: path, Ecosystem: Pypi}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := cleanRequirement(sc.Text())
		if line == "" {
			continue
		}
		name := reqName(line)
		if name == "" {
			continue
		}
		d := Dep{Name: name, Spec: line, Kind: KindRequirements}
		d.Resolvable = pypiNameRe.MatchString(name)
		if !d.Resolvable {
			d.SkipReason = "non-registry specifier"
		}
		m.Deps = append(m.Deps, d)
	}
	return m, sc.Err()
}

func cleanRequirement(line string) string {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
		return ""
	}
	if i := strings.Index(line, "#"); i >= 0 {
		line = strings.TrimSpace(line[:i])
	}
	if i := strings.Index(line, ";"); i >= 0 {
		line = strings.TrimSpace(line[:i])
	}
	return line
}

func reqName(spec string) string {
	for _, p := range []string{"git+", "http://", "https://", "file:", "./", "../"} {
		if strings.HasPrefix(spec, p) {
			return ""
		}
	}
	for i, r := range spec {
		switch r {
		case '[', '<', '>', '=', '!', '~', ' ':
			return strings.TrimSpace(spec[:i])
		}
	}
	return spec
}

func ParsePyprojectToml(r io.Reader, path string) (*Manifest, error) {
	m := &Manifest{Path: path, Ecosystem: Pypi}
	sc := bufio.NewScanner(r)
	inArray := false
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inArray = false
			continue
		}
		if inArray {
			extractQuoted(line, m)
			if strings.Contains(line, "]") {
				inArray = false
			}
			continue
		}
		if strings.HasPrefix(line, "dependencies") && strings.Contains(line, "=") {
			extractQuoted(line, m)
			if !strings.Contains(line, "]") {
				inArray = true
			}
		}
	}
	return m, sc.Err()
}

func extractQuoted(s string, m *Manifest) {
	body := s
	for {
		i := strings.Index(body, "\"")
		if i < 0 {
			return
		}
		body = body[i+1:]
		j := strings.Index(body, "\"")
		if j < 0 {
			return
		}
		addPyprojectDep(m, body[:j])
		body = body[j+1:]
	}
}

func addPyprojectDep(m *Manifest, spec string) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return
	}
	name := reqName(spec)
	if name == "" {
		return
	}
	d := Dep{Name: name, Spec: spec, Kind: KindPyproject}
	d.Resolvable = pypiNameRe.MatchString(name)
	if !d.Resolvable {
		d.SkipReason = "non-registry specifier"
	}
	m.Deps = append(m.Deps, d)
}
