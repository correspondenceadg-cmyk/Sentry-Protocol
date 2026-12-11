package guard

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/manifest"
	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/registry"
	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/score"
)

type fakeFetcher struct {
	pkg    registry.Package
	pkgErr error
	dl     int64
	dlErr  error
}

func (f fakeFetcher) Package(ctx context.Context, name string) (registry.Package, error) {
	return f.pkg, f.pkgErr
}

func (f fakeFetcher) WeeklyDownloads(ctx context.Context, name string) (int64, error) {
	return f.dl, f.dlErr
}

func headManifest() *manifest.Manifest {
	return &manifest.Manifest{
		Path: "package.json",
		Deps: []manifest.Dep{{Name: "test-pkg", Spec: "^1.0.0", Kind: manifest.KindProd, Resolvable: true}},
	}
}

func TestAuditExists(t *testing.T) {
	f := fakeFetcher{pkgErr: registry.ErrNotFound}
	res := Audit(context.Background(), Options{Fetcher: f, Head: headManifest(), Now: time.Now()})
	if res.Verdict != score.Fail {
		t.Fatalf("verdict = %s, want FAIL", res.Verdict)
	}
	if len(res.Rows) == 0 || res.Rows[0].Signal != "EXISTS" {
		t.Fatalf("rows = %+v", res.Rows)
	}
	if res.MaxSeverity != score.SeverityCritical {
		t.Fatalf("MaxSeverity = %v", res.MaxSeverity)
	}
}

func TestAuditAge(t *testing.T) {
	now := time.Now()
	f := fakeFetcher{
		pkg: registry.Package{Name: "test-pkg", Latest: "1.0.0", Created: now.Add(-48 * time.Hour), Repository: "https://github.com/x/y"},
		dl:  100000,
	}
	res := Audit(context.Background(), Options{Fetcher: f, Head: headManifest(), AgeDays: 30, MinDownloads: 1000, Now: now})
	if res.Verdict != score.Warn {
		t.Fatalf("verdict = %s, want WARN", res.Verdict)
	}
}

func TestAuditFailOpen(t *testing.T) {
	f := fakeFetcher{pkgErr: errors.New("network down")}
	res := Audit(context.Background(), Options{Fetcher: f, Head: headManifest(), Now: time.Now()})
	if res.Verdict != score.Pass {
		t.Fatalf("verdict = %s, want PASS", res.Verdict)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("want a warning")
	}
}

func TestAuditLowAdoption(t *testing.T) {
	now := time.Now()
	f := fakeFetcher{
		pkg: registry.Package{Name: "test-pkg", Latest: "1.0.0", Created: now.AddDate(-1, 0, 0), Repository: "https://github.com/x/y"},
		dl:  5,
	}
	res := Audit(context.Background(), Options{Fetcher: f, Head: headManifest(), AgeDays: 30, MinDownloads: 1000, Now: now})
	if res.Verdict != score.Warn {
		t.Fatalf("verdict = %s, want WARN", res.Verdict)
	}
}

func TestAuditIgnore(t *testing.T) {
	f := fakeFetcher{pkgErr: registry.ErrNotFound}
	res := Audit(context.Background(), Options{Fetcher: f, Head: headManifest(), Ignore: []string{"test-*"}, Now: time.Now()})
	if res.Verdict != score.Pass {
		t.Fatalf("verdict = %s, want PASS", res.Verdict)
	}
}

type fakePypi struct {
	pkg registry.PypiPackage
	err error
}

func (f fakePypi) PypiPackage(ctx context.Context, name string) (registry.PypiPackage, error) {
	return f.pkg, f.err
}

func pypiHead() *manifest.Manifest {
	return &manifest.Manifest{
		Path:      "requirements.txt",
		Ecosystem: manifest.Pypi,
		Deps:      []manifest.Dep{{Name: "flask", Spec: ">=2.0", Kind: manifest.KindRequirements, Resolvable: true}},
	}
}

func TestAuditPypiNotFound(t *testing.T) {
	f := fakePypi{err: registry.ErrNotFound}
	res := Audit(context.Background(), Options{Pypi: f, Head: pypiHead(), Now: time.Now()})
	if res.Verdict != score.Fail {
		t.Fatalf("verdict = %s, want FAIL", res.Verdict)
	}
	if len(res.Rows) == 0 || res.Rows[0].Signal != "EXISTS" {
		t.Fatalf("rows = %+v", res.Rows)
	}
}

func TestAuditPypiFailOpen(t *testing.T) {
	f := fakePypi{err: errors.New("pypi down")}
	res := Audit(context.Background(), Options{Pypi: f, Head: pypiHead(), Now: time.Now()})
	if res.Verdict != score.Pass {
		t.Fatalf("verdict = %s, want PASS", res.Verdict)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("want a warning")
	}
}

type fakeGo struct {
	mod registry.GoModule
	err error
}

func (f fakeGo) GoModule(ctx context.Context, name string) (registry.GoModule, error) {
	return f.mod, f.err
}

func goHead() *manifest.Manifest {
	return &manifest.Manifest{
		Path:      "go.mod",
		Ecosystem: manifest.Go,
		Deps:      []manifest.Dep{{Name: "github.com/x/y", Spec: "v1.0.0", Kind: manifest.KindGoMod, Resolvable: true}},
	}
}

func TestAuditGoNotFound(t *testing.T) {
	f := fakeGo{err: registry.ErrNotFound}
	res := Audit(context.Background(), Options{Go: f, Head: goHead(), Now: time.Now()})
	if res.Verdict != score.Fail {
		t.Fatalf("verdict = %s, want FAIL", res.Verdict)
	}
	if len(res.Rows) == 0 || res.Rows[0].Signal != "EXISTS" {
		t.Fatalf("rows = %+v", res.Rows)
	}
}

func TestAuditGoFailOpen(t *testing.T) {
	f := fakeGo{err: errors.New("proxy down")}
	res := Audit(context.Background(), Options{Go: f, Head: goHead(), Now: time.Now()})
	if res.Verdict != score.Pass {
		t.Fatalf("verdict = %s, want PASS", res.Verdict)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("want a warning")
	}
}

type fakeMaven struct {
	err error
}

func (f fakeMaven) MavenArtifact(ctx context.Context, name string) (registry.MavenArtifact, error) {
	return registry.MavenArtifact{Name: name}, f.err
}

func mavenHead() *manifest.Manifest {
	return &manifest.Manifest{
		Path:      "pom.xml",
		Ecosystem: manifest.Maven,
		Deps:      []manifest.Dep{{Name: "org.example:lib", Spec: "1.0", Kind: manifest.KindPom, Resolvable: true}},
	}
}

func TestAuditMavenNotFound(t *testing.T) {
	f := fakeMaven{err: registry.ErrNotFound}
	res := Audit(context.Background(), Options{Maven: f, Head: mavenHead(), Now: time.Now()})
	if res.Verdict != score.Fail {
		t.Fatalf("verdict = %s, want FAIL", res.Verdict)
	}
	if len(res.Rows) == 0 || res.Rows[0].Signal != "EXISTS" {
		t.Fatalf("rows = %+v", res.Rows)
	}
}

func TestAuditMavenFailOpen(t *testing.T) {
	f := fakeMaven{err: errors.New("central down")}
	res := Audit(context.Background(), Options{Maven: f, Head: mavenHead(), Now: time.Now()})
	if res.Verdict != score.Pass {
		t.Fatalf("verdict = %s, want PASS", res.Verdict)
	}
	if len(res.Warnings) == 0 {
		t.Fatal("want a warning")
	}
}
