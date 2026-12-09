package report

import (
	"strings"
	"testing"

	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/score"
)

func TestCommentEmpty(t *testing.T) {
	out := Comment(score.Pass, nil)
	if !strings.HasPrefix(out, Marker) {
		t.Fatalf("missing marker: %.40q", out)
	}
	if !strings.Contains(out, "SlopSquat Guard — PASS") {
		t.Errorf("missing verdict: %.60q", out)
	}
	if !strings.Contains(out, "No new or changed dependencies.") {
		t.Errorf("missing empty note: %.80q", out)
	}
}

func TestCommentRows(t *testing.T) {
	rows := []Row{{Package: "lodahs", Change: "added", Severity: "high", Signal: "LOOKALIKE", Evidence: "distance 1 from lodash | top-1000"}}
	out := Comment(score.Fail, rows)
	if !strings.Contains(out, "lodahs") {
		t.Errorf("missing package: %q", out)
	}
	if !strings.Contains(out, "lodash \\| top-1000") {
		t.Errorf("pipe not escaped: %q", out)
	}
}
