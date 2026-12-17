package repository

import (
	"regexp"
	"strings"
)

// REQ-1 «Origen del reporte»: quién hizo el reporte. victim_contact_reporter_role guarda el
// rol de sesión de quien reportó (NULL o vacío = formulario público, sin sesión) y
// victim_contact_general_user su icode. Lo usan el listado de reportes y la descarga.

// reportOriginRoleExpr rol de quien reportó, NULL si fue externo.
const reportOriginRoleExpr = `NULLIF(btrim(vc.victim_contact_reporter_role), '')`

// reportOriginSelectCols columnas para armar la etiqueta (alias reporter_*). Subconsultas
// para no tocar los JOIN ni el conteo de las consultas que lo usan.
// Todas devuelven ” en vez de NULL (” en reporter_role = externo).
const reportOriginSelectCols = `
    COALESCE(` + reportOriginRoleExpr + `, '') AS reporter_role,
    COALESCE((SELECT r.role_name FROM security.role r
      WHERE r.role_code = ` + reportOriginRoleExpr + ` LIMIT 1), '') AS reporter_role_name,
    COALESCE((SELECT btrim(COALESCE(p.general_user_profile_names, '') || ' ' || COALESCE(p.general_user_profile_last_names, ''))
       FROM security.general_user u
       JOIN security.general_user_profile p ON p.general_user_profile_id = u.general_user_general_user_profile
      WHERE ` + reportOriginRoleExpr + ` IS NOT NULL
        AND ` + reportOriginUserMatch + ` LIMIT 1), '') AS reporter_name,
    COALESCE((SELECT eb.entity_branch_name
       FROM security.general_user u
       JOIN salvia.entity_branch eb ON eb.entity_branch_id = u.entity_branch_id
      WHERE ` + reportOriginRoleExpr + ` IS NOT NULL
        AND ` + reportOriginUserMatch + ` LIMIT 1), '') AS reporter_entity
`

// reportOriginUserMatch el usuario se guarda por i_code, pero en otras columnas del sistema
// a veces quedó el general_user_id; se aceptan ambos para no perder el nombre.
const reportOriginUserMatch = `(u.general_user_i_code = vc.victim_contact_general_user
             OR u.general_user_id::text = vc.victim_contact_general_user)`

// ReportOriginExterno valor del filtro y etiqueta para reportes sin sesión.
const ReportOriginExterno = "externo"

// reportOriginRoleLabels etiqueta por rol (mismos textos que victim_contact_v2_reporter_role_*
// en salvia/config/Locale.go). Otro rol usa role_name de security.role.
var reportOriginRoleLabels = map[string]string{
	"en": "Enlace territorial",
	"op": "Agente integral",
	"et": "Entidad",
}

// ReportOriginLabel arma «Externo», «Enlace territorial - Juan Pérez» o, para el rol
// Entidad, «Entidad - Fiscalía Seccional X - Juan Pérez». Las partes vacías se omiten.
func ReportOriginLabel(roleCode, roleName, reporterName, entityName string) string {
	roleCode = strings.TrimSpace(roleCode)
	if roleCode == "" {
		return "Externo"
	}
	label := reportOriginRoleLabels[roleCode]
	if label == "" {
		label = strings.TrimSpace(roleName)
	}
	if label == "" {
		label = roleCode
	}
	parts := []string{label}
	if roleCode == "et" {
		if e := strings.TrimSpace(entityName); e != "" {
			parts = append(parts, e)
		}
	}
	if n := strings.TrimSpace(reporterName); n != "" {
		parts = append(parts, n)
	}
	return strings.Join(parts, " - ")
}

var reportOriginFilterValue = regexp.MustCompile(`^[a-z]{1,8}$`)

// reportOriginFilterClause filtro «Origen del reporte»: "externo" o un código de rol.
// Un valor que no parece código no filtra (ok=false).
func reportOriginFilterClause(value string) (clause string, args []interface{}, ok bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == ReportOriginExterno {
		return reportOriginRoleExpr + " IS NULL", nil, true
	}
	if !reportOriginFilterValue.MatchString(value) {
		return "", nil, false
	}
	return reportOriginRoleExpr + " = ?", []interface{}{value}, true
}
