// Package models — case_timeline_event.go
// Modelo para registrar eventos/trazabilidad de un caso en el timeline.
package models

import (
	"time"

	"gorm.io/gorm"
)

// ─── Categorías del timeline ─────────────────────────────────────────────────
const (
	TimelineCategoryGeneral        = "General"
	TimelineCategoryBarreras       = "Barreras"
	TimelineCategorySeguimientos   = "Seguimientos"
	TimelineCategoryOficios        = "Oficios"
	TimelineCategoryEntidades      = "Entidades"
	TimelineCategoryMedidas        = "Medidas"
	TimelineCategoryPsicosocial    = "Psicosocial"
	TimelineCategoryEstabilizacion = "Estabilización"
	TimelineCategoryMecanismos     = "Mecanismos"
	TimelineCategoryEquipoTecnico  = "Equipo Técnico"
	// Hitos de un reporte (victim_contact) antes de ser caso: WP-1 T5/T6.
	TimelineCategoryReportes = "Reportes"
)

// ─── Tipos de evento (Type) ──────────────────────────────────────────────────
const (
	TimelineTypeCreacionCaso            = "Creación de Caso"
	TimelineTypeIntentoSeguimiento      = "Intento de Seguimiento"
	TimelineTypeSeguimientoPospuesto    = "Seguimiento Pospuesto"
	TimelineTypeReasignacionCaso        = "Reasignación de Caso"
	TimelineTypeReasignacionSeg         = "Reasignación de Seguimiento"
	TimelineTypeSeguimientoProgramado   = "Seguimiento Programado"
	TimelineTypeSeguimientoEjecutado    = "Seguimiento Ejecutado"
	TimelineTypeSeguimientoEditado      = "Seguimiento Editado"
	TimelineTypeCierreCaso              = "Cierre de Caso"
	TimelineTypeReabrirCaso             = "Reapertura de Caso"
	TimelineTypeCambioEstado            = "Cambio de Estado"
	TimelineTypeBarreraIdentificada     = "Barrera Identificada"
	TimelineTypeBarreraArticulada       = "Barrera Articulada"
	TimelineTypeGestionPropia           = "Gestión propia registrada"
	TimelineTypeArticulacionTerritorial = "Articulación territorial"
	TimelineTypeNota                    = "Nota"

	// Oficios (EntityLetter) — un Type por estado destino
	TimelineTypeOficioParaRevisar        = "Oficio para revisar"
	TimelineTypeOficioEnCorreccion       = "Oficio en corrección"
	TimelineTypeOficioAprobacionJuridica = "Oficio en aprobación jurídica"
	TimelineTypeOficioParaRadicar        = "Oficio para radicar"
	TimelineTypeOficioRadicado           = "Oficio radicado"
	TimelineTypeOficioRespondido         = "Oficio respondido"

	TimelineTypeHechosCaso = "Hechos del caso"

	TimelineTypeSolicitudEntidad = "Solicitud a entidad"
	TimelineTypeRespuestaEntidad = "Respuesta institucional"

	TimelineTypeSolicitudAAprobacion = "Solicitud enviada a aprobación"
	TimelineTypeSolicitudDevuelta    = "Solicitud devuelta por notificaciones"
	TimelineTypeSolicitudReenviada   = "Solicitud reenviada a notificaciones"
	TimelineTypeSolicitudAprobada    = "Solicitud aprobada por notificaciones"

	TimelineTypeMecanismoRegistrado = "Mecanismo articulador registrado"
	TimelineTypeGestionMecanismo    = "Gestión del mecanismo"

	TimelineTypeComentarioEquipoTecnico = "Comentario del Equipo Técnico"
	TimelineTypeRemisionEquipos         = "Remisión a equipos registrada"
	TimelineTypeRemisionRiesgoInminente = "Remisión de riesgo inminente"
	TimelineTypeViaAtencionDecidida     = "Vía de atención decidida"
	TimelineTypeEscalamientoCruzRoja    = "Escalamiento a Cruz Roja confirmado"
	TimelineTypeMedidaEntregadaCruzRoja = "Medida entregada por Cruz Roja"
	TimelineTypeEntregaMedidaConfirmada = "Entrega de medida confirmada"
	TimelineTypeMedidasEnRevision       = "Medidas enviadas a revisión"
	TimelineTypeEnviadaAsignacion       = "Enviada a asignación de agente"
	TimelineTypeAgenteMedidasAsignado   = "Agente de medidas asignado"
	TimelineTypeDevolucionEquipoTecnico = "Devolución del Equipo Técnico"
	TimelineTypeRemisionReenviada       = "Remisión reenviada a revisión"
	TimelineTypeRemisionDescartada      = "Remisión descartada"
	TimelineTypeContactoVictima         = "Contacto con la víctima"
	TimelineTypeIntentoFallido          = "Intento de contacto fallido"
	TimelineTypeCierreNoContacto        = "Remisión cerrada por no contacto"

	// Entrevista de caracterización (Medidas de Emergencia).
	TimelineTypeCaracterizacionCompletada = "Caracterización completada"
	TimelineTypeCaracterizacionDevuelta   = "Caracterización devuelta"
	TimelineTypeCaracterizacionEditada    = "Caracterización editada tras devolución"
	TimelineTypeCaracterizacionSinCambios = "Caracterización guardada sin cambios"

	TimelineDescRemisionRiesgoInminente = "Se remitió a medidas de emergencia por riesgo inminente"
	TimelineDescViaA                    = "Vía A — asignación al agente"
	TimelineDescViaB                    = "Vía B — escalar a Cruz Roja"
	TimelineDescEscalamientoCruzRoja    = "Supervisión del Convenio confirmó el escalamiento a Cruz Roja"
	TimelineDescEntregaMedidaConfirmada = "El agente de medidas confirmó la entrega de la medida."
	TimelineDescEnviadaAsignacion       = "Se envió para asignación de agente."
	TimelineDescAgenteMedidasAsignado   = "Se asignó el agente de medidas."
	TimelineDescRemisionDescartada      = "El agente de seguimiento descartó la remisión."
	TimelineDescContactoVictima         = "La víctima contestó. Se abrió la entrevista de caracterización."
	TimelineDescCierreNoContacto        = "Se cerró la remisión por no contacto tras %d intentos fallidos."

	TimelineTypeMesaTecnicaAbierta = "Mesa técnica abierta"

	// Hitos del reporte (categoría Reportes). El intento fallido reutiliza
	// TimelineTypeIntentoFallido y la reasignación el ícono TimelineIconReasignacion.
	TimelineTypeReporteRecibido        = "Reporte recibido"
	TimelineTypeReporteAsignado        = "Reporte asignado"
	TimelineTypeReporteReasignado      = "Reporte reasignado"
	TimelineTypeContactoLogrado        = "Contacto logrado"
	TimelineTypeReporteCerradoInvalido = "Reporte cerrado como inválido"
	TimelineTypeBorradorCasoIniciado   = "Borrador de caso iniciado"
)

