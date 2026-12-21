package service

import (
	"bitsflow/internal/models"
	"bitsflow/internal/repository"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var ErrCaseTaskNotFound = errors.New("case_task: registro no encontrado")
var ErrEntityUserNotFound = errors.New("no hay usuario de entidad asociado a esta sede")
var ErrEntityUserNotUnique = errors.New("hay más de un usuario de entidad para esta sede")

// ErrSolicitudNoAutorizada indica que quien cierra la tarea no es el rol o el
// agente que corresponde a ese paso del circuito de Mi Salvia.
var ErrSolicitudNoAutorizada = errors.New("su rol no puede gestionar esta solicitud")

// ErrDevolucionSinObservaciones indica que se intentó devolver la revisión de
// caracterización sin escribir las observaciones para el Agente de Medidas.
// El controller lo mapea a 422 para que el modal muestre el mensaje.
var ErrDevolucionSinObservaciones = errors.New("indica las observaciones de la devolución")

// ErrCierreSinDatos indica que se intentó cerrar la gestión de la entrevista de
// caracterización sin los datos obligatorios de la rama elegida: la conclusión
// sin ME exige motivo + observación; la falta de consentimiento exige observación.
// El controller lo mapea a 422 para que el modal muestre el mensaje.
var ErrCierreSinDatos = errors.New("faltan datos obligatorios para registrar el cierre")

// CaseTaskService define las operaciones de negocio sobre CaseTask.
type CaseTaskService interface {
	GetByID(ctx context.Context, id string) (*models.CaseTask, error)
	List(ctx context.Context, page, limit int) (repository.PageResult[models.CaseTask], error)
	Create(ctx context.Context, ct *models.CaseTask) error
	Update(ctx context.Context, ct *models.CaseTask) error
	Delete(ctx context.Context, id string) error

	// ListByCaseID devuelve todas las tareas de un caso.
	ListByCaseID(ctx context.Context, caseID string) ([]models.CaseTask, error)

	// ListByCaseIDAndBarrier devuelve las tareas de un caso filtradas por barrera.
	ListByCaseIDAndBarrier(ctx context.Context, caseID, barrierID string) ([]models.CaseTask, error)

	// ListByCaseIDAndPsychosocial devuelve las tareas de un caso filtradas por remisión psicosocial.
	ListByCaseIDAndPsychosocial(ctx context.Context, caseID, psychosocialID string) ([]models.CaseTask, error)

	// ListByReferralID devuelve las tareas de una remisión de medidas de emergencia.
	ListByReferralID(ctx context.Context, referralID string) ([]models.CaseTask, error)

	// ReferralChat arma el hilo de revisión y ajustes de una remisión.
	ReferralChat(ctx context.Context, referralID string) ([]ReferralChatMessage, error)

	// SolicitudChat arma el hilo de aprobación de una solicitud de Mi Salvia.
	SolicitudChat(ctx context.Context, formData datatypes.JSON) ([]ReferralChatMessage, error)

	// UpdateEntityLetter actualiza campos de un EntityLetter.
	UpdateEntityLetter(ctx context.Context, entityLetterID string, fields map[string]interface{}) error

	// GetDB retorna la instancia de GORM para queries directos.
	GetDB() *gorm.DB

	// Reassign reasigna una tarea a otro usuario.
	Reassign(ctx context.Context, taskID, newAssignedUserID string) error

	// ListByAssignedUserIDWithRelations es la consulta principal para la pantalla
	// "Mis Barreras": devuelve las tareas con barrierId asignadas al usuario,
	// enriquecidas con datos de barrier_v2 y victim_case.
	ListByAssignedUserIDWithRelations(ctx context.Context, assignedUserID string) ([]models.CaseTaskWithRelations, error)

	// ListByAssignedUserIDPaged es la consulta de la pantalla "Mis Tareas":
	// todas las tareas del agente (no solo las de barrera), paginadas y con
	// filtro opcional por estado.
	ListByAssignedUserIDPaged(ctx context.Context, assignedUserID, status, role string, page, pageSize int) (repository.PageResult[models.CaseTaskWithRelations], error)

	// Complete ejecuta el flujo "Cuando Guardar Gestionar":
	//   1. Actualiza CaseTask → status=Done, result, completedAt
	//   2. Actualiza BarrierV2 → status=Articulada  (si la tarea tiene barrierId)
	//   3. Crea un CaseTimelineEvent de tipo BARRERA_ARTICULADA
	Complete(ctx context.Context, id string, result string) error

	// CompleteWithFormData completa una CaseTask del tipo gestion_llamada,
	// proyectar_oficio, comite_caso o Corregir oficio guardando el JSON del
	// formulario y ejecutando los efectos de lado correspondientes a cada tipo.
	CompleteWithFormData(ctx context.Context, id string, userId string, formData datatypes.JSON) (*models.CaseTask, error)

	// CreateGestionPropia crea una CaseTask ya completada (sin pasar por ToDo)
	// para una gestión que el Enlace Territorial realizó por iniciativa propia
	// sobre una barrera. Valida que la barrera pertenezca a enlaceDepartmentID
	// antes de crear nada. Ver DocsMD/Otros/temp/req-registrar-gestion-propia-enlace.md.
	CreateGestionPropia(ctx context.Context, caseID, barrierID, tipo, descripcion, userID, enlaceDepartmentID string) (*models.CaseTask, error)

	// SaveArticulacionTerritorial completa o crea+completa una tarea
	// articulacion_territorial (Mis Barreras y gestión propia en Detalle).
	// Si requiere seguimiento, crea un ToDo compromiso_con_enlace.
	// Completar una ToDo existente exige user_territory_link_id.
	// Crear sin taskId admite asignación al usuario o mismo departamento del enlace.
	SaveArticulacionTerritorial(ctx context.Context, userID, enlaceDepartmentID, barrierID, taskID string, formData datatypes.JSON) (*models.CaseTask, error)

	// SaveGestionMecanismo crea siempre una case_task Done para el formulario
	// de Casos Mecanismo. Nunca actualiza una tarea previa.
	SaveGestionMecanismo(ctx context.Context, userID, mechanismID string, formData datatypes.JSON) (*models.CaseTask, error)

	// SaveComentarioEquipoTecnico crea una case_task Done (tipo
	// comentario_equipo_tecnico) con el texto del comentario en Result, y
	// registra el evento correspondiente en el timeline del caso. Solo el rol
	// 'te' puede invocarla (verificado en el controller).
	SaveComentarioEquipoTecnico(ctx context.Context, userID, caseID, texto string) (*models.CaseTask, error)

	// AbrirMesaTecnica crea una case_task ToDo tipo comite_caso para analizar el
	// caso en mesa técnica, sin vincularla a ninguna barrera. justificacion es
	// el motivo de la remisión y queda guardado en Description. Queda en el
	// pool del Equipo Técnico (assigned_user_id vacío) — mismo efecto que
	// marcar la gestión "Alerta por barreras" al guardar un seguimiento. Solo
	// los roles 'sv' y 'te' pueden invocarla (verificado en el controller).
	AbrirMesaTecnica(ctx context.Context, userID, caseID, justificacion string) (*models.CaseTask, error)

	// InitCaracterizacion crea (o reutiliza) el submission del formulario
	// dinámico de la entrevista de caracterización, precargado y editable desde
	// el Registro de Caso, y lo enlaza a la tarea (form_data.submissionId).
	// role es el rol de sesión (am o sv); el am debe ser el asignado.
	InitCaracterizacion(ctx context.Context, taskID, userID, role string) (*CaracterizacionInit, error)
}

// ErrBarrierDepartmentMismatch indica que la barrera no pertenece al
// departamento asignado del Enlace que intenta registrar la gestión propia.
var ErrBarrierDepartmentMismatch = errors.New("case_task: la barrera no pertenece al departamento asignado del enlace")

// ErrBarrierNotFound indica que la barrera referenciada no existe.
var ErrBarrierNotFound = errors.New("case_task: barrera no encontrada")

// ErrBarrierLinkMismatch indica que la barrera no está asignada al Enlace
// autenticado (user_territory_link_id).
var ErrBarrierLinkMismatch = errors.New("case_task: la barrera no está asignada a este enlace")

// ErrArticulacionInvalid indica formData incompleto o inválido.
var ErrArticulacionInvalid = errors.New("case_task: datos de articulación inválidos")

// ErrArticulacionTaskMismatch indica que taskId no es ToDo de articulación
// de esa barrera y usuario.
var ErrArticulacionTaskMismatch = errors.New("case_task: la tarea no corresponde a esta articulación")

// ErrArticulacionNotAssigned indica que la articulación sin barrera no está
// asignada al usuario que intenta gestionarla.
var ErrArticulacionNotAssigned = errors.New("case_task: la solicitud no está asignada a este enlace")

// ErrComentarioEquipoTecnicoInvalid indica caseId o texto vacío.
var ErrComentarioEquipoTecnicoInvalid = errors.New("case_task: comentario del equipo técnico inválido")

// ErrAbrirMesaTecnicaInvalid indica caseId vacío.
var ErrAbrirMesaTecnicaInvalid = errors.New("case_task: caso inválido para abrir mesa técnica")

// ErrComiteEnlaceRequired indica que se marcó "Activar Enlace" en una tarea de
// comité sin barrera y no se indicó el Enlace Territorial destino. El mensaje
// llega tal cual al modal.
var ErrComiteEnlaceRequired = errors.New("selecciona el Enlace Territorial al que se enviará la solicitud")

// ErrComiteBarrierCaseMismatch indica que la barrera elegida en el comité no
// pertenece al caso de la tarea.
var ErrComiteBarrierCaseMismatch = errors.New("la barrera seleccionada no pertenece a este caso")

// CaseTaskServiceDeps agrupa las dependencias necesarias para CaseTaskService.
type CaseTaskServiceDeps struct {
	CaseTaskRepo     repository.CaseTaskRepository
	BarrierV2Repo    repository.BarrierV2Repository
	CaseTimelineRepo repository.CaseTimelineEventRepository
	EntityLetterSvc  EntityLetterService
	EntityLetterRepo repository.EntityLetterRepository
	EntityCaseSvc    EntityCaseService
	MechanismRepo    repository.CaseArticulatingMechanismRepository
	// MechanismSvc reutiliza la lógica probada de escalamiento al mecanismo
	// articulador (validación de scope/ubicación/usuario mc + creación del
	// CaseArticulatingMechanism + timeline) para que la decisión
	// "mecanismo_articulador" del comité cree el mismo registro que el flujo
	// dedicado (case-mecanismos.js → POST /casos/:id/mecanismos). Se inyecta el
	// servicio ya construido en main.go (sin ciclo: el mechanismSvc no depende
	// de caseTaskService).
	MechanismSvc CaseArticulatingMechanismService
	DB           *gorm.DB
	// FormSvc se usa para tomar la foto de respuestas de la entrevista de
	// caracterización (timeline de cambios). Opcional: sin él, el cierre funciona
	// igual y el timeline no puede listar las preguntas cambiadas.
	FormSvc FormService
}

type caseTaskService struct {
	repo             repository.CaseTaskRepository
	barrierRepo      repository.BarrierV2Repository
	timelineRepo     repository.CaseTimelineEventRepository
	entityLetterSvc  EntityLetterService
	entityLetterRepo repository.EntityLetterRepository
	entityCaseSvc    EntityCaseService
	mechanismRepo    repository.CaseArticulatingMechanismRepository
	mechanismSvc     CaseArticulatingMechanismService
	db               *gorm.DB
	formReader       formSubmissionStructuredReader
}

func NewCaseTaskService(deps CaseTaskServiceDeps) CaseTaskService {
	svc := &caseTaskService{
		repo:             deps.CaseTaskRepo,
		barrierRepo:      deps.BarrierV2Repo,
		timelineRepo:     deps.CaseTimelineRepo,
		entityLetterSvc:  deps.EntityLetterSvc,
		entityLetterRepo: deps.EntityLetterRepo,
		entityCaseSvc:    deps.EntityCaseSvc,
		mechanismRepo:    deps.MechanismRepo,
		mechanismSvc:     deps.MechanismSvc,
		db:               deps.DB,
	}
	if deps.FormSvc != nil {
		svc.formReader = deps.FormSvc
	}
	return svc
}

func (s *caseTaskService) GetDB() *gorm.DB {
	return s.db
}

func (s *caseTaskService) GetByID(ctx context.Context, id string) (*models.CaseTask, error) {
	ct, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCaseTaskNotFound
		}
		return nil, err
	}
	return ct, nil
}

func (s *caseTaskService) List(ctx context.Context, page, limit int) (repository.PageResult[models.CaseTask], error) {
	return s.repo.FindWithPagination(ctx, page, limit)
}

func (s *caseTaskService) ListByCaseID(ctx context.Context, caseID string) ([]models.CaseTask, error) {
	return s.repo.FindByCaseID(ctx, caseID)
}

func (s *caseTaskService) ListByCaseIDAndBarrier(ctx context.Context, caseID, barrierID string) ([]models.CaseTask, error) {
	return s.repo.FindByCaseIDAndBarrier(ctx, caseID, barrierID)
}

func (s *caseTaskService) ListByCaseIDAndPsychosocial(ctx context.Context, caseID, psychosocialID string) ([]models.CaseTask, error) {
	return s.repo.FindByCaseIDAndPsychosocial(ctx, caseID, psychosocialID)
}

func (s *caseTaskService) ListByReferralID(ctx context.Context, referralID string) ([]models.CaseTask, error) {
	return s.repo.FindByReferralID(ctx, referralID)
}

func (s *caseTaskService) UpdateEntityLetter(ctx context.Context, entityLetterID string, fields map[string]interface{}) error {
	if s.entityLetterRepo == nil {
		return nil
	}
	return s.entityLetterRepo.UpdateFields(ctx, entityLetterID, fields)
}

func (s *caseTaskService) Reassign(ctx context.Context, taskID, newAssignedUserID string) error {
	_, err := s.repo.FindByID(ctx, taskID)
	if err != nil {
		return ErrCaseTaskNotFound
	}
	return s.repo.UpdateFields(ctx, taskID, map[string]interface{}{
		"assigned_user_id": newAssignedUserID,
	})
}

func (s *caseTaskService) Create(ctx context.Context, ct *models.CaseTask) error {
	if ct.Status == "" {
		ct.Status = models.CaseTaskStatusToDo
	}
	if err := s.repo.Create(ctx, ct); err != nil {
		return err
	}
	// Si la tarea está asociada a una barrera y es pendiente, marcar barrera como "En Gestion"
	if ct.BarrierID != nil && *ct.BarrierID != "" && ct.Status == models.CaseTaskStatusToDo {
		s.barrierRepo.UpdateFields(ctx, *ct.BarrierID, map[string]interface{}{
			"status": models.BarrierV2StatusEnGestion,
		})
	}
	return nil
}

func (s *caseTaskService) Update(ctx context.Context, ct *models.CaseTask) error {
	return s.repo.Update(ctx, ct)
}

func (s *caseTaskService) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrCaseTaskNotFound
	}
	return err
}

func (s *caseTaskService) ListByAssignedUserIDWithRelations(ctx context.Context, assignedUserID string) ([]models.CaseTaskWithRelations, error) {
	return s.repo.FindByAssignedUserIDWithRelations(ctx, assignedUserID)
}

func (s *caseTaskService) ListByAssignedUserIDPaged(ctx context.Context, assignedUserID, status, role string, page, pageSize int) (repository.PageResult[models.CaseTaskWithRelations], error) {
	return s.repo.FindByAssignedUserIDPaged(ctx, assignedUserID, status, role, page, pageSize)
}

// Complete ejecuta el flujo "Cuando Guardar Gestionar":
//
//  1. Lee la CaseTask para obtener barrierID, caseID y assignedUserID.
//  2. Marca la CaseTask como Done (status, result, completedAt).
//  3. Actualiza la BarrierV2 relacionada a status "Articulada".
//  4. Crea un CaseTimelineEvent de tipo BARRERA_ARTICULADA.
//
// Los pasos 3 y 4 son best-effort: si fallan se loguea el error pero NO se
// revierte la actualización del CaseTask (que ya se completó exitosamente).
func (s *caseTaskService) Complete(ctx context.Context, id string, result string) error {
	// ── 1. Leer la tarea ──────────────────────────────────────────────────────
	task, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCaseTaskNotFound
		}
		return fmt.Errorf("complete: leer task: %w", err)
	}

	// ── 2. Actualizar CaseTask ────────────────────────────────────────────────
	now := time.Now()
	if err := s.repo.UpdateFields(ctx, id, map[string]interface{}{
		"status":       models.CaseTaskStatusDone,
		"result":       result,
		"completed_at": now,
	}); err != nil {
		return fmt.Errorf("complete: actualizar case_task: %w", err)
	}

	// ── 3. Actualizar BarrierV2 → Articulada ─────────────────────────────────
	if task.BarrierID != nil && *task.BarrierID != "" {
		barrierIDStr := (*task.BarrierID)
		if err := s.barrierRepo.UpdateFields(ctx, barrierIDStr, map[string]interface{}{
			"status": models.BarrierV2StatusArticulada,
		}); err != nil {
			// No bloqueante: la tarea ya quedó en Done
			log.Printf("[CaseTaskService.Complete] WARN: no se pudo actualizar barrier_v2 %s: %v", barrierIDStr, err)
		}
	}

	// ── 4. Crear CaseTimelineEvent ────────────────────────────────────────────
	barrierIDForEvent := ""
	if task.BarrierID != nil {
		barrierIDForEvent = *task.BarrierID
	}

	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		Category:    models.TimelineCategoryBarreras,
		Type:        models.TimelineTypeBarreraArticulada,
		EventType:   models.TimelineEventBarreraArticulada,
		Icon:        models.TimelineIconBarreraArticulada,
		Color:       models.TimelineColorGreen,
		Date:        now,
		EventUserID: task.AssignedUserID,
		BarrierID:   barrierIDForEvent,
		TaskID:      task.ID,
		Description: result,
	}

	if err := s.timelineRepo.Create(ctx, event); err != nil {
		// No bloqueante
		log.Printf("[CaseTaskService.Complete] WARN: no se pudo crear timeline event para case %s: %v", task.CaseID, err)
	}

	return nil
}

