package report

import (
	"fmt"
	"strings"

	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/score"
)

const Marker = "<!-- sentry-protocol-guard -->"

type Row struct {
	Package  string
	Change   string
	Severity string
	Signal   string
	Evidence string
}

func Comment(verdict score.Verdict, rows []Row) string {
	var b strings.Builder
	b.WriteString(Marker)
	b.WriteString("\n\n## SlopSquat Guard — ")
	b.WriteString(string(verdict))
	b.WriteString("\n")
	if len(rows) == 0 {
		b.WriteString("\nNo new or changed dependencies.\n")
		return b.String()
	}
	b.WriteString("\n| package | change | severity | signal | evidence |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
			esc(r.Package), esc(r.Change), esc(r.Severity), esc(r.Signal), esc(r.Evidence))
	}
	return b.String()
}

func esc(s string) string {
	return strings.NewReplacer("|", "\\|", "\n", " ").Replace(s)
}
