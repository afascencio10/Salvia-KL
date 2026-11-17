package service

import (
	"bitsflow/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const (
	solicitudResultadoAprobado = "aprobado"
	solicitudResultadoDevuelto = "devuelto"

	solicitudTextoEnvio    = "Envió la solicitud a aprobación"
	solicitudTextoReenvio  = "Reenvió la solicitud"
	solicitudTextoAprobada = "Aprobó la solicitud"
	solicitudTextoRemitida = "Remitió la solicitud a la entidad"
)

type caseTaskActorRoleKey struct{}

// WithCaseTaskActorRole guarda el rol de la sesión para los cierres que lo exigen.
func WithCaseTaskActorRole(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, caseTaskActorRoleKey{}, strings.TrimSpace(role))
}

func caseTaskActorRole(ctx context.Context) string {
	role, _ := ctx.Value(caseTaskActorRoleKey{}).(string)
	return strings.TrimSpace(role)
}

// solicitudRequiereAprobacion distingue la tarea de Mi Salvia del seguimiento
// V.4 de las solicitudes que siguen remitiendo directo a la entidad.
func solicitudRequiereAprobacion(raw datatypes.JSON) bool {
	if len(raw) == 0 {
		return false
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false
	}
	flag, ok := payload["requiereAprobacionNotificaciones"]
	if !ok {
		return false
	}
	var v bool
	if err := json.Unmarshal(flag, &v); err != nil {
		return false
	}
	return v
}

// HiloSolicitudID es el identificador compartido por las tareas de una misma
// solicitud. Vacío si esa tarea no pertenece al circuito de aprobación.
func HiloSolicitudID(raw datatypes.JSON) string {
	circuito, ok := leerCircuitoSolicitud(raw)
	if !ok {
		return ""
	}
	return circuito.HiloID
}

// AgenteSeguimientoDeSolicitud es quien armó la solicitud y debe recibir la
// devolución o la remisión aprobada.
func AgenteSeguimientoDeSolicitud(raw datatypes.JSON) string {
	circuito, ok := leerCircuitoSolicitud(raw)
	if !ok {
		return ""
	}
	return circuito.AgenteID
}

type solicitudCircuito struct {
	HiloID      string
	AgenteID    string
	EntityName  string
	Checklist   []solicitudChecklistItem
	Solicitudes []solicitudItem
	Comentario  string
	Resultado   string
}

