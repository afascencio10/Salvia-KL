package repository

import (
	"bitsflow/internal/models"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

var ErrVictimContactNotFound = errors.New("reporte no encontrado")
var ErrVictimContactAlreadyClosed = errors.New("el reporte ya está cerrado")
var ErrSchemeNotComplete = errors.New("el esquema 3x3 no está completo todavía")
var ErrCloseReasonNotFound = errors.New("motivo de cierre no encontrado")

// ErrVictimContactHasDraft: el reporte tiene un borrador de caso de Registro V3 (bo/in).
// No admite más intentos ni cierres distintos de co y dp.
var ErrVictimContactHasDraft = errors.New("el reporte tiene un borrador de caso iniciado")

// CloseReasonLegacy — "código" sintético que se devuelve para los reportes invalidados
// por el flujo legado (no existe como fila de enum): hace que el modal abra en 'cerrado'.
const CloseReasonLegacy = "legado"

// closeReasonLabels — texto en UI de cada motivo de cierre (related-tables.md). La
// observación (co/dp) se concatena en el cliente, no aquí.
var closeReasonLabels = map[string]string{
	"ni": "Inválido por No información Mínima",
	"rp": "Inválido por Cierre por reporte de prueba",
	"nc": "Inválido por Cierre por no contacto",
	"co": "Inválido por Cierre por no competencia",
	"dp": "Inválido por Cierre por decisión de la persona",
	"ap": "Válido - Apertura de Caso Salvia",
}

// VictimContactsManagementRepository acceso a datos para el detalle,
// intentos y cierre de un reporte (gestion-reporte-modal). Ver
// DocsMD/Componentes/Gestion Reporte Modal/related-tables.md.
type VictimContactsManagementRepository interface {
	GetDetail(ctx context.Context, icode string) (*models.ReportDetailExt, error)
	// InsertAttempt registra el intento y su hito del timeline en una transacción (WP-1 T6).
	InsertAttempt(ctx context.Context, icode, result, agentICode string) (intentosHoy int, diasCompletos int, err error)
	// Close cierra el reporte y escribe el hito de cierre en una transacción; agentICode es quien cierra (WP-1 T6).
	Close(ctx context.Context, icode, closeReasonCode, observation, agentICode string) (categoryLabel string, err error)
}

type victimContactsManagementRepository struct {
	db *gorm.DB
}

func NewVictimContactsManagementRepository(db *gorm.DB) VictimContactsManagementRepository {
	return &victimContactsManagementRepository{db: db}
}

type victimContactRow struct {
	ID                      int64   `gorm:"column:victim_contact_id"`
	ICode                   string  `gorm:"column:victim_contact_i_code"`
	Names                   string  `gorm:"column:victim_contact_names"`
	LastNames               string  `gorm:"column:victim_contact_last_names"`
	AgentID                 *string `gorm:"column:victim_contact_agent_id"`
	CloseReasonID           *int64  `gorm:"column:victim_contact_close_reason"`
	CloseReasonCode         *string `gorm:"column:close_reason_code"`
	CloseReasonName         *string `gorm:"column:close_reason_name"`
	CloseObservation        *string `gorm:"column:victim_contact_close_observation"`
	LegacyStatus            string  `gorm:"column:victim_contact_status"`
	LegacyStatusDescription *string `gorm:"column:victim_contact_status_description"`
	ReportType              *string `gorm:"column:report_type"`
	ReporterNames           *string `gorm:"column:reporter_names"`
	ReporterLast            *string `gorm:"column:reporter_last_names"`
	Parentesco              *string `gorm:"column:parentesco"`
	ReporterEmail           *string `gorm:"column:reporter_email"`
	Telefono                *string `gorm:"column:telefono"`
	AjusteRazonable         *string `gorm:"column:ajuste_razonable"`
	Hechos                  *string `gorm:"column:descripcion_hechos"`
	Radicado                *string `gorm:"column:radicado"`
	ReportTypeCode          *string `gorm:"column:report_type_code"`
	DraftCaseICode          *string `gorm:"column:draft_case_icode"`
	LinkedStatus            *string `gorm:"column:linked_status"`
	HasLinkedCase           bool    `gorm:"column:has_linked_case"`
}

// GetDetail carga el reporte + su origen (form1/form2/form2_v2, GAP-1) + historial de intentos +
// contadores del esquema 3x3. Parentesco y ajustes razonables se devuelven como clave de traducción
// `categoría_código` (la misma que usa el wizard); el servicio las convierte a texto con Locale.
func (r *victimContactsManagementRepository) GetDetail(ctx context.Context, icode string) (*models.ReportDetailExt, error) {
	const query = `
		SELECT
			vc.victim_contact_id,
			vc.victim_contact_i_code,
			vc.victim_contact_names,
			vc.victim_contact_last_names,
			vc.victim_contact_agent_id,
			vc.victim_contact_close_reason,
			closeEnum.victim_case_form2_enums_code AS close_reason_code,
			closeEnum.victim_case_form2_enums_name AS close_reason_name,
			vc.victim_contact_close_observation,
			vc.victim_contact_status,
			vc.victim_contact_status_description,
			vc.victim_contact_radicado AS radicado,
			(` + reportTypeSelect + `) AS report_type,
			(SELECT e.victim_case_form2_enums_code
			   FROM salvia.victim_contact_form2 vf
			   JOIN salvia.victim_case_form2_enums e ON e.victim_case_form2_enums_id = vf.victim_contact_form2_report_type
			  WHERE vf.victim_contact_form2_victim_contact = vc.victim_contact_id
			    AND e.victim_case_form2_enums_category = 'victim_case_form2_report_type_v2'
			  ORDER BY vf.victim_contact_form2_id DESC LIMIT 1) AS report_type_code,
			(SELECT c.victim_case_i_code FROM salvia.victim_case c
			  WHERE c.victim_case_victim_contact = vc.victim_contact_id AND c.victim_case_status IN ('bo', 'in')
			  ORDER BY c.victim_case_creation_date DESC, c.victim_case_id DESC LIMIT 1) AS draft_case_icode,
			(SELECT c.victim_case_status FROM salvia.victim_case c
			  WHERE c.victim_case_victim_contact = vc.victim_contact_id AND c.victim_case_status IN ('bo', 'in', 'te', 'cd')
			  ORDER BY c.victim_case_creation_date DESC, c.victim_case_id DESC LIMIT 1) AS linked_status,
			EXISTS (SELECT 1 FROM salvia.victim_case c WHERE c.victim_case_victim_contact = vc.victim_contact_id) AS has_linked_case,
			(SELECT vf.victim_contact_form2_reporter_names FROM salvia.victim_contact_form2_v2 v2
			   JOIN salvia.victim_contact_form2 vf ON vf.victim_contact_form2_id = v2.victim_contact_form2_v2_victim_contact_form2
			  WHERE vf.victim_contact_form2_victim_contact = vc.victim_contact_id LIMIT 1) AS reporter_names,
			(SELECT v2.victim_contact_form2_v2_reporter_last_names FROM salvia.victim_contact_form2_v2 v2
			   JOIN salvia.victim_contact_form2 vf ON vf.victim_contact_form2_id = v2.victim_contact_form2_v2_victim_contact_form2
			  WHERE vf.victim_contact_form2_victim_contact = vc.victim_contact_id LIMIT 1) AS reporter_last_names,
			(SELECT pe.victim_case_form2_enums_category || '_' || pe.victim_case_form2_enums_code FROM salvia.victim_contact_form2_v2 v2
			   JOIN salvia.victim_contact_form2 vf ON vf.victim_contact_form2_id = v2.victim_contact_form2_v2_victim_contact_form2
			   LEFT JOIN salvia.victim_case_form2_enums pe ON pe.victim_case_form2_enums_id = v2.victim_contact_form2_v2_parentesco
			  WHERE vf.victim_contact_form2_victim_contact = vc.victim_contact_id LIMIT 1) AS parentesco,
			(SELECT v2.victim_contact_form2_v2_reporter_email FROM salvia.victim_contact_form2_v2 v2
			   JOIN salvia.victim_contact_form2 vf ON vf.victim_contact_form2_id = v2.victim_contact_form2_v2_victim_contact_form2
			  WHERE vf.victim_contact_form2_victim_contact = vc.victim_contact_id LIMIT 1) AS reporter_email,
			COALESCE(
				(SELECT NULLIF(vf.victim_contact_form2_victim_col_phone, 0)::text FROM salvia.victim_contact_form2 vf
				  WHERE vf.victim_contact_form2_victim_contact = vc.victim_contact_id
				  ORDER BY vf.victim_contact_form2_id DESC LIMIT 1),
				(SELECT NULLIF(vf.victim_contact_form2_reporter_phone, 0)::text FROM salvia.victim_contact_form2 vf
				  WHERE vf.victim_contact_form2_victim_contact = vc.victim_contact_id
				  ORDER BY vf.victim_contact_form2_id DESC LIMIT 1),
				(SELECT vf1.victim_contact_form1_phone FROM salvia.victim_contact_form1 vf1
				  WHERE vf1.victim_contact_form1_victim_contact = vc.victim_contact_id
				  ORDER BY vf1.victim_contact_form1_id DESC LIMIT 1)
			) AS telefono,
			(SELECT string_agg(e.victim_case_form2_enums_category || '_' || e.victim_case_form2_enums_code, ', ')
			   FROM salvia.victim_contact_form2 vf
			   JOIN salvia.rel_victim_case_form2_enums_victim_contact_form2 rel
			     ON rel.victim_contact_form2_id = vf.victim_contact_form2_id
			   JOIN salvia.victim_case_form2_enums e ON e.victim_case_form2_enums_id = rel.victim_case_form2_enums_id
			  WHERE vf.victim_contact_form2_victim_contact = vc.victim_contact_id) AS ajuste_razonable,
			COALESCE(
				(SELECT vf.victim_contact_form2_facts_description FROM salvia.victim_contact_form2 vf
				  WHERE vf.victim_contact_form2_victim_contact = vc.victim_contact_id
				  ORDER BY vf.victim_contact_form2_id DESC LIMIT 1),
				(SELECT vf1.victim_contact_form1_facts_description FROM salvia.victim_contact_form1 vf1
				  WHERE vf1.victim_contact_form1_victim_contact = vc.victim_contact_id
				  ORDER BY vf1.victim_contact_form1_id DESC LIMIT 1)
			) AS descripcion_hechos
		FROM salvia.victim_contact vc
		LEFT JOIN salvia.victim_case_form2_enums closeEnum
		       ON closeEnum.victim_case_form2_enums_id = vc.victim_contact_close_reason
		WHERE vc.victim_contact_i_code = ?
	`

	var row victimContactRow
	if err := r.db.WithContext(ctx).Raw(query, icode).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ICode == "" {
		return nil, ErrVictimContactNotFound
	}

	var attempts []struct {
		Date      time.Time `gorm:"column:victim_contact_attempt_date"`
		Result    string    `gorm:"column:victim_contact_attempt_result"`
		AgentName string    `gorm:"column:agent_name"`
	}
	const attemptsQuery = `
		SELECT vca.victim_contact_attempt_date, vca.victim_contact_attempt_result,
		       COALESCE(gup.general_user_profile_names || ' ' || gup.general_user_profile_last_names, '') AS agent_name
		FROM salvia.victim_contact_attempt vca
		LEFT JOIN security.general_user gu ON gu.general_user_i_code = vca.victim_contact_attempt_agent
		LEFT JOIN security.general_user_profile gup ON gup.general_user_profile_id = gu.general_user_general_user_profile
		WHERE vca.victim_contact_attempt_victim_contact = ?
		  AND vca.victim_contact_attempt_deleted_at IS NULL
		ORDER BY vca.victim_contact_attempt_date ASC
	`
	if err := r.db.WithContext(ctx).Raw(attemptsQuery, icode).Scan(&attempts).Error; err != nil {
		return nil, err
	}

	items := make([]models.ReportAttemptItem, len(attempts))
	intentosHoy := 0
	fallidosPorDia := map[string]int{}
	today := time.Now().In(bogotaLocation()).Format("2006-01-02")
	for i, a := range attempts {
		items[i] = models.ReportAttemptItem{Date: a.Date, Result: a.Result, AgentName: a.AgentName}
		if a.Result == "fallido" {
			dia := a.Date.In(bogotaLocation()).Format("2006-01-02")
			fallidosPorDia[dia]++
			if dia == today {
				intentosHoy++
			}
		}
	}
	diasCompletos := 0
	for _, n := range fallidosPorDia {
		if n >= 3 {
			diasCompletos++
		}
	}

	nombreMostrado := strings.TrimSpace(row.Names + " " + row.LastNames)
	closeCategory := ""
	closeCode := derefStr(row.CloseReasonCode)
	closeLabel := closeReasonLabels[closeCode]
	if closeCode != "" {
		if closeCode == "ap" {
			closeCategory = "Válido"
		} else {
			closeCategory = "Inválido"
		}
	} else if row.LegacyStatus == victimContactLegacyInvalidated {
		// Reporte invalidado por el flujo legado de /salvia/primer_contacto: se lee como
		// "Cerrado - inválido" de solo lectura, con su descripción como motivo (related-tables.md).
		closeCode = CloseReasonLegacy
		closeCategory = "Inválido"
		closeLabel = strings.TrimSpace(derefStr(row.LegacyStatusDescription))
		if closeLabel == "" {
			closeLabel = "Invalidado en el flujo anterior"
		}
	}

	// Estado derivado (T7): sin motivo de cierre, un caso de Registro V3 vinculado ya terminado o cerrado
	// (te/cd) se lee como «Cerrado — válido» (Apertura de Caso Salvia) sin que nadie lo cierre a mano; uno en
	// bo/in es el borrador iniciado. Un caso de otro flujo no cambia el estado.
	linkedStatus := derefStr(row.LinkedStatus)
	if closeCode == "" && (linkedStatus == "te" || linkedStatus == "cd") {
		closeCode = "ap"
		closeCategory = "Válido"
		closeLabel = closeReasonLabels["ap"]
	}
	draftCaseIcode := ""
	if closeCode == "" && (linkedStatus == "bo" || linkedStatus == "in") {
		draftCaseIcode = derefStr(row.DraftCaseICode)
	}

	reportTypeCode := derefStr(row.ReportTypeCode)
	canManage := closeCode == "" && draftCaseIcode == ""
	canConvert := canManage && !row.HasLinkedCase && (reportTypeCode == "v" || reportTypeCode == "r" || reportTypeCode == "fm")

	return &models.ReportDetailExt{
		ReportDetail: models.ReportDetail{
			ICode:             row.ICode,
			NombreMostrado:    nombreMostrado,
			ReportType:        derefStr(row.ReportType),
			ReporterNames:     derefStr(row.ReporterNames),
			ReporterLastNames: derefStr(row.ReporterLast),
			Parentesco:        derefStr(row.Parentesco),
			Telefono:          derefStr(row.Telefono),
			ReporterEmail:     derefStr(row.ReporterEmail),
			AjusteRazonable:   derefStr(row.AjusteRazonable),
			DescripcionHechos: derefStr(row.Hechos),
			Attempts:          items,
			IntentosHoy:       intentosHoy,
			DiasCompletos:     diasCompletos,
			CloseReasonCode:   closeCode,
			CloseReasonLabel:  closeLabel,
			CloseCategory:     closeCategory,
			CloseObservation:  derefStr(row.CloseObservation),
			CanManage:         canManage,
		},
		Radicado:       derefStr(row.Radicado),
		ReportTypeCode: reportTypeCode,
		DraftCaseIcode: draftCaseIcode,
		CanConvert:     canConvert,
	}, nil
}

func bogotaLocation() *time.Location {
	loc, err := time.LoadLocation("America/Bogota")
	if err != nil {
		return time.UTC
	}
	return loc
}

// lockOpenVictimContact lee el reporte con FOR UPDATE dentro de la transacción tx
// (serializa intentos y cierres concurrentes del mismo reporte) y devuelve
// ErrVictimContactNotFound si no existe o ErrVictimContactAlreadyClosed si ya tiene
// motivo de cierre o fue invalidado en el flujo legado.
// permitDraft deja pasar un caso vinculado en bo o in: solo lo usa el cierre co/dp.
func lockOpenVictimContact(tx *gorm.DB, icode string, permitDraft bool) error {
	var vc struct {
		ID          int64  `gorm:"column:victim_contact_id"`
		ICode       string `gorm:"column:victim_contact_i_code"`
		CloseReason *int64 `gorm:"column:victim_contact_close_reason"`
		Status      string `gorm:"column:victim_contact_status"`
	}
	if err := tx.Raw(`SELECT victim_contact_id, victim_contact_i_code, victim_contact_close_reason, victim_contact_status FROM salvia.victim_contact WHERE victim_contact_i_code = ? FOR UPDATE`, icode).Scan(&vc).Error; err != nil {
		return err
	}
	if vc.ICode == "" {
		return ErrVictimContactNotFound
	}
	if vc.CloseReason != nil || vc.Status == victimContactLegacyInvalidated {
		return ErrVictimContactAlreadyClosed
	}

	// T7: con un caso de Registro V3 vinculado. Terminado o cerrado (te/cd): el reporte se lee como
	// cerrado (409). Borrador o iniciado (bo/in): no admite más intentos ni cierres distintos de co/dp
	// (409, ErrVictimContactHasDraft). Esos dos cierres pasan con permitDraft y no cancelan el caso.
	var linkedStatus string
	if err := tx.Raw(`
		SELECT c.victim_case_status FROM salvia.victim_case c
		 WHERE c.victim_case_victim_contact = ? AND c.victim_case_status IN ('bo', 'in', 'te', 'cd')
		 ORDER BY c.victim_case_creation_date DESC, c.victim_case_id DESC LIMIT 1`, vc.ID).Scan(&linkedStatus).Error; err != nil {
		return err
	}
	switch linkedStatus {
	case "te", "cd":
		return ErrVictimContactAlreadyClosed
	case "bo", "in":
		if !permitDraft {
			return ErrVictimContactHasDraft
		}
	}
	return nil
}

// InsertAttempt registra un intento y recalcula los contadores del esquema
// 3x3. "Día completo" = día con >= 3 intentos fallidos — ver corrección
// 2026-10-12 en related-tables.md.
//
// WP-1 T6: todo ocurre en UNA transacción junto con el hito del reporte en el
// timeline («Intento de contacto fallido» o «Contacto logrado»); si el evento
// falla se revierte el intento, para mantener «un evento por hito».
func (r *victimContactsManagementRepository) InsertAttempt(ctx context.Context, icode, result, agentICode string) (int, int, error) {
	var intentosHoy, diasCompletos int
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockOpenVictimContact(tx, icode, false); err != nil {
			return err
		}

		// Se guarda en UTC explícito: la columna es `timestamp without time zone` y todo el pipeline de
		// lectura asume UTC; con time.Now() quedaba la hora local del servidor (distinta en dev y en Docker).
		now := time.Now().UTC()
		if err := tx.Exec(`
			INSERT INTO salvia.victim_contact_attempt (
				victim_contact_attempt_i_code, victim_contact_attempt_victim_contact,
				victim_contact_attempt_result, victim_contact_attempt_date,
				victim_contact_attempt_agent, victim_contact_attempt_creation_date
			) VALUES (gen_random_uuid(), ?, ?, ?, ?, ?)
		`, icode, result, now, agentICode, now).Error; err != nil {
			return err
		}

		var err error
		if intentosHoy, diasCompletos, err = computeAttemptCounters(tx, icode); err != nil {
			return err
		}

		milestone := ReportMilestoneAttemptFailed
		description := fmt.Sprintf("Intento fallido registrado (%d hoy).", intentosHoy)
		if result == "exitoso" {
			milestone = ReportMilestoneContactMade
			description = "Contacto logrado el " + now.In(bogotaLocation()).Format("02/01/2006 15:04") + "."
		}
		return NewCaseTimelineEventRepository(tx).Create(ctx, NewReportMilestoneEvent(icode, milestone, description, agentICode, "", now))
	})
	if err != nil {
		return 0, 0, err
	}
	return intentosHoy, diasCompletos, nil
}

