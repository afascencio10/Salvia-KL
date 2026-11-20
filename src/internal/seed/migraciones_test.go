package seed

import (
	"os"
	"strings"
	"testing"
)

func TestPreparaMigracionRechazaLoQueBorra(t *testing.T) {
	for _, sql := range []string{
		"ALTER TABLE a DROP COLUMN b;", "truncate salvia.x;", "DELETE FROM salvia.x WHERE true;", "drop table x;",
	} {
		if _, err := preparaMigracion("m.sql", sql); err == nil {
			t.Errorf("debía rechazar %q", sql)
		}
	}
	// Un comentario que menciona DROP no cuenta.
	if _, err := preparaMigracion("m.sql", "-- no hace DROP de nada\nSELECT 1;"); err != nil {
		t.Errorf("rechazó un comentario: %v", err)
	}
}

// Las migraciones reales del repo deben pasar la guarda y quedar sin el
// BEGIN/COMMIT propio (la transacción la pone EnsureMigraciones).
func TestMigracionesDelRepoSePuedenAplicarSolas(t *testing.T) {
	archivos, err := os.ReadDir("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	vistas := 0
	for _, a := range archivos {
		if !nombreMigracion.MatchString(a.Name()) {
			continue
		}
		raw, _ := os.ReadFile("../../migrations/" + a.Name())
		sql, err := preparaMigracion(a.Name(), string(raw))
		if err != nil {
			t.Errorf("%v", err)
			continue
		}
		if controlTx.MatchString(sql) {
			t.Errorf("%s: sigue con BEGIN/COMMIT propio", a.Name())
		}
		if !strings.Contains(strings.ToUpper(sql), "IF NOT EXISTS") && !strings.Contains(strings.ToUpper(sql), "WHERE NOT EXISTS") {
			t.Errorf("%s: no parece idempotente", a.Name())
		}
		vistas++
	}
	if vistas != 3 {
		t.Errorf("esperaba 3 migraciones fechadas y encontré %d", vistas)
	}
}
