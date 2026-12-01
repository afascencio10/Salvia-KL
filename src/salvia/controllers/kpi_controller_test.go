package salvia_ctrl

import "testing"

func TestValidKpiDate(t *testing.T) {
	for in, want := range map[string]bool{
		"":                      true,
		"2026-01-31":            true,
		"2026-13-01":            false,
		"2026-01-01' OR '1'='1": false,
		"01/01/2026":            false,
	} {
		if got := validKpiDate(in); got != want {
			t.Errorf("validKpiDate(%q) = %v, quiero %v", in, got, want)
		}
	}
}