// completeDecidirVia asigna el agente, mueve el estado de la remisión,
// crea la tarea siguiente y cierra la de decidir vía. Si algo falla, no queda nada escrito.
func (s *caseTaskService) completeDecidirVia(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	via, _ := fd["via"].(string)
	via = strings.TrimSpace(via)
	agentID, _ := fd["agentId"].(string)
	agentID = strings.TrimSpace(agentID)
	if (via != "A" && via != "B") || agentID == "" {
		return fmt.Errorf("CompleteWithFormData: vía o agente inválido")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}

	var activos int
	if err := s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)::int
		FROM security.general_user gu
		JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
		JOIN security.role role ON role.role_id = rr.role_id
		WHERE gu.general_user_i_code = ?
		  AND role.role_code = 'am'
		  AND gu.general_user_status = 'e'
	`, agentID).Scan(&activos).Error; err != nil {
		return fmt.Errorf("CompleteWithFormData: validar agente: %w", err)
	}
	if activos == 0 {
		return fmt.Errorf("CompleteWithFormData: el agente no es un Agente de Medidas activo")
	}

	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	status := models.EmergencyReferralStatusAsignada
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if via == "A" {
		next.Type = models.CaseTaskTypeIntentarContacto3x3
		next.Description = models.CaseTaskDescIntentarContacto3x3
		next.AssignedUserID = agentID
	} else {
		status = models.EmergencyReferralStatusRiesgoPorEscalarCruzRoja
		role := models.CaseTaskRoleSupervisionConvenio
		next.Type = models.CaseTaskTypeEscalarCruzRoja
		next.Description = models.CaseTaskDescEscalarCruzRoja
		next.AssignedRole = &role
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET assigned_agent_id = ?,
			       status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, agentID, status, refID, models.EmergencyReferralStatusRiesgoPorDecidirVia)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está por decidir vía")
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear tarea siguiente: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la decisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineViaDecidida(ctx, task, userID, via, now)
	return nil
}

// registrarTimelineViaDecidida corre después de cerrar la decisión.
// Un fallo no revierte la remisión ni las tareas.
func (s *caseTaskService) registrarTimelineViaDecidida(ctx context.Context, task *models.CaseTask, userID, via string, now time.Time) {
	if s.timelineRepo == nil {
		log.Printf("[registrarTimelineViaDecidida] WARN: sin repositorio de timeline")
		return
	}
	desc := models.TimelineDescViaA
	if via == "B" {
		desc = models.TimelineDescViaB
	}
	actorName := strings.TrimSpace(userID)
	if s.mechanismRepo != nil && userID != "" {
		if name, err := s.mechanismRepo.UserFullName(ctx, userID); err == nil && strings.TrimSpace(name) != "" {
			actorName = strings.TrimSpace(name)
		}
	}
	followUp := ""
	if task.FollowUpID != nil {
		followUp = *task.FollowUpID
	}
	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		FollowUpID:  followUp,
		TaskID:      task.ID,
		EventType:   models.TimelineEventViaAtencionDecidida,
		Category:    models.TimelineCategoryMedidas,
		Type:        models.TimelineTypeViaAtencionDecidida,
		Icon:        models.TimelineIconRiesgoInminente,
		Color:       models.TimelineColorRed,
		Description: desc,
		EventUserID: userID,
		ActorID:     userID,
		ActorName:   actorName,
		Date:        now,
		CreatedAt:   now,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[registrarTimelineViaDecidida] WARN: no se pudo crear el evento del caso %s: %v", task.CaseID, err)
	}
}

// completeEscalarCruzRoja cierra la tarea de Supervisión del Convenio,
// deja la remisión por entregar medida y crea la tarea de Cruz Roja.
func (s *caseTaskService) completeEscalarCruzRoja(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	role := models.CaseTaskRoleCruzRoja
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeEntregarMedidaInmediata,
		Description:                models.CaseTaskDescEntregarMedidaInmediata,
		AssignedRole:               &role,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, models.EmergencyReferralStatusRiesgoPorEntregarMedida, refID, models.EmergencyReferralStatusRiesgoPorEscalarCruzRoja)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está por escalar a Cruz Roja")
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear tarea de entrega: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar el escalamiento: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineEscalamientoCruzRoja(ctx, task, userID, now)
	return nil
}

func (s *caseTaskService) registrarTimelineEscalamientoCruzRoja(ctx context.Context, task *models.CaseTask, userID string, now time.Time) {
	if s.timelineRepo == nil {
		log.Printf("[registrarTimelineEscalamientoCruzRoja] WARN: sin repositorio de timeline")
		return
	}
	actorName := strings.TrimSpace(userID)
	if s.mechanismRepo != nil && userID != "" {
		if name, err := s.mechanismRepo.UserFullName(ctx, userID); err == nil && strings.TrimSpace(name) != "" {
			actorName = strings.TrimSpace(name)
		}
	}
	followUp := ""
	if task.FollowUpID != nil {
		followUp = *task.FollowUpID
	}
	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		FollowUpID:  followUp,
		TaskID:      task.ID,
		EventType:   models.TimelineEventEscalamientoCruzRoja,
		Category:    models.TimelineCategoryMedidas,
		Type:        models.TimelineTypeEscalamientoCruzRoja,
		Icon:        models.TimelineIconRiesgoInminente,
		Color:       models.TimelineColorRed,
		Description: models.TimelineDescEscalamientoCruzRoja,
		EventUserID: userID,
		ActorID:     userID,
		ActorName:   actorName,
		Date:        now,
		CreatedAt:   now,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[registrarTimelineEscalamientoCruzRoja] WARN: no se pudo crear el evento del caso %s: %v", task.CaseID, err)
	}
}

// completeEntregarMedidaInmediata cierra la entrega de Cruz Roja, marca las
// medidas elegidas y deja la confirmación de lugar seguro en el agente ya asignado.
func (s *caseTaskService) completeEntregarMedidaInmediata(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	codes, comentario, err := medidasEntregadasDesdeForm(fd)
	if err != nil {
		return err
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeConfirmarLugarSeguro,
		Description:                models.CaseTaskDescConfirmarLugarSeguro,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, models.EmergencyReferralStatusRiesgoPorConfirmarSeguridad, refID, models.EmergencyReferralStatusRiesgoPorEntregarMedida)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está por entregar medida")
		}
		var agentID string
		if err := tx.Raw(`
			SELECT COALESCE(BTRIM(assigned_agent_id), '')
			FROM salvia.emergency_measure_referral
			WHERE id::text = ?
			  AND deleted_at IS NULL
		`, refID).Scan(&agentID).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: leer el agente: %w", err)
		}
		agentID = strings.TrimSpace(agentID)
		if agentID == "" {
			return fmt.Errorf("CompleteWithFormData: la remisión no tiene agente de medidas")
		}
		var vigentes []string
		if err := tx.Raw(`
			SELECT type
			FROM salvia.emergency_measure
			WHERE referral_id::text = ?
			  AND deleted_at IS NULL
			  AND status = ?
		`, refID, models.EmergencyMeasureStatusActive).Scan(&vigentes).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: leer medidas: %w", err)
		}
		disponibles := make(map[string]bool, len(vigentes))
		for _, tipo := range vigentes {
			disponibles[tipo] = true
		}
		for _, code := range codes {
			if !disponibles[code] {
				return fmt.Errorf("CompleteWithFormData: la medida %s no está pendiente en la remisión", code)
			}
		}
		res = tx.Exec(`
			UPDATE salvia.emergency_measure
			   SET status = ?,
			       updated_at = NOW()
			 WHERE referral_id::text = ?
			   AND deleted_at IS NULL
			   AND status = ?
			   AND type IN ?
		`, models.EmergencyMeasureStatusEntregada, refID, models.EmergencyMeasureStatusActive, codes)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: marcar medidas: %w", res.Error)
		}
		if res.RowsAffected < int64(len(codes)) {
			return fmt.Errorf("CompleteWithFormData: no se pudieron marcar las medidas entregadas")
		}
		next.AssignedUserID = agentID
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear la confirmación de lugar seguro: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la entrega: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineEntregaCruzRoja(ctx, task, userID, codes, comentario, now)
	return nil
}

func medidasEntregadasDesdeForm(fd map[string]interface{}) ([]string, string, error) {
	raw, ok := fd["medidas"].([]interface{})
	if !ok || len(raw) == 0 {
		return nil, "", fmt.Errorf("CompleteWithFormData: elige al menos una medida")
	}
	seen := make(map[string]bool, len(raw))
	codes := make([]string, 0, len(raw))
	for _, item := range raw {
		code, isStr := item.(string)
		if !isStr {
			return nil, "", fmt.Errorf("CompleteWithFormData: medida inválida")
		}
		code = strings.TrimSpace(code)
		if code == "" {
			return nil, "", fmt.Errorf("CompleteWithFormData: medida inválida")
		}
		if seen[code] {
			continue
		}
		seen[code] = true
		codes = append(codes, code)
	}
	if len(codes) == 0 {
		return nil, "", fmt.Errorf("CompleteWithFormData: elige al menos una medida")
	}
	comentario := ""
	if rawComment, exists := fd["comentario"]; exists && rawComment != nil {
		text, isStr := rawComment.(string)
		if !isStr {
			return nil, "", fmt.Errorf("CompleteWithFormData: comentario inválido")
		}
		comentario = strings.TrimSpace(text)
	}
	return codes, comentario, nil
}

func descripcionEntregaCruzRoja(codes []string, comentario string) string {
	nombres := make([]string, 0, len(codes))
	for _, code := range codes {
		nombres = append(nombres, models.EmergencyMeasureTypeLabel(code))
	}
	desc := "Cruz Roja entregó " + unirMedidas(nombres) + ". En espera de confirmación del agente."
	if strings.TrimSpace(comentario) != "" {
		desc += " Comentario: " + strings.TrimSpace(comentario)
	}
	return desc
}

func unirMedidas(nombres []string) string {
	switch len(nombres) {
	case 0:
		return "la medida"
	case 1:
		return nombres[0]
	case 2:
		return nombres[0] + " y " + nombres[1]
	default:
		return strings.Join(nombres[:len(nombres)-1], ", ") + " y " + nombres[len(nombres)-1]
	}
}

func (s *caseTaskService) registrarTimelineEntregaCruzRoja(ctx context.Context, task *models.CaseTask, userID string, codes []string, comentario string, now time.Time) {
	if s.timelineRepo == nil {
		log.Printf("[registrarTimelineEntregaCruzRoja] WARN: sin repositorio de timeline")
		return
	}
	actorName := strings.TrimSpace(userID)
	if s.mechanismRepo != nil && userID != "" {
		if name, err := s.mechanismRepo.UserFullName(ctx, userID); err == nil && strings.TrimSpace(name) != "" {
			actorName = strings.TrimSpace(name)
		}
	}
	followUp := ""
	if task.FollowUpID != nil {
		followUp = *task.FollowUpID
	}
	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		FollowUpID:  followUp,
		TaskID:      task.ID,
		EventType:   models.TimelineEventMedidaEntregadaCruzRoja,
		Category:    models.TimelineCategoryMedidas,
		Type:        models.TimelineTypeMedidaEntregadaCruzRoja,
		Icon:        models.TimelineIconRiesgoInminente,
		Color:       models.TimelineColorRed,
		Description: descripcionEntregaCruzRoja(codes, comentario),
		EventUserID: userID,
		ActorID:     userID,
		ActorName:   actorName,
		Date:        now,
		CreatedAt:   now,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[registrarTimelineEntregaCruzRoja] WARN: no se pudo crear el evento del caso %s: %v", task.CaseID, err)
	}
}

// completeConfirmarLugarSeguro cierra la confirmación del agente, deja la
// remisión asignada y crea el contacto 3×3 para ese mismo agente.
func (s *caseTaskService) completeConfirmarLugarSeguro(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	agentID := strings.TrimSpace(task.AssignedUserID)
	if agentID == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene agente de medidas")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeIntentarContacto3x3,
		Description:                models.CaseTaskDescIntentarContacto3x3,
		AssignedUserID:             agentID,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, models.EmergencyReferralStatusAsignada, refID, models.EmergencyReferralStatusRiesgoPorConfirmarSeguridad)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está por confirmar seguridad")
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear el contacto 3×3: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la confirmación: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineEntregaConfirmada(ctx, task, userID, now)
	return nil
}

func (s *caseTaskService) registrarTimelineEntregaConfirmada(ctx context.Context, task *models.CaseTask, userID string, now time.Time) {
	if s.timelineRepo == nil {
		log.Printf("[registrarTimelineEntregaConfirmada] WARN: sin repositorio de timeline")
		return
	}
	actorName := strings.TrimSpace(userID)
	if s.mechanismRepo != nil && userID != "" {
		if name, err := s.mechanismRepo.UserFullName(ctx, userID); err == nil && strings.TrimSpace(name) != "" {
			actorName = strings.TrimSpace(name)
		}
	}
	followUp := ""
	if task.FollowUpID != nil {
		followUp = *task.FollowUpID
	}
	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		FollowUpID:  followUp,
		TaskID:      task.ID,
		EventType:   models.TimelineEventEntregaMedidaConfirmada,
		Category:    models.TimelineCategoryMedidas,
		Type:        models.TimelineTypeEntregaMedidaConfirmada,
		Icon:        models.TimelineIconRiesgoInminente,
		Color:       models.TimelineColorRed,
		Description: models.TimelineDescEntregaMedidaConfirmada,
		EventUserID: userID,
		ActorID:     userID,
		ActorName:   actorName,
		Date:        now,
		CreatedAt:   now,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[registrarTimelineEntregaConfirmada] WARN: no se pudo crear el evento del caso %s: %v", task.CaseID, err)
	}
}

// completeRevisionEquipoTecnico aprueba la remisión para caracterización,
// la deja por asignar y crea la tarea del supervisor de medidas.
func (s *caseTaskService) completeRevisionEquipoTecnico(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if strings.TrimSpace(userID) == "" {
		return fmt.Errorf("CompleteWithFormData: sin usuario de la sesión")
	}
	concepto, _ := fd["concepto"].(string)
	concepto = strings.TrimSpace(concepto)
	resultado, _ := fd["resultado"].(string)
	resultado = strings.TrimSpace(resultado)
	if concepto == "" {
		return fmt.Errorf("CompleteWithFormData: la revisión exige concepto")
	}
	if resultado == models.EmergencyReferralReviewDevueltoAjuste {
		return s.completeDevolucionRevision(ctx, task, userID, formData, concepto, resultado, now)
	}
	if resultado != models.EmergencyReferralReviewAprobadoCaracterizacion {
		return fmt.Errorf("CompleteWithFormData: resultado de revisión inválido")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	role := models.CaseTaskRoleSupervisorMedidas
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeAsignarAgenteMedidas,
		Description:                models.CaseTaskDescAsignarAgenteMedidas,
		AssignedRole:               &role,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET review_professional_id = ?,
			       review_concept = ?,
			       review_result = ?,
			       review_date = ?::date,
			       status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, userID, concepto, resultado, now.Format("2006-01-02"), models.EmergencyReferralStatusPorAsignar, refID, models.EmergencyReferralStatusPendienteDeRevision)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está pendiente de revisión")
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear la asignación de agente: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(map[string]interface{}{
				"form_data":        formData,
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
	s.registrarTimelineEnviadaAsignacion(ctx, task, userID, now)
	return nil
}

func (s *caseTaskService) registrarTimelineEnviadaAsignacion(ctx context.Context, task *models.CaseTask, userID string, now time.Time) {
	if s.timelineRepo == nil {
		log.Printf("[registrarTimelineEnviadaAsignacion] WARN: sin repositorio de timeline")
		return
	}
	actorName := strings.TrimSpace(userID)
	if s.mechanismRepo != nil && userID != "" {
		if name, err := s.mechanismRepo.UserFullName(ctx, userID); err == nil && strings.TrimSpace(name) != "" {
			actorName = strings.TrimSpace(name)
		}
	}
	followUp := ""
	if task.FollowUpID != nil {
		followUp = *task.FollowUpID
	}
	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		FollowUpID:  followUp,
		TaskID:      task.ID,
		EventType:   models.TimelineEventEnviadaAsignacion,
		Category:    models.TimelineCategoryMedidas,
		Type:        models.TimelineTypeEnviadaAsignacion,
		Icon:        models.TimelineIconRiesgoInminente,
		Color:       models.TimelineColorRed,
		Description: models.TimelineDescEnviadaAsignacion,
		EventUserID: userID,
		ActorID:     userID,
		ActorName:   actorName,
		Date:        now,
		CreatedAt:   now,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[registrarTimelineEnviadaAsignacion] WARN: no se pudo crear el evento del caso %s: %v", task.CaseID, err)
	}
}

// completeDevolucionRevision devuelve la remisión a quien la remitió.
func (s *caseTaskService) completeDevolucionRevision(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, concepto, resultado string, now time.Time) error {
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	if resultado != models.EmergencyReferralReviewDevueltoAjuste {
		return fmt.Errorf("CompleteWithFormData: resultado de revisión inválido")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	status := models.EmergencyReferralStatusDevueltaParaJustificacion
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeAjustarRemisionDevuelta,
		Description:                models.CaseTaskDescAjustarRemisionDevuelta,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var submitter string
		if err := tx.Raw(`
			SELECT COALESCE(BTRIM(submitted_by), '')
			FROM salvia.emergency_measure_referral
			WHERE id::text = ?
			  AND deleted_at IS NULL
		`, refID).Scan(&submitter).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: leer quien remitió: %w", err)
		}
		submitter = strings.TrimSpace(submitter)
		if submitter == "" {
			return fmt.Errorf("CompleteWithFormData: la remisión no tiene agente de seguimiento")
		}
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET review_professional_id = ?,
			       review_concept = ?,
			       review_result = ?,
			       review_date = ?::date,
			       status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, userID, concepto, resultado, now.Format("2006-01-02"), status, refID, models.EmergencyReferralStatusPendienteDeRevision)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está pendiente de revisión")
		}
		next.AssignedUserID = submitter
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear el ajuste: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(map[string]interface{}{
				"form_data":        formData,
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
	s.registrarTimelineDevolucion(ctx, task, userID, concepto, now)
	return nil
}

func descripcionDevolucion(concepto string) string {
	return "El Equipo Técnico devolvió la remisión para ajuste. Observaciones: " + strings.TrimSpace(concepto)
}

func (s *caseTaskService) registrarTimelineDevolucion(ctx context.Context, task *models.CaseTask, userID, concepto string, now time.Time) {
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineDevolucion", models.TimelineEventDevolucionEquipoTecnico, models.TimelineTypeDevolucionEquipoTecnico, descripcionDevolucion(concepto))
}

// completeIntentarContacto3x3 cierra el intento. Si contestó, abre la entrevista.
// Si no, deja otro intento hasta el tercero, que cierra la remisión.
func (s *caseTaskService) completeIntentarContacto3x3(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	agentID := strings.TrimSpace(task.AssignedUserID)
	if agentID == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene agente")
	}
	contesto, _ := fd["contesto"].(string)
	contesto = strings.TrimSpace(contesto)
	if contesto != "si" && contesto != "no" {
		return fmt.Errorf("CompleteWithFormData: indica si contestó")
	}
	nota, _ := fd["nota"].(string)
	nota = strings.TrimSpace(nota)
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	cerrar := false
	numero := 0
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var status string
		if err := tx.Raw(`
			SELECT status
			FROM salvia.emergency_measure_referral
			WHERE id::text = ?
			  AND deleted_at IS NULL
			FOR UPDATE
		`, refID).Scan(&status).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: leer la remisión: %w", err)
		}
		if strings.TrimSpace(status) != models.EmergencyReferralStatusAsignada {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está asignada")
		}
		next := &models.CaseTask{
			Category:                   models.CaseTaskCategoryMedidas,
			AssignedUserID:             agentID,
			Status:                     models.CaseTaskStatusToDo,
			CaseID:                     task.CaseID,
			FollowUpID:                 task.FollowUpID,
			EmergencyMeasureReferralID: &refID,
		}
		if contesto == "si" {
			next.Type = models.CaseTaskTypeEntrevistaCaracterizacion
			next.Description = models.CaseTaskDescEntrevistaCaracterizacion
		} else {
			var previos int
			if err := tx.Raw(`
				SELECT COUNT(*)::int
				FROM salvia.case_task
				WHERE emergency_measure_referral_id::text = ?
				  AND type = ?
				  AND status = ?
				  AND deleted_at IS NULL
				  AND form_data->>'contesto' = 'no'
			`, refID, models.CaseTaskTypeIntentarContacto3x3, models.CaseTaskStatusDone).Scan(&previos).Error; err != nil {
				return fmt.Errorf("CompleteWithFormData: contar intentos: %w", err)
			}
			numero = previos + 1
			if numero > 10 {
				return fmt.Errorf("CompleteWithFormData: se alcanzó el máximo de intentos")
			}
			cerrarPedido, _ := fd["cerrar"].(bool)
			if numero >= 10 || (numero == 9 && cerrarPedido) {
				cerrar = true
				res := tx.Exec(`
					UPDATE salvia.emergency_measure_referral
					   SET status = ?,
					       updated_at = NOW()
					 WHERE id::text = ?
					   AND status = ?
					   AND deleted_at IS NULL
				`, models.EmergencyReferralStatusCerradaPorNoContacto, refID, models.EmergencyReferralStatusAsignada)
				if res.Error != nil {
					return fmt.Errorf("CompleteWithFormData: cerrar la remisión: %w", res.Error)
				}
				if res.RowsAffected != 1 {
					return fmt.Errorf("CompleteWithFormData: la remisión ya no está asignada")
				}
				res = tx.Exec(`
					UPDATE salvia.emergency_measure
					   SET status = ?,
					       updated_at = NOW()
					 WHERE referral_id::text = ?
					   AND deleted_at IS NULL
					   AND status = ?
				`, models.EmergencyMeasureStatusClosed, refID, models.EmergencyMeasureStatusActive)
				if res.Error != nil {
					return fmt.Errorf("CompleteWithFormData: cerrar medidas: %w", res.Error)
				}
			} else {
				next.Type = models.CaseTaskTypeIntentarContacto3x3
				next.Description = models.CaseTaskDescIntentarContacto3x3
			}
		}
		if !cerrar {
			if err := tx.Create(next).Error; err != nil {
				return fmt.Errorf("CompleteWithFormData: crear la tarea siguiente: %w", err)
			}
		}
		res := tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar el intento: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	descripcion := models.TimelineDescContactoVictima
	tipo := models.TimelineTypeContactoVictima
	evento := models.TimelineEventContactoVictima
	if contesto == "no" && cerrar {
		descripcion = fmt.Sprintf(models.TimelineDescCierreNoContacto, numero)
		tipo = models.TimelineTypeCierreNoContacto
		evento = models.TimelineEventCierreNoContacto
	} else if contesto == "no" {
		descripcion = fmt.Sprintf("Intento de contacto fallido (%d de 9).", numero)
		tipo = models.TimelineTypeIntentoFallido
		evento = models.TimelineEventIntentoFallido
	}
	if nota != "" {
		descripcion += " Nota: " + nota
	}
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineContacto", evento, tipo, descripcion)
	return nil
}

// completeAsignarAgenteMedidas deja la remisión asignada y abre el contacto 3×3.
func (s *caseTaskService) completeAsignarAgenteMedidas(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	agentID, _ := fd["agentId"].(string)
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return fmt.Errorf("CompleteWithFormData: el agente es obligatorio")
	}
	comentario, _ := fd["comentario"].(string)
	comentario = strings.TrimSpace(comentario)
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	var activos int
	if err := s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)::int
		FROM security.general_user gu
		JOIN security.rel_role_general_user rr ON rr.general_user_id = gu.general_user_id
		JOIN security.role role ON role.role_id = rr.role_id
		WHERE gu.general_user_i_code = ?
		  AND role.role_code = 'am'
		  AND gu.general_user_status = 'e'
	`, agentID).Scan(&activos).Error; err != nil {
		return fmt.Errorf("CompleteWithFormData: validar agente: %w", err)
	}
	if activos == 0 {
		return fmt.Errorf("CompleteWithFormData: el agente no es un Agente de Medidas activo")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeIntentarContacto3x3,
		Description:                models.CaseTaskDescIntentarContacto3x3,
		AssignedUserID:             agentID,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var res *gorm.DB
		if comentario != "" {
			res = tx.Exec(`
				UPDATE salvia.emergency_measure_referral
				   SET assigned_agent_id = ?,
				       status = ?,
				       assignment_comment = ?,
				       updated_at = NOW()
				 WHERE id::text = ?
				   AND status = ?
				   AND deleted_at IS NULL
			`, agentID, models.EmergencyReferralStatusAsignada, comentario, refID, models.EmergencyReferralStatusPorAsignar)
		} else {
			res = tx.Exec(`
				UPDATE salvia.emergency_measure_referral
				   SET assigned_agent_id = ?,
				       status = ?,
				       updated_at = NOW()
				 WHERE id::text = ?
				   AND status = ?
				   AND deleted_at IS NULL
			`, agentID, models.EmergencyReferralStatusAsignada, refID, models.EmergencyReferralStatusPorAsignar)
		}
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está por asignar")
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear el contacto: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la asignación: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineAsignacionAgente", models.TimelineEventAgenteMedidasAsignado, models.TimelineTypeAgenteMedidasAsignado, descripcionAsignacionAgente(comentario))
	return nil
}

