package repository

import (
	"bitsflow/internal/models"
	"context"
	"log"
	"strings"
)

// EmergencyReferralView AJU-3: una remisión a medidas de emergencia del caso, con su
// estado en texto, quién la remitió y su historial de movimientos (trazabilidad). El
// detalle del caso agrupa las medidas bajo esta remisión en vez de listarlas sueltas.
// Si la devolvieron, RejectionReason / ReviewConcept / ReviewResult traen el motivo.
type EmergencyReferralView struct {
	models.EmergencyMeasureReferral
	StatusLabel     string                         `json:"statusLabel"`
	SubmittedByName string                         `json:"submittedByName"`
	Events          []models.EmergencyMeasureEvent `json:"events"`
}

// loadEmergencyReferrals devuelve las remisiones de las medidas dadas (una por
// referral_id), de la más antigua a la más reciente. Nunca falla el detalle del caso:
// ante un error registra el aviso y devuelve la lista vacía.
func (r *caseDetailRepository) loadEmergencyReferrals(ctx context.Context, caseICode string, measures []models.EmergencyMeasure) []EmergencyReferralView {
	out := []EmergencyReferralView{}
	ids := []string{}
	seen := map[string]bool{}
	for _, m := range measures {
		if m.ReferralID == nil || strings.TrimSpace(*m.ReferralID) == "" || seen[*m.ReferralID] {
			continue
		}
		seen[*m.ReferralID] = true
		ids = append(ids, *m.ReferralID)
	}
	if len(ids) == 0 {
		return out
	}

	var refs []models.EmergencyMeasureReferral
	if err := r.db.WithContext(ctx).
		Where("id IN ? AND case_id = ?", ids, caseICode).
		Order("created_at ASC").
		Find(&refs).Error; err != nil {
		log.Printf("[CaseDetail] WARN: remisiones de medidas de emergencia del caso %s: %v", caseICode, err)
		return out
	}

	var events []models.EmergencyMeasureEvent
	if err := r.db.WithContext(ctx).
		Where("referral_id IN ?", ids).
		Order("created_at ASC").
		Find(&events).Error; err != nil {
		log.Printf("[CaseDetail] WARN: historial de remisiones del caso %s: %v", caseICode, err)
	}
	eventsByRef := map[string][]models.EmergencyMeasureEvent{}
	for _, e := range events {
		eventsByRef[e.ReferralID] = append(eventsByRef[e.ReferralID], e)
	}

	// Nombre de quien remitió: submitted_by guarda el i_code o el id del usuario.
	submitters := []string{}
	for _, ref := range refs {
		if ref.SubmittedBy != nil && strings.TrimSpace(*ref.SubmittedBy) != "" {
			submitters = append(submitters, *ref.SubmittedBy)
		}
	}
	names := map[string]string{}
	if len(submitters) > 0 {
		var rows []struct {
			ICode string `gorm:"column:i_code"`
			ID    string `gorm:"column:id"`
			Name  string `gorm:"column:name"`
		}
		err := r.db.WithContext(ctx).Raw(`
			SELECT gu.general_user_i_code AS i_code,
			       gu.general_user_id::text AS id,
			       btrim(COALESCE(p.general_user_profile_names, '') || ' ' || COALESCE(p.general_user_profile_last_names, '')) AS name
			FROM security.general_user gu
			JOIN security.general_user_profile p ON p.general_user_profile_id = gu.general_user_general_user_profile
			WHERE gu.general_user_i_code IN ? OR gu.general_user_id::text IN ?`, submitters, submitters).Scan(&rows).Error
		if err != nil {
			log.Printf("[CaseDetail] WARN: nombres de quien remitió las medidas del caso %s: %v", caseICode, err)
		}
		for _, row := range rows {
			names[row.ICode] = row.Name
			names[row.ID] = row.Name
		}
	}

	for _, ref := range refs {
		view := EmergencyReferralView{
			EmergencyMeasureReferral: ref,
			StatusLabel:              models.EmergencyReferralStatusLabel(ref.Status),
			Events:                   eventsByRef[ref.ID],
		}
		if view.Events == nil {
			view.Events = []models.EmergencyMeasureEvent{}
		}
		if ref.SubmittedBy != nil {
			view.SubmittedByName = names[*ref.SubmittedBy]
		}
		out = append(out, view)
	}
	return out
}
