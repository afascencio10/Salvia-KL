package repository

import (
	"strings"
	"testing"
)

// La tabla muestra el nombre de la entidad, así que el filtro tiene que buscar ahí.
func TestFiltroEntidadBuscaPorNombreDeLaEntidad(t *testing.T) {
	where, args := buildRelationsWhere(EntityLetterListFilter{Entidad: "Fiscal"})
	for _, col := range []string{"el.entidad", "eb.entity_branch_name"} {
		if !strings.Contains(where, col+" ILIKE ?") {
			t.Fatalf("el filtro no busca en %s: %s", col, where)
		}
	}
	if strings.Count(where, "?") != len(args) {
		t.Errorf("marcadores y argumentos no cuadran: %q %v", where, args)
	}
}

// El detalle del caso pide la lista con ListAll: sin estas condiciones saldrían todos los oficios.
func TestFiltroPorCasoYBarrera(t *testing.T) {
	for col, filter := range map[string]EntityLetterListFilter{
		"el.case_id":    {CaseID: "c1", ListAll: true},
		"el.barrier_id": {BarrierID: "b1", ListAll: true},
	} {
		where, args := buildRelationsWhere(filter)
		if !strings.Contains(where, col+" = ?") || len(args) != 1 {
			t.Errorf("no se limita por %s: %q %v", col, where, args)
		}
	}
}
