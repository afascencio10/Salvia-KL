package models

import (
	"time"

	"gorm.io/datatypes"
)

// UrgentAlert es el registro del formulario de Alerta Inminente de un caso. Solo guarda
// lo que se diligenció: ya no crea remisiones ni tareas. Las preguntas y respuestas van
// en un único campo JSON (Respuestas) para que agregar una pregunta no cambie la tabla;
// FormVersion indica con qué versión del formulario se llenó.
type UrgentAlert struct {
	ID   string `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Code string `gorm:"type:varchar(20);not null;uniqueIndex"          json:"code"` // AI-AAAAMMDD-NN

	CaseID string `gorm:"type:varchar(36);not null;index;column:case_id" json:"caseId"`

	FormVersion int `gorm:"not null;default:1;column:form_version" json:"formVersion"`
	// Respuestas: [{"clave","pregunta","respuesta"}]; respuesta es texto o lista de textos.
	Respuestas datatypes.JSON `gorm:"type:jsonb;not null" json:"respuestas"`

	CreatedByID   string `gorm:"type:varchar(36);not null;column:created_by_id" json:"createdById"`
	CreatedByName string `gorm:"type:varchar(200);column:created_by_name"       json:"createdByName"`
	CreatedByRole string `gorm:"type:varchar(10);column:created_by_role"        json:"createdByRole"`

	CreatedAt time.Time `gorm:"index" json:"createdAt"`
}

func (UrgentAlert) TableName() string { return "salvia.urgent_alert" }

// UrgentAlertFormVersion es la versión actual del formulario de Alerta Inminente.
const UrgentAlertFormVersion = 1

// UrgentAlertRespuesta es una pregunta del formulario con su respuesta.
type UrgentAlertRespuesta struct {
	Clave     string      `json:"clave"`
	Pregunta  string      `json:"pregunta"`
	Respuesta interface{} `json:"respuesta"`
	// ID opcional de lo elegido (usuario del supervisor o del agente activador).
	ID string `json:"id,omitempty"`
}
