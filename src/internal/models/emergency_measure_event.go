package models

import "time"

// Tipos de evento de la trazabilidad de una medida de emergencia.
const (
	EmergencyMeasureEventComentario = "comentario"
	EmergencyMeasureEventAvance     = "avance"
	EmergencyMeasureEventOtorgada   = "otorgada"
	// cotizacion: cada guardado de la cotización de la medida (valor, comentario, link).
	EmergencyMeasureEventCotizacion = "cotizacion"
	// cotizacion_enviada: las cotizaciones de la remisión se enviaron a aprobación.
	EmergencyMeasureEventCotizacionEnviada = "cotizacion_enviada"
)

// EmergencyMeasureEvent es un evento guardado de la trazabilidad de una medida
// (comentario, cambio de porcentaje o marcada como otorgada). Es append-only:
// el código solo inserta y lee; no hay update ni delete sobre esta tabla.
// No tiene DeletedAt a propósito.
type EmergencyMeasureEvent struct {
	ID            string `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	MeasureID     string `gorm:"type:uuid;not null;index;column:measure_id" json:"measureId"`
	ReferralID    string `gorm:"type:uuid;not null;index;column:referral_id" json:"referralId"`
	Type          string `gorm:"type:varchar(20);not null" json:"type"`
	Text          string `gorm:"type:text" json:"text"`
	PercentBefore *int   `gorm:"column:percent_before" json:"percentBefore,omitempty"`
	PercentAfter  *int   `gorm:"column:percent_after" json:"percentAfter,omitempty"`
	// Solo eventos de cotización: valor y link (el comentario va en Text).
	QuotedValue *float64  `gorm:"column:quoted_value;type:numeric(18,2)" json:"quotedValue,omitempty"`
	QuoteLink   string    `gorm:"column:quote_link;type:text" json:"quoteLink,omitempty"`
	ActorID     string    `gorm:"type:varchar(36);column:actor_id" json:"actorId"`
	ActorName   string    `gorm:"type:varchar(255);column:actor_name" json:"actorName"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (EmergencyMeasureEvent) TableName() string { return "salvia.emergency_measure_event" }
