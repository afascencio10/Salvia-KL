package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/datatypes"
)

func TestCierreTareaUpdatesGuardaUsuarioSinTocarRol(t *testing.T) {
	now := time.Date(2026, 11, 25, 15, 0, 0, 0, time.UTC)
	form := datatypes.JSON(`{"resultado":"aprobado"}`)

	updates := cierreTareaUpdates(form, now, "USR-SC-1", "")

	assert.Equal(t, "USR-SC-1", updates["assigned_user_id"])
	assert.Equal(t, "Done", updates["status"])
	assert.Equal(t, form, updates["form_data"])
	assert.Equal(t, now, updates["completed_at"])
	_, tocaRol := updates["assigned_role"]
	assert.False(t, tocaRol)
}

func TestCierreTareaUpdatesSinUsuarioNoAgregaClave(t *testing.T) {
	updates := cierreTareaUpdates(datatypes.JSON(`{}`), time.Now(), "  ", "")
	_, ok := updates["assigned_user_id"]
	assert.False(t, ok)
}

func TestCierreTareaUpdatesNoReemplazaPersona(t *testing.T) {
	updates := cierreTareaUpdates(datatypes.JSON(`{}`), time.Now(), "USR-SV", "USR-AM-PEDRO")
	_, ok := updates["assigned_user_id"]
	assert.False(t, ok)
}

// Asignar agente nace en el pool (assigned_user_id vacío, assigned_role sm).
// El cierre guarda el usuario de la sesión y no manda assigned_role, así el rol queda.
func TestCierreTareaUpdatesPoolAsignarAgente(t *testing.T) {
	updates := cierreTareaUpdates(datatypes.JSON(`{"agentId":"ag-1"}`), time.Now(), "USR-SM-1", "")

	assert.Equal(t, "USR-SM-1", updates["assigned_user_id"])
	_, tocaRol := updates["assigned_role"]
	assert.False(t, tocaRol)
}
