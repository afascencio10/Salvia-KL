package service

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"bitsflow/internal/models"
)

// ─────────────────────────────────────────────────────────────────────────────
// Datos "ya en SALVIA" de la Entrevista de Caracterización: solo lectura.
//
// Las answers que el init precarga desde SALVIA se marcan con
// marcaPrecargaSoloLectura en answer.question_snapshot (columna que el motor de
// formularios dinámicos no usa). Con esa marca:
//   - el init devuelve al front los question_id de solo lectura para que
//     <dinamic-form> los muestre como dato visible (prop opt-in);
//   - SaveSection (solo para este formulario) conserva el valor precargado aunque
//     el cliente mande otro.
// Una pregunta sin dato en SALVIA no lleva marca: queda editable.
// ─────────────────────────────────────────────────────────────────────────────

// marcaPrecargaSoloLectura se escribe en answer.question_snapshot de las answers
// precargadas desde SALVIA.
const marcaPrecargaSoloLectura = "salvia:precarga-solo-lectura"

// conservarPrecargadasSoloLectura devuelve recibidas con el valor precargado
// restituido en las preguntas marcadas como solo lectura. existentes son las
// answers directas ya guardadas del submission. Función pura: no modifica los
// slices de entrada.
func conservarPrecargadasSoloLectura(existentes []models.Answer, recibidas []SaveAnswerInput) []SaveAnswerInput {
	bloqueadas := map[string]string{}
	for _, a := range existentes {
		if a.QuestionSnapshot != nil && *a.QuestionSnapshot == marcaPrecargaSoloLectura && strings.TrimSpace(a.Value) != "" {
			bloqueadas[a.QuestionID] = a.Value
		}
	}
	if len(bloqueadas) == 0 {
		return recibidas
	}
	out := make([]SaveAnswerInput, len(recibidas))
	for i, r := range recibidas {
		if v, ok := bloqueadas[r.QuestionID]; ok {
			r.Value = v
		}
		out[i] = r
	}
	return out
}

// idsSoloLecturaCaracterizacion devuelve los question_id marcados como solo
// lectura (con valor) en el submission.
func idsSoloLecturaCaracterizacion(ctx context.Context, db *gorm.DB, submissionID string) []string {
	ids := []string{}
	if strings.TrimSpace(submissionID) == "" {
		return ids
	}
	var rows []string
	if err := db.WithContext(ctx).Raw(`
		SELECT question_id::text
		  FROM salvia.answer
		 WHERE form_submission_id::text = ?
		   AND repeater_entry_id IS NULL
		   AND deleted_at IS NULL
		   AND question_snapshot = ?
		   AND COALESCE(value, '') <> ''
	`, submissionID, marcaPrecargaSoloLectura).Scan(&rows).Error; err != nil {
		return ids
	}
	return append(ids, rows...)
}
