package service

import (
	"bitsflow/internal/models"
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
)

var (
	// ErrAlertaInminenteInvalida: faltan el caso, el actor o el destino.
	ErrAlertaInminenteInvalida = errors.New("form_service: alerta inminente inválida")
	// ErrAlertaInminenteSinMedidas: la remisión a Medidas de Emergencia exige al menos una medida.
	ErrAlertaInminenteSinMedidas = errors.New("form_service: la alerta a medidas de emergencia necesita al menos una medida")
)

const (
	AlertaInminenteDestinoMedidas     = "medidas"
	AlertaInminenteDestinoPsicosocial = "psicosocial"
)

// RemisionRiesgoInminenteInput es lo que pide el botón flotante de Alerta Inminente.
type RemisionRiesgoInminenteInput struct {
	CaseID      string
	ActorID     string
	Destination string   // medidas | psicosocial
	Medidas     []string // solo para medidas
	Detalle     string   // situación, criterios y observación, en texto
}

// RemisionRiesgoInminenteResult identifica la remisión creada.
type RemisionRiesgoInminenteResult struct {
	ReferralType string // medidas | psicosocial
	ReferralID   string
}

// CrearRemisionRiesgoInminente abre una remisión con la marca de riesgo inminente:
//   - medidas: igual que una remisión a Medidas de Emergencia con riesgo inminente (por decidir vía).
//   - psicosocial: remisión psicosocial abierta y marcada; no pasa por los puntos de criterios
//     de la remisión normal, porque aquí aplican los criterios de la alerta.
func (s *formService) CrearRemisionRiesgoInminente(ctx context.Context, in RemisionRiesgoInminenteInput) (*RemisionRiesgoInminenteResult, error) {
	in.CaseID, in.ActorID = strings.TrimSpace(in.CaseID), strings.TrimSpace(in.ActorID)
	if in.CaseID == "" || in.ActorID == "" {
		return nil, ErrAlertaInminenteInvalida
	}
	if s.caseRepo != nil {
		if _, err := s.caseRepo.FindByICode(ctx, in.CaseID); err != nil {
			return nil, ErrCaseNotFound
		}
	}
	switch in.Destination {
	case AlertaInminenteDestinoMedidas:
		medidas := make([]string, 0, len(in.Medidas))
		for _, m := range in.Medidas {
			if m = strings.TrimSpace(m); m != "" {
				medidas = append(medidas, m)
			}
		}
		if len(medidas) == 0 {
			return nil, ErrAlertaInminenteSinMedidas
		}
		id, err := s.createEmergencyMeasureReferralID(ctx, in.CaseID, nil, in.ActorID, medidas, true, false)
		if err != nil {
			return nil, fmt.Errorf("CrearRemisionRiesgoInminente: medidas: %w", err)
		}
		return &RemisionRiesgoInminenteResult{ReferralType: AlertaInminenteDestinoMedidas, ReferralID: id}, nil
	case AlertaInminenteDestinoPsicosocial:
		return s.crearRemisionPsicosocialInminente(ctx, in)
	}
	return nil, ErrAlertaInminenteInvalida
}

func (s *formService) crearRemisionPsicosocialInminente(ctx context.Context, in RemisionRiesgoInminenteInput) (*RemisionRiesgoInminenteResult, error) {
	if s.psychosocialSupportRepo == nil {
		return nil, fmt.Errorf("CrearRemisionRiesgoInminente: repositorio psicosocial no configurado")
	}
	actor := in.ActorID
	ps := &models.PsychosocialSupport{
		CaseID:          in.CaseID,
		Type:            "derivacion",
		Status:          models.PsychosocialSupportStatusAbierto,
		SubmittedBy:     &actor,
		SubmittedByTeam: s.submittedByTeam(ctx, actor),
	}
	if d := strings.TrimSpace(in.Detalle); d != "" {
		ps.ReferralEvidence = &d
	}
	if err := s.psychosocialSupportRepo.Create(ctx, ps); err != nil {
		return nil, fmt.Errorf("CrearRemisionRiesgoInminente: psicosocial: %w", err)
	}
	if s.caseTaskRepo != nil {
		psID := ps.ID
		task := &models.CaseTask{
			Category:              "Psicosocial",
			Type:                  "validar_remision",
			Description:           "Validar que remision a psicosocial es valida",
			Status:                models.CaseTaskStatusToDo,
			CaseID:                in.CaseID,
			PsychosocialSupportID: &psID,
		}
		if err := s.caseTaskRepo.Create(ctx, task); err != nil {
			log.Printf("[CrearRemisionRiesgoInminente] WARN: no se pudo crear la tarea de validación (psychosocial_support=%s): %v", ps.ID, err)
		}
	}
	if s.caseTimelineRepo != nil {
		now := time.Now()
		event := &models.CaseTimelineEvent{
			CaseID:      in.CaseID,
			Category:    models.TimelineCategoryGeneral,
			Type:        models.TimelineTypeRemisionEquipos,
			Icon:        models.TimelineIconRegistro,
			Date:        now,
			Description: "Alerta inminente: remisión a Atención Psicosocial con riesgo inminente",
			EventUserID: actor,
			Color:       models.TimelineColorOrange,
			CreatedAt:   now,
		}
		if err := s.caseTimelineRepo.Create(ctx, event); err != nil {
			log.Printf("[CrearRemisionRiesgoInminente] WARN: no se pudo crear el evento del timeline (caso %s): %v", in.CaseID, err)
		}
	}
	return &RemisionRiesgoInminenteResult{ReferralType: AlertaInminenteDestinoPsicosocial, ReferralID: ps.ID}, nil
}
