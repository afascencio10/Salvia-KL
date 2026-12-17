package service

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// EnlaceDepartamento es un Enlace Territorial (rol 'en') candidato para la
// decisión "Activar Enlace" del comité.
type EnlaceDepartamento struct {
	ICode    string `json:"icode" gorm:"column:general_user_i_code"`
	FullName string `json:"fullName" gorm:"column:full_name"`
}

// EnlacesDepartamentoCaso son los enlaces del departamento del caso y la
// ubicación del caso, para poder decirle al usuario dónde falta crear el enlace.
type EnlacesDepartamentoCaso struct {
	Enlaces      []EnlaceDepartamento `json:"enlaces"`
	Departamento string               `json:"departamento"`
	Municipio    string               `json:"municipio"`
}

// BuscarEnlacesDepartamentoCaso resuelve el departamento del caso (victim_case →
// town → city → department) y devuelve los usuarios activos con rol 'en' cuyo
// municipio de perfil está en ese departamento. Es la única regla para el modal
// "Decisiones del Comité" y para la validación al completarlo.
func BuscarEnlacesDepartamentoCaso(ctx context.Context, db *gorm.DB, caseID string) (EnlacesDepartamentoCaso, error) {
	out := EnlacesDepartamentoCaso{Enlaces: []EnlaceDepartamento{}}

	var ubic struct {
		Departamento string `gorm:"column:departamento"`
		Municipio    string `gorm:"column:municipio"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(d.department_name, '') AS departamento,
		       COALESCE(t.town_name, '')       AS municipio
		FROM salvia.victim_case vc
		LEFT JOIN security.town t       ON t.town_code = vc.victim_case_victim_town_code
		LEFT JOIN security.city ci      ON ci.city_id = t.city_id
		LEFT JOIN security.department d ON d.department_id = ci.department_id
		WHERE vc.victim_case_i_code = ?
		LIMIT 1`, caseID).Scan(&ubic).Error; err != nil {
		return out, err
	}
	out.Departamento = strings.TrimSpace(ubic.Departamento)
	out.Municipio = strings.TrimSpace(ubic.Municipio)

	if err := db.WithContext(ctx).Raw(`
		WITH caso_dept AS (
			SELECT ci.department_id AS department_id
			FROM salvia.victim_case vc
			JOIN security.town t ON t.town_code = vc.victim_case_victim_town_code
			JOIN security.city ci ON ci.city_id = t.city_id
			WHERE vc.victim_case_i_code = ?
			LIMIT 1
		)
		SELECT DISTINCT gu.general_user_i_code,
			   gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names AS full_name
		FROM security.general_user gu
		JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
		JOIN security.town et ON et.town_code = gup.general_user_profile_town
		JOIN security.city eci ON eci.city_id = et.city_id
		JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
		JOIN security.role r ON r.role_id = rr.role_id
		JOIN caso_dept cd ON cd.department_id = eci.department_id
		WHERE r.role_code = 'en'
		  AND gu.general_user_status = 'e'
		ORDER BY full_name ASC`, caseID).Scan(&out.Enlaces).Error; err != nil {
		return out, err
	}
	if out.Enlaces == nil {
		out.Enlaces = []EnlaceDepartamento{}
	}
	return out, nil
}

// MensajeSinEnlaceDepartamento explica por qué no se puede activar el enlace y
// qué crear. Lo usan el backend (error al completar) y, con el mismo texto, el modal.
func MensajeSinEnlaceDepartamento(departamento, municipio string) string {
	donde := "el departamento del caso"
	if departamento != "" {
		donde = "el departamento de " + departamento
	}
	if municipio != "" {
		donde += " (municipio del caso: " + municipio + ")"
	}
	return fmt.Sprintf("No hay un Enlace Territorial activo en %s. Para activar el enlace, primero cree o active un usuario con rol Enlace Territorial cuyo municipio de perfil sea de ese departamento.", donde)
}

// validarEnlaceComite se ejecuta al completar un comite_caso con la decisión
// "activar_enlace", con o sin barrera. Sin enlace elegido no se completa: antes,
// con barrera, la tarea quedaba Done, la barrera con enlace_activado y ningún
// enlace ni tarea articulacion_territorial (BUG-2). Si el departamento no tiene
// enlace, el error dice cuál es para que lo creen.
func (s *caseTaskService) validarEnlaceComite(ctx context.Context, caseID string, fd map[string]interface{}) error {
	enlaceID, _ := fd["enlaceId"].(string)
	if strings.TrimSpace(enlaceID) != "" {
		return nil
	}
	if s.db == nil {
		return ErrComiteEnlaceRequired
	}
	info, err := BuscarEnlacesDepartamentoCaso(ctx, s.db, caseID)
	if err != nil {
		return fmt.Errorf("CompleteWithFormData: buscar enlaces del departamento: %w", err)
	}
	if len(info.Enlaces) == 0 {
		return fmt.Errorf("%s", MensajeSinEnlaceDepartamento(info.Departamento, info.Municipio))
	}
	return ErrComiteEnlaceRequired
}