// ─── Iconos ──────────────────────────────────────────────────────────────────
const (
	TimelineIconRegistro          = "clipboard-list"
	TimelineIconSeguimiento       = "calendar-check"
	TimelineIconReasignacion      = "arrows-rotate"
	TimelineIconPospuesto         = "calendar-days"
	TimelineIconEstado            = "shuffle"
	TimelineIconBarrera           = "triangle-exclamation"
	TimelineIconBarreraArticulada = "circle-check"
	TimelineIconGestionPropia     = "link"
	TimelineIconNota              = "note-sticky"
	TimelineIconCierre            = "circle-xmark"

	TimelineIconHechosCaso = "file-lines"

	// Oficios
	TimelineIconOficioRevisar    = "eye"
	TimelineIconOficioCorreccion = "triangle-exclamation"
	TimelineIconOficioJuridica   = "scale-balanced"
	TimelineIconOficioRadicar    = "paper-plane"
	TimelineIconOficioRespondido = "envelope-open"

	TimelineIconSolicitudEntidad = "folder"
	TimelineIconRespuestaEntidad = "reply"
	TimelineIconMecanismo        = "scale-balanced"
	TimelineIconComentario       = "comment-dots"
	TimelineIconRiesgoInminente  = "fire"

	// Hitos del reporte
	TimelineIconReporteRecibido = "inbox"
	TimelineIconReporteAsignado = "user-check"
	TimelineIconIntentoFallido  = "phone-slash"
	TimelineIconContactoLogrado = "handshake"
	TimelineIconBorradorCaso    = "folder-open"
)