func descripcionAsignacionAgente(comment string) string {
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return models.TimelineDescAgenteMedidasAsignado
	}
	return models.TimelineDescAgenteMedidasAsignado + " " + comment
}

// completeAjustarRemision reenvía la remisión al Equipo Técnico o la descarta.
func (s *caseTaskService) completeAjustarRemision(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	descartar, _ := fd["descartar"].(bool)
	ajuste, _ := fd["ajuste"].(string)
	ajuste = strings.TrimSpace(ajuste)
	if !descartar && ajuste == "" {
		return fmt.Errorf("CompleteWithFormData: el ajuste es obligatorio para reenviar")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	role := models.CaseTaskRoleEquipoTecnicoMedidas
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeRevisionEquipoTecnico,
		Description:                models.CaseTaskDescRevisionEquipoTecnico,
		AssignedRole:               &role,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	nuevoEstado := models.EmergencyReferralStatusPendienteDeRevision
	if descartar {
		nuevoEstado = models.EmergencyReferralStatusDescartada
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status IN (?, ?)
			   AND deleted_at IS NULL
		`, nuevoEstado, refID, models.EmergencyReferralStatusDevueltaParaJustificacion, models.EmergencyReferralStatusDevueltaASeguimiento)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está devuelta")
		}
		if descartar {
			res = tx.Exec(`
				UPDATE salvia.emergency_measure
				   SET status = ?,
				       updated_at = NOW()
				 WHERE referral_id::text = ?
				   AND deleted_at IS NULL
				   AND status = ?
			`, models.EmergencyMeasureStatusClosed, refID, models.EmergencyMeasureStatusActive)
			if res.Error != nil {
				return fmt.Errorf("CompleteWithFormData: cerrar medidas: %w", res.Error)
			}
		}
		if !descartar {
			if err := tx.Create(next).Error; err != nil {
				return fmt.Errorf("CompleteWithFormData: crear la nueva revisión: %w", err)
			}
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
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
	if descartar {
		s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineDescarte", models.TimelineEventRemisionDescartada, models.TimelineTypeRemisionDescartada, models.TimelineDescRemisionDescartada)
		return nil
	}
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineReenvio", models.TimelineEventRemisionReenviada, models.TimelineTypeRemisionReenviada, "El agente de seguimiento reenvió la remisión a revisión del Equipo Técnico. Ajuste: "+ajuste)
	return nil
}

// completeEntrevistaCaracterizacion cierra la entrevista del Agente de Medidas,
// deja la remisión caracterizada y crea la revisión de caracterización (rol sm).
//
// Bifurca según fd["resultado"]:
//   - "caracterizado" (o vacío/ausente, por compatibilidad con el click directo
//     histórico): CAMINO FELIZ. Avanza la remisión asignada → caracterizado y crea
//     la revisión de caracterización (rol sm). El form_data entrante (hallazgos,
//     medidasRequeridas, planAccion, enlaceCruzRoja, enlaceDeclaracion, etc.) se
//     persiste tal cual en la tarea al cerrarla, para que el modal de revisar
//     caracterización del sm empiece a consumir esos campos.
//   - "concluido_sin_me": la gestión se concluye sin medidas. Exige motivo +
//     observacion (422 si faltan). Cierra la remisión en estado descartada,
//     cierra la tarea Done con el form_data entrante y NO crea tarea siguiente.
//   - "sin_consentimiento": la víctima no otorga el consentimiento. Exige
//     observacion (422 si falta). Cierra la remisión en el MISMO estado descartada
//     (decisión del usuario: mismo estado, distinto resultado), cierra la tarea y
//     NO crea tarea siguiente.
//
// Todas las ramas usan guardas optimistas de estado (UPDATE ... WHERE
// status='asignada', RowsAffected==1) y timeline best-effort.
func (s *caseTaskService) completeEntrevistaCaracterizacion(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)

	resultado, _ := fd["resultado"].(string)
	resultado = strings.TrimSpace(resultado)

	// ── Rama CONCLUIR SIN ME / SIN CONSENTIMIENTO: cierra la remisión en estado
	// descartada, cierra la tarea Done con el form_data entrante y NO crea tarea
	// siguiente. Ambos resultados comparten el MISMO estado de cierre (descartada),
	// solo cambia el resultado persistido. ──
	if resultado == "concluido_sin_me" || resultado == "sin_consentimiento" {
		// Validaciones de datos obligatorios por rama.
		observacion, _ := fd["observacion"].(string)
		observacion = strings.TrimSpace(observacion)
		if resultado == "concluido_sin_me" {
			motivo, _ := fd["motivo"].(string)
			motivo = strings.TrimSpace(motivo)
			if motivo == "" || observacion == "" {
				return ErrCierreSinDatos
			}
		} else { // sin_consentimiento
			if observacion == "" {
				return ErrCierreSinDatos
			}
		}
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			// Cierre optimista de la remisión: asignada → descartada.
			res := tx.Exec(`
				UPDATE salvia.emergency_measure_referral
				   SET status = ?,
				       updated_at = NOW()
				 WHERE id::text = ?
				   AND status = ?
				   AND deleted_at IS NULL
			`, models.EmergencyReferralStatusDescartada, refID, models.EmergencyReferralStatusAsignada)
			if res.Error != nil {
				return fmt.Errorf("CompleteWithFormData: descartar remisión: %w", res.Error)
			}
			if res.RowsAffected != 1 {
				return fmt.Errorf("CompleteWithFormData: la remisión ya no está asignada")
			}
			// Cierra la tarea con el form_data entrante (resultado + motivo/observacion).
			res = tx.Model(&models.CaseTask{}).
				Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
				Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
			if res.Error != nil {
				return fmt.Errorf("CompleteWithFormData: cerrar la entrevista (cierre sin ME): %w", res.Error)
			}
			if res.RowsAffected != 1 {
				return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
			}
			return nil
		}); err != nil {
			return err
		}
		// Timeline best-effort: texto según la rama.
		var detalle string
		if resultado == "concluido_sin_me" {
			motivo, _ := fd["motivo"].(string)
			detalle = "La gestión de la entrevista de caracterización se concluyó sin medidas de emergencia (motivo: " + strings.TrimSpace(motivo) + "). La remisión queda descartada. Observación: " + observacion
		} else {
			detalle = "La víctima no otorgó el consentimiento informado para la entrevista de caracterización. La remisión queda descartada. Observación: " + observacion
		}
		s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineCaracterizacionCierre", models.TimelineEventRemisionDescartada, models.TimelineTypeRemisionDescartada, detalle)
		return nil
	}

	// ── Rama CARACTERIZADO (camino feliz; también el valor por defecto por
	// compatibilidad con el click directo histórico): avanza asignada →
	// caracterizado, crea la revisión (rol sm) y persiste el form_data entrante. ──
	role := models.CaseTaskRoleSupervisorMedidas
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeRevisarCaracterizacion,
		Description:                models.CaseTaskDescRevisarCaracterizacion,
		AssignedRole:               &role,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}

	// FASE 2b-2: el form_data final conserva el submissionId del formulario
	// dinámico (para que el modal de revisar lo pueda leer) y se calculan, antes
	// de abrir la transacción, las medidas solicitadas (chips + repeater RG-3).
	submissionID := s.submissionIDCaracterizacion(ctx, task, fd)
	finalFD := make(map[string]interface{}, len(fd)+1)
	for k, v := range fd {
		finalFD[k] = v
	}
	if submissionID != "" {
		finalFD["submissionId"] = submissionID
	} else {
		delete(finalFD, "submissionId")
	}

	// Hallazgos, plan de acción y enlaces salen del formulario (sección
	// Resultado), no del modal: el servidor los copia al form_data con las mismas
	// claves que leen la revisión y la precarga tras una devolución.
	if submissionID != "" {
		resultado, rErr := leerResultadoCaracterizacion(ctx, s.db, submissionID)
		if rErr != nil {
			return fmt.Errorf("CompleteWithFormData: %w", rErr)
		}
		for k, v := range resultado {
			finalFD[k] = v
		}
		if resultado["hallazgos"] == "" || resultado["planAccion"] == "" {
			return fmt.Errorf("CompleteWithFormData: completa los hallazgos y el plan de acción en la sección Resultado del formulario")
		}
	}

	// Foto de respuestas del submission (form_data.answersSnapshot) para listar
	// en el timeline las preguntas que cambian entre guardados. La foto la fija
	// SIEMPRE el servidor (se descarta la que mande el cliente). La referencia
	// para comparar es la de la última entrevista_caracterizacion Done de la
	// remisión, leída de la BD: la tarea recreada por la devolución copia ese
	// form_data, pero el cliente reenvía el suyo y puede no traer la foto.
	// Best-effort: si no se puede leer, el cierre sigue y el timeline lo indica.
	var leida *caracterizacionLeida
	var foto *fotoRespuestasCaracterizacion
	if submissionID != "" && s.formReader != nil {
		if l, lErr := leerCaracterizacion(ctx, s.formReader, submissionID); lErr != nil {
			log.Printf("[completeEntrevistaCaracterizacion] WARN: sin foto de respuestas: %v", lErr)
		} else {
			leida = l
			foto = fotoDeCaracterizacion(l)
		}
	}
	if foto != nil {
		finalFD["answersSnapshot"] = foto
	} else {
		delete(finalFD, "answersSnapshot")
	}
	formDataPrevio := s.ultimoFormDataPorTipo(ctx, refID, models.CaseTaskTypeEntrevistaCaracterizacion)
	fotoPrevia := fotoDeFormData(formDataPrevio)

	finalFormData := formData
	if b, mErr := json.Marshal(finalFD); mErr == nil {
		finalFormData = datatypes.JSON(b)
	} else {
		log.Printf("[completeEntrevistaCaracterizacion] WARN: no se pudo reserializar form_data: %v", mErr)
	}
	var fromForm []medidaSolicitadaCaracterizacion
	if submissionID != "" {
		var rErr error
		fromForm, rErr = leerMedidasSolicitadasCaracterizacion(ctx, s.db, submissionID)
		if rErr != nil {
			return fmt.Errorf("CompleteWithFormData: %w", rErr)
		}
	}
	tiposMedidas, notasMedidas := unirTiposMedidas(tiposMedidasDeChips(fd), fromForm)
	var resumenMedidas resumenMedidasCaracterizacion

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, models.EmergencyReferralStatusCaracterizado, refID, models.EmergencyReferralStatusAsignada)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está asignada")
		}
		// Columna real remisión <-> submission (UPDATE acotado a esta remisión).
		// form_data.submissionId se mantiene en finalFormData.
		if submissionID != "" {
			if err := guardarSubmissionEnRemision(tx, refID, submissionID); err != nil {
				return fmt.Errorf("CompleteWithFormData: enlazar el submission a la remisión: %w", err)
			}
		}
		// Medidas: reutiliza, asocia o crea por tipo (misma transacción).
		rm, mErr := asociarMedidasCaracterizacion(tx, task, refID, tiposMedidas, notasMedidas)
		if mErr != nil {
			return fmt.Errorf("CompleteWithFormData: medidas: %w", mErr)
		}
		resumenMedidas = rm
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear la revisión de caracterización: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(finalFormData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la caracterización: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	// Timeline: "completada" la primera vez; tras una devolución (ya hay una
	// entrevista Done previa) "editada" con los nombres de las preguntas que
	// cambiaron, o "guardada sin cambios". Un solo evento por guardado.
	evento, tipoTL, descTL := eventoCaracterizacionGuardada(formDataPrevio != nil, fotoPrevia, foto, leida)
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineCaracterizacion", evento, tipoTL, descTL+descripcionMedidasCaracterizacion(resumenMedidas))
	return nil
}

// completeRevisarCaracterizacion cierra la revisión del Supervisor de Medidas.
// Bifurca según fd["resultado"]:
//   - "aprobado" (o vacío/ausente, por compatibilidad con el click directo):
//     deja la remisión por revisar trazabilidad y crea la revisión (rol sc).
//   - "devuelto": DEVOLUCIÓN AUTOMÁTICA. RETROCEDE el estado del referral
//     (caracterizado → asignada) para volver al paso anterior, cierra esta tarea
//     como Done con resultado + observaciones en su form_data (el front la muestra
//     como "Devuelto") Y, en la misma transacción, CREA y asigna automáticamente la
//     tarea anterior entrevista_caracterizacion al Agente de Medidas de la remisión
//     (assigned_agent_id del referral — la fuente más fiable; fallback al
//     AssignedUserID de la última entrevista_caracterizacion), precargando su
//     form_data con el de la última entrevista_caracterizacion en Done de esa
//     remisión. Hoy ese form_data puede venir vacío (el modal de caracterización aún
//     no existe), pero el mecanismo de precarga queda listo. Requiere observaciones
//     no vacías. Ya no hay botones extra: todo ocurre al devolver.
func (s *caseTaskService) completeRevisarCaracterizacion(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)

	resultado, _ := fd["resultado"].(string)
	resultado = strings.TrimSpace(resultado)

	// ── Rama DEVUELTO (devolución automática): retrocede el referral
	// (caracterizado → asignada), cierra esta tarea como Done con resultado +
	// observaciones en form_data y crea automáticamente la tarea anterior
	// entrevista_caracterizacion asignada al Agente de Medidas, precargada con el
	// form_data de la última entrevista_caracterizacion previa en Done. ──
	if resultado == "devuelto" {
		observaciones, _ := fd["observaciones"].(string)
		observaciones = strings.TrimSpace(observaciones)
		if observaciones == "" {
			return ErrDevolucionSinObservaciones
		}
		// Agente al que se reasigna la entrevista: fuente fiable = assigned_agent_id
		// del referral; fallback = AssignedUserID de la última entrevista previa.
		agentID := s.agenteDeRemision(ctx, refID)
		if agentID == "" {
			return fmt.Errorf("CompleteWithFormData: la remisión no tiene agente de medidas para la devolución")
		}
		// Precarga: form_data de la última entrevista_caracterizacion en Done de esta
		// remisión (lo que el agente había puesto). Vacío si no existe ninguna.
		prevFormData := s.formDataConDevolucion(ctx, s.ultimoFormDataPorTipo(ctx, refID, models.CaseTaskTypeEntrevistaCaracterizacion), observaciones, userID, models.CaseTaskRoleSupervisorMedidas, now)
		next := &models.CaseTask{
			Category:                   models.CaseTaskCategoryMedidas,
			Type:                       models.CaseTaskTypeEntrevistaCaracterizacion,
			Description:                models.CaseTaskDescEntrevistaCaracterizacion,
			AssignedUserID:             agentID,
			Status:                     models.CaseTaskStatusToDo,
			CaseID:                     task.CaseID,
			FollowUpID:                 task.FollowUpID,
			EmergencyMeasureReferralID: &refID,
			FormData:                   prevFormData,
		}
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			// Retroceso optimista: caracterizado → asignada.
			res := tx.Exec(`
				UPDATE salvia.emergency_measure_referral
				   SET status = ?,
				       updated_at = NOW()
				 WHERE id::text = ?
				   AND status = ?
				   AND deleted_at IS NULL
			`, models.EmergencyReferralStatusAsignada, refID, models.EmergencyReferralStatusCaracterizado)
			if res.Error != nil {
				return fmt.Errorf("CompleteWithFormData: retroceder remisión: %w", res.Error)
			}
			if res.RowsAffected != 1 {
				return fmt.Errorf("CompleteWithFormData: la remisión ya no está caracterizada")
			}
			res = tx.Model(&models.CaseTask{}).
				Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
				Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
			if res.Error != nil {
				return fmt.Errorf("CompleteWithFormData: cerrar la revisión de caracterización (devuelta): %w", res.Error)
			}
			if res.RowsAffected != 1 {
				return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
			}
			// Devolución automática: crea la tarea anterior (entrevista_caracterizacion).
			if err := tx.Create(next).Error; err != nil {
				return fmt.Errorf("CompleteWithFormData: crear la entrevista de caracterización (devolución): %w", err)
			}
			return nil
		}); err != nil {
			return err
		}
		s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineRevisarCaracterizacionDevuelta", models.TimelineEventDevolucionEquipoTecnico, models.TimelineTypeCaracterizacionDevuelta, "El Supervisor de Medidas devolvió la caracterización para ajuste. La remisión vuelve a asignada y se reabrió la entrevista de caracterización para el Agente de Medidas. Observaciones: "+observaciones)
		return nil
	}

	// ── Rama APROBADO (camino feliz; también el valor por defecto): avanza. ──
	role := models.CaseTaskRoleSupervisionConvenio
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeRevisarTrazabilidad,
		Description:                models.CaseTaskDescRevisarTrazabilidad,
		AssignedRole:               &role,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, models.EmergencyReferralStatusPorRevisarTrazabilidad, refID, models.EmergencyReferralStatusCaracterizado)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está caracterizada")
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear la revisión de trazabilidad: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la revisión de caracterización: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineRevisarCaracterizacion", models.TimelineEventContactoVictima, models.TimelineTypeContactoVictima, "Se revisó la caracterización. La remisión pasa a revisión de trazabilidad.")
	return nil
}

// completeRevisarTrazabilidad cierra la revisión de Supervisión del Convenio.
// Bifurca según fd["resultado"]:
//   - "aprobado" / "preaprobado" (sinónimos del camino feliz; también el valor por
//     defecto / vacío, por compatibilidad con el click directo que manda "aprobado"):
//     deja la remisión por cotizar y crea la carga de cotizaciones (rol cr).
//   - "devuelto": DEVOLUCIÓN AUTOMÁTICA. RETROCEDE el estado del referral
//     (por_revisar_trazabilidad → caracterizado) para volver al flujo anterior,
//     cierra esta tarea guardando resultado + observaciones en su form_data (el
//     front la muestra como "Devuelto") Y, en la misma transacción, CREA y asigna
//     automáticamente la tarea anterior revisar_caracterizacion (rol sm) para la
//     misma remisión, precargando su form_data con el de la última tarea
//     revisar_caracterizacion en Done de esa remisión (la revisión previa del sm),
//     para que el sm vea lo que había puesto y corrija. Si no existe ninguna
//     previa, la crea con form_data vacío. Requiere observaciones no vacías. Ya no
//     hay botón manual de "reenviar": todo ocurre al devolver.
func (s *caseTaskService) completeRevisarTrazabilidad(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)

	resultado, _ := fd["resultado"].(string)
	resultado = strings.TrimSpace(resultado)

	// ── Rama DEVUELTO (devolución automática): retrocede el referral a
	// 'caracterizado', cierra la tarea como Done con resultado + observaciones en
	// form_data y crea automáticamente la tarea anterior revisar_caracterizacion
	// (rol sm) precargada con el form_data de la última revisar_caracterizacion
	// previa en Done. ──
	if resultado == "devuelto" {
		observaciones, _ := fd["observaciones"].(string)
		observaciones = strings.TrimSpace(observaciones)
		if observaciones == "" {
			return ErrDevolucionSinObservaciones
		}
		// Precarga: form_data de la última revisar_caracterizacion en Done de esta
		// remisión (la revisión previa del sm). Vacío si no existe ninguna.
		prevFormData := s.formDataConDevolucion(ctx, s.ultimoFormDataPorTipo(ctx, refID, models.CaseTaskTypeRevisarCaracterizacion), observaciones, userID, models.CaseTaskRoleSupervisionConvenio, now)
		role := models.CaseTaskRoleSupervisorMedidas
		next := &models.CaseTask{
			Category:                   models.CaseTaskCategoryMedidas,
			Type:                       models.CaseTaskTypeRevisarCaracterizacion,
			Description:                models.CaseTaskDescRevisarCaracterizacion,
			AssignedRole:               &role,
			Status:                     models.CaseTaskStatusToDo,
			CaseID:                     task.CaseID,
			FollowUpID:                 task.FollowUpID,
			EmergencyMeasureReferralID: &refID,
			FormData:                   prevFormData,
		}
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			// Retroceso optimista: por_revisar_trazabilidad → caracterizado.
			res := tx.Exec(`
				UPDATE salvia.emergency_measure_referral
				   SET status = ?,
				       updated_at = NOW()
				 WHERE id::text = ?
				   AND status = ?
				   AND deleted_at IS NULL
			`, models.EmergencyReferralStatusCaracterizado, refID, models.EmergencyReferralStatusPorRevisarTrazabilidad)
			if res.Error != nil {
				return fmt.Errorf("CompleteWithFormData: retroceder remisión: %w", res.Error)
			}
			if res.RowsAffected != 1 {
				return fmt.Errorf("CompleteWithFormData: la remisión ya no está por revisar trazabilidad")
			}
			res = tx.Model(&models.CaseTask{}).
				Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
				Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
			if res.Error != nil {
				return fmt.Errorf("CompleteWithFormData: cerrar la revisión de trazabilidad (devuelta): %w", res.Error)
			}
			if res.RowsAffected != 1 {
				return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
			}
			// Devolución automática: crea la tarea anterior (revisar_caracterizacion, sm).
			if err := tx.Create(next).Error; err != nil {
				return fmt.Errorf("CompleteWithFormData: crear la revisión de caracterización (devolución): %w", err)
			}
			return nil
		}); err != nil {
			return err
		}
		s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineRevisarTrazabilidadDevuelta", models.TimelineEventDevolucionEquipoTecnico, models.TimelineTypeDevolucionEquipoTecnico, "Supervisión del Convenio devolvió la trazabilidad a Medidas de Emergencia. La remisión vuelve a caracterizado y se reabrió la revisión de caracterización para el Supervisor de Medidas. Observaciones: "+observaciones)
		return nil
	}

	// ── Rama APROBADO/PREAPROBADO (camino feliz; también el valor por defecto). ──
	role := models.CaseTaskRoleCruzRoja
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeCargarCotizaciones,
		Description:                models.CaseTaskDescCargarCotizaciones,
		AssignedRole:               &role,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, models.EmergencyReferralStatusPorCotizar, refID, models.EmergencyReferralStatusPorRevisarTrazabilidad)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está por revisar trazabilidad")
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear la carga de cotizaciones: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la revisión de trazabilidad: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineRevisarTrazabilidad", models.TimelineEventContactoVictima, models.TimelineTypeContactoVictima, "Se revisó la trazabilidad. La remisión pasa a carga de cotizaciones.")
	return nil
}

// ultimoFormDataPorTipo devuelve el form_data de la última tarea (más reciente
// por completed_at/created_at) del tipo indicado, en estado Done, para la
// remisión dada. Se usa para PRECARGAR la tarea anterior que se recrea en una
// devolución automática, de modo que la persona vea lo que había puesto y
// corrija. Best-effort: si no hay remisión, no hay base de datos, falla la
// consulta o no existe ninguna tarea previa, devuelve nil (form_data vacío).
func (s *caseTaskService) ultimoFormDataPorTipo(ctx context.Context, referralID, taskType string) datatypes.JSON {
	referralID = strings.TrimSpace(referralID)
	if referralID == "" || s.db == nil {
		return nil
	}
	var raw []byte
	if err := s.db.WithContext(ctx).Raw(`
		SELECT form_data
		FROM salvia.case_task
		WHERE emergency_measure_referral_id::text = ?
		  AND type = ?
		  AND status = ?
		  AND deleted_at IS NULL
		  AND form_data IS NOT NULL
		ORDER BY completed_at DESC NULLS LAST, created_at DESC
		LIMIT 1
	`, referralID, taskType, models.CaseTaskStatusDone).Scan(&raw).Error; err != nil {
		log.Printf("[ultimoFormDataPorTipo] WARN: no se pudo leer form_data previo (%s): %v", taskType, err)
		return nil
	}
	if len(raw) == 0 {
		return nil
	}
	return quitarDevolucionAnterior(datatypes.JSON(raw))
}

// agenteDeRemision devuelve el icode del Agente de Medidas asignado a la
// remisión. Fuente principal: assigned_agent_id del emergency_measure_referral
// (la columna autoritativa que fija quién atiende la remisión). Fallback:
// AssignedUserID de la última entrevista_caracterizacion de esa remisión. Best-
// effort: devuelve "" si no se encuentra, y el caller decide qué hacer.
func (s *caseTaskService) agenteDeRemision(ctx context.Context, referralID string) string {
	referralID = strings.TrimSpace(referralID)
	if referralID == "" || s.db == nil {
		return ""
	}
	var agentID string
	if err := s.db.WithContext(ctx).Raw(`
		SELECT COALESCE(BTRIM(assigned_agent_id), '')
		FROM salvia.emergency_measure_referral
		WHERE id::text = ?
		  AND deleted_at IS NULL
	`, referralID).Scan(&agentID).Error; err != nil {
		log.Printf("[agenteDeRemision] WARN: no se pudo leer assigned_agent_id: %v", err)
	}
	agentID = strings.TrimSpace(agentID)
	if agentID != "" {
		return agentID
	}
	// Fallback: última entrevista_caracterizacion de la remisión.
	var fallback string
	if err := s.db.WithContext(ctx).Raw(`
		SELECT COALESCE(BTRIM(assigned_user_id), '')
		FROM salvia.case_task
		WHERE emergency_measure_referral_id::text = ?
		  AND type = ?
		  AND deleted_at IS NULL
		  AND BTRIM(assigned_user_id) <> ''
		ORDER BY completed_at DESC NULLS LAST, created_at DESC
		LIMIT 1
	`, referralID, models.CaseTaskTypeEntrevistaCaracterizacion).Scan(&fallback).Error; err != nil {
		log.Printf("[agenteDeRemision] WARN: no se pudo leer agente de la entrevista previa: %v", err)
	}
	return strings.TrimSpace(fallback)
}

// completeCargarCotizaciones cierra la carga de Cruz Roja, deja la remisión
// por aprobar cotizaciones y crea la aprobación (rol sc).
//
// Persistencia de los valores cotizados: NO existe una columna/tabla para el
// valor cotizado en salvia.emergency_measure ni una tabla de cotizaciones
// relacionada (ver modelo EmergencyMeasure). Por eso los montos se guardan en el
// form_data de ESTA tarea (cargar_cotizaciones): el modal manda
// { cotizaciones: { "<medida>": <valor>, ... } } y el UPDATE de cierre de abajo
// escribe ese formData completo en form_data al pasar la tarea a Done. El futuro
// modal de "aprobar cotizaciones" (rol sc) podrá leerlo desde esta tarea Done de
// la misma remisión. No se validan montos aquí: si fd llega sin cotizaciones
// (p.ej. el click directo histórico que manda resultado:"aprobado"), la tarea se
// cierra igual sin persistir montos, sin romper ese camino.
func (s *caseTaskService) completeCargarCotizaciones(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, now time.Time) error {
	return s.completeCargarCotizacionesConExtra(ctx, task, userID, formData, now, nil)
}

// CotizacionesSender lo usa la pestaña "Medidas de emergencia" para enviar las
// cotizaciones a aprobación reutilizando completeCargarCotizaciones. extra (opcional)
// corre dentro de la MISMA transacción que cierra la tarea: si falla, no se marca nada.
type CotizacionesSender interface {
	EnviarCotizaciones(ctx context.Context, referralID, userID string, formData datatypes.JSON, extra func(tx *gorm.DB) error) error
}

// EnviarCotizaciones cierra la tarea cargar_cotizaciones en ToDo de la remisión con
// el form_data dado (misma forma que el modal anterior: { cotizaciones: {...} } más
// cotizacionesDetalle). Devuelve error si no hay tarea abierta.
func (s *caseTaskService) EnviarCotizaciones(ctx context.Context, referralID, userID string, formData datatypes.JSON, extra func(tx *gorm.DB) error) error {
	if s.db == nil {
		return fmt.Errorf("EnviarCotizaciones: sin base de datos")
	}
	var task models.CaseTask
	res := s.db.WithContext(ctx).
		Where("emergency_measure_referral_id::text = ? AND type = ? AND status = ?",
			strings.TrimSpace(referralID), models.CaseTaskTypeCargarCotizaciones, models.CaseTaskStatusToDo).
		Order("created_at DESC").
		Limit(1).
		Find(&task)
	if res.Error != nil {
		return fmt.Errorf("EnviarCotizaciones: buscar la tarea: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("EnviarCotizaciones: no hay una tarea de cargar cotizaciones pendiente")
	}
	return s.completeCargarCotizacionesConExtra(ctx, &task, userID, formData, time.Now(), extra)
}

func (s *caseTaskService) completeCargarCotizacionesConExtra(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, now time.Time, extra func(tx *gorm.DB) error) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	role := models.CaseTaskRoleSupervisionConvenio
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeAprobarCotizaciones,
		Description:                models.CaseTaskDescAprobarCotizaciones,
		AssignedRole:               &role,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, models.EmergencyReferralStatusPorAprobarCotizaciones, refID, models.EmergencyReferralStatusPorCotizar)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está por cotizar")
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear la aprobación de cotizaciones: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la carga de cotizaciones: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		if extra != nil {
			if err := extra(tx); err != nil {
				return fmt.Errorf("CompleteWithFormData: registrar la trazabilidad: %w", err)
			}
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineCargarCotizaciones", models.TimelineEventContactoVictima, models.TimelineTypeContactoVictima, "Cruz Roja cargó las cotizaciones de las medidas. La remisión pasa a aprobación de cotizaciones (Supervisión del Convenio).")
	return nil
}

// completeAprobarCotizaciones cierra la aprobación de Supervisión del Convenio.
// Bifurca según el resultado del formulario: si se aprueba ("aprobado"), deja la
// remisión aprobada y crea la gestión de territorio (rol en). Si NO cumple
// (cualquier otro valor; el modal envía "devuelto"), aplica la devolución
// automática: exige observaciones, retrocede la remisión a por_cotizar, cierra la
// tarea como "devuelto" + observaciones y recrea cargar_cotizaciones (rol cr)
// PRECARGADA con el form_data de la última carga previa.
func (s *caseTaskService) completeAprobarCotizaciones(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)

	// Aprobación POR MEDIDA (opción B): cada cotización pendiente se aprueba o se
	// devuelve con su motivo. Las ya aprobadas en una ronda anterior no se tocan.
	// Si alguna se devuelve, la remisión entera vuelve a Cruz Roja (solo recotiza
	// las devueltas); si todas quedan aprobadas, avanza a gestión en territorio.
	// fd["resultado"]/fd["observaciones"] se derivan de las decisiones para que el
	// resto del flujo (chips, aviso de devolución, precarga) siga igual.
	decisionesTx, rErr := s.prepararDecisionesCotizacion(ctx, refID, fd)
	if rErr != nil {
		return rErr
	}
	if b, mErr := json.Marshal(fd); mErr == nil {
		formData = datatypes.JSON(b)
	}

	resultado, _ := fd["resultado"].(string)
	resultado = strings.TrimSpace(resultado)

	// ── Rama NO CUMPLE / RECOTIZAR (devolución automática): exige observaciones,
	// retrocede el referral (por_aprobar_cotizaciones → por_cotizar), cierra esta
	// tarea como Done con resultado "devuelto" + observaciones en form_data (para
	// que el front pinte el chip "Devuelto"), y crea automáticamente la tarea
	// anterior cargar_cotizaciones (rol cr) PRECARGADA con el form_data de la última
	// cargar_cotizaciones previa, para que Cruz Roja vea/corrija los valores que
	// había puesto. Cualquier valor distinto de "aprobado" entra aquí (p.ej.
	// "devuelto" o "recotizar"), manteniendo un fallback seguro. ──
	if resultado != "aprobado" {
		observaciones, _ := fd["observaciones"].(string)
		observaciones = strings.TrimSpace(observaciones)
		if observaciones == "" {
			return ErrDevolucionSinObservaciones
		}
		// Precarga: form_data de la última cargar_cotizaciones en Done de esta
		// remisión (lo que Cruz Roja había cotizado). Vacío si no existe ninguna.
		prevFormData := s.formDataConDevolucion(ctx, s.ultimoFormDataPorTipo(ctx, refID, models.CaseTaskTypeCargarCotizaciones), observaciones, userID, models.CaseTaskRoleSupervisionConvenio, now)
		role := models.CaseTaskRoleCruzRoja
		next := &models.CaseTask{
			Category:                   models.CaseTaskCategoryMedidas,
			Type:                       models.CaseTaskTypeCargarCotizaciones,
			Description:                models.CaseTaskDescCargarCotizaciones,
			AssignedRole:               &role,
			Status:                     models.CaseTaskStatusToDo,
			CaseID:                     task.CaseID,
			FollowUpID:                 task.FollowUpID,
			EmergencyMeasureReferralID: &refID,
			FormData:                   prevFormData,
		}
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := decisionesTx(tx); err != nil {
				return err
			}
			// Retroceso optimista: por_aprobar_cotizaciones → por_cotizar.
			res := tx.Exec(`
				UPDATE salvia.emergency_measure_referral
				   SET status = ?,
				       updated_at = NOW()
				 WHERE id::text = ?
				   AND status = ?
				   AND deleted_at IS NULL
			`, models.EmergencyReferralStatusPorCotizar, refID, models.EmergencyReferralStatusPorAprobarCotizaciones)
			if res.Error != nil {
				return fmt.Errorf("CompleteWithFormData: retroceder remisión: %w", res.Error)
			}
			if res.RowsAffected != 1 {
				return fmt.Errorf("CompleteWithFormData: la remisión ya no está por aprobar cotizaciones")
			}
			res = tx.Model(&models.CaseTask{}).
				Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
				Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
			if res.Error != nil {
				return fmt.Errorf("CompleteWithFormData: cerrar la aprobación de cotizaciones (devuelta): %w", res.Error)
			}
			if res.RowsAffected != 1 {
				return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
			}
			// Devolución automática: crea la tarea anterior (cargar_cotizaciones).
			if err := tx.Create(next).Error; err != nil {
				return fmt.Errorf("CompleteWithFormData: crear la carga de cotizaciones (devolución): %w", err)
			}
			return nil
		}); err != nil {
			return err
		}
		s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineAprobarCotizacionesDevuelta", models.TimelineEventDevolucionEquipoTecnico, models.TimelineTypeDevolucionEquipoTecnico, "Supervisión del Convenio revisó las cotizaciones por medida y devolvió a Cruz Roja las que no cumplen. Las aprobadas quedan fijas; la remisión vuelve a por cotizar solo para recotizar las devueltas. "+resumenDecisionesCotizacion(fd))
		return nil
	}

	// ── Rama APROBAR (camino feliz): pasa directo a seguimiento y crea el marcado de
	// otorgadas de Cruz Roja. Ya no existe el paso "Gestionar territorio" del Enlace
	// Territorial: el rol ot (Operador territorio medidas) solo comenta en la
	// trazabilidad de cada medida. completeGestionarTerritorio se conserva para las
	// tareas viejas que aún existan. ──
	destino := models.EmergencyReferralStatusEnSeguimiento
	role := models.CaseTaskRoleCruzRoja
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeMarcarOtorgadas,
		Description:                models.CaseTaskDescMarcarOtorgadas,
		AssignedRole:               &role,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := decisionesTx(tx); err != nil {
			return err
		}
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, destino, refID, models.EmergencyReferralStatusPorAprobarCotizaciones)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está por aprobar cotizaciones")
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear la tarea siguiente: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la aprobación de cotizaciones: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineAprobarCotizaciones", models.TimelineEventContactoVictima, models.TimelineTypeContactoVictima, "Se aprobaron las cotizaciones de todas las medidas. La remisión pasa a seguimiento y se creó el marcado de medidas otorgadas (Cruz Roja).")
	return nil
}

// decisionCotizacion es la decisión de Supervisión del Convenio sobre una medida.
type decisionCotizacion struct {
	MeasureID string   `json:"measureId"`
	Medida    string   `json:"medida"`
	Valor     *float64 `json:"valor,omitempty"`
	Decision  string   `json:"decision"` // "aprobada" | "devuelta"
	Motivo    string   `json:"motivo,omitempty"`
	// Previa: ya estaba aprobada en una ronda anterior (no se volvió a decidir).
	Previa bool `json:"previa,omitempty"`
}

// prepararDecisionesCotizacion valida las decisiones por medida que manda el
// modal (fd["decisiones"]: { "<measureId>": { "decision": "aprobada|devuelta",
// "motivo": "..." } }) contra las medidas activas cotizadas de la remisión, y
// reescribe fd con resultado, observaciones y la lista "decisiones" para el
// form_data de la tarea. Sin decisiones (cliente antiguo) aplica fd["resultado"]
// a todas las pendientes. Devuelve la función que, dentro de la transacción,
// guarda quote_status / quote_review_comment de cada medida decidida.
func (s *caseTaskService) prepararDecisionesCotizacion(ctx context.Context, refID string, fd map[string]interface{}) (func(tx *gorm.DB) error, error) {
	type medidaRow struct {
		ID          string   `gorm:"column:id"`
		Type        string   `gorm:"column:type"`
		QuotedValue *float64 `gorm:"column:quoted_value"`
		QuoteStatus *string  `gorm:"column:quote_status"`
	}
	var medidas []medidaRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT id::text AS id, type, quoted_value, quote_status
		  FROM salvia.emergency_measure
		 WHERE referral_id::text = ?
		   AND status = ?
		   AND deleted_at IS NULL
		 ORDER BY created_at, id
	`, refID, models.EmergencyMeasureStatusActive).Scan(&medidas).Error; err != nil {
		return nil, fmt.Errorf("CompleteWithFormData: leer las medidas de la remisión: %w", err)
	}

	entrantes := map[string]map[string]interface{}{}
	if raw, ok := fd["decisiones"].(map[string]interface{}); ok {
		for id, v := range raw {
			if m, ok := v.(map[string]interface{}); ok {
				entrantes[strings.TrimSpace(id)] = m
			}
		}
	}
	legacy := len(entrantes) == 0
	resultadoLegacy, _ := fd["resultado"].(string)
	obsLegacy, _ := fd["observaciones"].(string)
	obsLegacy = strings.TrimSpace(obsLegacy)

	lista := []decisionCotizacion{}
	aGuardar := []decisionCotizacion{}
	devueltas := []string{}
	for _, m := range medidas {
		label := models.EmergencyMeasureTypeLabel(m.Type)
		if m.QuoteStatus != nil && *m.QuoteStatus == models.EmergencyMeasureQuoteAprobada {
			lista = append(lista, decisionCotizacion{MeasureID: m.ID, Medida: label, Valor: m.QuotedValue, Decision: models.EmergencyMeasureQuoteAprobada, Previa: true})
			continue
		}
		d := decisionCotizacion{MeasureID: m.ID, Medida: label, Valor: m.QuotedValue}
		if legacy {
			if strings.TrimSpace(resultadoLegacy) == "aprobado" {
				d.Decision = models.EmergencyMeasureQuoteAprobada
			} else {
				d.Decision = models.EmergencyMeasureQuoteDevuelta
				d.Motivo = obsLegacy
			}
		} else {
			e, ok := entrantes[m.ID]
			if !ok {
				return nil, fmt.Errorf("CompleteWithFormData: falta decidir la cotización de %s", label)
			}
			dec, _ := e["decision"].(string)
			motivo, _ := e["motivo"].(string)
			switch strings.TrimSpace(dec) {
			case models.EmergencyMeasureQuoteAprobada:
				d.Decision = models.EmergencyMeasureQuoteAprobada
			case models.EmergencyMeasureQuoteDevuelta:
				d.Decision = models.EmergencyMeasureQuoteDevuelta
				d.Motivo = strings.TrimSpace(motivo)
			default:
				return nil, fmt.Errorf("CompleteWithFormData: falta decidir la cotización de %s", label)
			}
		}
		if d.Decision == models.EmergencyMeasureQuoteDevuelta {
			if d.Motivo == "" {
				return nil, ErrDevolucionSinObservaciones
			}
			devueltas = append(devueltas, label+": "+d.Motivo)
		}
		lista = append(lista, d)
		aGuardar = append(aGuardar, d)
	}

	fd["decisiones"] = lista
	if len(devueltas) > 0 {
		fd["resultado"] = "devuelto"
		fd["observaciones"] = strings.Join(devueltas, "\n")
	} else {
		fd["resultado"] = "aprobado"
		delete(fd, "observaciones")
	}

	return func(tx *gorm.DB) error {
		for _, d := range aGuardar {
			var comentario interface{}
			if d.Motivo != "" {
				comentario = d.Motivo
			}
			if err := tx.Exec(`
				UPDATE salvia.emergency_measure
				   SET quote_status = ?, quote_review_comment = ?, updated_at = NOW()
				 WHERE id::text = ?
			`, d.Decision, comentario, d.MeasureID).Error; err != nil {
				return fmt.Errorf("CompleteWithFormData: guardar la decisión de %s: %w", d.Medida, err)
			}
		}
		return nil
	}, nil
}

// resumenDecisionesCotizacion arma el texto del timeline con las decisiones por medida.
func resumenDecisionesCotizacion(fd map[string]interface{}) string {
	lista, _ := fd["decisiones"].([]decisionCotizacion)
	partes := []string{}
	for _, d := range lista {
		if d.Previa {
			continue
		}
		if d.Decision == models.EmergencyMeasureQuoteDevuelta {
			partes = append(partes, d.Medida+": devuelta ("+d.Motivo+")")
		} else {
			partes = append(partes, d.Medida+": aprobada")
		}
	}
	if len(partes) == 0 {
		return ""
	}
	return "Decisiones: " + strings.Join(partes, "; ") + "."
}

// completeGestionarTerritorio cierra la gestión del Enlace Territorial, deja la
// remisión en seguimiento y crea el marcado de medidas otorgadas (rol cr).
//
// Persistencia de la gestión en campo: el modal "Gestionar medida en territorio"
// (rol en) envía { fechaGestion: "<yyyy-mm-dd>", acciones: "<texto>" } y el UPDATE
// de cierre de abajo escribe ese formData completo en form_data al pasar la tarea
// a Done (misma vía que cargar_cotizaciones). No se validan estos campos en el
// backend: la obligatoriedad se exige en el front. Si fd llega sin ellos (p.ej. el
// click directo histórico), la tarea se cierra igual sin romper ese camino.
func (s *caseTaskService) completeGestionarTerritorio(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	role := models.CaseTaskRoleCruzRoja
	next := &models.CaseTask{
		Category:                   models.CaseTaskCategoryMedidas,
		Type:                       models.CaseTaskTypeMarcarOtorgadas,
		Description:                models.CaseTaskDescMarcarOtorgadas,
		AssignedRole:               &role,
		Status:                     models.CaseTaskStatusToDo,
		CaseID:                     task.CaseID,
		FollowUpID:                 task.FollowUpID,
		EmergencyMeasureReferralID: &refID,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET status = ?,
			       updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, models.EmergencyReferralStatusEnSeguimiento, refID, models.EmergencyReferralStatusAprobadas)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está aprobada")
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: crear el marcado de otorgadas: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar la gestión de territorio: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineGestionarTerritorio", models.TimelineEventContactoVictima, models.TimelineTypeContactoVictima, "El Enlace Territorial registró la gestión de la medida en territorio. La remisión pasa a seguimiento y se creó el marcado de medidas otorgadas (Cruz Roja).")
	return nil
}

// completeMarcarOtorgadas cierra el último paso de la cadena normal: Cruz Roja
// marca las medidas como entregadas. La remisión queda en en_seguimiento (estado
// final de la cadena, no hay un estado "otorgadas"/"cerrada" en el catálogo). No
// crea tarea siguiente. La lógica de cierre se deja COMO ESTÁ (el estado final lo
// definirá el usuario después); SOLO se persiste el formulario.
//
// Persistencia del otorgamiento: el modal "Marcar medidas como otorgadas" (rol cr)
// envía { fechaOtorgamiento: "<yyyy-mm-dd>", comentarios: "<texto>" } y el UPDATE
// de cierre de abajo escribe ese formData completo en form_data al pasar la tarea
// a Done (misma vía que cargar_cotizaciones). No se validan estos campos en el
// backend: la obligatoriedad se exige en el front. Si fd llega sin ellos (p.ej. el
// click directo histórico), la tarea se cierra igual sin romper ese camino.
func (s *caseTaskService) completeMarcarOtorgadas(ctx context.Context, task *models.CaseTask, userID string, formData datatypes.JSON, now time.Time) error {
	if task.Status != models.CaseTaskStatusToDo {
		return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
	}
	if task.EmergencyMeasureReferralID == nil || strings.TrimSpace(*task.EmergencyMeasureReferralID) == "" {
		return fmt.Errorf("CompleteWithFormData: la tarea no tiene remisión")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}
	refID := strings.TrimSpace(*task.EmergencyMeasureReferralID)
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Guarda optimista: la remisión debe seguir en seguimiento (estado final
		// de la cadena). No se cambia su estado porque no hay uno posterior.
		res := tx.Exec(`
			UPDATE salvia.emergency_measure_referral
			   SET updated_at = NOW()
			 WHERE id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, refID, models.EmergencyReferralStatusEnSeguimiento)
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: actualizar remisión: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la remisión ya no está en seguimiento")
		}
		// Marca como entregadas las medidas activas de la remisión.
		if err := tx.Exec(`
			UPDATE salvia.emergency_measure
			   SET status = ?,
			       updated_at = NOW()
			 WHERE referral_id::text = ?
			   AND status = ?
			   AND deleted_at IS NULL
		`, models.EmergencyMeasureStatusEntregada, refID, models.EmergencyMeasureStatusActive).Error; err != nil {
			return fmt.Errorf("CompleteWithFormData: marcar medidas entregadas: %w", err)
		}
		res = tx.Model(&models.CaseTask{}).
			Where("id = ? AND status = ?", task.ID, models.CaseTaskStatusToDo).
			Updates(cierreTareaUpdates(formData, now, userID, task.AssignedUserID))
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: cerrar el marcado de otorgadas: %w", res.Error)
		}
		if res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return nil
	}); err != nil {
		return err
	}
	s.registrarTimelineMedidas(ctx, task, userID, now, "registrarTimelineMarcarOtorgadas", models.TimelineEventEntregaMedidaConfirmada, models.TimelineTypeEntregaMedidaConfirmada, "Cruz Roja registró el otorgamiento de las medidas a la víctima. Fin de la cadena normal de medidas.")
	return nil
}

// cierreTareaUpdates arma el mapa con el que una tarea de medidas pasa a Done.
// Si la tarea no tiene persona y se conoce quién la completó, guarda ese icode
// en assigned_user_id. No incluye assigned_role: el pool sigue viendo la tarea.
// Si ya hay una persona (Intentar contacto, entrevista), no la reemplaza.
func cierreTareaUpdates(formData datatypes.JSON, now time.Time, userID, assignedUserID string) map[string]interface{} {
	updates := map[string]interface{}{
		"form_data":    formData,
		"status":       models.CaseTaskStatusDone,
		"completed_at": now,
	}
	if strings.TrimSpace(assignedUserID) == "" && strings.TrimSpace(userID) != "" {
		updates["assigned_user_id"] = strings.TrimSpace(userID)
	}
	return updates
}

// quitarDevolucionAnterior devuelve el form_data sin la clave devolucionAnterior.
// Evita que el motivo de una devoluci├│n se arrastre a recreaciones posteriores a
// trav├®s de ultimoFormDataPorTipo. Si no hay clave o el JSON no es un objeto,
// devuelve el original.
func quitarDevolucionAnterior(raw datatypes.JSON) datatypes.JSON {
	if len(raw) == 0 {
		return raw
	}
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return raw
	}
	if _, ok := m["devolucionAnterior"]; !ok {
		return raw
	}
	delete(m, "devolucionAnterior")
	out, err := json.Marshal(m)
	if err != nil {
		return raw
	}
	return datatypes.JSON(out)
}

// formDataConDevolucion arma el form_data de la tarea recreada en una devoluci├│n:
// la precarga (prev) m├ís devolucionAnterior = { observaciones, por, rol, fecha }.
// Solo conserva la ├ÜLTIMA devoluci├│n: antes de poner la nueva quita cualquier
// devolucionAnterior que trajera la precarga. rolDevuelve es el rol que devolvi├│.
func (s *caseTaskService) formDataConDevolucion(ctx context.Context, prev datatypes.JSON, observaciones, userID, rolDevuelve string, now time.Time) datatypes.JSON {
	m := map[string]interface{}{}
	if len(prev) > 0 {
		if err := json.Unmarshal(prev, &m); err != nil || m == nil {
			m = map[string]interface{}{}
		}
	}
	delete(m, "devolucionAnterior")
	por := strings.TrimSpace(userID)
	if s.mechanismRepo != nil && por != "" {
		if name, err := s.mechanismRepo.UserFullName(ctx, por); err == nil && strings.TrimSpace(name) != "" {
			por = strings.TrimSpace(name)
		}
	}
	m["devolucionAnterior"] = map[string]interface{}{
		"observaciones": observaciones,
		"por":           por,
		"rol":           rolDevuelve,
		"fecha":         now.Format(time.RFC3339),
	}
	out, err := json.Marshal(m)
	if err != nil {
		return prev
	}
	return datatypes.JSON(out)
}

func (s *caseTaskService) registrarTimelineMedidas(ctx context.Context, task *models.CaseTask, userID string, now time.Time, logName, eventType, timelineType, description string) {
	if s.timelineRepo == nil {
		log.Printf("[%s] WARN: sin repositorio de timeline", logName)
		return
	}
	actorName := strings.TrimSpace(userID)
	if s.mechanismRepo != nil && userID != "" {
		if name, err := s.mechanismRepo.UserFullName(ctx, userID); err == nil && strings.TrimSpace(name) != "" {
			actorName = strings.TrimSpace(name)
		}
	}
	followUp := ""
	if task.FollowUpID != nil {
		followUp = *task.FollowUpID
	}
	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		FollowUpID:  followUp,
		TaskID:      task.ID,
		EventType:   eventType,
		Category:    models.TimelineCategoryMedidas,
		Type:        timelineType,
		Icon:        models.TimelineIconRiesgoInminente,
		Color:       models.TimelineColorRed,
		Description: description,
		EventUserID: userID,
		ActorID:     userID,
		ActorName:   actorName,
		Date:        now,
		CreatedAt:   now,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[%s] WARN: no se pudo crear el evento del caso %s: %v", logName, task.CaseID, err)
	}
}

// ReferralChatMessage es un turno del historial de revisión de una remisión.
type ReferralChatMessage struct {
	Lado      string    `json:"lado"`
	Texto     string    `json:"texto"`
	Resultado string    `json:"resultado,omitempty"`
	Fecha     time.Time `json:"fecha"`
}

// ReferralChat arma el hilo con las revisiones y los ajustes ya cerrados.
func (s *caseTaskService) ReferralChat(ctx context.Context, referralID string) ([]ReferralChatMessage, error) {
	referralID = strings.TrimSpace(referralID)
	if referralID == "" || s.db == nil {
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
		WHERE emergency_measure_referral_id::text = ?
		  AND status = ?
		  AND deleted_at IS NULL
		  AND type IN (?, ?)
		ORDER BY completed_at ASC NULLS LAST, created_at ASC
	`, referralID, models.CaseTaskStatusDone, models.CaseTaskTypeRevisionEquipoTecnico, models.CaseTaskTypeAjustarRemisionDevuelta).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("ReferralChat: %w", err)
	}
	out := make([]ReferralChatMessage, 0, len(rows))
	for _, row := range rows {
		msg, ok := mensajeDeTarea(row.Type, row.FormData, row.CompletedAt)
		if ok {
			out = append(out, msg)
		}
	}
	return out, nil
}

func mensajeDeTarea(taskType string, raw datatypes.JSON, completedAt *time.Time) (ReferralChatMessage, bool) {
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
	switch taskType {
	case models.CaseTaskTypeRevisionEquipoTecnico:
		texto, _ := fd["concepto"].(string)
		texto = strings.TrimSpace(texto)
		if texto == "" {
			return ReferralChatMessage{}, false
		}
		resultado, _ := fd["resultado"].(string)
		return ReferralChatMessage{Lado: "equipo", Texto: texto, Resultado: strings.TrimSpace(resultado), Fecha: fecha}, true
	case models.CaseTaskTypeAjustarRemisionDevuelta:
		if descartar, _ := fd["descartar"].(bool); descartar {
			return ReferralChatMessage{}, false
		}
		texto, _ := fd["ajuste"].(string)
		texto = strings.TrimSpace(texto)
		if texto == "" {
			return ReferralChatMessage{}, false
		}
		return ReferralChatMessage{Lado: "agente", Texto: texto, Fecha: fecha}, true
	default:
		return ReferralChatMessage{}, false
	}
}

// CompleteWithFormData completa una CaseTask de tipo gestion_llamada,
// proyectar_oficio, comite_caso o Corregir oficio. Persiste el JSON del
// formulario y ejecuta los efectos de lado propios de cada tipo.
//
// Para proyectar_oficio: guarda form_data en la tarea y delega en
// EntityLetterService.PerformAction("proyectar") que actualiza el oficio
// y marca la tarea Done a través de completarCaseTask().
//
// Para Corregir oficio: delega en PerformAction("corregir") que transiciona
// el entity_letter (en_correccion → para_revisar) y marca la tarea Done.
//
// Para gestion_llamada y comite_caso: marca la tarea Done + guarda form_data
// primero; los efectos de lado son best-effort (se loguean pero no abortan).
func (s *caseTaskService) CompleteWithFormData(ctx context.Context, id string, userId string, formData datatypes.JSON) (*models.CaseTask, error) {
	// ── 1. Cargar la tarea ────────────────────────────────────────────────────
	task, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCaseTaskNotFound
		}
		return nil, fmt.Errorf("CompleteWithFormData: cargar tarea: %w", err)
	}

	// ── 2. Parsear formData ───────────────────────────────────────────────────
	var fd map[string]interface{}
	if err := json.Unmarshal(formData, &fd); err != nil {
		return nil, fmt.Errorf("CompleteWithFormData: formData inválido: %w", err)
	}

	now := time.Now()

	// ── 3. Lógica por tipo ────────────────────────────────────────────────────
	switch task.Type {

	case "proyectar_oficio":
		// Guardar form_data antes de llamar a PerformAction (sin cambiar status aún
		// — PerformAction llamará completarCaseTask() que lo marcará Done).
		if err := s.repo.UpdateFields(ctx, id, map[string]interface{}{
			"form_data": formData,
		}); err != nil {
			return nil, fmt.Errorf("CompleteWithFormData: guardar form_data: %w", err)
		}

		if task.EntityLetterID == nil {
			return nil, fmt.Errorf("CompleteWithFormData: proyectar_oficio sin entity_letter_id")
		}

		input := s.buildProyectarInput(userId, fd)
		input.TaskDescription = &task.Description
		if _, err := s.entityLetterSvc.PerformAction(ctx, *task.EntityLetterID, input); err != nil {
			return nil, fmt.Errorf("CompleteWithFormData: proyectar oficio: %w", err)
		}

	case "Corregir oficio":
		// Sin form_data relevante: delega directamente en PerformAction("corregir")
		// que transiciona el entity_letter (en_correccion → para_revisar) y llama
		// completarCaseTask() [fire-and-forget] para marcar esta tarea Done.
		if task.EntityLetterID == nil {
			return nil, fmt.Errorf("CompleteWithFormData: Corregir oficio sin entity_letter_id")
		}

		input := ActionInput{Action: "corregir", UserID: userId, TaskDescription: &task.Description}
		if _, err := s.entityLetterSvc.PerformAction(ctx, *task.EntityLetterID, input); err != nil {
			return nil, fmt.Errorf("CompleteWithFormData: corregir oficio: %w", err)
		}

	case "gestion_llamada":
		if err := s.repo.UpdateFields(ctx, id, map[string]interface{}{
			"form_data":    formData,
			"status":       models.CaseTaskStatusDone,
			"completed_at": now,
		}); err != nil {
			return nil, fmt.Errorf("CompleteWithFormData: marcar Done: %w", err)
		}
		go s.sideEffectsGestionLlamada(context.Background(), task, fd, userId, now)

	case "comite_caso":
		// FIABILIDAD (decisión "mecanismo_articulador"): enrutar el caso al
		// mecanismo articulador es una acción crítica ("enviar al mecanismo"). Si
		// se hiciera dentro de la goroutine fire-and-forget de
		// sideEffectsComiteCaso y el Create fallara (p. ej. usuario mc inválido o
		// fuera de la geografía), el usuario vería "tarea completada" pero el caso
		// NO quedaría enrutado. Por eso, cuando el comité marca
		// "mecanismo_articulador", creamos el CaseArticulatingMechanism de forma
		// SÍNCRONA ANTES de marcar la tarea Done: si falla, devolvemos el error al
		// controller (que lo propaga al modal) y la tarea queda intacta. El resto
		// de efectos (enlace, oficio, recomendaciones, timeline genérico) siguen
		// siendo best-effort en la goroutine, y sideEffectsComiteCaso ya no vuelve
		// a crear el mecanismo (evitamos duplicar el registro y su timeline).
		// BUG-2: con o sin barrera, "Activar Enlace" exige un enlace destino. Si el
		// departamento del caso no tiene enlace, el error lo nombra para que lo creen.
		// Va antes del mecanismo para no dejar nada creado si falla.
		if comiteDecisiones(fd)["activar_enlace"] {
			if err := s.validarEnlaceComite(ctx, task.CaseID, fd); err != nil {
				return nil, err
			}
		}

		var comiteMecanismoID string
		if comiteDecisiones(fd)["mecanismo_articulador"] {
			mech, err := s.createMecanismoFromComite(ctx, task, fd, userId)
			if err != nil {
				return nil, err
			}
			if mech != nil {
				comiteMecanismoID = mech.ID
			}
		}

		// "Activar Enlace" sobre una tarea SIN barrera (p. ej. la creada con el
		// botón "Remitir a mesa técnica"): valida y crea de forma SÍNCRONA la
		// articulacion_territorial del enlace antes de marcar Done, para que un
		// error llegue al modal. Con barrera en la tarea no se toca el flujo actual
		// (best-effort en sideEffectsComiteCaso).
		if comiteDecisiones(fd)["activar_enlace"] && (task.BarrierID == nil || *task.BarrierID == "") {
			if err := s.activarEnlaceSinBarreraTarea(ctx, task, fd); err != nil {
				return nil, err
			}
		}

		// La tarea comite_caso nace en el pool del Equipo Técnico (assigned_user_id
		// vacío). Al completarla, el integrante 'te' que la gestionó la "reclama":
		// se registra su icode en assigned_user_id para dejar constancia de quién la
		// resolvió (se muestra luego como "Completado por").
		// El modal del comité no reenvía la perspectiva. Sin esta copia, el
		// reemplazo de form_data la borra y el detalle de la tarea la pierde.
		formData = preservePerspectivaProfesional(task.FormData, formData)
		comiteUpdates := map[string]interface{}{
			"form_data":    formData,
			"status":       models.CaseTaskStatusDone,
			"completed_at": now,
		}
		if userId != "" {
			comiteUpdates["assigned_user_id"] = userId
		}
		if err := s.repo.UpdateFields(ctx, id, comiteUpdates); err != nil {
			return nil, fmt.Errorf("CompleteWithFormData: marcar Done: %w", err)
		}
		// Vínculo exacto comité → mecanismo (lectura "mesa técnica → derivados").
		s.mergeComiteDerivados(ctx, id, map[string]string{"mecanismoId": comiteMecanismoID})
		go s.sideEffectsComiteCaso(context.Background(), task, fd, userId, now)

	case "justificar_remision":
		if err := s.repo.UpdateFields(ctx, id, map[string]interface{}{
			"form_data":    formData,
			"status":       models.CaseTaskStatusDone,
			"completed_at": now,
		}); err != nil {
			return nil, fmt.Errorf("CompleteWithFormData: marcar Done: %w", err)
		}
		go s.sideEffectsJustificarRemision(context.Background(), task, userId, now)

	case "solicitud_entidad":
		if err := s.completeSolicitudEntidad(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeAprobarSolicitudEntidad:
		if err := s.completeAprobarSolicitudEntidad(ctx, task, userId, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeAjustarSolicitudEntidad:
		if err := s.completeAjustarSolicitudEntidad(ctx, task, userId, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeRemitirSolicitudEntidad:
		if err := s.completeRemitirSolicitudEntidad(ctx, task, userId, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeDecidirViaRiesgoInminente:
		if err := s.completeDecidirVia(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeEscalarCruzRoja:
		if err := s.completeEscalarCruzRoja(ctx, task, userId, formData, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeEntregarMedidaInmediata:
		if err := s.completeEntregarMedidaInmediata(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeConfirmarLugarSeguro:
		if err := s.completeConfirmarLugarSeguro(ctx, task, userId, formData, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeRevisionEquipoTecnico:
		if err := s.completeRevisionEquipoTecnico(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeIntentarContacto3x3:
		if err := s.completeIntentarContacto3x3(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeAsignarAgenteMedidas:
		if err := s.completeAsignarAgenteMedidas(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeAjustarRemisionDevuelta:
		if err := s.completeAjustarRemision(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeEntrevistaCaracterizacion:
		if err := s.completeEntrevistaCaracterizacion(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeRevisarCaracterizacion:
		if err := s.completeRevisarCaracterizacion(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeRevisarTrazabilidad:
		if err := s.completeRevisarTrazabilidad(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeCargarCotizaciones:
		if err := s.completeCargarCotizaciones(ctx, task, userId, formData, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeAprobarCotizaciones:
		if err := s.completeAprobarCotizaciones(ctx, task, userId, formData, fd, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeGestionarTerritorio:
		if err := s.completeGestionarTerritorio(ctx, task, userId, formData, now); err != nil {
			return nil, err
		}

	case models.CaseTaskTypeMarcarOtorgadas:
		if err := s.completeMarcarOtorgadas(ctx, task, userId, formData, now); err != nil {
			return nil, err
		}

	case "respuesta_entidad":
		estado, _ := fd["estadoInstitucional"].(string)
		estado = strings.TrimSpace(estado)
		if estado != "iniciado" && estado != "en_proceso" && estado != "concluido" {
			return nil, fmt.Errorf("CompleteWithFormData: estado institucional inválido")
		}
		if err := s.repo.UpdateFields(ctx, id, map[string]interface{}{
			"form_data":    formData,
			"status":       models.CaseTaskStatusDone,
			"completed_at": now,
		}); err != nil {
			return nil, fmt.Errorf("CompleteWithFormData: marcar Done: %w", err)
		}
		label, _ := fd["label"].(string)
		label = strings.TrimSpace(label)
		if label == "" {
			label = "obligación institucional"
		}
		estadoTxt := map[string]string{
			"iniciado":   "Iniciado",
			"en_proceso": "En proceso",
			"concluido":  "Concluido",
		}[estado]
		s.createEntidadTimelineEvent(ctx, task, userId, now,
			models.TimelineEventRespuestaEntidad,
			models.TimelineTypeRespuestaEntidad,
			models.TimelineIconRespuestaEntidad,
			models.TimelineColorGreen,
			fmt.Sprintf("Respuesta sobre: %s (%s)", label, estadoTxt),
		)

	default:
		return nil, fmt.Errorf("CompleteWithFormData: tipo de tarea no soportado: %s", task.Type)
	}

	// ── 4. Barrier OPEN → En Gestion (fire-and-forget, aplica a cualquier tipo) ──
	if task.BarrierID != nil && *task.BarrierID != "" {
		go s.actualizarBarreraEnGestion(context.Background(), *task.BarrierID, id)
	}

	// ── 5. Retornar tarea actualizada ─────────────────────────────────────────
	return s.repo.FindByID(ctx, id)
}

type solicitudItem struct {
	ObligationID string
	Label        string
	Descripcion  string
}

func parseSolicitudes(fd map[string]interface{}) ([]solicitudItem, error) {
	raw, ok := fd["solicitudes"]
	if !ok {
		return nil, fmt.Errorf("CompleteWithFormData: solicitudes requeridas")
	}
	arr, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("CompleteWithFormData: solicitudes debe ser un arreglo")
	}
	if len(arr) < 1 {
		return nil, fmt.Errorf("CompleteWithFormData: selecciona al menos un ítem del checklist")
	}
	out := make([]solicitudItem, 0, len(arr))
	for i, item := range arr {
		m, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("CompleteWithFormData: solicitud #%d inválida", i+1)
		}
		id, _ := m["obligationId"].(string)
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("CompleteWithFormData: solicitud #%d sin obligationId", i+1)
		}
		desc, _ := m["descripcion"].(string)
		if strings.TrimSpace(desc) == "" {
			return nil, fmt.Errorf("CompleteWithFormData: la descripción es obligatoria en cada ítem seleccionado")
		}
		label, _ := m["label"].(string)
		out = append(out, solicitudItem{
			ObligationID: strings.TrimSpace(id),
			Label:        strings.TrimSpace(label),
			Descripcion:  strings.TrimSpace(desc),
		})
	}
	return out, nil
}

// taskHasSolicitudChecklist distingue una tarea de Mi Salvia (trae la clave
// checklist, aunque esté vacía) de una tarea vieja sin ese campo.
func taskHasSolicitudChecklist(raw datatypes.JSON) bool {
	if len(raw) == 0 {
		return false
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false
	}
	checklist, ok := payload["checklist"]
	return ok && string(checklist) != "null"
}

// obligacionesParaSolicitud arma las filas que se asignan a la entidad al
// confirmar la solicitud. Una obligación de catálogo que ya existe no se
// duplica. "otra" siempre crea una fila con texto libre.
func obligacionesParaSolicitud(entityCaseID, actorID string, followUpID *string, solicitudes []solicitudItem, yaExisten map[string]bool) []models.EntityCaseObligation {
	if yaExisten == nil {
		yaExisten = map[string]bool{}
	}
	out := make([]models.EntityCaseObligation, 0)
	for _, sol := range solicitudes {
		if sol.ObligationID == "otra" {
			label := strings.TrimSpace(sol.Label)
			if label == "" {
				label = "Otra"
			}
			out = append(out, models.EntityCaseObligation{
				EntityCaseID: entityCaseID,
				Status:       models.EntityCaseObligationStatusPendiente,
				FollowUpID:   followUpID,
				CreatedByID:  actorID,
				CustomLabel:  &label,
			})
			continue
		}
		if yaExisten[sol.ObligationID] {
			continue
		}
		id := sol.ObligationID
		out = append(out, models.EntityCaseObligation{
			EntityCaseID:       entityCaseID,
			EntityObligationID: &id,
			Status:             models.EntityCaseObligationStatusPendiente,
			FollowUpID:         followUpID,
			CreatedByID:        actorID,
		})
		yaExisten[id] = true
	}
	return out
}

func (s *caseTaskService) findUsersByEntityBranchID(ctx context.Context, branchID int64) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Raw(`
		SELECT general_user_i_code
		FROM security.general_user
		WHERE entity_branch_id = ?
		ORDER BY general_user_id ASC
	`, branchID).Scan(&ids).Error
	return ids, err
}

// completeSolicitudEntidad valida el checklist, resuelve el único usuario de
// la sede y, en la misma transacción, marca la tarea Done y crea una
// respuesta_entidad por ítem seleccionado.
func (s *caseTaskService) completeSolicitudEntidad(ctx context.Context, task *models.CaseTask, userId string, formData datatypes.JSON, fd map[string]interface{}, now time.Time) error {
	if task.EntityCaseID == nil || *task.EntityCaseID == "" {
		return fmt.Errorf("CompleteWithFormData: solicitud_entidad sin entity_case_id")
	}
	solicitudes, err := parseSolicitudes(fd)
	if err != nil {
		return err
	}
	if solicitudRequiereAprobacion(task.FormData) {
		if task.Status != models.CaseTaskStatusToDo {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}
		return s.enviarSolicitudAAprobacion(ctx, task, userId, fd, solicitudes, now)
	}
	return s.remitirSolicitudEntidad(ctx, task, userId, formData, fd, solicitudes, now, false)
}

// remitirSolicitudEntidad crea las obligaciones pendientes y una
// respuesta_entidad por ítem. soloSiPendiente exige que la tarea siga en ToDo,
// para el cierre de la remisión ya aprobada.
func (s *caseTaskService) remitirSolicitudEntidad(ctx context.Context, task *models.CaseTask, userId string, formData datatypes.JSON, fd map[string]interface{}, solicitudes []solicitudItem, now time.Time, soloSiPendiente bool) error {
	if task.EntityCaseID == nil || *task.EntityCaseID == "" {
		return fmt.Errorf("CompleteWithFormData: solicitud_entidad sin entity_case_id")
	}
	if s.db == nil {
		return fmt.Errorf("CompleteWithFormData: sin base de datos")
	}

	var branchID int64
	if err := s.db.WithContext(ctx).Raw(
		`SELECT entity_branch_id FROM salvia.entity_case WHERE id = ? AND deleted_at IS NULL`,
		*task.EntityCaseID,
	).Scan(&branchID).Error; err != nil {
		return fmt.Errorf("CompleteWithFormData: cargar entity_case: %w", err)
	}
	if branchID == 0 {
		return fmt.Errorf("CompleteWithFormData: entity_case no encontrado")
	}

	users, err := s.findUsersByEntityBranchID(ctx, branchID)
	if err != nil {
		return fmt.Errorf("CompleteWithFormData: buscar usuario de entidad: %w", err)
	}
	if len(users) == 0 {
		return ErrEntityUserNotFound
	}
	if len(users) > 1 {
		return ErrEntityUserNotUnique
	}
	assignedTo := users[0]

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Model(&models.CaseTask{}).Where("id = ?", task.ID)
		if soloSiPendiente {
			q = q.Where("status = ?", models.CaseTaskStatusToDo)
		}
		res := q.Updates(map[string]interface{}{
			"form_data":    formData,
			"status":       models.CaseTaskStatusDone,
			"completed_at": now,
		})
		if res.Error != nil {
			return fmt.Errorf("CompleteWithFormData: marcar Done: %w", res.Error)
		}
		if soloSiPendiente && res.RowsAffected != 1 {
			return fmt.Errorf("CompleteWithFormData: la tarea ya no está pendiente")
		}

		// Checklist presente: las pendientes venían del formulario y todavía
		// no están asignadas. Se crean aquí, antes de las tareas de respuesta.
		// Sin checklist (psicosocial, registro o tareas viejas) no se insertan.
		if taskHasSolicitudChecklist(task.FormData) {
			var ids []string
			if err := tx.Model(&models.EntityCaseObligation{}).
				Where("entity_case_id = ? AND entity_obligation_id IS NOT NULL", *task.EntityCaseID).
				Pluck("entity_obligation_id", &ids).Error; err != nil {
				return fmt.Errorf("CompleteWithFormData: leer obligaciones existentes: %w", err)
			}
			ya := make(map[string]bool, len(ids))
			for _, id := range ids {
				ya[id] = true
			}
			for _, eco := range obligacionesParaSolicitud(*task.EntityCaseID, userId, task.FollowUpID, solicitudes, ya) {
				row := eco
				if err := tx.Create(&row).Error; err != nil {
					return fmt.Errorf("CompleteWithFormData: crear obligación institucional: %w", err)
				}
			}
		}

		for _, sol := range solicitudes {
			childFD, err := json.Marshal(map[string]interface{}{
				"solicitudTaskId":      task.ID,
				"obligationId":         sol.ObligationID,
				"label":                sol.Label,
				"descripcionSolicitud": sol.Descripcion,
			})
			if err != nil {
				return fmt.Errorf("CompleteWithFormData: serializar form_data respuesta: %w", err)
			}
			desc := sol.Label
			if desc == "" {
				desc = "Responder solicitud de la entidad"
			} else {
				desc = "Responder solicitud: " + desc
			}
			child := &models.CaseTask{
				Category:       "Entidades",
				Type:           "respuesta_entidad",
				Description:    desc,
				AssignedUserID: assignedTo,
				Status:         models.CaseTaskStatusToDo,
				FormData:       datatypes.JSON(childFD),
				CaseID:         task.CaseID,
				FollowUpID:     task.FollowUpID,
				EntityCaseID:   task.EntityCaseID,
			}
			if err := tx.Create(child).Error; err != nil {
				return fmt.Errorf("CompleteWithFormData: crear respuesta_entidad: %w", err)
			}
		}
		return nil
	}); err != nil {
		return err
	}

	entityName, _ := fd["entityName"].(string)
	entityName = strings.TrimSpace(entityName)
	desc := "Solicitudes enviadas a la entidad"
	if entityName != "" {
		desc = "Solicitudes enviadas a " + entityName
	}
	n := len(solicitudes)
	if n == 1 {
		desc += " (1 ítem)"
	} else {
		desc += fmt.Sprintf(" (%d ítems)", n)
	}
	s.createEntidadTimelineEvent(ctx, task, userId, now,
		models.TimelineEventSolicitudEntidad,
		models.TimelineTypeSolicitudEntidad,
		models.TimelineIconSolicitudEntidad,
		models.TimelineColorPurple,
		desc,
	)
	return nil
}

func (s *caseTaskService) createEntidadTimelineEvent(ctx context.Context, task *models.CaseTask, userId string, now time.Time, eventType, typeLabel, icon, color, description string) {
	followUpID := ""
	if task.FollowUpID != nil {
		followUpID = *task.FollowUpID
	}
	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		Category:    models.TimelineCategoryEntidades,
		Type:        typeLabel,
		EventType:   eventType,
		Icon:        icon,
		Color:       color,
		Date:        now,
		EventUserID: userId,
		TaskID:      task.ID,
		FollowUpID:  followUpID,
		Description: description,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[CaseTaskService] WARN: no se pudo crear timeline event entidad para case %s task %s: %v", task.CaseID, task.ID, err)
	}
}

// CreateGestionPropia crea una CaseTask ya completada para una gestión que el
// Enlace Territorial registra por iniciativa propia sobre una barrera — a
// diferencia de Complete/CompleteWithFormData, no existe una CaseTask "ToDo"
// previa: se crea y se completa en un solo paso.
//
//  1. Verifica que la barrera exista y pertenezca a enlaceDepartmentID.
//  2. Crea la CaseTask con status=Done directo (category=Barreras, type=gestion_propia).
//  3. Crea un CaseTimelineEvent (fire-and-forget).
//  4. Si la barrera estaba OPEN, la transiciona a "En Gestion" (fire-and-forget,
//     mismo mecanismo que actualizarBarreraEnGestion).
func (s *caseTaskService) CreateGestionPropia(ctx context.Context, caseID, barrierID, tipo, descripcion, userID, enlaceDepartmentID string) (*models.CaseTask, error) {
	// ── 1. Verificar barrera y departamento ──────────────────────────────────
	barrier, err := s.barrierRepo.FindByID(ctx, barrierID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBarrierNotFound
		}
		return nil, fmt.Errorf("CreateGestionPropia: leer barrera: %w", err)
	}
	if barrier.DepartmentID != enlaceDepartmentID {
		return nil, ErrBarrierDepartmentMismatch
	}

	// ── 2. Crear la CaseTask ya completada ───────────────────────────────────
	now := time.Now()
	formData, err := json.Marshal(map[string]string{"subtipo": tipo})
	if err != nil {
		return nil, fmt.Errorf("CreateGestionPropia: serializar formData: %w", err)
	}

	newTask := &models.CaseTask{
		Category:       "Barreras",
		Type:           "gestion_propia",
		Description:    descripcion,
		Status:         models.CaseTaskStatusDone,
		CompletedAt:    &now,
		AssignedUserID: userID,
		CaseID:         caseID,
		BarrierID:      &barrierID,
		FormData:       datatypes.JSON(formData),
	}
	if err := s.repo.Create(ctx, newTask); err != nil {
		return nil, fmt.Errorf("CreateGestionPropia: crear case_task: %w", err)
	}

	// ── 3. Timeline event (fire-and-forget) ──────────────────────────────────
	event := &models.CaseTimelineEvent{
		CaseID:      caseID,
		Category:    models.TimelineCategoryBarreras,
		Type:        models.TimelineTypeGestionPropia,
		EventType:   models.TimelineEventGestionPropia,
		Icon:        models.TimelineIconGestionPropia,
		Color:       models.TimelineColorOrange,
		Date:        now,
		EventUserID: userID,
		BarrierID:   barrierID,
		TaskID:      newTask.ID,
		Description: "Enlace territorial registró una gestión por iniciativa propia (" + tipo + "): " + descripcion,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[CaseTaskService.CreateGestionPropia] WARN: no se pudo crear timeline event para case %s: %v", caseID, err)
	}

	// ── 4. Barrier OPEN → En Gestion (fire-and-forget) ───────────────────────
	go s.actualizarBarreraEnGestion(context.Background(), barrierID, newTask.ID)

	return newTask, nil
}

type articulacionFormPayload struct {
	FechaContacto       string `json:"fechaContacto"`
	Compromiso          string `json:"compromiso"`
	RequiereSeguimiento *bool  `json:"requiereSeguimiento"`
	FechaSeguimiento    string `json:"fechaSeguimiento"`
	SugerenciasRemision string `json:"sugerenciasRemision"`
	EntityBranchID      *int64 `json:"entityBranchId"`
}

func parseArticulacionForm(formData datatypes.JSON) (*articulacionFormPayload, error) {
	var fd articulacionFormPayload
	if err := json.Unmarshal(formData, &fd); err != nil {
		return nil, ErrArticulacionInvalid
	}
	fd.FechaContacto = strings.TrimSpace(fd.FechaContacto)
	fd.Compromiso = strings.TrimSpace(fd.Compromiso)
	fd.FechaSeguimiento = strings.TrimSpace(fd.FechaSeguimiento)
	fd.SugerenciasRemision = strings.TrimSpace(fd.SugerenciasRemision)
	if fd.FechaContacto == "" || fd.Compromiso == "" || fd.RequiereSeguimiento == nil {
		return nil, ErrArticulacionInvalid
	}
	if *fd.RequiereSeguimiento && fd.FechaSeguimiento == "" {
		return nil, ErrArticulacionInvalid
	}
	return &fd, nil
}

func barrierAssignedToUser(barrier *models.BarrierV2, userID string) bool {
	return barrier.UserTerritoryLinkID != nil && *barrier.UserTerritoryLinkID == userID
}

// SaveArticulacionTerritorial completa una ToDo existente o crea+completa
// articulacion_territorial. Si hay seguimiento, crea ToDo compromiso_con_enlace.
func (s *caseTaskService) SaveArticulacionTerritorial(ctx context.Context, userID, enlaceDepartmentID, barrierID, taskID string, formData datatypes.JSON) (*models.CaseTask, error) {
	fd, err := parseArticulacionForm(formData)
	if err != nil {
		return nil, err
	}

	// Solicitud de mesa técnica SIN barrera: se gestiona sobre la propia tarea.
	if strings.TrimSpace(barrierID) == "" {
		return s.saveArticulacionSinBarrera(ctx, userID, taskID, fd)
	}

	barrier, err := s.barrierRepo.FindByID(ctx, barrierID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBarrierNotFound
		}
		return nil, fmt.Errorf("SaveArticulacionTerritorial: leer barrera: %w", err)
	}
	// Autorización: la barrera debe estar asignada al enlace (user_territory_link_id)
	// o pertenecer a su departamento asignado.
	if !barrierAssignedToUser(barrier, userID) && barrier.DepartmentID != enlaceDepartmentID {
		return nil, ErrBarrierDepartmentMismatch
	}

	now := time.Now()

	// El campo entidad no se toma del cliente: siempre se fija con la entidad real
	// de la barrera (solo lectura, no editable ni por API).
	fd.EntityBranchID = barrier.EntityBranchID

	// Múltiples gestiones sin sobreescribir: CADA gestión crea un nuevo registro
	// Done (un compromiso adquirido). No se completa una tarea existente — así el
	// enlace puede registrar cuantas gestiones necesite sobre la misma barrera.
	// Si venía un taskId de una ToDo abierta (la que creó el comité), esa ToDo se
	// cierra la primera vez para que no quede pendiente; las siguientes gestiones
	// simplemente agregan nuevos registros.
	if tid := strings.TrimSpace(taskID); tid != "" {
		if existing, ferr := s.repo.FindByID(ctx, tid); ferr == nil &&
			existing.Type == models.CaseTaskTypeArticulacionTerritorial &&
			existing.Status == models.CaseTaskStatusToDo &&
			existing.BarrierID != nil && *existing.BarrierID == barrierID {
			// Cierra la ToDo inicial sin abortar si falla.
			if err := s.repo.UpdateFields(ctx, existing.ID, map[string]interface{}{
				"status":       models.CaseTaskStatusDone,
				"completed_at": now,
			}); err != nil {
				log.Printf("[CaseTaskService.SaveArticulacionTerritorial] WARN: no se pudo cerrar ToDo inicial %s: %v", existing.ID, err)
			}
		}
	}

	// Reserializar formData con la entidad forzada de la barrera.
	formDataFixed, mErr := json.Marshal(fd)
	if mErr != nil {
		formDataFixed = formData // fallback: usa el original
	}

	newTask := &models.CaseTask{
		Category:       "Barreras",
		Type:           models.CaseTaskTypeArticulacionTerritorial,
		Description:    "Gestión propia",
		Result:         &fd.Compromiso,
		Status:         models.CaseTaskStatusDone,
		CompletedAt:    &now,
		AssignedUserID: userID,
		CaseID:         barrier.CaseID,
		BarrierID:      &barrierID,
		FormData:       datatypes.JSON(formDataFixed),
	}
	if err := s.repo.Create(ctx, newTask); err != nil {
		return nil, fmt.Errorf("SaveArticulacionTerritorial: crear tarea: %w", err)
	}
	task := newTask

	if *fd.RequiereSeguimiento {
		seguimientoData, err := json.Marshal(map[string]interface{}{
			"fechaSeguimiento":   fd.FechaSeguimiento,
			"articulacionTaskId": task.ID,
		})
		if err != nil {
			return nil, fmt.Errorf("SaveArticulacionTerritorial: serializar seguimiento: %w", err)
		}
		follow := &models.CaseTask{
			Category:       "Barreras",
			Type:           models.CaseTaskTypeCompromisoConEnlace,
			Description:    "Seguimiento al compromiso adquirido",
			Status:         models.CaseTaskStatusToDo,
			AssignedUserID: userID,
			CaseID:         barrier.CaseID,
			BarrierID:      &barrierID,
			FormData:       datatypes.JSON(seguimientoData),
		}
		if err := s.repo.Create(ctx, follow); err != nil {
			log.Printf("[CaseTaskService.SaveArticulacionTerritorial] WARN: no se pudo crear compromiso_con_enlace: %v", err)
		}
	}

	event := &models.CaseTimelineEvent{
		CaseID:      barrier.CaseID,
		Category:    models.TimelineCategoryBarreras,
		Type:        models.TimelineTypeArticulacionTerritorial,
		EventType:   models.TimelineEventArticulacionTerritorial,
		Icon:        models.TimelineIconGestionPropia,
		Color:       models.TimelineColorPurple,
		Date:        now,
		EventUserID: userID,
		ActorName:   s.nombreUsuarioEnlace(ctx, userID),
		BarrierID:   barrierID,
		TaskID:      task.ID,
		Description: descripcionGestionEnlace(fd),
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[CaseTaskService.SaveArticulacionTerritorial] WARN: timeline: %v", err)
	}

	go s.actualizarBarreraEnGestion(context.Background(), barrierID, task.ID)

	return task, nil
}

// saveArticulacionSinBarrera completa la articulacion_territorial ToDo creada por
// el comité (Activar Enlace sin barrera). A diferencia del flujo con barrera, la
// respuesta NO va a barrier_v2: se guarda en la propia tarea (form_data + result,
// conservando la referencia al comité de origen) y en el timeline del caso.
// Autorización: solo el enlace asignado a la tarea (AssignedUserID).
func (s *caseTaskService) saveArticulacionSinBarrera(ctx context.Context, userID, taskID string, fd *articulacionFormPayload) (*models.CaseTask, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, ErrArticulacionInvalid
	}
	task, err := s.repo.FindByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCaseTaskNotFound
		}
		return nil, fmt.Errorf("SaveArticulacionTerritorial: cargar tarea: %w", err)
	}
	if task.Type != models.CaseTaskTypeArticulacionTerritorial ||
		task.Status != models.CaseTaskStatusToDo ||
		(task.BarrierID != nil && *task.BarrierID != "") {
		return nil, ErrArticulacionTaskMismatch
	}
	if task.AssignedUserID != userID {
		return nil, ErrArticulacionNotAssigned
	}

	// Sin barrera no hay entidad que forzar: no se acepta la del cliente.
	fd.EntityBranchID = nil

	// Conserva lo que dejó el comité (origen y solicitud) junto a la respuesta.
	merged := map[string]interface{}{}
	if len(task.FormData) > 0 {
		_ = json.Unmarshal(task.FormData, &merged)
	}
	merged["fechaContacto"] = fd.FechaContacto
	merged["compromiso"] = fd.Compromiso
	merged["requiereSeguimiento"] = *fd.RequiereSeguimiento
	merged["fechaSeguimiento"] = fd.FechaSeguimiento
	merged["sugerenciasRemision"] = fd.SugerenciasRemision
	formFixed, err := json.Marshal(merged)
	if err != nil {
		return nil, fmt.Errorf("SaveArticulacionTerritorial: serializar formData: %w", err)
	}

	now := time.Now()
	if err := s.repo.UpdateFields(ctx, task.ID, map[string]interface{}{
		"status":       models.CaseTaskStatusDone,
		"completed_at": now,
		"result":       fd.Compromiso,
		"form_data":    datatypes.JSON(formFixed),
	}); err != nil {
		return nil, fmt.Errorf("SaveArticulacionTerritorial: completar tarea: %w", err)
	}

	if *fd.RequiereSeguimiento {
		seguimientoData, mErr := json.Marshal(map[string]interface{}{
			"fechaSeguimiento":   fd.FechaSeguimiento,
			"articulacionTaskId": task.ID,
		})
		if mErr == nil {
			follow := &models.CaseTask{
				Category:       "Barreras",
				Type:           models.CaseTaskTypeCompromisoConEnlace,
				Description:    "Seguimiento al compromiso adquirido",
				Status:         models.CaseTaskStatusToDo,
				AssignedUserID: userID,
				CaseID:         task.CaseID,
				FormData:       datatypes.JSON(seguimientoData),
			}
			if err := s.repo.Create(ctx, follow); err != nil {
				log.Printf("[CaseTaskService.SaveArticulacionTerritorial] WARN: no se pudo crear compromiso_con_enlace (sin barrera): %v", err)
			}
		}
	}

	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		Category:    models.TimelineCategoryBarreras,
		Type:        models.TimelineTypeArticulacionTerritorial,
		EventType:   models.TimelineEventArticulacionTerritorial,
		Icon:        models.TimelineIconGestionPropia,
		Color:       models.TimelineColorPurple,
		Date:        now,
		EventUserID: userID,
		ActorName:   s.nombreUsuarioEnlace(ctx, userID),
		TaskID:      task.ID,
		Description: descripcionGestionEnlace(fd),
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[CaseTaskService.SaveArticulacionTerritorial] WARN: timeline (sin barrera): %v", err)
	}

	task.Status = models.CaseTaskStatusDone
	task.CompletedAt = &now
	task.Result = &fd.Compromiso
	task.FormData = datatypes.JSON(formFixed)
	return task, nil
}

type gestionMecanismoForm struct {
	AbordadoEnSesion      string `json:"abordadoEnSesion"`
	AbordadoEnSesionTexto string `json:"abordadoEnSesionTexto"`
	FechaSesion           string `json:"fechaSesion"`
	Compromisos           string `json:"compromisos"`
	FechaProxima          string `json:"fechaProxima"`
	DetalleProxima        string `json:"detalleProxima"`
	ReporteGestion        string `json:"reporteGestion"`
	RemisionResponsables  string `json:"remisionResponsables"`
	AsistenciasFecha      string `json:"asistenciasFecha"`
	AsistenciasTexto      string `json:"asistenciasTexto"`
}

func parseGestionMecanismoForm(scope string, formData datatypes.JSON) (*gestionMecanismoForm, error) {
	var fd gestionMecanismoForm
	if len(formData) > 0 {
		if err := json.Unmarshal(formData, &fd); err != nil {
			return nil, ErrGestionMecanismoInvalid
		}
	}
	fd.AbordadoEnSesion = strings.TrimSpace(fd.AbordadoEnSesion)
	fd.AbordadoEnSesionTexto = strings.TrimSpace(fd.AbordadoEnSesionTexto)
	fd.FechaSesion = strings.TrimSpace(fd.FechaSesion)
	fd.Compromisos = strings.TrimSpace(fd.Compromisos)
	fd.FechaProxima = strings.TrimSpace(fd.FechaProxima)
	fd.DetalleProxima = strings.TrimSpace(fd.DetalleProxima)
	fd.ReporteGestion = strings.TrimSpace(fd.ReporteGestion)
	fd.RemisionResponsables = strings.TrimSpace(fd.RemisionResponsables)
	fd.AsistenciasFecha = strings.TrimSpace(fd.AsistenciasFecha)
	fd.AsistenciasTexto = strings.TrimSpace(fd.AsistenciasTexto)

	switch scope {
	case models.ArticulatingMechanismScopeMunicipal:
		switch fd.AbordadoEnSesion {
		case "si_ordinaria", "si_extraordinaria", "no":
		default:
			return nil, ErrGestionMecanismoInvalid
		}
		if fd.ReporteGestion == "" {
			return nil, ErrGestionMecanismoInvalid
		}
	case models.ArticulatingMechanismScopeDepartamental:
		if fd.FechaProxima == "" || fd.DetalleProxima == "" || fd.ReporteGestion == "" {
			return nil, ErrGestionMecanismoInvalid
		}
	case models.ArticulatingMechanismScopeNacional:
		if fd.ReporteGestion == "" || fd.AsistenciasFecha == "" || fd.AsistenciasTexto == "" {
			return nil, ErrGestionMecanismoInvalid
		}
	default:
		return nil, ErrMechanismInvalidScope
	}
	return &fd, nil
}

func buildGestionMecanismoResult(scope string, fd *gestionMecanismoForm) string {
	parts := make([]string, 0, 6)
	appendPart := func(label, value string) {
		if strings.TrimSpace(value) == "" {
			return
		}
		parts = append(parts, label+": "+strings.TrimSpace(value))
	}
	switch scope {
	case models.ArticulatingMechanismScopeMunicipal:
		label := fd.AbordadoEnSesionTexto
		if label == "" {
			switch fd.AbordadoEnSesion {
			case "si_ordinaria":
				label = "Sí, sesión ordinaria"
			case "si_extraordinaria":
				label = "Sí, sesión extraordinaria"
			case "no":
				label = "No"
			}
		}
		appendPart("Abordado en sesión", label)
		appendPart("Fecha", fd.FechaSesion)
		appendPart("Compromisos", fd.Compromisos)
		appendPart("Próxima sesión", strings.TrimSpace(fd.FechaProxima+" "+fd.DetalleProxima))
		appendPart("Reporte de gestión", fd.ReporteGestion)
		appendPart("Remisión a responsables", fd.RemisionResponsables)
	case models.ArticulatingMechanismScopeDepartamental:
		appendPart("Próxima sesión", strings.TrimSpace(fd.FechaProxima+" "+fd.DetalleProxima))
		appendPart("Reporte de gestión", fd.ReporteGestion)
		appendPart("Remisión a responsables", fd.RemisionResponsables)
	case models.ArticulatingMechanismScopeNacional:
		appendPart("Reporte de gestión", fd.ReporteGestion)
		appendPart("Asistencias técnicas", strings.TrimSpace(fd.AsistenciasFecha+" "+fd.AsistenciasTexto))
	}
	return strings.Join(parts, ". ")
}

func gestionMecanismoDescription(scope string) string {
	switch scope {
	case models.ArticulatingMechanismScopeMunicipal:
		return "Gestión del Comité Municipal"
	case models.ArticulatingMechanismScopeDepartamental:
		return "Gestión del Comité Departamental"
	default:
		return "Gestión de la Instancia Nacional"
	}
}

// SaveGestionMecanismo crea una case_task Done por cada envío del formulario del mecanismo.
func (s *caseTaskService) SaveGestionMecanismo(ctx context.Context, userID, mechanismID string, formData datatypes.JSON) (*models.CaseTask, error) {
	mechanismID = strings.TrimSpace(mechanismID)
	userID = strings.TrimSpace(userID)
	if mechanismID == "" || userID == "" {
		return nil, ErrGestionMecanismoInvalid
	}
	row, err := s.mechanismRepo.FindByID(ctx, mechanismID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMechanismNotFound
		}
		return nil, fmt.Errorf("SaveGestionMecanismo: leer mecanismo: %w", err)
	}
	if row.AssignedUserID != userID {
		return nil, ErrMechanismNotAssigned
	}
	if row.Status != models.CaseArticulatingMechanismStatusActive {
		return nil, ErrMechanismNotActive
	}

	fd, err := parseGestionMecanismoForm(row.Scope, formData)
	if err != nil {
		return nil, err
	}
	formFixed, mErr := json.Marshal(fd)
	if mErr != nil {
		formFixed = formData
	}
	result := buildGestionMecanismoResult(row.Scope, fd)
	now := time.Now()
	mechID := row.ID
	task := &models.CaseTask{
		Category:                    models.CaseTaskCategoryMecanismos,
		Type:                        models.CaseTaskTypeGestionMecanismo,
		Description:                 gestionMecanismoDescription(row.Scope),
		Result:                      &result,
		Status:                      models.CaseTaskStatusDone,
		CompletedAt:                 &now,
		AssignedUserID:              userID,
		CaseID:                      row.CaseID,
		CaseArticulatingMechanismID: &mechID,
		FormData:                    datatypes.JSON(formFixed),
	}
	if err := s.repo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("SaveGestionMecanismo: crear tarea: %w", err)
	}

	actorName := ""
	if name, nErr := s.mechanismRepo.UserFullName(ctx, userID); nErr == nil {
		actorName = strings.TrimSpace(name)
	}
	event := &models.CaseTimelineEvent{
		CaseID:                  row.CaseID,
		EventType:               models.TimelineEventGestionMecanismo,
		Description:             result,
		ActorID:                 userID,
		ActorName:               actorName,
		Category:                models.TimelineCategoryMecanismos,
		Type:                    models.TimelineTypeGestionMecanismo,
		Icon:                    models.TimelineIconMecanismo,
		Date:                    now,
		EventUserID:             userID,
		Color:                   models.TimelineColorPurple,
		TaskID:                  task.ID,
		ArticulatingMechanismID: row.ID,
		CreatedAt:               now,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[CaseTaskService.SaveGestionMecanismo] WARN: timeline caso %s tarea %s: %v", row.CaseID, task.ID, err)
	}

	return task, nil
}

// SaveComentarioEquipoTecnico crea una case_task Done por cada comentario que el
// Equipo Técnico agrega en el tab Derivaciones de Detalle del Caso. El texto va
// en Result; nunca pasa por ToDo.
func (s *caseTaskService) SaveComentarioEquipoTecnico(ctx context.Context, userID, caseID, texto string) (*models.CaseTask, error) {
	userID = strings.TrimSpace(userID)
	caseID = strings.TrimSpace(caseID)
	texto = strings.TrimSpace(texto)
	if userID == "" || caseID == "" || texto == "" {
		return nil, ErrComentarioEquipoTecnicoInvalid
	}

	now := time.Now()
	task := &models.CaseTask{
		Category:       models.CaseTaskCategoryEquipoTecnico,
		Type:           models.CaseTaskTypeComentarioEquipoTecnico,
		Description:    "Comentario del Equipo Técnico",
		Result:         &texto,
		Status:         models.CaseTaskStatusDone,
		CompletedAt:    &now,
		AssignedUserID: userID,
		CaseID:         caseID,
	}
	if err := s.repo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("SaveComentarioEquipoTecnico: crear tarea: %w", err)
	}

	// UserFullName es una consulta genérica por i_code (vive en mechanismRepo por
	// historia, no por acoplamiento a mecanismos — ver su implementación).
	actorName := ""
	if name, nErr := s.mechanismRepo.UserFullName(ctx, userID); nErr == nil {
		actorName = strings.TrimSpace(name)
	}
	event := &models.CaseTimelineEvent{
		CaseID:      caseID,
		EventType:   models.TimelineEventComentarioEquipoTecnico,
		Description: texto,
		ActorID:     userID,
		ActorName:   actorName,
		Category:    models.TimelineCategoryEquipoTecnico,
		Type:        models.TimelineTypeComentarioEquipoTecnico,
		Icon:        models.TimelineIconComentario,
		Date:        now,
		EventUserID: userID,
		Color:       models.TimelineColorPurple,
		TaskID:      task.ID,
		CreatedAt:   now,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[CaseTaskService.SaveComentarioEquipoTecnico] WARN: timeline caso %s tarea %s: %v", caseID, task.ID, err)
	}

	return task, nil
}

