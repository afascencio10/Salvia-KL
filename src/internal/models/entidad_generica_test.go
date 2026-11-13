package models

import "testing"

func TestEntidadesGenericasUnicas(t *testing.T) {
	seenForm := map[string]bool{}
	seenCode := map[string]bool{}
	seenICode := map[string]bool{}
	list := EntidadesGenericas()
	if len(list) != 10 {
		t.Fatalf("se esperaban 10 entidades genéricas, hay %d", len(list))
	}
	for _, g := range list {
		if seenForm[g.SectorForm] || seenCode[g.SectorCode] || seenICode[g.ICode] {
			t.Fatalf("código repetido en %+v", g)
		}
		seenForm[g.SectorForm] = true
		seenCode[g.SectorCode] = true
		seenICode[g.ICode] = true
		if len(g.SectorCode) != 2 {
			t.Fatalf("el sector de %s no tiene dos letras", g.Nombre)
		}
	}
	if SectorFormAEntitySector("otras_instituciones") != "os" {
		t.Fatal("otras_instituciones debe seguir siendo os")
	}
	if g, ok := EntidadGenericaPorSector("otras_instituciones"); !ok || g.ICode != "generica-os" {
		t.Fatal("otras_instituciones debe usar la entidad genérica generica-os")
	}
	if SectorFormAEntitySector("educacion") != "ed" {
		t.Fatal("educacion debe mapear a ed")
	}
	if _, ok := EntidadGenericaPorSector("desconocido"); ok {
		t.Fatal("un sector desconocido no tiene genérica")
	}
}
