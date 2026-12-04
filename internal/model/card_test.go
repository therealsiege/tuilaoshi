package model

import (
	"testing"
	"time"
)

// A card dated today is due all day, wherever the learner is: east of UTC
// the morning is still the previous day in UTC.
func TestACardIsDueOnItsDayInEveryZone(t *testing.T) {
	next := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC) // as dates are read
	for _, zone := range []string{"Pacific/Kiritimati", "Asia/Shanghai", "UTC", "America/Chicago", "Pacific/Pago_Pago"} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		c := Card{NextReview: next}
		for _, hour := range []int{0, 7, 23} {
			if !c.IsDue(time.Date(2026, 11, 29, hour, 0, 0, 0, loc)) {
				t.Errorf("%s %02d:00: not due on its day", zone, hour)
			}
			if c.IsDue(time.Date(2026, 11, 28, hour, 0, 0, 0, loc)) {
				t.Errorf("%s %02d:00 the day before: due", zone, hour)
			}
		}
	}
}
