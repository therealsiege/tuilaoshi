package mobile

import (
	"strings"
	"testing"
)

func TestADownloadThatChangesNothingKeepsAnOpenCrossing(t *testing.T) {
	fixRolls(t, never, never)
	c, rm := openRoad(t)
	srv := contentServer(t, testCourse)
	if _, err := c.DownloadContent(srv.URL, "good", nil); err != nil {
		t.Fatal(err)
	}
	data, err := c.Road() // the first download changed the course: read afresh
	rm = must[roadMap](t)(data, err)
	cr := rm.Crossing
	c.walk.Pos.X, c.walk.Pos.Y = cr.X+1, cr.Y
	if o := step(t, c, -1, 0); o.Kind != "crossing" {
		t.Fatalf("the river: %+v", o)
	}
	must[roadEvent](t)(c.Choose(2)) // wait a day
	if out, err := c.DownloadContent(srv.URL, "good", nil); err != nil || !strings.Contains(out, `"downloaded":0`) {
		t.Fatalf("a second download = %s, %v", out, err)
	}
	on := must[stepOutcome](t)(c.WalkOn())
	if on.Pos != (point{cr.X, cr.Y}) || !strings.Contains(on.Text, "across") {
		t.Errorf("after crossing: %+v", on)
	}
}
