package models

import (
	"time"

	"gorm.io/datatypes"
)

// ImminentAlert guarda el detalle de una Alerta Inminente: lo que reportó el profesional
// (situación, criterios, observación). La alerta se gestiona como una remisión del caso
// (Medidas de Emergencia o Psicosocial, con la marca de riesgo inminente): el estado y quien
// la atiende viven en la remisión, no aquí.
type ImminentAlert struct {
	ID   string `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Code string `gorm:"type:varchar(20);not null;uniqueIndex"          json:"code"` // AI-AAAAMMDD-NN

	CaseID        *string `gorm:"type:varchar(36);index;column:case_id" json:"caseId,omitempty"`
	CaseAgentName string  `gorm:"type:varchar(200);column:case_agent_name" json:"caseAgentName"`

	// Datos de la víctima: solo las alertas anteriores a la remisión los traen; ahora salen del caso.
	VictimName     string `gorm:"type:varchar(200);not null;column:victim_name" json:"victimName"`
	VictimPhone    string `gorm:"type:varchar(40);not null;column:victim_phone" json:"victimPhone"`
	VictimLocation string `gorm:"type:varchar(200);column:victim_location"      json:"victimLocation"`
	VictimAddress  string `gorm:"type:varchar(300);column:victim_address"       json:"victimAddress"`

	// Destination: "psicosocial" o "medidas".
	Destination string         `gorm:"type:varchar(20);not null;index" json:"destination"`
	Scenario    string         `gorm:"type:varchar(200);not null"      json:"scenario"`
	Criteria    datatypes.JSON `gorm:"type:jsonb"                      json:"criteria"` // {"generales":[],"rutas":[],"poblacion":[]}
	Observation string         `gorm:"type:text"                       json:"observation"`

	// Status, TakenBy* y AttendedAt son del circuito anterior a la remisión; no se usan en las nuevas.
	Status string `gorm:"type:varchar(20);not null;default:'pending';index" json:"status"`

	// Remisión que gestiona la alerta: ReferralType "medidas" (emergency_measure_referral)
	// o "psicosocial" (psychosocial_support).
	ReferralType string  `gorm:"type:varchar(20);column:referral_type;index" json:"referralType,omitempty"`
	ReferralID   *string `gorm:"type:varchar(36);column:referral_id;index"   json:"referralId,omitempty"`

	CreatedByID   string `gorm:"type:varchar(36);not null;column:created_by_id" json:"createdById"`
	CreatedByName string `gorm:"type:varchar(200);column:created_by_name"       json:"createdByName"`
	CreatedByRole string `gorm:"type:varchar(10);column:created_by_role"        json:"createdByRole"`

	TakenByID   *string    `gorm:"type:varchar(36);column:taken_by_id"   json:"takenById,omitempty"`
	TakenByName *string    `gorm:"type:varchar(200);column:taken_by_name" json:"takenByName,omitempty"`
	TakenAt     *time.Time `gorm:"column:taken_at"                        json:"takenAt,omitempty"`
	AttendedAt  *time.Time `gorm:"column:attended_at"                     json:"attendedAt,omitempty"`

	// History: [{"ts":"RFC3339","by":"nombre (rol)","action":"texto"}]
	History datatypes.JSON `gorm:"type:jsonb" json:"history"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (ImminentAlert) TableName() string { return "salvia.imminent_alert" }

const (
	ImminentAlertPending    = "pending"
	ImminentAlertInProgress = "in_progress"
	ImminentAlertAttended   = "attended"

	ImminentAlertToPsychosocial = "psicosocial"
	ImminentAlertToMeasures     = "medidas"
)