func (c solicitudCircuito) marshal(extra map[string]interface{}) (datatypes.JSON, error) {
	sols := make([]map[string]string, 0, len(c.Solicitudes))
	for _, sol := range c.Solicitudes {
		sols = append(sols, map[string]string{
			"obligationId": sol.ObligationID,
			"label":        sol.Label,
			"descripcion":  sol.Descripcion,
		})
	}
	checklist := c.Checklist
	if checklist == nil {
		checklist = []solicitudChecklistItem{}
	}
	payload := map[string]interface{}{
		"hiloId":                           c.HiloID,
		"agenteSeguimientoId":              c.AgenteID,
		"entityName":                       c.EntityName,
		"checklist":                        checklist,
		"solicitudes":                      sols,
		"requiereAprobacionNotificaciones": true,
	}
	if strings.TrimSpace(c.Comentario) != "" {
		payload["comentario"] = strings.TrimSpace(c.Comentario)
	}
	if strings.TrimSpace(c.Resultado) != "" {
		payload["resultado"] = strings.TrimSpace(c.Resultado)
	}
	for k, v := range extra {
		payload[k] = v
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return datatypes.JSON(raw), nil
}

func leerCircuitoSolicitud(raw datatypes.JSON) (solicitudCircuito, bool) {
	if len(raw) == 0 {
		return solicitudCircuito{}, false
	}
	var payload struct {
		HiloID      string                   `json:"hiloId"`
		AgenteID    string                   `json:"agenteSeguimientoId"`
		EntityName  string                   `json:"entityName"`
		Checklist   []solicitudChecklistItem `json:"checklist"`
		Comentario  string                   `json:"comentario"`
		Resultado   string                   `json:"resultado"`
		Solicitudes []struct {
			ObligationID string `json:"obligationId"`
			Label        string `json:"label"`
			Descripcion  string `json:"descripcion"`
		} `json:"solicitudes"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return solicitudCircuito{}, false
	}
	out := solicitudCircuito{
		HiloID:     strings.TrimSpace(payload.HiloID),
		AgenteID:   strings.TrimSpace(payload.AgenteID),
		EntityName: strings.TrimSpace(payload.EntityName),
		Checklist:  payload.Checklist,
		Comentario: strings.TrimSpace(payload.Comentario),
		Resultado:  strings.TrimSpace(payload.Resultado),
	}
	for _, sol := range payload.Solicitudes {
		out.Solicitudes = append(out.Solicitudes, solicitudItem{
			ObligationID: strings.TrimSpace(sol.ObligationID),
			Label:        strings.TrimSpace(sol.Label),
			Descripcion:  strings.TrimSpace(sol.Descripcion),
		})
	}
	if out.Checklist == nil {
		out.Checklist = []solicitudChecklistItem{}
	}
	return out, true
}

func circuitoDesdeTarea(task *models.CaseTask, solicitudes []solicitudItem, entityName, agenteID string) solicitudCircuito {
	base, _ := leerCircuitoSolicitud(task.FormData)
	if strings.TrimSpace(entityName) != "" {
		base.EntityName = strings.TrimSpace(entityName)
	}
	if strings.TrimSpace(agenteID) != "" {
		base.AgenteID = strings.TrimSpace(agenteID)
	}
	if base.AgenteID == "" {
		base.AgenteID = strings.TrimSpace(task.AssignedUserID)
	}
	if strings.TrimSpace(base.HiloID) == "" {
		base.HiloID = uuid.New().String()
	}
	if solicitudes != nil {
		base.Solicitudes = solicitudes
	}
	return base
}

func nuevaTareaSolicitud(task *models.CaseTask, taskType, desc, assignedUser string, role *string, fd datatypes.JSON) *models.CaseTask {
	next := &models.CaseTask{
		Category:       "Entidades",
		Type:           taskType,
		Description:    desc,
		AssignedUserID: assignedUser,
		AssignedRole:   role,
		Status:         models.CaseTaskStatusToDo,
		FormData:       fd,
		CaseID:         task.CaseID,
	}
	if task.FollowUpID != nil {
		id := *task.FollowUpID
		next.FollowUpID = &id
	}
	if task.EntityCaseID != nil {
		id := *task.EntityCaseID
		next.EntityCaseID = &id
	}
	return next
}

func (s *caseTaskService) enviarSolicitudAAprobacion(ctx context.Context, task *models.CaseTask, userID string, fd map[string]interface{}, solicitudes []solicitudItem, now time.Time) error {
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	entityName, _ := fd["entityName"].(string)
	circuito := circuitoDesdeTarea(task, solicitudes, entityName, task.AssignedUserID)
	if strings.TrimSpace(circuito.AgenteID) == "" {
		circuito.AgenteID = strings.TrimSpace(userID)
	}
	cerrado, err := circuito.marshal(nil)
	if err != nil {
		return fmt.Errorf("CompleteWithFormData: serializar la solicitud: %w", err)
	}
	siguiente, err := circuito.marshal(nil)
	if err != nil {
		return fmt.Errorf("CompleteWithFormData: serializar la aprobación: %w", err)
	}
	role := models.CaseTaskRoleAgenteNotificaciones
	next := nuevaTareaSolicitud(task, models.CaseTaskTypeAprobarSolicitudEntidad, models.CaseTaskDescAprobarSolicitudEntidad, "", &role, siguiente)
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear la aprobación: %w", err)
		}
		res := tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(map[string]interface{}{
				"form_data":    cerrado,
				"status":       models.CaseTaskStatusDone,
				"completed_at": now,
			})
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la solicitud: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.createEntidadTimelineEvent(ctx, task, userID, now,
		models.TimelineEventSolicitudAAprobacion,
		models.TimelineTypeSolicitudAAprobacion,
		models.TimelineIconSolicitudEntidad,
		models.TimelineColorPurple,
		"La solicitud quedó pendiente de aprobación de notificaciones",
	)
	return nil
}

func (s *caseTaskService) completeAprobarSolicitudEntidad(ctx context.Context, task *models.CaseTask, userID string, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if caseTaskActorRole(ctx) != models.CaseTaskRoleAgenteNotificaciones {
		return ErrSolicitudNoAutorizada
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	resultado, _ := fd["resultado"].(string)
	resultado = strings.TrimSpace(resultado)
	comentario, _ := fd["comentario"].(string)
	comentario = strings.TrimSpace(comentario)
	if resultado != solicitudResultadoAprobado && resultado != solicitudResultadoDevuelto {
		return fmt.Errorf("CompleteWithFormData: resultado de revisión inválido")
	}
	if resultado == solicitudResultadoDevuelto && comentario == "" {
		return fmt.Errorf("CompleteWithFormData: la devolución exige un comentario")
	}
	circuito, ok := leerCircuitoSolicitud(task.FormData)
	if !ok || circuito.HiloID == "" || circuito.AgenteID == "" {
		return fmt.Errorf("CompleteWithFormData: la solicitud no tiene agente de seguimiento")
	}
	if len(circuito.Solicitudes) == 0 {
		return fmt.Errorf("CompleteWithFormData: selecciona al menos un ítem del checklist")
	}
	circuito.Resultado = resultado
	circuito.Comentario = comentario
	cerrado, err := circuito.marshal(nil)
	if err != nil {
		return fmt.Errorf("CompleteWithFormData: serializar la revisión: %w", err)
	}
	siguiente := circuito
	siguiente.Resultado = ""
	siguiente.Comentario = ""
	siguienteFD, err := siguiente.marshal(nil)
	if err != nil {
		return fmt.Errorf("CompleteWithFormData: serializar la tarea siguiente: %w", err)
	}
	taskType := models.CaseTaskTypeRemitirSolicitudEntidad
	desc := models.CaseTaskDescRemitirSolicitudEntidad
	if resultado == solicitudResultadoDevuelto {
		taskType = models.CaseTaskTypeAjustarSolicitudEntidad
		desc = models.CaseTaskDescAjustarSolicitudEntidad
	}
	next := nuevaTareaSolicitud(task, taskType, desc, circuito.AgenteID, nil, siguienteFD)
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear la tarea siguiente: %w", err)
		}
		res := tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(map[string]interface{}{
				"form_data":        cerrado,
				"status":           models.CaseTaskStatusDone,
				"completed_at":     now,
				"assigned_user_id": userID,
			})
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la revisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	if resultado == solicitudResultadoDevuelto {
		s.createEntidadTimelineEvent(ctx, task, userID, now,
			models.TimelineEventSolicitudDevuelta,
			models.TimelineTypeSolicitudDevuelta,
			models.TimelineIconSolicitudEntidad,
			models.TimelineColorOrange,
			"Notificaciones devolvió la solicitud. Observaciones: "+comentario,
		)
		return nil
	}
	texto := "Notificaciones aprobó la solicitud. Queda pendiente la remisión a la entidad."
	if comentario != "" {
		texto += " Comentario: " + comentario
	}
	s.createEntidadTimelineEvent(ctx, task, userID, now,
		models.TimelineEventSolicitudAprobada,
		models.TimelineTypeSolicitudAprobada,
		models.TimelineIconSolicitudEntidad,
		models.TimelineColorGreen,
		texto,
	)
	return nil
}

func (s *caseTaskService) completeAjustarSolicitudEntidad(ctx context.Context, task *models.CaseTask, userID string, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if strings.TrimSpace(task.AssignedUserID) == "" || task.AssignedUserID != strings.TrimSpace(userID) {
		return ErrSolicitudNoAutorizada
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	solicitudes, err := parseSolicitudes(fd)
	if err != nil {
		return err
	}
	nota, _ := fd["comentario"].(string)
	nota = strings.TrimSpace(nota)
	circuito, ok := leerCircuitoSolicitud(task.FormData)
	if !ok || circuito.HiloID == "" || circuito.AgenteID == "" {
		return fmt.Errorf("CompleteWithFormData: la solicitud no tiene historial")
	}
	entityName, _ := fd["entityName"].(string)
	if strings.TrimSpace(entityName) == "" {
		entityName = circuito.EntityName
	}
	cerrado := circuito
	cerrado.Solicitudes = solicitudes
	cerrado.EntityName = strings.TrimSpace(entityName)
	cerrado.Comentario = nota
	cerrado.Resultado = ""
	cerradoFD, err := cerrado.marshal(nil)
	if err != nil {
		return fmt.Errorf("CompleteWithFormData: serializar el ajuste: %w", err)
	}
	siguiente := cerrado
	siguiente.Comentario = ""
	siguienteFD, err := siguiente.marshal(nil)
	if err != nil {
		return fmt.Errorf("CompleteWithFormData: serializar la aprobación: %w", err)
	}
	role := models.CaseTaskRoleAgenteNotificaciones
	next := nuevaTareaSolicitud(task, models.CaseTaskTypeAprobarSolicitudEntidad, models.CaseTaskDescAprobarSolicitudEntidad, "", &role, siguienteFD)
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear la aprobación: %w", err)
		}
		res := tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(map[string]interface{}{
				"form_data":    cerradoFD,
				"status":       models.CaseTaskStatusDone,
				"completed_at": now,
			})
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar el ajuste: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	detalle := "El agente de seguimiento reenvió la solicitud a notificaciones."
	if nota != "" {
		detalle += " Nota: " + nota
	}
	s.createEntidadTimelineEvent(ctx, task, userID, now,
		models.TimelineEventSolicitudReenviada,
		models.TimelineTypeSolicitudReenviada,
		models.TimelineIconSolicitudEntidad,
		models.TimelineColorPurple,
		detalle,
	)
	return nil
}

func (s *caseTaskService) completeRemitirSolicitudEntidad(ctx context.Context, task *models.CaseTask, userID string, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if strings.TrimSpace(task.AssignedUserID) == "" || task.AssignedUserID != strings.TrimSpace(userID) {
		return ErrSolicitudNoAutorizada
	}
	circuito, ok := leerCircuitoSolicitud(task.FormData)
	if !ok || len(circuito.Solicitudes) == 0 {
		return fmt.Errorf("CompleteWithFormData: selecciona al menos un ítem del checklist")
	}
	stored, err := circuito.marshal(nil)
	if err != nil {
		return fmt.Errorf("CompleteWithFormData: serializar la remisión: %w", err)
	}
	fd := map[string]interface{}{"entityName": circuito.EntityName}
	return s.remitirSolicitudEntidad(ctx, task, userID, stored, fd, circuito.Solicitudes, now, true)
}

// SolicitudChat arma el hilo con los turnos ya cerrados de una solicitud.
func (s *caseTaskService) SolicitudChat(ctx context.Context, formData datatypes.JSON) ([]ReferralChatMessage, error) {
	hilo := HiloSolicitudID(formData)
	if hilo == "" || s.db == nil {
		return []ReferralChatMessage{}, nil
	}
	var rows []struct {
		Type        string         `gorm:"column:type"`
		FormData    datatypes.JSON `gorm:"column:form_data"`
		CompletedAt *time.Time     `gorm:"column:completed_at"`
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT type, form_data, completed_at
		FROM salvia.case_task
		WHERE deleted_at IS NULL
		  AND status = ?
		  AND form_data->>'hiloId' = ?
		  AND type IN (?, ?, ?, ?)
		ORDER BY completed_at ASC NULLS LAST, created_at ASC
	`, models.CaseTaskStatusDone, hilo,
		models.CaseTaskTypeSolicitudEntidad,
		models.CaseTaskTypeAprobarSolicitudEntidad,
		models.CaseTaskTypeAjustarSolicitudEntidad,
		models.CaseTaskTypeRemitirSolicitudEntidad,
	).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("SolicitudChat: %w", err)
	}
	out := make([]ReferralChatMessage, 0, len(rows))
	for _, row := range rows {
		msg, ok := mensajeDeSolicitud(row.Type, row.FormData, row.CompletedAt)
		if ok {
			out = append(out, msg)
		}
	}
	return out, nil
}