// ─── Colores ─────────────────────────────────────────────────────────────────
// Paleta alineada a SALVIA (#5106A7 primario) con tonos accesibles para badges
// con fondo tintado claro (12% opacidad) y texto bold del color principal.
const (
	TimelineColorPurple   = "#5106A7"
	TimelineColorGreen    = "#15803d"
	TimelineColorBlue     = "#1d4ed8"
	TimelineColorOrange   = "#c2410c"
	TimelineColorGray     = "#4b5563"
	TimelineColorTeal     = "#0f766e"
	TimelineColorYellow   = "#a16207"
	TimelineColorRed      = "#b91c1c"
	TimelineColorLightRed = "#dc2626"
)

// ─── Constantes legacy (compatibilidad con eventos existentes en BD) ─────────
const (
	TimelineEventRegistro                = "REGISTRO"
	TimelineEventSeguimiento             = "SEGUIMIENTO_CREADO"
	TimelineEventReasignacion            = "REASIGNACION"
	TimelineEventReasignSeg              = "REASIGNACION_SEGUIMIENTO"
	TimelineEventEstadoCambio            = "CAMBIO_ESTADO"
	TimelineEventBarrera                 = "BARRERA_IDENTIFICADA"
	TimelineEventBarreraArticulada       = "BARRERA_ARTICULADA"
	TimelineEventGestionPropia           = "GESTION_PROPIA_REGISTRADA"
	TimelineEventArticulacionTerritorial = "ARTICULACION_TERRITORIAL"
	TimelineEventNota                    = "NOTA"
	TimelineEventOficioActualizado       = "OFICIO_ACTUALIZADO"
	TimelineEventSolicitudEntidad        = "SOLICITUD_ENTIDAD"
	TimelineEventRespuestaEntidad        = "RESPUESTA_ENTIDAD"
	TimelineEventSolicitudAAprobacion    = "SOLICITUD_A_APROBACION"
	TimelineEventSolicitudDevuelta       = "SOLICITUD_DEVUELTA_AN"
	TimelineEventSolicitudReenviada      = "SOLICITUD_REENVIADA_AN"
	TimelineEventSolicitudAprobada       = "SOLICITUD_APROBADA_AN"
	TimelineEventMecanismo               = "MECANISMO_REGISTRADO"
	TimelineEventGestionMecanismo        = "GESTION_MECANISMO"
	TimelineEventComentarioEquipoTecnico = "COMENTARIO_EQUIPO_TECNICO"
	TimelineEventMesaTecnicaAbierta      = "MESA_TECNICA_ABIERTA"
	TimelineEventRemisionRiesgoInminente = "RIESGO_INMINENTE_REMITIDO"
	TimelineEventViaAtencionDecidida     = "VIA_ATENCION_DECIDIDA"
	TimelineEventEscalamientoCruzRoja    = "ESCALAMIENTO_CRUZ_ROJA"
	TimelineEventMedidaEntregadaCruzRoja = "MEDIDA_ENTREGADA_CR"
	TimelineEventEntregaMedidaConfirmada = "ENTREGA_CONFIRMADA"
	TimelineEventMedidasEnRevision       = "MEDIDAS_A_REVISION"
	TimelineEventEnviadaAsignacion       = "ENVIADA_ASIGNACION"
	TimelineEventAgenteMedidasAsignado   = "AGENTE_ASIGNADO"
	TimelineEventDevolucionEquipoTecnico = "DEVOLUCION_EQUIPO"
	TimelineEventRemisionReenviada       = "REENVIO_A_REVISION"
	TimelineEventRemisionDescartada      = "REMISION_DESCARTADA"
	TimelineEventContactoVictima         = "CONTACTO_VICTIMA"
	TimelineEventIntentoFallido          = "INTENTO_FALLIDO"
	TimelineEventCierreNoContacto        = "CIERRE_NO_CONTACTO"

	TimelineEventCaracterizacionCompletada = "CARACTERIZACION_COMPLETADA"
	TimelineEventCaracterizacionEditada    = "CARACTERIZACION_EDITADA"

	// Hitos del reporte (el intento fallido reutiliza TimelineEventIntentoFallido)
	TimelineEventReporteRecibido        = "REPORTE_RECIBIDO"
	TimelineEventReporteAsignado        = "REPORTE_ASIGNADO"
	TimelineEventReporteReasignado      = "REPORTE_REASIGNADO"
	TimelineEventContactoLogrado        = "CONTACTO_LOGRADO"
	TimelineEventReporteCerradoInvalido = "REPORTE_CERRADO_INVALIDO"
	TimelineEventBorradorCasoIniciado   = "BORRADOR_CASO_INICIADO"
)

