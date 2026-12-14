package repository

import (
	"bitsflow/internal/businessdays"
	"bitsflow/internal/models"
	"strings"
	"time"
)

// FollowUpScheduledDay es la versión en Go de followUpScheduledDayExpr (misma regla
// de día programado): medianoche UTC exacta = fecha sin hora → día UTC, salvo que
// scheduled_time empiece por 19:00 (hora real en Colombia); todo lo demás → día en
// Bogotá. Si cambia una de las dos, debe cambiar la otra.
func FollowUpScheduledDay(scheduledDate time.Time, scheduledTime string) businessdays.Day {
	u := scheduledDate.UTC()
	if u.Hour() == 0 && u.Minute() == 0 && u.Second() == 0 && u.Nanosecond() == 0 &&
		!strings.HasPrefix(scheduledTime, "19:00") {
		return businessdays.DayOf(u)
	}
	return businessdays.DayOf(scheduledDate.In(businessdays.Bogota))
}

// FollowUpFormDeadline es el instante hasta el cual puede terminarse un seguimiento
// con el formulario iniciado: las 12:00 m. (hora Colombia) del siguiente día hábil
// después de su día programado. Es la única definición del plazo; el frontend recibe
// este valor en FollowUpV2.FormDeadline y no recalcula festivos.
func FollowUpFormDeadline(f models.FollowUpV2) time.Time {
	return businessdays.Deadline(FollowUpScheduledDay(f.ScheduledDate, f.ScheduledTime))
}

// FillFollowUpFormDeadlines completa el campo virtual FormDeadline de cada seguimiento.
func FillFollowUpFormDeadlines(items []models.FollowUpV2) {
	for i := range items {
		d := FollowUpFormDeadline(items[i])
		items[i].FormDeadline = &d
	}
}
