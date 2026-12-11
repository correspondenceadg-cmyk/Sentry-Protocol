package registry

import (
	"context"
	"regexp"
	"strings"
	"time"
)

var pypiNameRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9._-]*[a-z0-9])?$`)

type PypiPackage struct {
	Name       string
	Latest     string
	Created    time.Time
	Repository string
}

func (c *Client) PypiPackage(ctx context.Context, name string) (PypiPackage, error) {
	if !pypiNameRe.MatchString(name) {
		return PypiPackage{}, ErrInvalidName
	}
	var doc struct {
		Info struct {
			Name        string            `json:"name"`
			Version     string            `json:"version"`
			HomePage    string            `json:"home_page"`
			ProjectURLs map[string]string `json:"project_urls"`
		} `json:"info"`
		Releases map[string][]struct {
			UploadTime string `json:"upload_time_iso_8601"`
		} `json:"releases"`
	}
	if err := c.get(ctx, c.Pypi+"/"+name+"/json", &doc); err != nil {
		return PypiPackage{}, err
	}
	p := PypiPackage{
		Name:       doc.Info.Name,
		Latest:     doc.Info.Version,
		Repository: pypiRepoURL(doc.Info.HomePage, doc.Info.ProjectURLs),
	}
	var earliest time.Time
	for _, files := range doc.Releases {
		for _, f := range files {
			if t, err := time.Parse(time.RFC3339, f.UploadTime); err == nil {
				if earliest.IsZero() || t.Before(earliest) {
					earliest = t
				}
			}
		}
	}
	p.Created = earliest
	return p, nil
}

// pypiRepoURL("", {"Source": "https://github.com/x/y"}) -> "https://github.com/x/y"
func pypiRepoURL(home string, urls map[string]string) string {
	for _, u := range urls {
		if repoHost(u) {
			return u
		}
	}
	if repoHost(home) {
		return home
	}
	return ""
}

func repoHost(u string) bool {
	return strings.Contains(u, "github.com") ||
		strings.Contains(u, "gitlab.com") ||
		strings.Contains(u, "bitbucket.org")
}