// computeAttemptCounters calcula los intentos fallidos de hoy y los «días completos»
// del reporte con la conexión db (la transacción del llamador o la base).
func computeAttemptCounters(db *gorm.DB, icode string) (int, int, error) {
	var intentosHoy int
	if err := db.Raw(`
		SELECT COUNT(*) FROM salvia.victim_contact_attempt
		WHERE victim_contact_attempt_victim_contact = ?
		  AND victim_contact_attempt_result = 'fallido'
		  AND victim_contact_attempt_deleted_at IS NULL
		  AND (victim_contact_attempt_date AT TIME ZONE 'UTC' AT TIME ZONE 'America/Bogota')::date = (NOW() AT TIME ZONE 'America/Bogota')::date
	`, icode).Scan(&intentosHoy).Error; err != nil {
		return 0, 0, err
	}

	var diasCompletos int
	if err := db.Raw(`
		SELECT COUNT(*) FROM (
			SELECT (victim_contact_attempt_date AT TIME ZONE 'UTC' AT TIME ZONE 'America/Bogota')::date AS dia, COUNT(*) AS n
			FROM salvia.victim_contact_attempt
			WHERE victim_contact_attempt_victim_contact = ?
			  AND victim_contact_attempt_result = 'fallido'
			  AND victim_contact_attempt_deleted_at IS NULL
			GROUP BY dia
		) dias WHERE dias.n >= 3
	`, icode).Scan(&diasCompletos).Error; err != nil {
		return 0, 0, err
	}
	return intentosHoy, diasCompletos, nil
}

