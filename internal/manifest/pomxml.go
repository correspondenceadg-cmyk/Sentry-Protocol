package manifest

import (
	"encoding/xml"
	"io"
	"strings"
)

const KindPom Kind = "pom.xml"

func ParsePomXML(r io.Reader, path string) (*Manifest, error) {
	m := &Manifest{Path: path, Ecosystem: Maven}
	var doc struct {
		Dependencies []struct {
			GroupID    string `xml:"groupId"`
			ArtifactID string `xml:"artifactId"`
			Version    string `xml:"version"`
		} `xml:"dependencies>dependency"`
	}
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return nil, err
	}
	for _, d := range doc.Dependencies {
		name := d.GroupID + ":" + d.ArtifactID
		if name == ":" {
			continue
		}
		if strings.Contains(d.Version, "${") {
			m.Deps = append(m.Deps, Dep{Name: name, Kind: KindPom, SkipReason: "property version"})
			continue
		}
		m.Deps = append(m.Deps, Dep{Name: name, Spec: d.Version, Kind: KindPom, Resolvable: true})
	}
	return m, nil
}
