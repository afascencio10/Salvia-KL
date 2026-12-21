package main

import (
	commondb "bitsflow/common/db"
	common_routers "bitsflow/common/facades"
	"bitsflow/common/utils"
	internaldb "bitsflow/internal/db"
	"bitsflow/internal/models"
	"bitsflow/internal/repository"
	"bitsflow/internal/seed"
	salvia_ctrl "bitsflow/salvia/controller"
	salvia_legacy "bitsflow/salvia/controllers"
	salvia_facades "bitsflow/salvia/facades"
	"bitsflow/salvia/service"
	security_routers "bitsflow/security/facades"
	"context"
	"embed"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // Embebe zonas horarias para que funcione en contenedores sin tzdata

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

//go:embed config/*
var configAssets embed.FS

// Solo las migraciones fechadas (AAAAMMDD_tema.sql); las add_*/alter_* viejas no se tocan.
//
//go:embed migrations/2*.sql
var migrationsAssets embed.FS

//go:embed frontend/* frontend/*/* frontend/*/*/* frontend/*/*/*/* frontend/*/*/*/*/*
var frontendAssets embed.FS

func main() {

	// SALVIA se usa únicamente en Colombia. Fijamos la zona horaria del proceso a
	// America/Bogota para que todo time.Now() y time.Time.Format() del backend opere
	// en hora Colombia por defecto, sin depender de la zona del contenedor/servidor
	// (que suele correr en UTC). Combinado con TimeZone=America/Bogota en el DSN de
	// GORM, deja un criterio de zona único y estable en todo el sistema.
	if loc, errTz := time.LoadLocation("America/Bogota"); errTz == nil {
		time.Local = loc
	} else {
		log.Printf("[main] WARN: no se pudo cargar America/Bogota, se usa la zona por defecto: %v", errTz)
	}

	// Definimos todos los archivos estáticos
	utils.ConfigAssets = configAssets
	utils.FrontendAssets = frontendAssets

	// ── Nuevo patrón: GORM + Repository + Service + Controller ──────────────
	gormDB, err := internaldb.NewGormDB(utils.LoadDBCLientConfig().AsGormConfig())
	if err != nil {
		log.Fatalf("Error conectando GORM: %v", err)
	}

	// Migraciones SQL de src/migrations: antes del router porque StartRouter carga
	// el catálogo de opciones en memoria y no debe leerlo sin las opciones nuevas.
	// Un fallo solo avisa: la app arranca y la migración se reintenta al reiniciar.
	// SALVIA_SKIP_AUTO_MIGRATIONS=1 la apaga.
	if os.Getenv("SALVIA_SKIP_AUTO_MIGRATIONS") == "1" {
		log.Printf("[INFO] migraciones automáticas apagadas por SALVIA_SKIP_AUTO_MIGRATIONS")
	} else if _, err := seed.EnsureMigraciones(gormDB, migrationsAssets, "migrations"); err != nil {
		log.Printf("[WARN] migraciones automáticas: %v", err)
	}

	var taskFuncs map[string]func() = map[string]func(){"UpdateVictimCasesOwnersAndRoles": salvia_facades.UpdateVictimCasesOwnersAndRoles}
	go utils.Load(taskFuncs)

	var router *gin.Engine = common_routers.InitRouter()
	salvia_facades.StartRouter(router)
	security_routers.StartRouter(router)

	// Permiso para radicar oficios. Solo agentes de notificaciones (rol an) con
	// este flag en true pueden radicar y aparecen en el filtro «Radicado por».
	// Los usuarios existentes quedan en false hasta que se les active en el alta o la edición.
	gormDB.Exec(`ALTER TABLE security.general_user
		ADD COLUMN IF NOT EXISTS general_user_can_radicar BOOLEAN NOT NULL DEFAULT false`)

	// Asegurar que usuarios sin town tengan Bogotá por defecto (evita error 500 en reasignación)
	gormDB.Exec(`UPDATE security.general_user_profile SET general_user_profile_town = '11001000' WHERE (general_user_profile_town IS NULL OR general_user_profile_town = '') AND general_user_profile_id IN (
		SELECT general_user_general_user_profile FROM security.general_user gu
		WHERE gu.general_user_status = 'e'
		  AND NOT EXISTS (
			SELECT 1 FROM security.rel_role_general_user rr
			JOIN security.role r ON r.role_id = rr.role_id
			WHERE rr.general_user_id = gu.general_user_id AND r.role_code = 'mc'
		  )
	)`)

	// Asegurar que exista el rol "Equipo Técnico" (código 'te'), destinatario de las
	// tareas "Decisiones del Comité". Idempotente: no hace nada si ya existe.
	// role_i_code NO es autogenerado: se llena con un UUID (mismo patrón que SetRoleDefaults).
	gormDB.Exec(`INSERT INTO security.role (role_i_code, role_code, role_name, role_description, role_creation_date, role_update_date)
		SELECT gen_random_uuid()::text, 'te', 'Equipo Técnico', 'Equipo técnico que gestiona las decisiones del comité sobre barreras', NOW(), NOW()
		WHERE NOT EXISTS (SELECT 1 FROM security.role WHERE role_code = 'te')`)

	// Roles de Medidas de Emergencia. te sigue en el comité y, además, comparte
	// la bandeja de remisiones con em (misma vista y las mismas tareas).
	for _, role := range []struct{ code, name, description string }{
		{"sm", "Supervisor de Medidas", "Supervisa las remisiones de medidas de emergencia: asigna agente y ve el listado completo"},
		{"em", "Equipo Técnico de Medidas", "Emite el concepto técnico de las remisiones pendientes de revisión"},
		{"sc", "Supervisión del Convenio", "Revisa trazabilidad, aprueba cotizaciones y escala a Cruz Roja"},
		{"cr", "Cruz Roja", "Cotiza, entrega la medida inmediata y ve las aprobadas pendientes de otorgamiento"},
		{"am", "Agente de Medidas", "Gestiona las remisiones asignadas a su perfil"},
		{"ot", "Operador territorio medidas", "Consulta las remisiones de medidas y deja comentarios en la trazabilidad de cada medida"},
	} {
		gormDB.Exec(`INSERT INTO security.role (role_i_code, role_code, role_name, role_description, role_creation_date, role_update_date)
			SELECT gen_random_uuid()::text, ?, ?, ?, NOW(), NOW()
			WHERE NOT EXISTS (SELECT 1 FROM security.role WHERE role_code = ?)`,
			role.code, role.name, role.description, role.code)
	}

	// AutoMigrate por tabla — warning en lugar de fatal para tablas ya existentes
	for _, m := range []interface{}{
		&models.Form{},
		&models.FormSection{},
		&models.RepeaterGroup{},
		&models.Question{},
		&models.VisibilityCondition{},
		&models.FormSubmission{},
		&models.RepeaterEntry{},
		&models.Answer{},
		&models.Option{},
		&models.FollowUpV2{},
		&models.EmergencyMeasureReferral{},
		&models.EmergencyMeasure{},
		&models.EmergencyMeasureEvent{},
		&models.Dupla{},
		&models.PsychosocialSupport{},
		&models.TeamContact{},
		&models.ContactAttempt{},
		&models.EconomicStabilization{},
		&models.CaseTimelineEvent{},
		&models.EntityLetter{},
		&models.CaseTask{},
		&models.RenderModification{},
		&models.MenTeamRemision{},
		&models.DiscapacidadRemision{},
		&models.BarrierV2{},
		&models.BarrierFollowUp{},
		&models.Directory{},
		&models.EntityCase{},
		&models.EntityObligation{},
		&models.EntityCaseObligation{},
		&models.EntityCaseObligationResponse{},
		&models.EntityCaseFollowUp{},
		&models.TeamMeeting{},
		&models.TeamMeetingAgent{},
		&models.ArticulatingMechanism{},
		&models.CaseArticulatingMechanism{},
		&models.CaseArticulatingMechanismComment{},
		&models.AppLog{},
		&models.MapeoActor{},
		&models.DataLoad{},
		&models.ImminentAlert{},
		&models.UrgentAlert{},
	} {
		if err := gormDB.AutoMigrate(m); err != nil {
			log.Printf("[WARN] AutoMigrate %T: %v", m, err)
		}
	}

	// ─── AutoMigrate para tablas legacy (schemas security/salvia) ───
	// Agrega columnas faltantes sin ALTER TABLE manual.
	// Si se necesita un campo nuevo en una tabla legacy, agregarlo aquí.
	migrateLegacyTables(gormDB)

	// ─── Datos indispensables ───
	if aplicado, err := seed.EnsureClosureForm(gormDB, service.ClosureFormID); err != nil {
		log.Printf("[WARN] seed del formulario de cierre psicosocial: %v", err)
	} else if aplicado {
		log.Printf("[INFO] formulario de cierre psicosocial creado (%s)", service.ClosureFormID)
	}

	if aplicado, err := seed.EnsureSeguimientoV4Form(gormDB); err != nil {
		log.Printf("[WARN] seed del formulario de seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] formulario de seguimiento V.4 creado (%s)", seed.SeguimientoV4FormID)
	}

	if aplicado, err := seed.EnsureSeguimientoV4Medidas(gormDB); err != nil {
		log.Printf("[WARN] sección de medidas de emergencia del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] sección de medidas de emergencia agregada al seguimiento V.4")
	}

	if aplicado, err := seed.EnsureCaracterizacionForm(gormDB); err != nil {
		log.Printf("[WARN] seed del formulario de entrevista de caracterización: %v", err)
	} else if aplicado {
		log.Printf("[INFO] formulario de entrevista de caracterización creado (%s)", seed.CaracterizacionFormID)
	}

	if aplicado, err := seed.EnsureCaracterizacionSinDatosCaso(gormDB); err != nil {
		log.Printf("[WARN] preguntas de datos del caso de la caracterización: %v", err)
	} else if aplicado {
		log.Printf("[INFO] caracterización: se quitaron las preguntas que ya están en el caso")
	}

	if aplicado, err := seed.EnsureCaracterizacionResultadoEnlaces(gormDB); err != nil {
		log.Printf("[WARN] enlaces del resultado de la caracterización: %v", err)
	} else if aplicado {
		log.Printf("[INFO] caracterización: enlaces de Cruz Roja y declaración jurada separados en el resultado")
	}

	// AJU-9: el estado "caracterizado" lo da completar la entrevista, no una pregunta.
	if aplicado, err := seed.EnsureCaracterizacionSinEstadoCaso(gormDB); err != nil {
		log.Printf("[WARN] pregunta de estado del caso de la caracterización: %v", err)
	} else if aplicado {
		log.Printf("[INFO] caracterización: quitada la pregunta «Estado del caso» del resultado")
	}

	if aplicado, err := seed.EnsureSeguimientoRiesgoInminente(gormDB); err != nil {
		log.Printf("[WARN] pregunta de riesgo inminente del seguimiento: %v", err)
	} else if aplicado {
		log.Printf("[INFO] pregunta de riesgo inminente agregada al seguimiento")
	}

	if aplicado, err := seed.EnsureSeguimientoV4RiesgoInminente(gormDB); err != nil {
		log.Printf("[WARN] pregunta de riesgo inminente del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] pregunta de riesgo inminente agregada al seguimiento V.4")
	}

	if aplicado, err := seed.EnsureSeguimientoV4ConfirmarBajo(gormDB); err != nil {
		log.Printf("[WARN] confirmación de riesgo bajo del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] confirmación de riesgo bajo agregada al seguimiento V.4")
	}

	if aplicado, err := seed.EnsureSeguimientoV4RemisionPlan(gormDB); err != nil {
		log.Printf("[WARN] motivos de remisión del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] motivos de remisión y aviso de aptitud agregados al seguimiento V.4")
	}

	if aplicado, err := seed.EnsureSeguimientoV4ExtremoBarrera(gormDB); err != nil {
		log.Printf("[WARN] aviso de medidas de emergencia del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] aviso de medidas de emergencia agregado al seguimiento V.4")
	}

	if aplicado, err := seed.EnsureSeguimientoV4SinInstitucion(gormDB); err != nil {
		log.Printf("[WARN] institución de la barrera nueva del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] institución de la barrera nueva oculta en el seguimiento V.4")
	}

	if aplicado, err := seed.EnsureSeguimientoV4ConclusionAcciones(gormDB); err != nil {
		log.Printf("[WARN] acciones de la conclusión del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] descripción y aviso de la conclusión agregados al seguimiento V.4")
	}

	if aplicado, err := seed.EnsureSeguimientoV4Protectores(gormDB); err != nil {
		log.Printf("[WARN] factores protectores del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] texto de factores protectores actualizado en el seguimiento V.4")
	}

	if creadas, err := seed.EnsureEntidadesGenericas(gormDB); err != nil {
		log.Printf("[WARN] entidades genéricas por sector: %v", err)
	} else if creadas > 0 {
		log.Printf("[INFO] %d entidad(es) genérica(s) por sector creada(s)", creadas)
	}

	if err := salvia_ctrl.AplicarSedesDirectorioAlArrancar(gormDB); err != nil {
		log.Printf("[WARN] sedes del Directorio: %v", err)
	}

	if escritas, err := seed.EnsureMapeoActores(gormDB); err != nil {
		log.Printf("[WARN] carga del mapeo de actores: %v", err)
	} else if escritas > 0 {
		log.Printf("[INFO] mapeo de actores: %d fila(s) cargada(s)", escritas)
	}

	if aplicado, err := seed.EnsureSeguimientoV4Alcance(gormDB); err != nil {
		log.Printf("[WARN] alcance de entidades del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] seguimiento V.4: sedes nacional y departamental y acción libre")
	}

	if aplicado, err := seed.EnsureSeguimientoV4EntidadesSel(gormDB); err != nil {
		log.Printf("[WARN] selección de entidades del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] seguimiento V.4: las fichas de entidad siguen la selección")
	}

	if aplicado, err := seed.EnsureSeguimientoV4SinInfoExclusion(gormDB); err != nil {
		log.Printf("[WARN] aviso de exclusión del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] seguimiento V.4: se quitó el aviso de exclusión al remitir a medidas")
	}

	if aplicado, err := seed.EnsureSeguimientoV4EntidadesDic(gormDB); err != nil {
		log.Printf("[WARN] ajustes de entidades del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] seguimiento V.4: ajustes de entidades y barreras")
	}

	if aplicado, err := seed.EnsureSeguimientoV4Aprobacion(gormDB); err != nil {
		log.Printf("[WARN] formulario aprobado del seguimiento V.4: %v", err)
	} else if aplicado {
		log.Printf("[INFO] seguimiento V.4: textos, visibilidad y escenario B del prototipo aprobado")
	}

	if creadas, err := seed.EnsureValidationTasks(gormDB); err != nil {
		log.Printf("[WARN] reparación de tareas de validación de remisiones: %v", err)
	} else if creadas > 0 {
		log.Printf("[INFO] %d remisión(es) psicosocial(es) recuperaron su tarea de validación", creadas)
	}

	// Fix: asignar sequence_number a seguimientos que lo tienen en 0 (bug de buildFollowUps).
	// Ordena por scheduled_date ASC dentro de cada caso para asignar 1, 2, 3...
	gormDB.Exec(`
        WITH numbered AS (
            SELECT id, ROW_NUMBER() OVER (PARTITION BY case_id ORDER BY scheduled_date ASC, created_at ASC) AS rn
            FROM salvia.follow_up_v2
            WHERE deleted_at IS NULL AND sequence_number = 0
        )
        UPDATE salvia.follow_up_v2 SET sequence_number = numbered.rn
        FROM numbered WHERE follow_up_v2.id = numbered.id
    `)

	// Repositories
	formRepo := repository.NewFormRepository(gormDB)
	formSectionRepo := repository.NewFormSectionRepository(gormDB)
	questionRepo := repository.NewQuestionRepository(gormDB)
	repeaterGroupRepo := repository.NewRepeaterGroupRepository(gormDB)
	visibilityCondRepo := repository.NewVisibilityConditionRepository(gormDB)
	renderModificationRepo := repository.NewRenderModificationRepository(gormDB)
	formSubmissionRepo := repository.NewFormSubmissionRepository(gormDB)
	repeaterEntryRepo := repository.NewRepeaterEntryRepository(gormDB)
	answerRepo := repository.NewAnswerRepository(gormDB)
	followUpRepo := repository.NewFollowUpRepository(gormDB)
	optionRepo := repository.NewOptionRepository(gormDB)
	barrierV2Repo := repository.NewBarrierV2Repository(gormDB)
	barrierFollowUpRepo := repository.NewBarrierFollowUpRepository(gormDB)
	victimCaseLightRepo := repository.NewVictimCaseLightRepository(gormDB)
	townLightRepo := repository.NewTownLightRepository(gormDB)
	attemptRepo := repository.NewFollowUpAttemptRepository(gormDB)
	emRepo := repository.NewEmergencyMeasureRepository(gormDB)
	referralRepo := repository.NewEmergencyMeasureReferralRepository(gormDB)
	psRepo := repository.NewPsychosocialSupportRepository(gormDB)
	teamContactRepo := repository.NewTeamContactRepository(gormDB)
	esRepo := repository.NewEconomicStabilizationRepository(gormDB)
	menTeamRemisionRepo := repository.NewMenTeamRemisionRepository(gormDB)
	discapacidadRemisionRepo := repository.NewDiscapacidadRemisionRepository(gormDB)
	agentLightRepo := repository.NewAgentLightRepository(gormDB)
	caseTimelineRepo := repository.NewCaseTimelineEventRepository(gormDB)
	caseTaskRepo := repository.NewCaseTaskRepository(gormDB)
	caseDetailRepo := repository.NewCaseDetailRepository(gormDB, caseTaskRepo)
	caseInfoRepo := repository.NewCaseInfoRepository(gormDB)
	reportRepo := repository.NewReportRepository(gormDB)
	entityLetterRepo := repository.NewEntityLetterRepository(gormDB)
	casesListRepo := repository.NewCasesListRepository(gormDB)
	casesReassignRepo := repository.NewCasesReassignRepository(gormDB)
	caseDecisionsRepo := repository.NewCaseDecisionsRepository(gormDB)
	psychosocialListRepo := repository.NewPsychosocialListRepository(gormDB)
	duplaRepo := repository.NewDuplaRepository(gormDB)
	psychosocialReassignRepo := repository.NewPsychosocialReassignRepository(gormDB)
	entityCaseRepo := repository.NewEntityCaseRepository(gormDB)
	entityObligationResponseRepo := repository.NewEntityCaseObligationResponseRepository(gormDB)
	caseProfessionalRepo := repository.NewCaseProfessionalRepository(gormDB)
	psychosocialCalendarRepo := repository.NewPsychosocialCalendarRepository(gormDB)
	victimCaseFormRepo := repository.NewVictimCaseFormRepository(gormDB)
	entityObligationRepo := repository.NewEntityObligationRepository(gormDB)
	entityCaseObligationRepo := repository.NewEntityCaseObligationRepository(gormDB)
	entityCaseFollowUpRepo := repository.NewEntityCaseFollowUpRepository(gormDB)
	articulatingMechanismRepo := repository.NewCaseArticulatingMechanismRepository(gormDB)
	repository.InitArticulatingMechanismIdentity(gormDB)
	appLogRepo := repository.NewAppLogRepository(gormDB)

	// Gestión de reportes (FigJam l25jrzyf)
	victimContactsListRepo := repository.NewVictimContactsListRepository(gormDB)
	victimContactsManagementRepo := repository.NewVictimContactsManagementRepository(gormDB)
	reportStatusRepo := repository.NewReportStatusRepository(gormDB)
	reportConversionRepo := repository.NewReportConversionRepository(gormDB)
	victimContactsReassignRepo := repository.NewVictimContactsReassignRepository(gormDB)

	// Registro V3 (DocsMD/Screens/Registro V3) — sin dinamic-form, decisión A1
	victimCaseV3Repo := repository.NewVictimCaseV3Repository(gormDB)

	// Services
	casoCierreSvc := service.NewCasoCierreService(victimCaseLightRepo, caseTimelineRepo)
	// Un caso con una remisión de riesgo inminente sin atender (Medidas o Psicosocial) no se puede cerrar.
	service.AlertasPendientesDelCaso = func(ctx context.Context, caseICode string) (int64, error) {
		var n int64
		err := gormDB.WithContext(ctx).Raw(`
			SELECT (SELECT COUNT(*) FROM salvia.emergency_measure_referral
			         WHERE case_id = ? AND urgency = ? AND status IN ? AND deleted_at IS NULL)
			     + (SELECT COUNT(*) FROM salvia.psychosocial_support
			         WHERE case_id = ? AND status = ? AND deleted_at IS NULL
			           AND id::text IN (SELECT referral_id FROM salvia.imminent_alert WHERE referral_type = 'psicosocial'))`,
			caseICode, models.EmergencyReferralUrgencyRiesgoInminente, models.EmergencyReferralStatusesRiesgo(),
			caseICode, models.PsychosocialSupportStatusAbierto).Scan(&n).Error
		return n, err
	}

	formSectionSvc := service.NewFormSectionService(formSectionRepo)
	questionSvc := service.NewQuestionService(questionRepo)
	repeaterGroupSvc := service.NewRepeaterGroupService(repeaterGroupRepo)
	visibilityCondSvc := service.NewVisibilityConditionService(visibilityCondRepo)
	formSubmissionSvc := service.NewFormSubmissionService(formSubmissionRepo)
	repeaterEntrySvc := service.NewRepeaterEntryService(repeaterEntryRepo)
	answerSvc := service.NewAnswerService(answerRepo)
	optionSvc := service.NewOptionService(optionRepo)
	followUpV2Svc := service.NewFollowUpV2Service(followUpRepo, formSubmissionRepo, barrierV2Repo, victimCaseLightRepo, townLightRepo, attemptRepo, emRepo, psRepo, esRepo, agentLightRepo, caseTimelineRepo, answerRepo, repeaterEntryRepo, appLogRepo)
	victimCaseFormSvc := service.NewVictimCaseFormService(victimCaseFormRepo, victimCaseLightRepo, caseTimelineRepo, followUpV2Svc)
	entityCaseSvc := service.NewEntityCaseService(entityCaseRepo, entityCaseObligationRepo, entityObligationResponseRepo)
	entityObligationResponseSvc := service.NewEntityObligationResponseService(entityObligationResponseRepo, entityCaseRepo)
	caseProfessionalSvc := service.NewCaseProfessionalService(caseProfessionalRepo)
	articulatingMechanismSvc := service.NewCaseArticulatingMechanismService(articulatingMechanismRepo, caseTimelineRepo)

	formSvc := service.NewFormService(service.FormServiceDeps{
		FormRepo:                     formRepo,
		FormSectionRepo:              formSectionRepo,
		QuestionRepo:                 questionRepo,
		RepeaterGroupRepo:            repeaterGroupRepo,
		OptionRepo:                   optionRepo,
		VisibilityCondRepo:           visibilityCondRepo,
		RenderModificationRepo:       renderModificationRepo,
		FormSubmissionRepo:           formSubmissionRepo,
		RepeaterEntryRepo:            repeaterEntryRepo,
		AnswerRepo:                   answerRepo,
		FollowUpRepo:                 followUpRepo,
		FollowUpAttemptRepo:          attemptRepo,
		EmergencyMeasureRepo:         emRepo,
		EmergencyMeasureReferralRepo: referralRepo,
		PsychosocialSupportRepo:      psRepo,
		EconomicStabilizationRepo:    esRepo,
		MenTeamRemisionRepo:          menTeamRemisionRepo,
		DiscapacidadRemisionRepo:     discapacidadRemisionRepo,
		BarrierV2Repo:                barrierV2Repo,
		BarrierFollowUpRepo:          barrierFollowUpRepo,
		CaseTimelineEventRepo:        caseTimelineRepo,
		AgentLightRepo:               agentLightRepo,
		CasoCierreService:            casoCierreSvc,
		CaseRepo:                     victimCaseLightRepo,
		FollowUpV2Svc:                followUpV2Svc,
		CaseTaskRepo:                 caseTaskRepo,
		EntityLetterRepo:             entityLetterRepo,
		TeamContactRepo:              teamContactRepo,
		DuplaRepo:                    duplaRepo,
		VictimCaseFormSvc:            victimCaseFormSvc,
		EntityCaseSvc:                entityCaseSvc,
		EntityObligationRepo:         entityObligationRepo,
		EntityCaseObligationRepo:     entityCaseObligationRepo,
		EntityCaseFollowUpRepo:       entityCaseFollowUpRepo,
		OtraSede:                     service.NewGormOtraSede(gormDB),
		EntityUsers:                  service.NewGormEntityUsers(gormDB),
	})
	caseDetailSvc := service.NewCaseDetailService(caseDetailRepo, gormDB)
	caseInfoSvc := service.NewCaseInfoService(caseInfoRepo)
	reportSvc := service.NewReportService(reportRepo)
	casesListSvc := service.NewCasesListService(casesListRepo)
	agentReportSvc := service.NewAgentReportService(casesListRepo)
	casesReassignSvc := service.NewCasesReassignService(casesReassignRepo, caseTimelineRepo, appLogRepo, gormDB)
	caseDecisionsSvc := service.NewCaseDecisionsService(caseDecisionsRepo, gormDB)
	agentsSearchSvc := service.NewAgentsSearchService(agentLightRepo)
	psychosocialSupportSvc := service.NewPsychosocialSupportService(psRepo)
	psychosocialListSvc := service.NewPsychosocialListService(psychosocialListRepo, duplaRepo)
	psychosocialReassignSvc := service.NewPsychosocialReassignService(psychosocialReassignRepo, gormDB)
	duplaAdminSvc := service.NewDuplaAdminService(duplaRepo, psychosocialReassignRepo)
	psychosocialCalendarSvc := service.NewPsychosocialCalendarService(psychosocialCalendarRepo)

	// Registro V3 -- Entidades/Barreras reusan las mismas instancias de
	// entityCaseRepo/entityCaseObligationRepo/barrierV2Repo que ya usan
	// "Gestión institucional" y Seguimiento (ver registro-v3-pendientes.md § B).
	//
	// WP-4 (REG-38*): WithVictimCaseV3Draft activa el borrador JSON de entidades y
	// barreras; al pasar el Caso de Borrador a Iniciado se materializan con las
	// mismas tareas, oficios y remisiones que crea Seguimiento v4.
	//
	// RV3-B04: WithVictimCaseV3FollowUp reusa la MISMA instancia de followUpV2Svc
	// que ya usa el flujo viejo (ver más abajo) -- Finalize ahora sí genera el
	// calendario de seguimientos, antes la pestaña "Seguimientos" quedaba vacía.
	victimCaseV3Svc := service.NewVictimCaseV3Service(victimCaseV3Repo, entityCaseRepo, entityCaseObligationRepo, barrierV2Repo,
		service.WithVictimCaseV3Draft(service.V3DraftDeps{
			DB:                           gormDB,
			CaseTaskRepo:                 caseTaskRepo,
			EntityLetterRepo:             entityLetterRepo,
			PsychosocialSupportRepo:      psRepo,
			EconomicStabilizationRepo:    esRepo,
			MenTeamRemisionRepo:          menTeamRemisionRepo,
			DiscapacidadRemisionRepo:     discapacidadRemisionRepo,
			EmergencyMeasureReferralRepo: referralRepo,
			AgentLightRepo:               agentLightRepo,
		}),
		service.WithVictimCaseV3FollowUp(followUpV2Svc),
		// RV3-B09: WithVictimCaseV3TeamAgent -- sin esto el Caso quedaba con
		// team/agente por defecto aunque el calendario ya se enrutara bien por riesgo.
		service.WithVictimCaseV3TeamAgent(victimCaseLightRepo))

	// Gestión de reportes (FigJam l25jrzyf)
	victimContactsListSvc := service.NewVictimContactsListService(victimContactsListRepo)
	victimContactsManagementSvc := service.NewVictimContactsManagementService(victimContactsManagementRepo)
	reportStatusSvc := service.NewReportStatusService(reportStatusRepo)
	reportConversionSvc := service.NewReportConversionService(reportConversionRepo, victimCaseV3Repo)
	victimContactsReassignSvc := service.NewVictimContactsReassignService(victimContactsReassignRepo, appLogRepo)

	// Inyectar el servicio en el controller legacy para generación automática del calendario
	salvia_legacy.FollowUpSvc = followUpV2Svc
	salvia_legacy.CaseTimelineRepo = caseTimelineRepo
	salvia_legacy.VictimCaseLightRepo = victimCaseLightRepo
	salvia_legacy.FormSvc = formSvc

	// Controllers
	formCtrl := salvia_ctrl.NewFormController(formSvc, victimCaseFormSvc)
	remisionManualCtrl := salvia_ctrl.NewRemisionManualController(formSvc)
	formSectionCtrl := salvia_ctrl.NewFormSectionController(formSectionSvc)
	questionCtrl := salvia_ctrl.NewQuestionController(questionSvc)
	repeaterGroupCtrl := salvia_ctrl.NewRepeaterGroupController(repeaterGroupSvc)
	visibilityCondCtrl := salvia_ctrl.NewVisibilityConditionController(visibilityCondSvc)
	formSubmissionCtrl := salvia_ctrl.NewFormSubmissionController(formSubmissionSvc)
	repeaterEntryCtrl := salvia_ctrl.NewRepeaterEntryController(repeaterEntrySvc)
	answerCtrl := salvia_ctrl.NewAnswerController(answerSvc)
	followUpV2Ctrl := salvia_ctrl.NewFollowUpV2Controller(followUpV2Svc)
	optionCtrl := salvia_ctrl.NewOptionController(optionSvc)
	caseDetailCtrl := salvia_ctrl.NewCaseDetailController(caseDetailSvc, caseTimelineRepo, casoCierreSvc)
	caseInfoCtrl := salvia_ctrl.NewCaseInfoController(caseInfoSvc, gormDB)
	reportCtrl := salvia_ctrl.NewReportController(reportSvc)
	reportAsyncCtrl := salvia_ctrl.NewReportAsyncController(reportSvc)
	barrierV2Svc := service.NewBarrierV2Service(barrierV2Repo, barrierFollowUpRepo, agentLightRepo)
	barrierV2GinCtrl := salvia_ctrl.NewBarrierV2GinController(barrierV2Svc)

	entityLetterSvc := service.NewEntityLetterService(entityLetterRepo, caseTimelineRepo, caseTaskRepo, barrierV2Repo)
	entityLetterCtrl := salvia_ctrl.NewEntityLetterController(entityLetterSvc)

	entityCaseCtrl := salvia_ctrl.NewEntityCaseController(entityCaseSvc)
	entityCaseCtrl.OtraSede = service.NewGormOtraSede(gormDB)
	entityObligationResponseCtrl := salvia_ctrl.NewEntityObligationResponseController(entityObligationResponseSvc)
	caseProfessionalCtrl := salvia_ctrl.NewCaseProfessionalController(caseProfessionalSvc)
	articulatingMechanismCtrl := salvia_ctrl.NewCaseArticulatingMechanismController(articulatingMechanismSvc)
	entityAPICtrl := salvia_ctrl.NewEntityAPIController(entityCaseSvc)

	caseTaskSvc := service.NewCaseTaskService(service.CaseTaskServiceDeps{
		CaseTaskRepo:     caseTaskRepo,
		BarrierV2Repo:    barrierV2Repo,
		CaseTimelineRepo: caseTimelineRepo,
		EntityLetterSvc:  entityLetterSvc,
		EntityLetterRepo: entityLetterRepo,
		EntityCaseSvc:    entityCaseSvc,
		MechanismRepo:    articulatingMechanismRepo,
		MechanismSvc:     articulatingMechanismSvc,
		DB:               gormDB,
		FormSvc:          formSvc,
	})
	caseTaskCtrl := salvia_ctrl.NewCaseTaskController(caseTaskSvc)

	entityBranchAPICtrl := salvia_ctrl.NewEntityBranchAPIController(gormDB)
	casesListCtrl := salvia_ctrl.NewCasesListController(casesListSvc)
	agentReportCtrl := salvia_ctrl.NewAgentReportController(agentReportSvc)
	casesReassignCtrl := salvia_ctrl.NewCasesReassignController(casesReassignSvc)
	caseDecisionsCtrl := salvia_ctrl.NewCaseDecisionsController(caseDecisionsSvc)
	agentsSearchCtrl := salvia_ctrl.NewAgentsSearchController(agentsSearchSvc)
	psychosocialSupportManualCtrl := salvia_ctrl.NewPsychosocialSupportGinController(psychosocialSupportSvc, victimCaseLightRepo, caseTaskRepo)
	psychosocialListCtrl := salvia_ctrl.NewPsychosocialListController(psychosocialListSvc)
	referralSvc := service.NewEmergencyMeasureReferralService(referralRepo, agentLightRepo,
		service.WithCaracterizacionReader(service.NewCaracterizacionReader(gormDB, formSvc)),
		service.WithObservacionSeguimiento(gormDB))
	referralCtrl := salvia_ctrl.NewEmergencyMeasureReferralController(referralSvc)
	// La pestaña "Medidas de emergencia" envía las cotizaciones a aprobación con
	// la lógica de completeCargarCotizaciones del servicio de tareas.
	caseTaskSender, _ := caseTaskSvc.(service.CotizacionesSender)
	measureTrackingCtrl := salvia_ctrl.NewEmergencyMeasureTrackingController(
		service.NewEmergencyMeasureTrackingService(referralRepo, repository.NewEmergencyMeasureTrackingRepository(gormDB), caseTaskSender))
	psychosocialDetailCtrl := salvia_ctrl.NewPsychosocialDetailController(gormDB)
	psychosocialReassignCtrl := salvia_ctrl.NewPsychosocialReassignController(psychosocialReassignSvc)
	duplaAdminCtrl := salvia_ctrl.NewDuplaAdminController(duplaAdminSvc)
	// Flujo 3x3 de Atención Psicosocial
	contactAttemptRepo := repository.NewContactAttemptRepository(gormDB)
	psychosocial3x3Svc := service.NewPsychosocial3x3Service(contactAttemptRepo, gormDB)
	psychosocialContactCtrl := salvia_ctrl.NewPsychosocialContactController(psychosocial3x3Svc)
	psychosocialCalendarCtrl := salvia_ctrl.NewPsychosocialCalendarController(psychosocialCalendarSvc)
	followUpV2Repo := repository.NewFollowUpV2Repository(gormDB)
	assignCaseSvc := service.NewAssignCaseService(victimCaseLightRepo, agentLightRepo, followUpV2Repo, appLogRepo)
	assignCaseCtrl := salvia_ctrl.NewAssignCaseController(assignCaseSvc)

	locationRepo := repository.NewLocationRepository(gormDB)
	locationCtrl := salvia_ctrl.NewLocationController(locationRepo)

	directoryRepo := repository.NewDirectoryRepository(gormDB)
	directorySvc := service.NewDirectoryService(directoryRepo, locationRepo)
	directoryCtrl := salvia_ctrl.NewDirectoryController(directorySvc)
	directoryUserCtrl := salvia_ctrl.NewDirectoryEntityUserController(gormDB, directorySvc)

	// Registro V3
	victimCaseV3Ctrl := salvia_ctrl.NewVictimCaseV3Controller(victimCaseV3Svc)

	// Gestión de reportes (FigJam l25jrzyf)
	victimContactsListCtrl := salvia_ctrl.NewVictimContactsListController(victimContactsListSvc)
	victimContactsManagementCtrl := salvia_ctrl.NewVictimContactsManagementController(victimContactsManagementSvc)
	reportStatusCtrl := salvia_ctrl.NewReportStatusController(reportStatusSvc)
	reportConversionCtrl := salvia_ctrl.NewReportConversionController(reportConversionSvc)
	victimContactsReassignCtrl := salvia_ctrl.NewVictimContactsReassignController(victimContactsReassignSvc)

	// Routes
	api := router.Group("/api/v1")
	formCtrl.RegisterRoutes(api)
	remisionManualCtrl.RegisterRoutes(api)
	formSubmissionCtrl.RegisterRoutes(api)
	formSectionCtrl.RegisterRoutes(api)
	questionCtrl.RegisterRoutes(api)
	repeaterGroupCtrl.RegisterRoutes(api)
	visibilityCondCtrl.RegisterRoutes(api)
	repeaterEntryCtrl.RegisterRoutes(api)
	answerCtrl.RegisterRoutes(api)
	followUpV2Ctrl.RegisterRoutes(api)
	optionCtrl.RegisterRoutes(api)
	caseDetailCtrl.RegisterRoutes(api)
	caseInfoCtrl.RegisterRoutes(api)
	reportCtrl.RegisterRoutes(api)
	reportAsyncCtrl.RegisterRoutes(api)
	entityLetterCtrl.RegisterRoutes(api)
	entityCaseCtrl.RegisterRoutes(api)
	entityObligationResponseCtrl.RegisterRoutes(api)
	caseProfessionalCtrl.RegisterRoutes(api)
	articulatingMechanismCtrl.RegisterRoutes(api)
	entityAPICtrl.RegisterRoutes(api)
	entityBranchAPICtrl.RegisterRoutes(api)
	barrierV2GinCtrl.RegisterRoutes(api)
	caseTaskCtrl.RegisterRoutes(api)
	salvia_ctrl.NewImminentAlertController(gormDB, formSvc).RegisterRoutes(api)
	locationCtrl.RegisterRoutes(api)
	directoryCtrl.RegisterRoutes(api)
	directoryUserCtrl.RegisterRoutes(api)
	casesListCtrl.RegisterRoutes(api)
	agentReportCtrl.RegisterRoutes(api)
	casesReassignCtrl.RegisterRoutes(api)
	caseDecisionsCtrl.RegisterRoutes(api)
	agentsSearchCtrl.RegisterRoutes(api)
	psychosocialSupportManualCtrl.RegisterRoutes(api)
	psychosocialListCtrl.RegisterRoutes(api)
	referralCtrl.RegisterRoutes(api)
	measureTrackingCtrl.RegisterRoutes(api)
	psychosocialDetailCtrl.RegisterRoutes(api)
	psychosocialReassignCtrl.RegisterRoutes(api)
	duplaAdminCtrl.RegisterRoutes(api)
	psychosocialContactCtrl.RegisterRoutes(api)
	psychosocialCalendarCtrl.RegisterRoutes(api)
	assignCaseCtrl.RegisterRoutes(api)
	victimCaseV3Ctrl.RegisterRoutes(api)
	victimContactsListCtrl.RegisterRoutes(api)
	victimContactsManagementCtrl.RegisterRoutes(api)
	reportStatusCtrl.RegisterRoutes(api)     // T4/REP-02: consulta pública por radicado (sin sesión)
	reportConversionCtrl.RegisterRoutes(api) // T7/REP-03: «Registro de caso» (borrador V3 desde un reporte)
	victimContactsReassignCtrl.RegisterRoutes(api)

	// Admin: endpoints de migración (protegidos por X-Security-Key)
	migrateCtrl := salvia_ctrl.NewMigrateController(gormDB)
	migrateCtrl.RegisterRoutes(api)

	// Admin: búsqueda de usuarios
	adminUsersCtrl := salvia_ctrl.NewAdminUsersController(gormDB)
	adminUsersCtrl.RegisterRoutes(api)

	// Admin: reporte Excel de usuarios
	adminUsersReportCtrl := salvia_ctrl.NewAdminUsersReportController(gormDB)
	adminUsersReportCtrl.RegisterRoutes(api)
	// ────────────────────────────────────────────────────────────────────────

	// ── Graceful shutdown ────────────────────────────────────────────────────
	srv := common_routers.NewHTTPServer()

	go func() {
		port := os.Getenv("PORT")
		if port != "" {
			log.Printf("Servidor corriendo en :%s", port)
			if err := srv.ListenAndServe(); err != nil && err.Error() != "http: Server closed" {
				log.Fatalf("Error iniciando servidor: %v", err)
			}
		} else {
			log.Println("Servidor corriendo en :443 (TLS)")
			if err := srv.ListenAndServeTLS("certs/salvia.crt", "certs/salvia.key"); err != nil && err.Error() != "http: Server closed" {
				log.Fatalf("Error iniciando servidor TLS: %v", err)
			}
		}
	}()

	// Esperar señal de apagado (Ctrl+C o SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Apagando servidor — cerrando conexiones...")

	// 1. Detener el servidor HTTP (esperar hasta 10s a que terminen requests activos)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("[HTTP] Error en shutdown: %v", err)
	}

	// 2. Cerrar pool GORM
	if sqlDB, err := gormDB.DB(); err == nil {
		sqlDB.Close()
		log.Println("[GORM] Conexiones cerradas")
	}

	// 3. Cerrar pool legacy pgx
	commondb.CloseAllConnections()

	log.Println("Servidor apagado correctamente ✓")
	// ─────────────────────────────────────────────────────────────────────────
}