// Close resuelve el enum de close_reason y actualiza victim_contact. Para
// code='nc' (cierre por no contacto) valida server-side que el esquema 3x3
// esté realmente completo — ver flow-M07.
//
// WP-1 T6: el cierre y el hito «Reporte cerrado como inválido» (con el motivo, la
// observación y el agente que cierra) van en UNA transacción; si el evento falla
// se revierte el cierre.
func (r *victimContactsManagementRepository) Close(ctx context.Context, icode, closeReasonCode, observation, agentICode string) (string, error) {
	category := "Inválido"
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// co y dp siguen disponibles mientras el caso vinculado está en borrador o iniciado.
		permitDraft := closeReasonCode == "co" || closeReasonCode == "dp"
		if err := lockOpenVictimContact(tx, icode, permitDraft); err != nil {
			return err
		}

		if closeReasonCode == "nc" {
			_, diasCompletos, err := computeAttemptCounters(tx, icode)
			if err != nil {
				return err
			}
			if diasCompletos < 3 {
				return ErrSchemeNotComplete
			}
		}

		var enumRow struct {
			ID   int64  `gorm:"column:victim_case_form2_enums_id"`
			Code string `gorm:"column:victim_case_form2_enums_code"`
		}
		if err := tx.Raw(`
			SELECT victim_case_form2_enums_id, victim_case_form2_enums_code
			FROM salvia.victim_case_form2_enums
			WHERE victim_case_form2_enums_category = 'victim_contact_close_reason' AND victim_case_form2_enums_code = ?
		`, closeReasonCode).Scan(&enumRow).Error; err != nil {
			return err
		}
		if enumRow.ID == 0 {
			return ErrCloseReasonNotFound
		}

		var observationArg interface{}
		trimmedObservation := strings.TrimSpace(observation)
		if trimmedObservation != "" {
			observationArg = trimmedObservation
		}

		now := time.Now().UTC()
		if err := tx.Exec(`
			UPDATE salvia.victim_contact SET
				victim_contact_close_reason = ?,
				victim_contact_close_observation = ?,
				victim_contact_closed_date = ?
			WHERE victim_contact_i_code = ?
		`, enumRow.ID, observationArg, now, icode).Error; err != nil {
			return err
		}

		if enumRow.Code == "ap" {
			// El cierre válido no lo escribe este flujo (la conversión lo deriva del caso): sin hito de «inválido».
			category = "Válido"
			return nil
		}
		label := closeReasonLabels[enumRow.Code]
		if label == "" {
			label = enumRow.Code
		}
		description := "Motivo: " + label + "."
		if trimmedObservation != "" {
			description += " " + trimmedObservation
		}
		return NewCaseTimelineEventRepository(tx).Create(ctx, NewReportMilestoneEvent(icode, ReportMilestoneClosedInvalid, description, agentICode, "", now))
	})
	if err != nil {
		return "", err
	}
	return category, nil
}