// AbrirMesaTecnica crea una case_task ToDo tipo "comite_caso" para que el
// Equipo Técnico analice el caso en mesa técnica, igual que cuando se marca la
// gestión "Alerta por barreras" al guardar un seguimiento (ver
// processFollowUpSubmission en form_service.go). A diferencia de esa, no nace
// de una barrera: BarrierID queda nil. Nace sin dueño (assigned_user_id vacío)
// — pool del Equipo Técnico, la toma y gestiona cualquier 'te' — y se
// completa por el mismo flujo que CompleteWithFormData ya resuelve para
// "comite_caso". justificacion es el motivo por el que se remite el caso a
// mesa técnica; se guarda en Description (mismo patrón que "justificar_remision",
// donde el motivo vive en Description y se muestra como contexto de solo
// lectura al completar la tarea).
func (s *caseTaskService) AbrirMesaTecnica(ctx context.Context, userID, caseID, justificacion string) (*models.CaseTask, error) {
	userID = strings.TrimSpace(userID)
	caseID = strings.TrimSpace(caseID)
	justificacion = strings.TrimSpace(justificacion)
	if caseID == "" || justificacion == "" {
		return nil, ErrAbrirMesaTecnicaInvalid
	}

	task := &models.CaseTask{
		Category:       "Barreras",
		Type:           "comite_caso",
		Description:    justificacion,
		Status:         models.CaseTaskStatusToDo,
		AssignedUserID: "",
		CaseID:         caseID,
	}
	if err := s.repo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("AbrirMesaTecnica: crear tarea: %w", err)
	}

	actorName := ""
	if name, nErr := s.mechanismRepo.UserFullName(ctx, userID); nErr == nil {
		actorName = strings.TrimSpace(name)
	}
	now := time.Now()
	event := &models.CaseTimelineEvent{
		CaseID:      caseID,
		EventType:   models.TimelineEventMesaTecnicaAbierta,
		Description: justificacion,
		ActorID:     userID,
		ActorName:   actorName,
		Category:    models.TimelineCategoryGeneral,
		Type:        models.TimelineTypeMesaTecnicaAbierta,
		Icon:        "users",
		Date:        now,
		EventUserID: userID,
		Color:       models.TimelineColorPurple,
		TaskID:      task.ID,
		CreatedAt:   now,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[CaseTaskService.AbrirMesaTecnica] WARN: timeline caso %s tarea %s: %v", caseID, task.ID, err)
	}

	return task, nil
}

