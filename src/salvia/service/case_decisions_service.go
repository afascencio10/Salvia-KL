package service

import (
	"bitsflow/internal/models"
	"bitsflow/internal/repository"
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

// ErrDecisionsTooMany se devuelve cuando los filtros traen más casos que el Excel admite.
var ErrDecisionsTooMany = errors.New("Hay más de 5000 casos con los filtros actuales. Acote la búsqueda e intente de nuevo.")

// CaseDecisionsService descarga el Excel de decisiones y aplica el archivo de vuelta.
type CaseDecisionsService interface {
	Export(ctx context.Context, input CasesListInput) (*excelize.File, error)
	Preview(ctx context.Context, file []byte) (DecisionPreview, error)
	Apply(ctx context.Context, file []byte, actorID, actorName string) (DecisionApplyResult, error)
}

type caseDecisionsService struct {
	repo repository.CaseDecisionsRepository
	db   *gorm.DB
}

func NewCaseDecisionsService(repo repository.CaseDecisionsRepository, db *gorm.DB) CaseDecisionsService {
	return &caseDecisionsService{repo: repo, db: db}
}

func (s *caseDecisionsService) Export(ctx context.Context, input CasesListInput) (*excelize.File, error) {
	rows, err := s.repo.ListForExport(ctx, decisionListFilters(input), DecisionMaxRows+1)
	if err != nil {
		return nil, err
	}
	if len(rows) > DecisionMaxRows {
		return nil, ErrDecisionsTooMany
	}
	agents, err := s.repo.ListActiveOperators(ctx)
	if err != nil {
		return nil, err
	}
	return BuildDecisionExcel(rows, agents)
}

func (s *caseDecisionsService) Preview(ctx context.Context, file []byte) (DecisionPreview, error) {
	plan, err := s.planFromFile(ctx, file)
	if err != nil {
		return DecisionPreview{}, err
	}
	return plan.preview(), nil
}

func (s *caseDecisionsService) Apply(ctx context.Context, file []byte, actorID, actorName string) (DecisionApplyResult, error) {
	plan, err := s.planFromFile(ctx, file)
	if err != nil {
		return DecisionApplyResult{}, err
	}
	actorName = strings.TrimSpace(actorName)
	if actorName == "" {
		actorName = "Supervisor"
	}

	result := DecisionApplyResult{
		Skipped: plan.Skipped,
		Errors:  append([]DecisionRowError{}, plan.Errors...),
	}
	for _, change := range plan.Changes {
		if err := s.applyOne(ctx, change, strings.TrimSpace(actorID), actorName); err != nil {
			log.Printf("[case-decisions] no se pudo actualizar case=%s fila=%d: %v", change.CaseID, change.Row, err)
			result.Errors = append(result.Errors, DecisionRowError{
				Row:      change.Row,
				CaseID:   change.CaseID,
				Document: change.Document,
				Message:  "No se pudo actualizar el caso.",
			})
			continue
		}
		result.Updated++
	}
	shown, count := capDecisionErrors(result.Errors)
	result.Errors = shown
	result.ErrorCount = count
	return result, nil
}

func (s *caseDecisionsService) planFromFile(ctx context.Context, file []byte) (DecisionPlan, error) {
	rows, err := parseDecisionBytes(file)
	if err != nil {
		return DecisionPlan{}, err
	}
	if len(rows) == 0 {
		return DecisionPlan{Errors: []DecisionRowError{}}, nil
	}

	caseIDs := uniqueDecisionIDs(rows, func(row DecisionSheetRow) string { return row.CaseID })
	agentEmails := uniqueDecisionIDs(rows, func(row DecisionSheetRow) string { return normalizeDecisionEmail(row.AgentEmail) })

	currentRows, err := s.repo.LoadCurrent(ctx, caseIDs)
	if err != nil {
		return DecisionPlan{}, err
	}
	agentRows, err := s.repo.FindAgentsByEmails(ctx, agentEmails)
	if err != nil {
		return DecisionPlan{}, err
	}

	current := make(map[string]DecisionCurrent, len(currentRows))
	for _, row := range currentRows {
		current[row.ICode] = DecisionCurrent{Status: row.Status, AgentID: row.AgentID, DocNumber: row.DocNumber}
	}
	agents := map[string][]DecisionAgent{}
	seen := map[string]map[string]struct{}{}
	for _, row := range agentRows {
		email := normalizeDecisionEmail(row.Email)
		if email == "" || strings.TrimSpace(row.ICode) == "" {
			continue
		}
		if seen[email] == nil {
			seen[email] = map[string]struct{}{}
		}
		if _, ok := seen[email][row.ICode]; ok {
			continue
		}
		seen[email][row.ICode] = struct{}{}
		agents[email] = append(agents[email], DecisionAgent{
			ICode:    row.ICode,
			FullName: row.FullName,
			Team:     row.Team,
			Active:   row.Status == "e",
		})
	}
	return ClassifyDecisionRows(rows, current, agents), nil
}

func (s *caseDecisionsService) applyOne(ctx context.Context, change DecisionChange, actorID, actorName string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		timeline := repository.NewCaseTimelineEventRepository(tx)
		logRepo := repository.NewAppLogRepository(tx)
		now := time.Now()

		if change.ClearAgent {
			if err := tx.WithContext(ctx).Exec(
				`UPDATE salvia.victim_case SET agent_id = '' WHERE victim_case_i_code = ?`,
				change.CaseID,
			).Error; err != nil {
				return err
			}
			if err := tx.WithContext(ctx).Exec(`
				UPDATE salvia.follow_up_v2
				SET agent_id = '',
				    updated_at = ?
				WHERE case_id = ?
				  AND status NOT IN ('REALIZADO', 'CERRADO')
				  AND deleted_at IS NULL
			`, now, change.CaseID).Error; err != nil {
				return err
			}
			description := fmt.Sprintf(
				"Caso dejado sin agente por %s mediante importación de decisiones. Deja de verse en la lista del agente anterior. Los seguimientos pendientes también quedan sin agente.",
				actorName,
			)
			if err := timeline.Create(ctx, &models.CaseTimelineEvent{
				CaseID:      change.CaseID,
				EventType:   models.TimelineEventReasignacion,
				Category:    models.TimelineCategorySeguimientos,
				Type:        models.TimelineTypeReasignacionCaso,
				Icon:        models.TimelineIconReasignacion,
				Color:       models.TimelineColorBlue,
				Date:        now,
				Description: description,
				ActorID:     actorID,
				ActorName:   actorName,
				EventUserID: actorID,
				CreatedAt:   now,
			}); err != nil {
				return err
			}
			if err := logRepo.Log(ctx, change.CaseID, "Importación de decisiones: agente retirado", map[string]interface{}{
				"previousAgent": change.AgentFrom,
				"actorICode":    actorID,
				"actorName":     actorName,
			}); err != nil {
				return err
			}
		} else if change.AgentTo != "" {
			reassign := repository.NewCasesReassignRepository(tx)
			if err := reassign.UpdateVictimCaseAgent(ctx, change.CaseID, change.AgentTo, change.AgentTeam); err != nil {
				return err
			}
			if _, err := reassign.UpdateFollowUpsForReassign(ctx, change.CaseID, change.AgentTo, change.AgentTeam); err != nil {
				return err
			}
			description := fmt.Sprintf(
				"Caso reasignado a %s por %s mediante importación de decisiones.",
				change.AgentName,
				actorName,
			)
			if err := timeline.Create(ctx, &models.CaseTimelineEvent{
				CaseID:      change.CaseID,
				EventType:   models.TimelineEventReasignacion,
				Category:    models.TimelineCategorySeguimientos,
				Type:        models.TimelineTypeReasignacionCaso,
				Icon:        models.TimelineIconReasignacion,
				Color:       models.TimelineColorBlue,
				Date:        now,
				Description: description,
				ActorID:     actorID,
				ActorName:   actorName,
				EventUserID: actorID,
				CreatedAt:   now,
			}); err != nil {
				return err
			}
			if err := logRepo.Log(ctx, change.CaseID, "Importación de decisiones: agente actualizado", map[string]interface{}{
				"agentICode": change.AgentTo,
				"agentName":  change.AgentName,
				"team":       change.AgentTeam,
				"actorICode": actorID,
				"actorName":  actorName,
			}); err != nil {
				return err
			}
		}

		if change.StatusTo != "" {
			if err := tx.WithContext(ctx).Exec(
				`UPDATE salvia.victim_case SET victim_case_status = ? WHERE victim_case_i_code = ?`,
				change.StatusTo, change.CaseID,
			).Error; err != nil {
				return err
			}
			description := fmt.Sprintf(
				"Estado actualizado de %s a %s por %s mediante importación de decisiones. No ejecuta el cierre formal ni modifica los seguimientos.",
				DecisionStatusLabel(change.StatusFrom),
				DecisionStatusLabel(change.StatusTo),
				actorName,
			)
			if change.StatusTo == "cd" {
				description += " Los seguimientos pendientes siguen abiertos."
			}
			if err := timeline.Create(ctx, &models.CaseTimelineEvent{
				CaseID:      change.CaseID,
				EventType:   models.TimelineEventEstadoCambio,
				Category:    models.TimelineCategoryGeneral,
				Type:        models.TimelineTypeCambioEstado,
				Icon:        models.TimelineIconEstado,
				Color:       models.TimelineColorOrange,
				Date:        now,
				Description: description,
				ActorID:     actorID,
				ActorName:   actorName,
				EventUserID: actorID,
				CreatedAt:   now,
			}); err != nil {
				return err
			}
			if err := logRepo.Log(ctx, change.CaseID, "Importación de decisiones: estado actualizado", map[string]interface{}{
				"from":       change.StatusFrom,
				"to":         change.StatusTo,
				"actorICode": actorID,
				"actorName":  actorName,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func decisionListFilters(input CasesListInput) repository.CasesListFilters {
	sort := input.Sort
	if sort != "next_follow_up" {
		sort = "registration_date"
	}
	order := input.Order
	if order != "asc" {
		order = "desc"
	}
	return repository.CasesListFilters{
		FilterKey:                         input.FilterKey,
		FilterValue:                       input.FilterValue,
		ChipFilter:                        input.ChipFilter,
		DropdownFilterKey:                 input.DropdownFilterKey,
		DropdownFilterValue:               input.DropdownFilterValue,
		FilterRiesgo:                      input.FilterRiesgo,
		FilterEquipo:                      input.FilterEquipo,
		FilterSeguimientosEjecutados:      input.FilterSeguimientosEjecutados,
		FilterEstadoCaso:                  input.FilterEstadoCaso,
		GroupFormStatusesWithActive:       true,
		FilterBarrerasActivas:             input.FilterBarrerasActivas,
		FilterSinAsignar:                  strings.TrimSpace(input.FilterSinAsignar),
		FilterAgenteInactivo:              strings.TrimSpace(input.FilterAgenteInactivo),
		FilterFechaRegistroDesde:          input.FilterFechaRegistroDesde,
		FilterFechaRegistroHasta:          input.FilterFechaRegistroHasta,
		FilterFechaUltimoSeguimientoDesde: input.FilterFechaUltimoSeguimientoDesde,
		FilterFechaUltimoSeguimientoHasta: input.FilterFechaUltimoSeguimientoHasta,
		Search:                            strings.TrimSpace(input.Search),
		Sort:                              sort,
		Order:                             order,
	}
}

func uniqueDecisionIDs(rows []DecisionSheetRow, pick func(DecisionSheetRow) string) []string {
	seen := make(map[string]struct{}, len(rows))
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		id := strings.TrimSpace(pick(row))
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
