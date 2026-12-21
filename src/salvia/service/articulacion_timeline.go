package service

import (
	"context"
	"log"
	"strings"
)

// AJU-10: la gestión de la enlace territorial se ve en el timeline del caso con
// todo lo que registró al cerrar la tarea (no solo el compromiso) y con su nombre.

// descripcionGestionEnlace arma el texto del evento de timeline de una gestión
// completada por la enlace territorial.
func descripcionGestionEnlace(fd *articulacionFormPayload) string {
	partes := []string{"Gestión de la enlace territorial."}
	if c := strings.TrimSpace(fd.Compromiso); c != "" {
		partes = append(partes, "Compromiso: "+c)
	} else {
		partes = append(partes, "Sin compromiso registrado.")
	}
	if f := fechaDMY(fd.FechaContacto); f != "" {
		partes = append(partes, "Fecha de contacto: "+f)
	}
	if fd.RequiereSeguimiento != nil && *fd.RequiereSeguimiento {
		seg := "Requiere seguimiento"
		if f := fechaDMY(fd.FechaSeguimiento); f != "" {
			seg += " el " + f
		}
		partes = append(partes, seg)
	}
	if sr := strings.TrimSpace(fd.SugerenciasRemision); sr != "" {
		partes = append(partes, "Sugerencia de remisión: "+sr)
	}
	return strings.Join(partes, "\n")
}

// fechaDMY convierte "YYYY-MM-DD..." a "DD/MM/YYYY" sin tocar la zona horaria
// (son fechas del formulario). Si no tiene ese formato la devuelve tal cual.
func fechaDMY(s string) string {
	s = strings.TrimSpace(s)
	if len(s) < 10 || s[4] != '-' || s[7] != '-' {
		return s
	}
	return s[8:10] + "/" + s[5:7] + "/" + s[0:4]
}

// nombreUsuarioEnlace resuelve el nombre completo del usuario. assigned_user_id
// guarda el i_code o el general_user_id, por eso busca por ambos.
func (s *caseTaskService) nombreUsuarioEnlace(ctx context.Context, userID string) string {
	if s.db == nil || strings.TrimSpace(userID) == "" {
		return ""
	}
	var nombre string
	err := s.db.WithContext(ctx).Raw(`
		SELECT TRIM(gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names)
		FROM security.general_user gu
		JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
		WHERE gu.general_user_i_code = ? OR gu.general_user_id::text = ?
		LIMIT 1`, userID, userID).Scan(&nombre).Error
	if err != nil {
		log.Printf("[CaseTaskService] WARN: nombre del enlace %s: %v", userID, err)
		return ""
	}
	return strings.TrimSpace(nombre)
}