// actualizarBarreraEnGestion transiciona barrier_v2 de OPEN a "En Gestion" si aplica.
// Es fire-and-forget: los errores se loguean pero no abortan el flujo principal.
func (s *caseTaskService) actualizarBarreraEnGestion(ctx context.Context, barrierID string, taskID string) {
	log.Printf("[CaseTaskService] DEBUG: actualizarBarreraEnGestion — barrier=%s task=%s", barrierID, taskID)

	barrier, err := s.barrierRepo.FindByID(ctx, barrierID)
	if err != nil {
		log.Printf("[CaseTaskService] WARN: actualizarBarreraEnGestion no pudo leer barrier %s (task %s): %v", barrierID, taskID, err)
		return
	}

	log.Printf("[CaseTaskService] DEBUG: barrier %s status actual=%s", barrierID, barrier.Status)

	if barrier.Status != models.BarrierV2StatusOpen {
		log.Printf("[CaseTaskService] DEBUG: barrier %s no está OPEN — sin cambios", barrierID)
		return
	}

	if err := s.barrierRepo.UpdateStatus(ctx, barrierID, models.BarrierV2StatusEnGestion); err != nil {
		log.Printf("[CaseTaskService] WARN: actualizarBarreraEnGestion no pudo actualizar barrier %s (task %s): %v", barrierID, taskID, err)
		return
	}

	log.Printf("[CaseTaskService] DEBUG: barrier %s actualizada OPEN → En Gestion (task %s)", barrierID, taskID)
}

