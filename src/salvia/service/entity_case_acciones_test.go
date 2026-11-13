package service

import (
	"bitsflow/internal/models"
	"bitsflow/internal/repository"
	"context"
	"testing"
	"time"
)

// Bug 162: el detalle del agente no mostraba lo que respondió la entidad.
func TestAccionesConRespuestaCruzaChecklistYRespuesta(t *testing.T) {
	respuestas := &fakeObligationResponseRepo{
		checklistItems: []repository.EntityObligationChecklistItem{
			{EntityCaseID: "ec-1", EntityObligationID: "ob-1", Label: "Recepción de denuncia"},
			{EntityCaseID: "ec-1", EntityObligationID: "ob-2", Label: "Medidas de protección"},
		},
		respuestas: []models.EntityCaseObligationResponse{{
			EntityCaseID: "ec-1", EntityObligationID: "ob-1",
			Estado: models.EntityCaseObligationEstadoEnTramite, Radicado: ptr("NUNC-1"),
			Ampliacion: ptr("En revisión"), UpdatedAt: time.Now(),
		}},
	}
	svc := &entityCaseService{responseRepo: respuestas}

	got := svc.accionesConRespuesta(context.Background(), "ec-1")

	if len(got) != 2 {
		t.Fatalf("se esperaban 2 acciones, hubo %d", len(got))
	}
	if got[0].Estado != models.EntityCaseObligationEstadoEnTramite || got[0].Radicado != "NUNC-1" || got[0].Ampliacion != "En revisión" || got[0].EstadoLabel != "En trámite" {
		t.Fatalf("la acción respondida perdió la respuesta: %+v", got[0])
	}
	if got[1].Estado != "" || got[1].RespondedAt != nil {
		t.Fatalf("la acción sin respuesta no debería traer estado: %+v", got[1])
	}
}
