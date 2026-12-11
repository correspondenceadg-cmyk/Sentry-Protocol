package registry

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

var mavenPartRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

type MavenArtifact struct {
	Name   string
	Latest string
}

func (c *Client) MavenArtifact(ctx context.Context, name string) (MavenArtifact, error) {
	group, artifact, ok := strings.Cut(name, ":")
	if !ok || group == "" || artifact == "" {
		return MavenArtifact{}, ErrInvalidName
	}
	if !mavenPartRe.MatchString(group) || !mavenPartRe.MatchString(artifact) {
		return MavenArtifact{}, ErrInvalidName
	}
	path := strings.ReplaceAll(group, ".", "/") + "/" + artifact + "/maven-metadata.xml"
	url := c.Maven + "/" + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return MavenArtifact{}, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return MavenArtifact{}, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return MavenArtifact{}, ErrNotFound
	case resp.StatusCode != http.StatusOK:
		return MavenArtifact{}, fmt.Errorf("%s: %s", url, resp.Status)
	}
	var doc struct {
		Versioning struct {
			Latest string `xml:"latest"`
		} `xml:"versioning"`
	}
	if err := xml.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&doc); err != nil {
		return MavenArtifact{}, err
	}
	return MavenArtifact{Name: name, Latest: doc.Versioning.Latest}, nil
}