// buildProyectarInput construye el ActionInput para PerformAction("proyectar")
// a partir del formData parseado.
func (s *caseTaskService) buildProyectarInput(userId string, fd map[string]interface{}) ActionInput {
	input := ActionInput{
		Action: "proyectar",
		UserID: userId,
	}
	if v, ok := fd["departamentoId"].(string); ok {
		input.DepartmentID = &v
	}
	if v, ok := fd["ciudadId"].(string); ok {
		input.CityID = &v
	}
	if v, ok := fd["municipioId"].(string); ok {
		input.TownID = &v
	}
	if v, ok := fd["entidadNombre"].(string); ok {
		input.EntityName = &v
	}
	if v, ok := fd["funcionario"].(string); ok {
		input.OfficialDependency = &v
	}
	if v, ok := fd["asunto"].(string); ok {
		input.Subject = &v
	}
	if v, ok := fd["rutaKofax"].(string); ok {
		input.UrlKofax = &v
	}
	if v, ok := fd["entidadId"].(float64); ok {
		id64 := int64(v)
		input.EntityBranchID = &id64
	}
	if v, ok := fd["prioridad"].(string); ok {
		input.Priority = &v
	}
	return input
}

// sideEffectsGestionLlamada ejecuta los efectos de lado de una tarea gestion_llamada
// de forma asíncrona (fire-and-forget). Los errores se loguean pero no abortan.
func (s *caseTaskService) sideEffectsGestionLlamada(ctx context.Context, task *models.CaseTask, fd map[string]interface{}, userId string, now time.Time) {
	generaOficio, _ := fd["generaOficio"].(bool)
	if generaOficio {
		letter := s.buildEntityLetterFromFormData(task, fd, userId, models.EntityLetterStateParaRevisar)
		if err := s.entityLetterRepo.Create(ctx, letter); err != nil {
			log.Printf("[CaseTaskService] WARN: gestion_llamada no pudo crear entity_letter para tarea %s: %v", task.ID, err)
		}
	}

	barrierID := ""
	if task.BarrierID != nil {
		barrierID = *task.BarrierID
	}
	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		Category:    models.TimelineCategoryBarreras,
		Type:        "Gestión de Llamada",
		EventType:   "GESTION_LLAMADA",
		Icon:        "phone",
		Color:       models.TimelineColorBlue,
		Date:        now,
		Description: "Tarea completada: " + task.Description,
		EventUserID: userId,
		BarrierID:   barrierID,
		TaskID:      task.ID,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[CaseTaskService] WARN: gestion_llamada no pudo crear timeline event para case %s: %v", task.CaseID, err)
	}
}

