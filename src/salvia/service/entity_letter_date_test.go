package service

import (
	"testing"
	"time"
)

func TestEsFechaFutura(t *testing.T) {
	// 2026-12-10 02:00 UTC todavía es 9 de diciembre en Colombia
	ahora := time.Date(2026, 12, 10, 2, 0, 0, 0, time.UTC)
	for fecha, esperado := range map[string]bool{"2026-12-09": false, "2026-12-08": false, "2026-12-10": true, "2027-01-01": true} {
		if got := esFechaFutura(fecha, ahora); got != esperado {
			t.Errorf("esFechaFutura(%s) = %v, quería %v", fecha, got, esperado)
		}
	}
}
