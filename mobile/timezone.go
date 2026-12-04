package mobile

import (
	"time"
	_ "time/tzdata" // iOS gives Go no zone database to read
)

// SetTimeZone makes the engine's dates local to name, an IANA zone such as
// "America/Chicago". On iOS Go can't see the device's zone and falls back
// to UTC, so a diary written in Chicago at 7 pm was dated tomorrow and the
// day's reviews rolled over early; the app passes its zone in before Open.
func SetTimeZone(name string) error {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return err
	}
	time.Local = loc
	return nil
}