// comiteDecisiones devuelve el conjunto de decisiones marcadas en el form_data
// del comité (fd["decisiones"] es un []string serializado como []interface{}).
func comiteDecisiones(fd map[string]interface{}) map[string]bool {
	out := map[string]bool{}
	decisiones, _ := fd["decisiones"].([]interface{})
	for _, d := range decisiones {
		if s, ok := d.(string); ok {
			out[strings.TrimSpace(s)] = true
		}
	}
	return out
}

// createMecanismoFromComite crea el CaseArticulatingMechanism cuando el comité
// marca la decisión "mecanismo_articulador", reutilizando la misma lógica
// probada del flujo dedicado (CaseArticulatingMechanismService.Create: valida
// scope/ubicación y que el usuario mc pertenezca a la geografía, crea el
// registro active + el evento de timeline de escalamiento). Se llama de forma
// SÍNCRONA desde CompleteWithFormData, antes de marcar la tarea Done, para que
// cualquier error de validación (usuario mc faltante o fuera de la geografía,
// ubicación incompleta, etc.) llegue al usuario y la tarea NO quede completada
// si el caso no se pudo enrutar. Las claves leídas de fd son EXACTAMENTE las que
// envía el modal (case-task-modal.js): nivelMecanismo (scope), assignedUserId,
// departmentId, cityId, townCode, salviaCommitment.
func (s *caseTaskService) createMecanismoFromComite(ctx context.Context, task *models.CaseTask, fd map[string]interface{}, userId string) (*models.CaseArticulatingMechanism, error) {
	if s.mechanismSvc == nil {
		return nil, fmt.Errorf("CompleteWithFormData: servicio de mecanismo no disponible")
	}
	scope, _ := fd["nivelMecanismo"].(string)
	assignedUserID, _ := fd["assignedUserId"].(string)
	departmentID, _ := fd["departmentId"].(string)
	cityID, _ := fd["cityId"].(string)
	townCode, _ := fd["townCode"].(string)
	salviaCommitment, _ := fd["salviaCommitment"].(string)

	input := CreateArticulatingMechanismInput{
		CaseID:           task.CaseID,
		Scope:            scope,
		AssignedUserID:   assignedUserID,
		DepartmentID:     departmentID,
		CityID:           cityID,
		TownCode:         townCode,
		SalviaCommitment: salviaCommitment,
		CreatedByID:      userId,
	}
	row, err := s.mechanismSvc.Create(ctx, input)
	if err != nil {
		return nil, err
	}
	return row, nil
}

