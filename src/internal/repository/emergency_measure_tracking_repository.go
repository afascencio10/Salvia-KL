package repository

import (
	"bitsflow/internal/models"
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Errores de la pestaña "Medidas de emergencia". El servicio los traduce.
var (
	ErrMeasureNotInReferral   = errSentinel("la medida no pertenece a la remisión")
	ErrMeasureProgressNot100  = errSentinel("la medida solo se marca como otorgada con avance de 100")
	ErrMeasureAlreadyGranted  = errSentinel("la medida ya está otorgada")
	ErrMeasureNotGrantable    = errSentinel("la medida no está activa y no se puede marcar como otorgada")
	ErrMeasureProgressInvalid = errSentinel("el avance debe ser un entero entre 0 y 100")
	ErrQuoteWindowClosed      = errSentinel("las cotizaciones solo se pueden cargar mientras la remisión está por cotizar y tiene una tarea de cargar cotizaciones pendiente")
	ErrMeasureNotQuotable     = errSentinel("la medida no está activa, no se puede cotizar")
	ErrMeasureQuoteApproved   = errSentinel("la cotización de esta medida ya fue aprobada por Supervisión del Convenio y no se puede modificar")
)

// EmergencyMeasureTrackingRepository lee y escribe la trazabilidad de las
// medidas de una remisión. La tabla de eventos es append-only: solo se inserta.
type EmergencyMeasureTrackingRepository interface {
	// ListMeasures devuelve las medidas de la remisión (referral_id), en orden de creación.
	ListMeasures(ctx context.Context, referralID string) ([]models.EmergencyMeasure, error)
	// ListEvents devuelve los eventos guardados de las medidas de la remisión, del más viejo al más nuevo.
	ListEvents(ctx context.Context, referralID string) ([]models.EmergencyMeasureEvent, error)
	// ListTasks devuelve las tareas de la remisión de los tipos dados (para derivar hitos).
	ListTasks(ctx context.Context, referralID string, types []string) ([]models.CaseTask, error)
	// AddComment inserta un comentario nuevo. Nunca actualiza uno existente.
	AddComment(ctx context.Context, referralID, measureID string, ev *models.EmergencyMeasureEvent) error
	// SetProgress cambia el avance de la medida y registra el evento. changed es false si el valor no cambió.
	SetProgress(ctx context.Context, referralID, measureID string, percent int, actorID, actorName string) (changed bool, err error)
	// MarkGranted pasa SOLO esa medida a otorgada (ENTREGADA) y registra el evento.
	// No toca la remisión ni ninguna tarea.
	MarkGranted(ctx context.Context, referralID, measureID, actorID, actorName string) error
	// QuoteWindowOpen es true si la remisión está en por_cotizar y tiene una tarea
	// cargar_cotizaciones en ToDo (única condición en la que se puede cotizar).
	QuoteWindowOpen(ctx context.Context, referralID string) (bool, error)
	// SaveQuote guarda la cotización vigente de la medida y registra el evento
	// "cotizacion", todo en una transacción que re-valida la ventana de cotización.
	SaveQuote(ctx context.Context, referralID, measureID string, value float64, comment, link, actorID, actorName string) error
	// RecordQuoteSent inserta los eventos "cotizacion_enviada" dentro de la
	// transacción que cierra la tarea (tx la entrega el servicio de tareas).
	RecordQuoteSent(tx *gorm.DB, events []models.EmergencyMeasureEvent) error
}

type emergencyMeasureTrackingRepository struct {
	db *gorm.DB
}

func NewEmergencyMeasureTrackingRepository(db *gorm.DB) EmergencyMeasureTrackingRepository {
	return &emergencyMeasureTrackingRepository{db: db}
}

func (r *emergencyMeasureTrackingRepository) ListMeasures(ctx context.Context, referralID string) ([]models.EmergencyMeasure, error) {
	var out []models.EmergencyMeasure
	err := r.db.WithContext(ctx).
		Where("referral_id::text = ?", strings.TrimSpace(referralID)).
		Order("created_at ASC, id ASC").
		Find(&out).Error
	return out, err
}

func (r *emergencyMeasureTrackingRepository) ListEvents(ctx context.Context, referralID string) ([]models.EmergencyMeasureEvent, error) {
	var out []models.EmergencyMeasureEvent
	err := r.db.WithContext(ctx).
		Where("referral_id::text = ?", strings.TrimSpace(referralID)).
		Order("created_at ASC, id ASC").
		Find(&out).Error
	return out, err
}

func (r *emergencyMeasureTrackingRepository) ListTasks(ctx context.Context, referralID string, types []string) ([]models.CaseTask, error) {
	var out []models.CaseTask
	err := r.db.WithContext(ctx).
		Where("emergency_measure_referral_id::text = ? AND type IN ?", strings.TrimSpace(referralID), types).
		Order("COALESCE(completed_at, created_at) ASC, created_at ASC").
		Find(&out).Error
	return out, err
}

// lockMeasure lee la medida de la remisión con bloqueo de fila. ErrMeasureNotInReferral si no coincide.
func lockMeasure(tx *gorm.DB, referralID, measureID string) (*models.EmergencyMeasure, error) {
	var m models.EmergencyMeasure
	res := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id::text = ? AND referral_id::text = ?", strings.TrimSpace(measureID), strings.TrimSpace(referralID)).
		Limit(1).
		Find(&m)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrMeasureNotInReferral
	}
	return &m, nil
}