func mensajeDeSolicitud(taskType string, raw datatypes.JSON, completedAt *time.Time) (ReferralChatMessage, bool) {
	if len(raw) == 0 {
		return ReferralChatMessage{}, false
	}
	var fd map[string]interface{}
	if err := json.Unmarshal(raw, &fd); err != nil {
		return ReferralChatMessage{}, false
	}
	fecha := time.Time{}
	if completedAt != nil {
		fecha = *completedAt
	}
	comentario, _ := fd["comentario"].(string)
	comentario = strings.TrimSpace(comentario)
	resultado, _ := fd["resultado"].(string)
	resultado = strings.TrimSpace(resultado)
	switch taskType {
	case models.CaseTaskTypeSolicitudEntidad:
		if comentario == "" {
			comentario = solicitudTextoEnvio
		}
		return ReferralChatMessage{Lado: "agente", Texto: comentario, Fecha: fecha}, true
	case models.CaseTaskTypeAjustarSolicitudEntidad:
		if comentario == "" {
			comentario = solicitudTextoReenvio
		}
		return ReferralChatMessage{Lado: "agente", Texto: comentario, Fecha: fecha}, true
	case models.CaseTaskTypeAprobarSolicitudEntidad:
		if resultado == solicitudResultadoDevuelto {
			if comentario == "" {
				return ReferralChatMessage{}, false
			}
			return ReferralChatMessage{Lado: "notificaciones", Texto: comentario, Resultado: resultado, Fecha: fecha}, true
		}
		if resultado == solicitudResultadoAprobado {
			if comentario == "" {
				comentario = solicitudTextoAprobada
			}
			return ReferralChatMessage{Lado: "notificaciones", Texto: comentario, Resultado: resultado, Fecha: fecha}, true
		}
		return ReferralChatMessage{}, false
	case models.CaseTaskTypeRemitirSolicitudEntidad:
		return ReferralChatMessage{Lado: "agente", Texto: solicitudTextoRemitida, Fecha: fecha}, true
	default:
		return ReferralChatMessage{}, false
	}
}
