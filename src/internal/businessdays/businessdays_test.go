package businessdays

import (
	"sort"
	"testing"
	"time"
)

func festivos(year int) []string {
	var out []string
	for d := range Holidays(year) {
		out = append(out, d.String())
	}
	sort.Strings(out)
	return out
}

func TestHolidays2026y2027(t *testing.T) {
	casos := map[int][]string{
		2026: {"2026-01-01", "2026-01-12", "2026-03-23", "2026-04-02", "2026-04-03", "2026-05-01",
			"2026-05-18", "2026-06-08", "2026-06-15", "2026-06-29", "2026-07-20", "2026-08-07",
			"2026-08-17", "2026-10-12", "2026-11-02", "2026-11-16", "2026-12-08", "2026-12-25"},
		2027: {"2027-01-01", "2027-01-11", "2027-03-22", "2027-03-25", "2027-03-26", "2027-05-01",
			"2027-05-10", "2027-05-31", "2027-06-07", "2027-07-05", "2027-07-20", "2027-08-07",
			"2027-08-16", "2027-10-18", "2027-11-01", "2027-11-15", "2027-12-08", "2027-12-25"},
	}
	for year, esperado := range casos {
		got := festivos(year)
		if len(got) != len(esperado) {
			t.Fatalf("%d: got %v, want %v", year, got, esperado)
		}
		for i := range got {
			if got[i] != esperado[i] {
				t.Fatalf("%d: got %v, want %v", year, got, esperado)
			}
		}
	}
}

func TestDeadline(t *testing.T) {
	casos := []struct {
		nombre     string
		programado Day
		esperado   string
	}{
		{"dia habil (miercoles)", Day{2026, time.December, 9}, "2026-12-10 12:00"},
		{"viernes salta al lunes", Day{2026, time.December, 4}, "2026-12-07 12:00"},
		{"viernes antes de lunes festivo", Day{2026, time.August, 14}, "2026-08-18 12:00"},
		{"miercoles antes de Jueves Santo", Day{2026, time.April, 1}, "2026-04-06 12:00"},
		{"Jueves Santo", Day{2026, time.April, 2}, "2026-04-06 12:00"},
		{"Viernes Santo", Day{2026, time.April, 3}, "2026-04-06 12:00"},
		{"fin de ano", Day{2026, time.December, 31}, "2027-01-04 12:00"},
	}
	for _, c := range casos {
		got := Deadline(c.programado)
		if s := got.Format("2006-01-02 15:04"); s != c.esperado {
			t.Errorf("%s: got %s, want %s", c.nombre, s, c.esperado)
		}
		if _, off := got.Zone(); off != -5*60*60 {
			t.Errorf("%s: zona %d, want -18000", c.nombre, off)
		}
	}
}
