package service

import (
	"bitsflow/internal/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/datatypes"
)

func TestTaskHasSolicitudChecklist(t *testing.T) {
	assert.False(t, taskHasSolicitudChecklist(nil))
	assert.False(t, taskHasSolicitudChecklist(datatypes.JSON(`{"solicitudes":[]}`)))
	assert.False(t, taskHasSolicitudChecklist(datatypes.JSON(`{"checklist":null}`)))
	assert.True(t, taskHasSolicitudChecklist(datatypes.JSON(`{"checklist":[]}`)))
	assert.True(t, taskHasSolicitudChecklist(datatypes.JSON(`{"checklist":[{"obligationId":"a","label":"A"}]}`)))
}

func TestObligacionesParaSolicitud(t *testing.T) {
	followUpID := "fu-1"
	rows := obligacionesParaSolicitud("ec-1", "agent-1", &followUpID, []solicitudItem{
		{ObligationID: "obl-1", Label: "Visita"},
		{ObligationID: "obl-1", Label: "Visita"},
		{ObligationID: "obl-2", Label: "Oficio"},
		{ObligationID: "otra", Label: "Acompañar"},
		{ObligationID: "otra", Label: "  "},
	}, map[string]bool{"obl-2": true})

	if assert.Len(t, rows, 3) {
		assert.Equal(t, "obl-1", *rows[0].EntityObligationID)
		assert.Equal(t, models.EntityCaseObligationStatusPendiente, rows[0].Status)
		assert.Equal(t, "ec-1", rows[0].EntityCaseID)
		assert.Equal(t, "agent-1", rows[0].CreatedByID)
		assert.Nil(t, rows[1].EntityObligationID)
		assert.Equal(t, "Acompañar", *rows[1].CustomLabel)
		assert.Nil(t, rows[2].EntityObligationID)
		assert.Equal(t, "Otra", *rows[2].CustomLabel)
	}

	assert.Empty(t, obligacionesParaSolicitud("ec-1", "agent-1", nil, nil, nil))
}

func TestSolicitudRequiereAprobacion(t *testing.T) {
	assert.False(t, solicitudRequiereAprobacion(nil))
	assert.False(t, solicitudRequiereAprobacion(datatypes.JSON(`{"checklist":[]}`)))
	assert.False(t, solicitudRequiereAprobacion(datatypes.JSON(`{"requiereAprobacionNotificaciones":false}`)))
	assert.True(t, solicitudRequiereAprobacion(datatypes.JSON(`{"checklist":[],"requiereAprobacionNotificaciones":true}`)))
}

func TestMensajeDeSolicitud(t *testing.T) {
	cuando := time.Date(2026, 11, 17, 10, 0, 0, 0, time.UTC)

	envio, ok := mensajeDeSolicitud(models.CaseTaskTypeSolicitudEntidad, datatypes.JSON(`{"hiloId":"h1"}`), &cuando)
	if assert.True(t, ok) {
		assert.Equal(t, "agente", envio.Lado)
		assert.Equal(t, solicitudTextoEnvio, envio.Texto)
		assert.Equal(t, cuando, envio.Fecha)
	}

	reenvio, ok := mensajeDeSolicitud(models.CaseTaskTypeAjustarSolicitudEntidad, datatypes.JSON(`{"comentario":"Corregí el texto"}`), &cuando)
	if assert.True(t, ok) {
		assert.Equal(t, "agente", reenvio.Lado)
		assert.Equal(t, "Corregí el texto", reenvio.Texto)
	}
	sinNota, ok := mensajeDeSolicitud(models.CaseTaskTypeAjustarSolicitudEntidad, datatypes.JSON(`{}`), &cuando)
	if assert.True(t, ok) {
		assert.Equal(t, solicitudTextoReenvio, sinNota.Texto)
	}

	_, ok = mensajeDeSolicitud(models.CaseTaskTypeAprobarSolicitudEntidad, datatypes.JSON(`{"resultado":"devuelto"}`), &cuando)
	assert.False(t, ok)
	devuelta, ok := mensajeDeSolicitud(models.CaseTaskTypeAprobarSolicitudEntidad, datatypes.JSON(`{"resultado":"devuelto","comentario":"Falta el radicado"}`), &cuando)
	if assert.True(t, ok) {
		assert.Equal(t, "notificaciones", devuelta.Lado)
		assert.Equal(t, "Falta el radicado", devuelta.Texto)
		assert.Equal(t, "devuelto", devuelta.Resultado)
	}
	aprobada, ok := mensajeDeSolicitud(models.CaseTaskTypeAprobarSolicitudEntidad, datatypes.JSON(`{"resultado":"aprobado"}`), &cuando)
	if assert.True(t, ok) {
		assert.Equal(t, "notificaciones", aprobada.Lado)
		assert.Equal(t, solicitudTextoAprobada, aprobada.Texto)
		assert.Equal(t, "aprobado", aprobada.Resultado)
	}

	remitida, ok := mensajeDeSolicitud(models.CaseTaskTypeRemitirSolicitudEntidad, datatypes.JSON(`{"hiloId":"h1"}`), &cuando)
	if assert.True(t, ok) {
		assert.Equal(t, "agente", remitida.Lado)
		assert.Equal(t, solicitudTextoRemitida, remitida.Texto)
	}
}
