package mobile

import (
	"encoding/json"
	"time"
)

// A rest day (wiki.BurnIncense): once a week the learner burns incense
// and rests, and the streak holds.

type restDay struct {
	Today bool   `json:"today"`           // today is the rest day
	Taken string `json:"taken,omitempty"` // when this week's was taken
}

// RestDay says whether this week's rest day is free, as JSON.
func (c *Core) RestDay() (string, error) {
	r, err := c.store.RestThisWeek(time.Now())
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(restDay{r.Today, r.Taken})
	return string(data), err
}

// BurnIncense makes today the week's rest day and returns RestDay's JSON;
// refused, the error says why in the learner's words.
func (c *Core) BurnIncense() (string, error) {
	if err := c.store.BurnIncense(time.Now()); err != nil {
		return "", err
	}
	return c.RestDay()
}
