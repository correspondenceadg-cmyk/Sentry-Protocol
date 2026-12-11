package registry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

var ErrNotFound = errors.New("not found")

type Client struct {
	HTTP      *http.Client
	Registry  string
	Downloads string
	Pypi      string
	GoProxy   string
	Maven     string
	UserAgent string
}

func New() *Client {
	return &Client{
		HTTP:      &http.Client{Timeout: 10 * time.Second},
		Registry:  "https://registry.npmjs.org",
		Downloads: "https://api.npmjs.org/downloads/point/last-week",
		Pypi:      "https://pypi.org/pypi",
		GoProxy:   "https://proxy.golang.org",
		Maven:     "https://repo1.maven.org/maven2",
		UserAgent: "sentry-protocol-guard",
	}
}

// get returns ErrNotFound for 404 and retries 429 and 5xx
func (c *Client) get(ctx context.Context, url string, out any) error {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 100 * time.Millisecond):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", c.UserAgent)
		req.Header.Set("Accept", "application/json")
		resp, err := c.HTTP.Do(req)
		if err != nil {
			last = err
			continue
		}
		switch {
		case resp.StatusCode == http.StatusNotFound:
			resp.Body.Close()
			return ErrNotFound
		case resp.StatusCode == http.StatusTooManyRequests, resp.StatusCode >= 500:
			resp.Body.Close()
			last = fmt.Errorf("%s: %s", url, resp.Status)
			continue
		case resp.StatusCode != http.StatusOK:
			resp.Body.Close()
			return fmt.Errorf("%s: %s", url, resp.Status)
		}
		err = json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
		resp.Body.Close()
		if err != nil {
			last = err
			continue
		}
		return nil
	}
	return last
}

// WeeklyDownloads("left-pad") -> 3000000, nil
func (c *Client) WeeklyDownloads(ctx context.Context, name string) (int64, error) {
	if !ValidName(name) {
		return 0, ErrInvalidName
	}

	var doc struct {
		Downloads int64 `json:"downloads"`
	}
	if err := c.get(ctx, c.Downloads+"/"+name, &doc); err != nil {
		return 0, err
	}
	return doc.Downloads, nil
}

type Package struct {
	Name        string
	Latest      string
	Created     time.Time
	Updated     time.Time
	Maintainers int
	Repository  string
	Scripts     []string
}

func (c *Client) Package(ctx context.Context, name string) (Package, error) {
	if !ValidName(name) {
		return Package{}, ErrInvalidName
	}

	var doc struct {
		Name     string            `json:"name"`
		DistTags map[string]string `json:"dist-tags"`
		Time     map[string]string `json:"time"`
		Versions map[string]struct {
			Scripts    map[string]string `json:"scripts"`
			Repository struct {
				URL string `json:"url"`
			} `json:"repository"`
		} `json:"versions"`
		Repository struct {
			URL string `json:"url"`
		} `json:"repository"`
		Maintainers []json.RawMessage `json:"maintainers"`
	}
	if err := c.get(ctx, c.Registry+"/"+name, &doc); err != nil {
		return Package{}, err
	}
	p := Package{
		Name:        doc.Name,
		Latest:      doc.DistTags["latest"],
		Maintainers: len(doc.Maintainers),
		Repository:  doc.Repository.URL,
	}
	p.Created, _ = time.Parse(time.RFC3339, doc.Time["created"])
	p.Updated, _ = time.Parse(time.RFC3339, doc.Time["modified"])
	if v, ok := doc.Versions[p.Latest]; ok {
		if p.Repository == "" {
			p.Repository = v.Repository.URL
		}
		for s := range v.Scripts {
			switch s {
			case "preinstall", "install", "postinstall":
				p.Scripts = append(p.Scripts, s)
			}
		}
		sort.Strings(p.Scripts)
	}
	if p.Created.IsZero() {
		p.Created = p.Updated
	}
	return p, nil
}
