package guard

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/manifest"
	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/registry"
	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/report"
	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/score"
)

type Fetcher interface {
	Package(ctx context.Context, name string) (registry.Package, error)
	WeeklyDownloads(ctx context.Context, name string) (int64, error)
}

type PypiFetcher interface {
	PypiPackage(ctx context.Context, name string) (registry.PypiPackage, error)
}

type GoFetcher interface {
	GoModule(ctx context.Context, name string) (registry.GoModule, error)
}

type MavenFetcher interface {
	MavenArtifact(ctx context.Context, name string) (registry.MavenArtifact, error)
}

type Options struct {
	Fetcher      Fetcher
	Pypi         PypiFetcher
	Go           GoFetcher
	Maven        MavenFetcher
	Base         *manifest.Manifest
	Head         *manifest.Manifest
	AgeDays      int
	MinDownloads int64
	Ignore       []string
	Now          time.Time
}

type Result struct {
	Verdict     score.Verdict
	MaxSeverity score.Severity
	Rows        []report.Row
	Warnings    []string
}

func Audit(ctx context.Context, o Options) Result {
	if o.Head == nil || (o.Fetcher == nil && o.Pypi == nil && o.Go == nil && o.Maven == nil) {
		return Result{Verdict: score.Pass}
	}
	if o.Now.IsZero() {
		o.Now = time.Now()
	}
	if o.AgeDays <= 0 {
		o.AgeDays = 30
	}
	var sigs []score.Signal
	var rows []report.Row
	var warns []string

	for _, c := range manifest.Diff(o.Base, o.Head) {
		if !c.Resolvable {
			warns = append(warns, fmt.Sprintf("%s skipped: %s", c.Name, c.SkipReason))
			continue
		}
		if ignored(c.Name, o.Ignore) {
			warns = append(warns, fmt.Sprintf("%s skipped: ignored", c.Name))
			continue
		}
		op := string(c.Op)

		if c.Ecosystem == manifest.Pypi {
			auditPypiDep(ctx, c, o, &sigs, &rows, &warns)
			continue
		}
		if c.Ecosystem == manifest.Go {
			auditGoDep(ctx, c, o, &sigs, &rows, &warns)
			continue
		}
		if c.Ecosystem == manifest.Maven {
			auditMavenDep(ctx, c, o, &sigs, &rows, &warns)
			continue
		}

		pkg, err := o.Fetcher.Package(ctx, c.Name)
		switch {
		case err == registry.ErrInvalidName:
			warns = append(warns, fmt.Sprintf("%s skipped: invalid name", c.Name))
			continue
		case err == registry.ErrNotFound:
			s := score.Signal{Code: "EXISTS", Severity: score.SeverityCritical, Evidence: "package not found in the npm registry"}
			sigs = append(sigs, s)
			rows = append(rows, report.Row{Package: c.Name, Change: op, Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
			continue
		case err != nil:
			warns = append(warns, fmt.Sprintf("%s skipped: registry error: %v", c.Name, err))
			continue
		}

		if !pkg.Created.IsZero() && o.Now.Sub(pkg.Created) < time.Duration(o.AgeDays)*24*time.Hour {
			s := score.Signal{Code: "AGE", Severity: score.SeverityHigh, Evidence: fmt.Sprintf("first published %s", pkg.Created.Format("2006-01-02"))}
			sigs = append(sigs, s)
			rows = append(rows, report.Row{Package: c.Name, Change: op, Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
		}

		if pkg.Repository == "" {
			s := score.Signal{Code: "NO_SOURCE", Severity: score.SeverityLow, Evidence: "no repository link in package metadata"}
			sigs = append(sigs, s)
			rows = append(rows, report.Row{Package: c.Name, Change: op, Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
		}

		dl, dlErr := o.Fetcher.WeeklyDownloads(ctx, c.Name)
		if dlErr == nil && dl < o.MinDownloads {
			s := score.Signal{Code: "LOW_ADOPTION", Severity: score.SeverityMedium, Evidence: fmt.Sprintf("%d weekly downloads", dl)}
			sigs = append(sigs, s)
			rows = append(rows, report.Row{Package: c.Name, Change: op, Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
		}
		if dlErr != nil {
			warns = append(warns, fmt.Sprintf("%s downloads unavailable: %v", c.Name, dlErr))
		}
		if len(pkg.Scripts) > 0 && (dlErr != nil || dl < o.MinDownloads) {
			s := score.Signal{Code: "INSTALL_SCRIPT", Severity: score.SeverityMedium, Evidence: fmt.Sprintf("install scripts: %s", strings.Join(pkg.Scripts, ", "))}
			sigs = append(sigs, s)
			rows = append(rows, report.Row{Package: c.Name, Change: op, Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
		}
	}

	var maxSev score.Severity
	for _, s := range sigs {
		if s.Severity > maxSev {
			maxSev = s.Severity
		}
	}
	return Result{Verdict: score.VerdictFor(sigs), MaxSeverity: maxSev, Rows: rows, Warnings: warns}
}

func ignored(name string, patterns []string) bool {
	for _, p := range patterns {
		if strings.HasSuffix(p, "*") && strings.HasPrefix(name, strings.TrimSuffix(p, "*")) {
			return true
		}
		if name == p {
			return true
		}
	}
	return false
}

func auditPypiDep(ctx context.Context, c manifest.Change, o Options, sigs *[]score.Signal, rows *[]report.Row, warns *[]string) {
	if o.Pypi == nil {
		*warns = append(*warns, fmt.Sprintf("%s skipped: no PyPI fetcher", c.Name))
		return
	}
	pkg, err := o.Pypi.PypiPackage(ctx, c.Name)
	switch {
	case err == registry.ErrInvalidName:
		*warns = append(*warns, fmt.Sprintf("%s skipped: invalid name", c.Name))
		return
	case err == registry.ErrNotFound:
		s := score.Signal{Code: "EXISTS", Severity: score.SeverityCritical, Evidence: "package not found on PyPI"}
		*sigs = append(*sigs, s)
		*rows = append(*rows, report.Row{Package: c.Name, Change: string(c.Op), Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
		return
	case err != nil:
		*warns = append(*warns, fmt.Sprintf("%s skipped: pypi error: %v", c.Name, err))
		return
	}
	if !pkg.Created.IsZero() && o.Now.Sub(pkg.Created) < time.Duration(o.AgeDays)*24*time.Hour {
		s := score.Signal{Code: "AGE", Severity: score.SeverityHigh, Evidence: fmt.Sprintf("first released %s", pkg.Created.Format("2006-01-02"))}
		*sigs = append(*sigs, s)
		*rows = append(*rows, report.Row{Package: c.Name, Change: string(c.Op), Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
	}
	if pkg.Repository == "" {
		s := score.Signal{Code: "NO_SOURCE", Severity: score.SeverityLow, Evidence: "no repository link on PyPI"}
		*sigs = append(*sigs, s)
		*rows = append(*rows, report.Row{Package: c.Name, Change: string(c.Op), Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
	}
}

func auditGoDep(ctx context.Context, c manifest.Change, o Options, sigs *[]score.Signal, rows *[]report.Row, warns *[]string) {
	if o.Go == nil {
		*warns = append(*warns, fmt.Sprintf("%s skipped: no Go fetcher", c.Name))
		return
	}
	mod, err := o.Go.GoModule(ctx, c.Name)
	switch {
	case err == registry.ErrInvalidName:
		*warns = append(*warns, fmt.Sprintf("%s skipped: invalid module path", c.Name))
		return
	case err == registry.ErrNotFound:
		s := score.Signal{Code: "EXISTS", Severity: score.SeverityCritical, Evidence: "module not found in the Go proxy"}
		*sigs = append(*sigs, s)
		*rows = append(*rows, report.Row{Package: c.Name, Change: string(c.Op), Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
		return
	case err != nil:
		*warns = append(*warns, fmt.Sprintf("%s skipped: go proxy error: %v", c.Name, err))
		return
	}
	if !mod.Created.IsZero() && o.Now.Sub(mod.Created) < time.Duration(o.AgeDays)*24*time.Hour {
		s := score.Signal{Code: "AGE", Severity: score.SeverityHigh, Evidence: fmt.Sprintf("first released %s", mod.Created.Format("2006-01-02"))}
		*sigs = append(*sigs, s)
		*rows = append(*rows, report.Row{Package: c.Name, Change: string(c.Op), Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
	}
}

func auditMavenDep(ctx context.Context, c manifest.Change, o Options, sigs *[]score.Signal, rows *[]report.Row, warns *[]string) {
	if o.Maven == nil {
		*warns = append(*warns, fmt.Sprintf("%s skipped: no Maven fetcher", c.Name))
		return
	}
	_, err := o.Maven.MavenArtifact(ctx, c.Name)
	switch {
	case err == registry.ErrInvalidName:
		*warns = append(*warns, fmt.Sprintf("%s skipped: invalid coordinate", c.Name))
		return
	case err == registry.ErrNotFound:
		s := score.Signal{Code: "EXISTS", Severity: score.SeverityCritical, Evidence: "artifact not found on Maven Central"}
		*sigs = append(*sigs, s)
		*rows = append(*rows, report.Row{Package: c.Name, Change: string(c.Op), Severity: s.Severity.String(), Signal: s.Code, Evidence: s.Evidence})
		return
	case err != nil:
		*warns = append(*warns, fmt.Sprintf("%s skipped: maven error: %v", c.Name, err))
	}
}