// CaseTimelineEvent registra un evento en la vida de un caso.
// Es append-only — los eventos no se modifican ni eliminan.
type CaseTimelineEvent struct {
	ID          string `gorm:"type:varchar(36);primaryKey;default:gen_random_uuid()" json:"id"`
	CaseID      string `gorm:"type:varchar(36);index;default:null"                   json:"case_id"`    // opcional desde WP-1 T5 (antes not null): un evento de reporte guarda NULL
	EventType   string `gorm:"type:varchar(30)"                                      json:"event_type"` // Legacy — se mantiene para compatibilidad
	Description string `gorm:"type:text"                                             json:"description"`
	ActorID     string `gorm:"type:varchar(36)"                                      json:"actor_id"`
	ActorName   string `gorm:"type:varchar(128)"                                     json:"actor_name"`

	// Reporte (icode de salvia.victim_contact) del que cuelga el evento — WP-1 T5.
	// Vacío en los eventos de caso; el «Borrador de caso iniciado» lleva ambos ids.
	VictimContactID string `gorm:"type:varchar(36);index;default:null" json:"victim_contact_id"`

	// Campos del esquema nuevo
	Category    string    `gorm:"type:varchar(50)"                                      json:"category"`
	Type        string    `gorm:"type:varchar(50)"                                      json:"type"`
	Icon        string    `gorm:"type:varchar(100)"                                     json:"icon"`
	Date        time.Time `gorm:"type:timestamp with time zone"                          json:"date"`
	EventUserID string    `gorm:"type:varchar(36)"                                      json:"event_user_id"`
	Color       string    `gorm:"type:varchar(20)"                                      json:"color"`

	// Relaciones
	TaskID                  string `gorm:"type:varchar(36)" json:"task_id"`
	FollowUpID              string `gorm:"type:varchar(36)" json:"follow_up_id"`
	EntityLetterID          string `gorm:"type:varchar(36)" json:"entity_letter_id"`
	BarrierID               string `gorm:"type:varchar(36)" json:"barrier_id"`
	EmergencyMeasureID      string `gorm:"type:varchar(36)" json:"emergency_measure_id"`
	PsychosocialSupportID   string `gorm:"type:varchar(36)" json:"psychosocial_support_id"`
	EconomicStabilizationID string `gorm:"type:varchar(36)" json:"economic_stabilization_id"`
	ArticulatingMechanismID string `gorm:"type:varchar(36)" json:"articulating_mechanism_id"`

	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (CaseTimelineEvent) TableName() string { return "salvia.case_timeline_event" }