// activarEnlaceSinBarreraTarea atiende la decisión "activar_enlace" cuando la
// tarea comite_caso NO tiene barrera (p. ej. la creada con "Remitir a mesa
// técnica"). Se ejecuta de forma SÍNCRONA antes de marcar la tarea Done:
//   - exige enlaceId (si falta, error al modal y la tarea queda intacta);
//   - si el comité eligió una barrera del caso (fd["barrierId"]), solo la valida
//     (existe y es del mismo caso); el UPDATE de barrier_v2 y la creación de la
//     articulacion_territorial con BarrierID los hace sideEffectsComiteCaso con
//     EXACTAMENTE el flujo existente;
//   - si no eligió barrera ("Ninguna"), crea la articulacion_territorial ligada
//     al CASO, asignada al enlace, sin BarrierID, con la solicitud del comité y
//     la referencia a la tarea de comité de origen en form_data.
func (s *caseTaskService) activarEnlaceSinBarreraTarea(ctx context.Context, task *models.CaseTask, fd map[string]interface{}) error {
	enlaceID, _ := fd["enlaceId"].(string)
	enlaceID = strings.TrimSpace(enlaceID)
	if enlaceID == "" {
		return ErrComiteEnlaceRequired
	}

	if chosen, _ := fd["barrierId"].(string); strings.TrimSpace(chosen) != "" {
		barrier, err := s.barrierRepo.FindByID(ctx, strings.TrimSpace(chosen))
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrBarrierNotFound
			}
			return fmt.Errorf("CompleteWithFormData: leer barrera elegida: %w", err)
		}
		if barrier.CaseID != task.CaseID {
			return ErrComiteBarrierCaseMismatch
		}
		return nil
	}

	solicitud, _ := fd["solicitudEnlace"].(string)
	solicitud = strings.TrimSpace(solicitud)
	descripcion := "Solicitud de mesa técnica"
	if solicitud != "" {
		descripcion = solicitud
	}
	origen, err := json.Marshal(map[string]interface{}{
		"origen":          "comite_caso",
		"comiteTaskId":    task.ID,
		"solicitudEnlace": solicitud,
	})
	if err != nil {
		return fmt.Errorf("CompleteWithFormData: serializar solicitud del enlace: %w", err)
	}
	artTask := &models.CaseTask{
		Category:       "Barreras",
		Type:           models.CaseTaskTypeArticulacionTerritorial,
		Description:    descripcion,
		Status:         models.CaseTaskStatusToDo,
		AssignedUserID: enlaceID,
		CaseID:         task.CaseID,
		FormData:       datatypes.JSON(origen),
	}
	if err := s.repo.Create(ctx, artTask); err != nil {
		return fmt.Errorf("CompleteWithFormData: no se pudo crear la tarea del enlace: %w", err)
	}
	return nil
}

// preservePerspectivaProfesional deja en el form_data que guarda el comité el
// comentario de «¿Cuál es su perspectiva profesional frente a la barrera?».
// Ese texto se escribe al crear la alerta y el modal no lo vuelve a enviar.
func preservePerspectivaProfesional(existing, incoming datatypes.JSON) datatypes.JSON {
	text := perspectivaProfesionalDe(existing)
	if text == "" {
		return incoming
	}
	next := map[string]interface{}{}
	if len(incoming) > 0 {
		if err := json.Unmarshal(incoming, &next); err != nil || next == nil {
			return incoming
		}
	}
	if cur, _ := next["perspectivaProfesional"].(string); strings.TrimSpace(cur) != "" {
		return incoming
	}
	next["perspectivaProfesional"] = text
	raw, err := json.Marshal(next)
	if err != nil {
		return incoming
	}
	return datatypes.JSON(raw)
}

func perspectivaProfesionalDe(raw datatypes.JSON) string {
	if len(raw) == 0 {
		return ""
	}
	var prev map[string]interface{}
	if err := json.Unmarshal(raw, &prev); err != nil {
		return ""
	}
	text, _ := prev["perspectivaProfesional"].(string)
	return strings.TrimSpace(text)
}

// mergeComiteDerivados guarda en case_task.form_data.derivados de la tarea
// comite_caso los ids de lo que derivó (mecanismoId, entityLetterId,
// articulacionTaskId), para que el bloque de solo lectura "mesas técnicas" del
// detalle del caso enlace cada derivado con su mesa de forma exacta. Es un merge
// no destructivo (el resto de form_data no se toca; las claves vacías se omiten)
// y solo registra WARN si falla: nunca afecta el flujo de la comité.
func (s *caseTaskService) mergeComiteDerivados(ctx context.Context, taskID string, ids map[string]string) {
	clean := map[string]string{}
	for k, v := range ids {
		if strings.TrimSpace(v) != "" {
			clean[k] = v
		}
	}
	if len(clean) == 0 || s.db == nil {
		return
	}
	b, err := json.Marshal(clean)
	if err != nil {
		return
	}
	if err := s.db.WithContext(ctx).Exec(`
		UPDATE salvia.case_task
		SET form_data = jsonb_set(
			COALESCE(form_data, '{}'::jsonb),
			'{derivados}',
			COALESCE(form_data->'derivados', '{}'::jsonb) || ?::jsonb,
			true)
		WHERE id = ?
	`, string(b), taskID).Error; err != nil {
		log.Printf("[CaseTaskService] WARN: comite_caso no pudo guardar derivados en form_data de %s: %v", taskID, err)
	}
}

// sideEffectsComiteCaso ejecuta los efectos de lado de una tarea comite_caso
// de forma asíncrona (fire-and-forget). Los errores se loguean pero no abortan.
// NOTA: la decisión "mecanismo_articulador" NO se procesa aquí: se crea de forma
// síncrona en CompleteWithFormData (ver createMecanismoFromComite) para que el
// error de escalamiento llegue al usuario; aquí solo se registra en el default
// que ya fue atendido para no perderla en silencio.
func (s *caseTaskService) sideEffectsComiteCaso(ctx context.Context, task *models.CaseTask, fd map[string]interface{}, userId string, now time.Time) {
	decisiones, _ := fd["decisiones"].([]interface{})
	// Ids de lo derivado, para guardarlos en form_data.derivados de la comité.
	derivados := map[string]string{}
	defer func() { s.mergeComiteDerivados(ctx, task.ID, derivados) }()

	for _, d := range decisiones {
		decision, _ := d.(string)
		switch decision {

		case "activar_enlace":
			enlaceID, _ := fd["enlaceId"].(string)
			solicitud, _ := fd["solicitudEnlace"].(string)
			solicitud = strings.TrimSpace(solicitud)

			// Barrera efectiva: la de la tarea (alerta por barreras) o, si la tarea no
			// tiene, la que el comité eligió en el selector opcional (ya validada como
			// del mismo caso en CompleteWithFormData). Sin ninguna, la articulación del
			// enlace ya se creó de forma síncrona (activarEnlaceSinBarreraTarea).
			effectiveBarrierID := ""
			if task.BarrierID != nil && *task.BarrierID != "" {
				effectiveBarrierID = *task.BarrierID
			} else if chosen, _ := fd["barrierId"].(string); strings.TrimSpace(chosen) != "" {
				effectiveBarrierID = strings.TrimSpace(chosen)
			}

			if effectiveBarrierID != "" {
				// Marca la barrera como enlace activado y le asigna el enlace destino
				// (user_territory_link_id) para que aparezca en su pantalla "Mis Barreras".
				fields := map[string]interface{}{"enlace_activado": true}
				if enlaceID != "" {
					fields["user_territory_link_id"] = enlaceID
				}
				if err := s.barrierRepo.UpdateFields(ctx, effectiveBarrierID, fields); err != nil {
					log.Printf("[CaseTaskService] WARN: comite_caso no pudo activar enlace en barrier %s: %v", effectiveBarrierID, err)
				}

				// Crea la tarea articulacion_territorial (ToDo) para el enlace destino.
				if enlaceID != "" {
					descripcion := "Articulación territorial"
					if solicitud != "" {
						descripcion = solicitud
					}
					barrierID := effectiveBarrierID
					artTask := &models.CaseTask{
						Category:       "Barreras",
						Type:           models.CaseTaskTypeArticulacionTerritorial,
						Description:    descripcion,
						Status:         models.CaseTaskStatusToDo,
						AssignedUserID: enlaceID,
						CaseID:         task.CaseID,
						BarrierID:      &barrierID,
					}
					if err := s.repo.Create(ctx, artTask); err != nil {
						log.Printf("[CaseTaskService] WARN: comite_caso no pudo crear articulacion_territorial para enlace %s: %v", enlaceID, err)
					} else {
						derivados["articulacionTaskId"] = artTask.ID
					}
				}
			}

			// Si el comité eligió "otra entidad", asociarla al caso (entity_case).
			if destino, _ := fd["entidadDestino"].(string); destino == "otra" {
				if otraID, ok := fd["otraEntidadId"].(float64); ok && otraID > 0 && s.entityCaseSvc != nil {
					_, err := s.entityCaseSvc.Create(ctx, CreateEntityCaseInput{
						CaseID:         task.CaseID,
						EntityBranchID: int64(otraID),
						CreatedByID:    userId,
					})
					if err != nil && !errors.Is(err, ErrEntityCaseDuplicate) {
						log.Printf("[CaseTaskService] WARN: comite_caso no pudo asociar otra entidad %d al caso %s: %v", int64(otraID), task.CaseID, err)
					}
				}
			}

		case "oficio":
			barrierID := ""
			if task.BarrierID != nil {
				barrierID = *task.BarrierID
			}
			letter := &models.EntityLetter{
				BarrierID: barrierID,
				CaseID:    task.CaseID,
				AgentID:   &userId,
				State:     models.EntityLetterStatePorProyectar,
			}
			if err := s.entityLetterRepo.Create(ctx, letter); err != nil {
				log.Printf("[CaseTaskService] WARN: comite_caso no pudo crear entity_letter para tarea %s: %v", task.ID, err)
				continue
			}
			derivados["entityLetterId"] = letter.ID
			newTask := &models.CaseTask{
				Category:       "Barreras",
				Type:           "proyectar_oficio",
				Description:    "Proyectar oficio — Decisión de comité",
				Status:         models.CaseTaskStatusToDo,
				AssignedUserID: userId,
				CaseID:         task.CaseID,
				BarrierID:      task.BarrierID,
				EntityLetterID: &letter.ID,
			}
			if err := s.repo.Create(ctx, newTask); err != nil {
				log.Printf("[CaseTaskService] WARN: comite_caso no pudo crear task proyectar_oficio para tarea %s: %v", task.ID, err)
			}

		case "recomendaciones_agente":
			// Opción 2 (visible, NO accionable): el texto ya queda guardado en
			// form_data.recomendacionesAgente (lo persiste CompleteWithFormData, igual
			// que el análisis de la mesa técnica) y el detalle del caso lo lee de ahí.
			// Aquí solo dejamos rastro en el timeline con el contenido; NO se crea
			// ninguna case_task nueva. Si no hay texto, no se registra nada.
			texto, _ := fd["recomendacionesAgente"].(string)
			texto = strings.TrimSpace(texto)
			if texto == "" {
				log.Printf("[CaseTaskService] WARN: comite_caso recomendaciones_agente sin texto para tarea %s", task.ID)
				break
			}
			recBarrierID := ""
			if task.BarrierID != nil {
				recBarrierID = *task.BarrierID
			}
			recEvent := &models.CaseTimelineEvent{
				CaseID:      task.CaseID,
				Category:    models.TimelineCategoryGeneral,
				Type:        "Recomendaciones al agente",
				EventType:   "COMITE_CASO",
				Icon:        "users",
				Color:       models.TimelineColorPurple,
				Date:        now,
				Description: texto,
				EventUserID: userId,
				BarrierID:   recBarrierID,
				TaskID:      task.ID,
			}
			if err := s.timelineRepo.Create(ctx, recEvent); err != nil {
				log.Printf("[CaseTaskService] WARN: comite_caso no pudo crear timeline event de recomendaciones para case %s: %v", task.CaseID, err)
			}

		case "mecanismo_articulador":
			// Ya se procesó de forma SÍNCRONA en CompleteWithFormData
			// (createMecanismoFromComite creó el CaseArticulatingMechanism y su
			// evento de timeline de escalamiento). No se repite aquí para no
			// duplicar el registro ni el evento.

		default:
			// Decisión no manejada: la dejamos registrada en WARN para que futuras
			// decisiones del comité no se pierdan en silencio.
			if decision != "" {
				log.Printf("[CaseTaskService] WARN: comite_caso decisión no manejada '%s' para tarea %s", decision, task.ID)
			}
		}
	}

	barrierID := ""
	if task.BarrierID != nil {
		barrierID = *task.BarrierID
	}
	event := &models.CaseTimelineEvent{
		CaseID:      task.CaseID,
		Category:    models.TimelineCategoryGeneral,
		Type:        "Decisiones del Comité",
		EventType:   "COMITE_CASO",
		Icon:        "users",
		Color:       models.TimelineColorPurple,
		Date:        now,
		Description: "Tarea completada: " + task.Description,
		EventUserID: userId,
		BarrierID:   barrierID,
		TaskID:      task.ID,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[CaseTaskService] WARN: comite_caso no pudo crear timeline event para case %s: %v", task.CaseID, err)
	}
}

// sideEffectsJustificarRemision se ejecuta cuando el agente responde al
// motivo de devolución de una remisión psicosocial (case_task
// "justificar_remision"): reabre la remisión (status → 'abierto') y crea una
// nueva case_task "validar_remision" para que la profesional psicosocial vuelva a
// evaluarla. La nueva tarea se asigna al profesional de la dupla (o al
// profesional individual) que tiene la remisión — si no hay ninguno asignado,
// la tarea queda sin asignar, igual que la remisión.
func (s *caseTaskService) sideEffectsJustificarRemision(ctx context.Context, task *models.CaseTask, userId string, now time.Time) {
	if task.PsychosocialSupportID == nil || *task.PsychosocialSupportID == "" {
		log.Printf("[CaseTaskService] WARN: justificar_remision sin psychosocial_support_id (tarea %s)", task.ID)
		return
	}
	psID := *task.PsychosocialSupportID

	var duplaID, professionalID string
	s.db.WithContext(ctx).Raw(`
		SELECT COALESCE(dupla_id, ''), COALESCE(professional_id, '')
		FROM salvia.psychosocial_support WHERE id = ?
	`, psID).Row().Scan(&duplaID, &professionalID)

	assignedTo := professionalID
	if duplaID != "" {
		var psychologistID string
		s.db.WithContext(ctx).Raw(`SELECT COALESCE(psychologist_id, '') FROM salvia.dupla WHERE id = ?`, duplaID).Row().Scan(&psychologistID)
		assignedTo = psychologistID
	}

	if err := s.db.WithContext(ctx).Exec(`
		UPDATE salvia.psychosocial_support SET status = 'abierto', updated_at = NOW() WHERE id = ?
	`, psID).Error; err != nil {
		log.Printf("[CaseTaskService] WARN: justificar_remision no pudo reabrir remisión %s: %v", psID, err)
	}

	newTask := &models.CaseTask{
		Category:              "Psicosocial",
		Type:                  "validar_remision",
		Description:           "Validar que remision a psicosocial es valida",
		Status:                models.CaseTaskStatusToDo,
		AssignedUserID:        assignedTo,
		CaseID:                task.CaseID,
		FollowUpID:            task.FollowUpID,
		PsychosocialSupportID: task.PsychosocialSupportID,
	}
	if err := s.repo.Create(ctx, newTask); err != nil {
		log.Printf("[CaseTaskService] WARN: justificar_remision no pudo crear nueva task validar_remision para remisión %s: %v", psID, err)
	}

	event := &models.CaseTimelineEvent{
		CaseID:                task.CaseID,
		Category:              models.TimelineCategoryPsicosocial,
		Type:                  "Remisión Justificada",
		Icon:                  "reply",
		Color:                 models.TimelineColorBlue,
		Date:                  now,
		Description:           "Agente respondió al motivo de devolución — remisión vuelve a validación",
		EventUserID:           userId,
		TaskID:                task.ID,
		PsychosocialSupportID: psID,
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		log.Printf("[CaseTaskService] WARN: justificar_remision no pudo crear timeline event para remisión %s: %v", psID, err)
	}
}

// buildEntityLetterFromFormData construye un EntityLetter a partir del formData
// de gestion_llamada. El state se pasa explícitamente.
func (s *caseTaskService) buildEntityLetterFromFormData(task *models.CaseTask, fd map[string]interface{}, userId string, state string) *models.EntityLetter {
	barrierID := ""
	if task.BarrierID != nil {
		barrierID = *task.BarrierID
	}
	letter := &models.EntityLetter{
		BarrierID:  barrierID,
		CaseID:     task.CaseID,
		AgentID:    &userId,
		RegisterBy: &userId,
		State:      state,
	}
	if v, ok := fd["departamentoId"].(string); ok {
		letter.DepartmentID = &v
	}
	if v, ok := fd["ciudadId"].(string); ok {
		letter.CityID = &v
	}
	if v, ok := fd["municipioId"].(string); ok {
		letter.TownID = &v
	}
	if v, ok := fd["entidadNombre"].(string); ok {
		letter.Entidad = &v
	}
	if v, ok := fd["funcionario"].(string); ok {
		letter.OfficialDependency = &v
	}
	if v, ok := fd["asunto"].(string); ok {
		letter.Subject = &v
	}
	if v, ok := fd["rutaKofax"].(string); ok {
		letter.UrlKofax = &v
	}
	if v, ok := fd["entidadId"].(float64); ok {
		id64 := int64(v)
		letter.EntityBranchID = &id64
	}
	return letter
}
