package salvia_config

import "testing"

// El listado de casos le abre al administrador (get_list_cases) y el detalle lo
// rechazaba con 401, porque CheckPermission responde 401 a cualquier rol ausente
// del mapa. Si alguien le quita ad al detalle, vuelve el callejón sin salida.
func TestAdminAbreListadoYDetalleDelCaso(t *testing.T) {
	for _, permiso := range []string{"get_list_cases", "get_case_detail_sv"} {
		if !PermissionsByRole[permiso]["ad"] {
			t.Errorf("el administrador debe estar en %s", permiso)
		}
	}
}

// Dar acceso para ver no es dar acceso para escribir: crear o actualizar casos
// y registrar seguimientos siguen siendo de otros roles.
func TestAdminSigueSinPermisosDeEscrituraDeCasos(t *testing.T) {
	for _, permiso := range []string{"set_follow_up", "set_follow_up_entry", "update_victim_case", "approve_victim_case"} {
		if PermissionsByRole[permiso]["ad"] {
			t.Errorf("el administrador no debe estar en %s: solo se le abrió la consulta del detalle", permiso)
		}
	}
}
