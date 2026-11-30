package mobile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// Every town the game has shows its painting in the app's asset catalog
// (scripts/ios-art.sh builds it).
func TestEveryTownHasItsPaintingInTheApp(t *testing.T) {
	c, err := journey.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	for _, town := range c.Towns {
		set := filepath.Join("../ios/App/Assets.xcassets/Towns", "town-"+town.ID+".imageset")
		if _, err := os.Stat(filepath.Join(set, "Contents.json")); err != nil {
			t.Errorf("no painting for town %s: %v", town.ID, err)
			continue
		}
		if _, err := os.Stat(filepath.Join(set, town.ID+".jpg")); err != nil {
			t.Errorf("town %s's imageset has no picture: %v", town.ID, err)
		}
	}
}
