// Package businessdays calcula días hábiles de Colombia (lunes a viernes sin
// festivos) y el plazo de cierre de un día: las 12:00 m. (hora Colombia) del
// siguiente día hábil.
package businessdays

import "time"

// CutoffHour es la hora (hora Colombia) en que vence el plazo del siguiente día hábil.
const CutoffHour = 12

// Bogota es la zona horaria de Colombia. Colombia no tiene horario de verano, así
// que un desfase fijo evita depender de la base de datos de zonas del sistema.
var Bogota = time.FixedZone("America/Bogota", -5*60*60)

// Day es un día calendario sin hora ni zona.
type Day struct {
	Year  int
	Month time.Month
	Day   int
}

// DayOf toma el día calendario de t tal como se ve en su propia zona.
func DayOf(t time.Time) Day {
	y, m, d := t.Date()
	return Day{y, m, d}
}

func (d Day) date() time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
}

// String devuelve el día como YYYY-MM-DD.
func (d Day) String() string { return d.date().Format("2006-01-02") }

// AddDays suma (o resta) días calendario.
func (d Day) AddDays(n int) Day { return DayOf(d.date().AddDate(0, 0, n)) }

// Weekday devuelve el día de la semana.
func (d Day) Weekday() time.Weekday { return d.date().Weekday() }

// easter calcula el domingo de Pascua gregoriano (algoritmo de Meeus/Jones/Butcher).
func easter(year int) Day {
	a := year % 19
	b := year / 100
	c := year % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := (h+l-7*m+114)%31 + 1
	return Day{year, time.Month(month), day}
}

// nextMonday devuelve el mismo día si es lunes; si no, el lunes siguiente (Ley Emiliani).
func nextMonday(d Day) Day {
	return d.AddDays((8 - int(d.Weekday())) % 7)
}

// Holidays devuelve los festivos de Colombia del año: fijos, trasladados al lunes
// (Ley Emiliani) y los que dependen de la Pascua.
func Holidays(year int) map[Day]string {
	h := map[Day]string{}
	fixed := func(m time.Month, d int, name string) { h[Day{year, m, d}] = name }
	moved := func(m time.Month, d int, name string) { h[nextMonday(Day{year, m, d})] = name }

	fixed(time.January, 1, "Año Nuevo")
	fixed(time.May, 1, "Día del Trabajo")
	fixed(time.July, 20, "Día de la Independencia")
	fixed(time.August, 7, "Batalla de Boyacá")
	fixed(time.December, 8, "Inmaculada Concepción")
	fixed(time.December, 25, "Navidad")

	moved(time.January, 6, "Reyes Magos")
	moved(time.March, 19, "San José")
	moved(time.June, 29, "San Pedro y San Pablo")
	moved(time.August, 15, "Asunción de la Virgen")
	moved(time.October, 12, "Día de la Raza")
	moved(time.November, 1, "Todos los Santos")
	moved(time.November, 11, "Independencia de Cartagena")

	e := easter(year)
	h[e.AddDays(-3)] = "Jueves Santo"
	h[e.AddDays(-2)] = "Viernes Santo"
	h[nextMonday(e.AddDays(39))] = "Ascensión del Señor"
	h[nextMonday(e.AddDays(60))] = "Corpus Christi"
	h[nextMonday(e.AddDays(68))] = "Sagrado Corazón"
	return h
}

// IsHoliday indica si d es festivo en Colombia.
func IsHoliday(d Day) bool {
	_, ok := Holidays(d.Year)[d]
	return ok
}

// IsBusinessDay indica si d es lunes a viernes y no festivo.
func IsBusinessDay(d Day) bool {
	wd := d.Weekday()
	return wd != time.Saturday && wd != time.Sunday && !IsHoliday(d)
}

// NextBusinessDay devuelve el primer día hábil estrictamente posterior a d.
func NextBusinessDay(d Day) Day {
	n := d.AddDays(1)
	for !IsBusinessDay(n) {
		n = n.AddDays(1)
	}
	return n
}

// Deadline devuelve el instante límite de un día programado: las 12:00 m. (hora
// Colombia) del siguiente día hábil.
func Deadline(scheduled Day) time.Time {
	n := NextBusinessDay(scheduled)
	return time.Date(n.Year, n.Month, n.Day, CutoffHour, 0, 0, 0, Bogota)
}