// ─── migrateLegacyTables ─────────────────────────────────────────────────────
// AutoMigrate para tablas legacy que no tienen modelos GORM propios.
// Cuando se necesite agregar una columna nueva a una tabla legacy,
// solo hay que agregarla al struct correspondiente aquí.
// GORM detecta columnas faltantes y las crea automáticamente (ADD COLUMN).
func migrateLegacyTables(db *gorm.DB) {
	// ─── security.general_user ───
	type GeneralUserSync struct {
		ID                 uint   `gorm:"column:general_user_id;primaryKey"`
		Team               string `gorm:"column:general_user_team;type:varchar(50)"`
		AssignedDepartment string `gorm:"column:general_user_assigned_department;type:varchar(20)"`
		// EntityBranchId: sede (salvia.entity_branch) del usuario rol et. Nullable.
		EntityBranchId *int64 `gorm:"column:entity_branch_id;type:bigint;index"`
		// ArticulatingMechanismId: registro 1:1 del usuario rol mc. Nullable.
		ArticulatingMechanismId *string `gorm:"column:articulating_mechanism_id;type:varchar(36);index"`
	}
	if err := db.Table("security.general_user").AutoMigrate(&GeneralUserSync{}); err != nil {
		log.Printf("[WARN] AutoMigrate security.general_user: %v", err)
	}

	// ─── salvia.victim_case ───
	type VictimCaseSync struct {
		ID      uint   `gorm:"column:victim_case_id;primaryKey"`
		Team    string `gorm:"column:victim_case_team;type:varchar(64)"`
		AgentID string `gorm:"column:agent_id;type:varchar(64)"`
	}
	if err := db.Table("salvia.victim_case").AutoMigrate(&VictimCaseSync{}); err != nil {
		log.Printf("[WARN] AutoMigrate salvia.victim_case: %v", err)
	}

	// ─── salvia.victim_contact ─── Gestión de reportes (FigJam l25jrzyf).
	// Columnas ya creadas manualmente (migrations/add_victim_contact_management.sql,
	// 2026-10-12, corrida como superusuario — victim_contact es owned por
	// postgres, igual que victim_case). Este struct queda registrado aquí
	// para que una columna nueva futura se agregue sola al desplegar, sin
	// ALTER TABLE manual — mismo patrón ya establecido para victim_case arriba.
	type VictimContactSync struct {
		ID               uint       `gorm:"column:victim_contact_id;primaryKey"`
		AgentID          string     `gorm:"column:victim_contact_agent_id;type:varchar(64)"`
		Team             string     `gorm:"column:victim_contact_team;type:varchar(64)"`
		CloseReason      *int64     `gorm:"column:victim_contact_close_reason"`
		CloseObservation string     `gorm:"column:victim_contact_close_observation;type:varchar(500)"`
		ClosedDate       *time.Time `gorm:"column:victim_contact_closed_date"`
		// Radicado público del reporte V2 (WP-1 T3/REP-01): «XXXX-XXXX». Nulable:
		// los reportes anteriores y los de V1 no tienen. Índice único con nombre fijo.
		Radicado *string `gorm:"column:victim_contact_radicado;type:varchar(16);uniqueIndex:uq_victim_contact_radicado"`
		// Rol de sesión de quien reportó con la sesión iniciada (WP-1 T8/REP-07). Nulable: anónimo y reportes anteriores.
		ReporterRole *string `gorm:"column:victim_contact_reporter_role;type:varchar(8)"`
	}
	if err := db.Table("salvia.victim_contact").AutoMigrate(&VictimContactSync{}); err != nil {
		log.Printf("[WARN] AutoMigrate salvia.victim_contact: %v", err)
	}
}
