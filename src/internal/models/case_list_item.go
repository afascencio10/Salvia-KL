package models

import "time"

// OpenBarrierItem barrera OPEN asociada a un caso en el listado (E-01).
type OpenBarrierItem struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Sector string `json:"sector"`
}

// CaseListItem representa un caso en la respuesta de GET /api/v1/cases/list.
type CaseListItem struct {
	ID           int64     `json:"id"`
	ICode        string    `json:"i_code"`
	Names        string    `json:"names"`
	LastNames    string    `json:"lastNames"`
	DocNumber    string    `json:"docNumber"`
	VictimPhone  string    `json:"victimPhone"`
	CreationDate time.Time `json:"creationDate"`
	// CreationDateCO y NextFollowUpDateCO son las mismas fechas ya formateadas en hora
	// Colombia (America/Bogota) como string "YYYY-MM-DD" desde el SQL. El frontend debe
	// mostrarlas tal cual, sin re-convertir con new Date(), para evitar el desfase de un
	// día que ocurría al interpretar el timestamp en UTC o en la zona del navegador.
	CreationDateCO          string     `json:"creationDateCO"`
	Status                  string     `json:"status"`
	OwnerNames              string     `json:"ownerNames"`
	OwnerLastNames          string     `json:"ownerLastNames"`
	OwnerTeam               string     `json:"ownerTeam"`
	CaseTeam                string     `json:"caseTeam"` // victim_case.victim_case_team (E-11)
	RiskStatus              *string    `json:"riskStatus"`
	NextFollowUpDate        *time.Time `json:"nextFollowUpDate"`
	NextFollowUpDateCO      string     `json:"nextFollowUpDateCO"`
	CompletedFollowUpsCount int        `json:"completedFollowUpsCount"`
	// LastExecutedFollowUpDateCO es el día en Colombia (YYYY-MM-DD) del follow_up_v2
	// REALIZADO más reciente, según completed_at. Vacío si no hay.
	LastExecutedFollowUpDateCO string `json:"lastExecutedFollowUpDateCO"`
	// CurrentContactAttempts es el attempts del seguimiento en curso
	// (PENDIENTE o REPROGRAMADO más antiguo). nil si no hay seguimiento abierto.
	CurrentContactAttempts *int `json:"currentContactAttempts"`
	// LastUrgentAlertDateCO día en Colombia (YYYY-MM-DD) de la alerta inminente más
	// reciente del caso (salvia.urgent_alert). Vacío si nunca tuvo alertas.
	LastUrgentAlertDateCO string `json:"lastUrgentAlertDateCO"`
	// UrgentAlertsCount cantidad de alertas inminentes registradas en el caso.
	UrgentAlertsCount int               `json:"urgentAlertsCount"`
	OpenBarriers      []OpenBarrierItem `json:"openBarriers"`
}
