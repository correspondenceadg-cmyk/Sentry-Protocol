package score

import "testing"

func TestVerdictFor(t *testing.T) {
	tests := []struct {
		name string
		sigs []Signal
		want Verdict
	}{
		{"empty", nil, Pass},
		{"one low", []Signal{{Code: "NO_SOURCE", Severity: SeverityLow}}, Pass},
		{"two low", []Signal{{Code: "A", Severity: SeverityLow}, {Code: "B", Severity: SeverityLow}}, Warn},
		{"one medium", []Signal{{Code: "LOW_ADOPTION", Severity: SeverityMedium}}, Warn},
		{"one high", []Signal{{Code: "AGE", Severity: SeverityHigh}}, Warn},
		{"two high", []Signal{{Code: "AGE", Severity: SeverityHigh}, {Code: "LOOKALIKE", Severity: SeverityHigh}}, Fail},
		{"critical", []Signal{{Code: "EXISTS", Severity: SeverityCritical}}, Fail},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := VerdictFor(tc.sigs); got != tc.want {
				t.Errorf("VerdictFor(%v) = %s, want %s", tc.sigs, got, tc.want)
			}
		})
	}
}
