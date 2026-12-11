package manifest

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

const KindGoMod Kind = "go.mod"

var goModNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)

func ParseGoMod(r io.Reader, path string) (*Manifest, error) {
	m := &Manifest{Path: path, Ecosystem: Go}
	sc := bufio.NewScanner(r)
	inRequire := false
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if inRequire {
			if line == ")" {
				inRequire = false
				continue
			}
			f := strings.Fields(line)
			if len(f) >= 2 {
				addGoDep(m, f[0], f[1])
			}
			continue
		}
		if line == "require (" {
			inRequire = true
			continue
		}
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if f[0] == "require" && len(f) == 3 {
			addGoDep(m, f[1], f[2])
		}
	}
	return m, sc.Err()
}

func addGoDep(m *Manifest, name, version string) {
	if !goModNameRe.MatchString(name) || strings.Contains(name, "..") {
		return
	}
	m.Deps = append(m.Deps, Dep{Name: name, Spec: version, Kind: KindGoMod, Resolvable: true})
}
