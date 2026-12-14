package security_ctrl

import (
	"os"
	"testing"

	"bitsflow/common/utils"
	security_daos "bitsflow/security/dao"
)

func TestSessionAccessChanged(t *testing.T) {
	// Nombre, correo y teléfono no entran en la comparación: si el acceso no cambia, la sesión sigue.
	if sessionAccessChanged(0, 0, "Riesgo alto", "Riesgo alto", "11", "11", 4, 4) {
		t.Fatal("sin cambio de rol, equipo, departamento ni sede no se cierra la sesión")
	}
	if !sessionAccessChanged(1, 0, "Riesgo alto", "Riesgo alto", "11", "11", 4, 4) {
		t.Fatal("quitar un rol cierra la sesión")
	}
	if !sessionAccessChanged(0, 1, "Riesgo alto", "Riesgo alto", "11", "11", 4, 4) {
		t.Fatal("agregar un rol cierra la sesión")
	}
	if !sessionAccessChanged(0, 0, "Riesgo alto", "Riesgo bajo", "11", "11", 4, 4) {
		t.Fatal("cambiar el equipo cierra la sesión")
	}
	if !sessionAccessChanged(0, 0, "Riesgo alto", "Riesgo alto", "11", "25", 4, 4) {
		t.Fatal("cambiar el departamento cierra la sesión")
	}
	if !sessionAccessChanged(0, 0, "Riesgo alto", "Riesgo alto", "11", "11", 4, 9) {
		t.Fatal("cambiar la sede cierra la sesión")
	}
}

func TestCleanRolesSameRoleKeepsSession(t *testing.T) {
	current := []security_daos.RoleDTO{{RoleICode: "role-op", RoleCode: "op"}}
	same := []security_daos.RoleDTO{{RoleICode: "role-op", RoleCode: "op"}}
	removed, added := cleanRoles(append([]security_daos.RoleDTO{}, current...), append([]security_daos.RoleDTO{}, same...))
	if sessionAccessChanged(len(removed), len(added), "Riesgo alto", "Riesgo alto", "", "", 0, 0) {
		t.Fatal("guardar el mismo rol no debe cerrar la sesión")
	}

	next := []security_daos.RoleDTO{{RoleICode: "role-sv", RoleCode: "sv"}}
	removed, added = cleanRoles(current, next)
	if !sessionAccessChanged(len(removed), len(added), "Riesgo alto", "Riesgo alto", "", "", 0, 0) {
		t.Fatal("pasar de operador a supervisor debe cerrar la sesión")
	}
}

func TestRoleCodeSetChanged(t *testing.T) {
	current := []security_daos.RoleDTO{{RoleCode: "op"}, {RoleCode: "ro"}}
	if roleCodeSetChanged(current, nil) {
		t.Fatal("sin roleCodes la petición no cambia roles")
	}
	if roleCodeSetChanged(current, []string{"ro", "op"}) {
		t.Fatal("el mismo conjunto de roles no cambia")
	}
	if !roleCodeSetChanged(current, []string{"sv"}) {
		t.Fatal("un rol distinto sí cambia")
	}
	if !roleCodeSetChanged(current, []string{"op"}) {
		t.Fatal("quitar un rol del conjunto sí cambia")
	}
}

func TestRoleChangeDropsOnlyThatSession(t *testing.T) {
	// El paquete de sesión escribe el archivo "sessions" en el directorio del test,
	// no en el del servidor. Se borra al terminar.
	t.Cleanup(func() { os.Remove("sessions") })

	const userICode = "user-icode-op-session-test"
	const userSession = "sid-op-activo"
	const adminSession = "sid-admin-activo"

	utils.AddCommonSession(userSession, &utils.CommonSession{
		UserICode:   userICode,
		SessionID:   userSession,
		CurrentRole: "op",
		Roles:       []string{"op"},
		Team:        "Riesgo alto",
	})
	utils.AddCommonSession(adminSession, &utils.CommonSession{
		UserICode:   "user-icode-ad-session-test",
		SessionID:   adminSession,
		CurrentRole: "ad",
		Roles:       []string{"ad"},
	})

	if !sessionAccessChanged(1, 1, "Riesgo alto", "Riesgo alto", "", "", 0, 0) {
		t.Fatal("el cambio de rol debería invalidar la sesión")
	}
	utils.RemoveCommonSessionsByUserICode(userICode)

	if _, err := utils.GetCommonSession(userSession); err == nil {
		t.Fatal("la sesión del usuario con rol cambiado debe desaparecer; la siguiente carga lo saca de la app")
	}
	if _, err := utils.GetCommonSession(adminSession); err != nil {
		t.Fatal("la sesión del admin que hizo el cambio debe seguir")
	}

	// Un guardado que no toca el acceso no llama a RemoveCommonSessionsByUserICode.
	if sessionAccessChanged(0, 0, "Riesgo alto", "Riesgo alto", "", "", 0, 0) {
		t.Fatal("cambiar solo datos de perfil no debe marcar la sesión")
	}
	if _, err := utils.GetCommonSession(adminSession); err != nil {
		t.Fatal("sin cambio de acceso la sesión sigue activa")
	}
}
