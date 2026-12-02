package service

import (
	"strings"
	"testing"
)

func TestCleanCustomObligations(t *testing.T) {
	got := cleanCustomObligations([]string{"  Orientar a la víctima ", "", "orientar a la víctima", "Otra", strings.Repeat("x", 400)})
	if len(got) != 3 || got[0] != "Orientar a la víctima" || got[1] != "Otra" || len([]rune(got[2])) != 300 {
		t.Fatalf("cleanCustomObligations = %q", got)
	}
}
