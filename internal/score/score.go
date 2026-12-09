package score

type Severity int

const (
	SeverityLow Severity = iota + 1
	SeverityMedium
	SeverityHigh
	SeverityCritical
)

func (s Severity) String() string {
	switch s {
	case SeverityLow:
		return "low"
	case SeverityMedium:
		return "medium"
	case SeverityHigh:
		return "high"
	case SeverityCritical:
		return "critical"
	}
	return "unknown"
}

type Signal struct {
	Code     string
	Severity Severity
	Evidence string
}

type Verdict string

const (
	Pass Verdict = "PASS"
	Warn Verdict = "WARN"
	Fail Verdict = "FAIL"
)

func weight(s Severity) int {
	switch s {
	case SeverityLow:
		return 1
	case SeverityMedium:
		return 2
	case SeverityHigh:
		return 4
	case SeverityCritical:
		return 8
	}
	return 0
}

func VerdictFor(signals []Signal) Verdict {
	if len(signals) == 0 {
		return Pass
	}
	total := 0
	max := SeverityLow
	for _, s := range signals {
		total += weight(s.Severity)
		if s.Severity > max {
			max = s.Severity
		}
	}
	switch {
	case max >= SeverityCritical, total >= 8:
		return Fail
	case max >= SeverityHigh, total >= 2:
		return Warn
	}
	return Pass
}
