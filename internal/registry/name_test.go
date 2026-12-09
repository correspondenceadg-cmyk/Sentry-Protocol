package registry

import "testing"

func TestValidName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"lodash", true},
		{"@babel/core", true},
		{"@scope/pkg-name", true},
		{"", false},
		{"UPPER", false},
		{"../evil", false},
		{"evil/../../x", false},
		{"evil?x=1", false},
		{"evil#frag", false},
		{"evil@host", false},
	}
	for _, tc := range tests {
		if got := ValidName(tc.name); got != tc.want {
			t.Errorf("ValidName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}