func (r *emergencyMeasureTrackingRepository) AddComment(ctx context.Context, referralID, measureID string, ev *models.EmergencyMeasureEvent) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m, err := lockMeasure(tx, referralID, measureID)
		if err != nil {
			return err
		}
		ev.MeasureID = m.ID
		ev.ReferralID = strings.TrimSpace(referralID)
		ev.Type = models.EmergencyMeasureEventComentario
		ev.CreatedAt = time.Now()
		return tx.Create(ev).Error
	})
}

func (r *emergencyMeasureTrackingRepository) SetProgress(ctx context.Context, referralID, measureID string, percent int, actorID, actorName string) (bool, error) {
	if percent < 0 || percent > 100 {
		return false, ErrMeasureProgressInvalid
	}
	changed := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m, err := lockMeasure(tx, referralID, measureID)
		if err != nil {
			return err
		}
		if m.ProgressPercent == percent {
			return nil
		}
		before, after := m.ProgressPercent, percent
		if err := tx.Model(&models.EmergencyMeasure{}).
			Where("id::text = ?", m.ID).
			Updates(map[string]interface{}{"progress_percent": percent, "updated_at": time.Now()}).Error; err != nil {
			return err
		}
		changed = true
		return tx.Create(&models.EmergencyMeasureEvent{
			MeasureID:     m.ID,
			ReferralID:    strings.TrimSpace(referralID),
			Type:          models.EmergencyMeasureEventAvance,
			PercentBefore: &before,
			PercentAfter:  &after,
			ActorID:       actorID,
			ActorName:     actorName,
			CreatedAt:     time.Now(),
		}).Error
	})
	return changed, err
}

// quoteWindowOpen consulta la ventana de cotización con el db/tx dado.
func quoteWindowOpen(db *gorm.DB, referralID string) (bool, error) {
	var n int64
	err := db.Raw(`
		SELECT COUNT(*) FROM salvia.emergency_measure_referral r
		WHERE r.id::text = ?
		  AND r.status = ?
		  AND r.deleted_at IS NULL
		  AND EXISTS (
		    SELECT 1 FROM salvia.case_task t
		    WHERE t.emergency_measure_referral_id::text = r.id::text
		      AND t.type = ?
		      AND t.status = ?
		      AND t.deleted_at IS NULL
		  )
	`, strings.TrimSpace(referralID), models.EmergencyReferralStatusPorCotizar,
		models.CaseTaskTypeCargarCotizaciones, models.CaseTaskStatusToDo).Scan(&n).Error
	return n > 0, err
}

func (r *emergencyMeasureTrackingRepository) QuoteWindowOpen(ctx context.Context, referralID string) (bool, error) {
	return quoteWindowOpen(r.db.WithContext(ctx), referralID)
}

func (r *emergencyMeasureTrackingRepository) SaveQuote(ctx context.Context, referralID, measureID string, value float64, comment, link, actorID, actorName string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m, err := lockMeasure(tx, referralID, measureID)
		if err != nil {
			return err
		}
		open, err := quoteWindowOpen(tx, referralID)
		if err != nil {
			return err
		}
		if !open {
			return ErrQuoteWindowClosed
		}
		if m.Status != models.EmergencyMeasureStatusActive {
			return ErrMeasureNotQuotable
		}
		if m.QuoteStatus != nil && *m.QuoteStatus == models.EmergencyMeasureQuoteAprobada {
			return ErrMeasureQuoteApproved
		}
		if err := tx.Model(&models.EmergencyMeasure{}).
			Where("id::text = ?", m.ID).
			Updates(map[string]interface{}{
				"quoted_value":  value,
				"quote_comment": comment,
				"quote_link":    link,
				"updated_at":    time.Now(),
			}).Error; err != nil {
			return err
		}
		v := value
		return tx.Create(&models.EmergencyMeasureEvent{
			MeasureID:   m.ID,
			ReferralID:  strings.TrimSpace(referralID),
			Type:        models.EmergencyMeasureEventCotizacion,
			Text:        comment,
			QuotedValue: &v,
			QuoteLink:   link,
			ActorID:     actorID,
			ActorName:   actorName,
			CreatedAt:   time.Now(),
		}).Error
	})
}

func (r *emergencyMeasureTrackingRepository) RecordQuoteSent(tx *gorm.DB, events []models.EmergencyMeasureEvent) error {
	if len(events) == 0 {
		return nil
	}
	return tx.Create(&events).Error
}

func (r *emergencyMeasureTrackingRepository) MarkGranted(ctx context.Context, referralID, measureID, actorID, actorName string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m, err := lockMeasure(tx, referralID, measureID)
		if err != nil {
			return err
		}
		if m.ProgressPercent != 100 {
			return ErrMeasureProgressNot100
		}
		switch m.Status {
		case models.EmergencyMeasureStatusEntregada:
			return ErrMeasureAlreadyGranted
		case models.EmergencyMeasureStatusActive:
		default:
			return ErrMeasureNotGrantable
		}
		// Solo esta fila: ni la remisión ni case_task se tocan aquí.
		res := tx.Model(&models.EmergencyMeasure{}).
			Where("id::text = ? AND status = ?", m.ID, models.EmergencyMeasureStatusActive).
			Updates(map[string]interface{}{"status": models.EmergencyMeasureStatusEntregada, "updated_at": time.Now()})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrMeasureAlreadyGranted
		}
		pct := 100
		return tx.Create(&models.EmergencyMeasureEvent{
			MeasureID:    m.ID,
			ReferralID:   strings.TrimSpace(referralID),
			Type:         models.EmergencyMeasureEventOtorgada,
			PercentAfter: &pct,
			ActorID:      actorID,
			ActorName:    actorName,
			CreatedAt:    time.Now(),
		}).Error
	})
}
