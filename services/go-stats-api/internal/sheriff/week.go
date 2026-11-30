package sheriff

import (
	"time"
	_ "time/tzdata" // a imagem distroless e o CI podem não ter zoneinfo
)

// Lisbon é o fuso das semanas do Sheriff.
var Lisbon = mustLoadLocation("Europe/Lisbon")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Week é uma semana de segunda 00:00 a domingo 23:59:59 (hora local).
type Week struct {
	// Start: segunda-feira às 00:00, no fuso da semana.
	Start time.Time
}

// WeekOf devolve a semana que contém t, no fuso loc.
func WeekOf(t time.Time, loc *time.Location) Week {
	l := t.In(loc)
	// time.Weekday: domingo = 0; a semana começa à segunda.
	back := (int(l.Weekday()) + 6) % 7
	d := l.AddDate(0, 0, -back)
	return Week{Start: time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)}
}

// End devolve o início da semana seguinte (exclusivo). Usa AddDate, por isso
// as semanas com mudança de hora têm 167 ou 169 horas.
func (w Week) End() time.Time { return w.Start.AddDate(0, 0, 7) }

// Next devolve a semana seguinte.
func (w Week) Next() Week { return Week{Start: w.End()} }

// Prev devolve a semana anterior.
func (w Week) Prev() Week { return Week{Start: w.Start.AddDate(0, 0, -7)} }

// Contains indica se t está na semana.
func (w Week) Contains(t time.Time) bool {
	return !t.Before(w.Start) && t.Before(w.End())
}

// FirstDay devolve a segunda-feira (AAAA-MM-DD).
func (w Week) FirstDay() string { return w.Start.Format(time.DateOnly) }

// LastDay devolve o domingo (AAAA-MM-DD).
func (w Week) LastDay() string { return w.Start.AddDate(0, 0, 6).Format(time.DateOnly) }

// ClosesAt é o instante da coroação: domingo às 23:59 (hora local).
func (w Week) ClosesAt() time.Time { return w.End().Add(-time.Minute) }

// ParseWeek lê uma semana a partir da segunda-feira (AAAA-MM-DD).
func ParseWeek(firstDay string, loc *time.Location) (Week, error) {
	t, err := time.ParseInLocation(time.DateOnly, firstDay, loc)
	if err != nil {
		return Week{}, err
	}
	return WeekOf(t, loc), nil
}
