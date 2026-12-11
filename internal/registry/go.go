package registry

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var goModPathRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)

type GoModule struct {
	Name    string
	Latest  string
	Created time.Time
}

func (c *Client) GoModule(ctx context.Context, name string) (GoModule, error) {
	if !goModPathRe.MatchString(name) || strings.Contains(name, "..") {
		return GoModule{}, ErrInvalidName
	}
	esc := goEsc(name)
	var latest struct {
		Version string
		Time    string
	}
	if err := c.get(ctx, c.GoProxy+"/"+esc+"/@latest", &latest); err != nil {
		return GoModule{}, err
	}
	gm := GoModule{Name: name, Latest: latest.Version}
	if t, err := time.Parse(time.RFC3339, latest.Time); err == nil {
		gm.Created = t
	}
	versions, err := c.goList(ctx, c.GoProxy+"/"+esc+"/@v/list")
	if err != nil || len(versions) == 0 {
		return gm, nil
	}
	var first struct {
		Time string
	}
	if err := c.get(ctx, c.GoProxy+"/"+esc+"/@v/"+versions[0]+".info", &first); err == nil {
		if t, err := time.Parse(time.RFC3339, first.Time); err == nil {
			gm.Created = t
		}
	}
	return gm, nil
}

// goEsc("github.com/Azure/x") -> "github.com/!azure/x"
func goEsc(path string) string {
	var b strings.Builder
	for _, r := range path {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('!')
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (c *Client) goList(ctx context.Context, url string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n"), nil
}
