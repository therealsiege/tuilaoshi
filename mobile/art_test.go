package mobile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

// catalog is the iOS app's asset catalog (scripts/ios-art.sh builds it).
const catalog = "../ios/App/Assets.xcassets"

// hasImageset reports whether the catalog's folder holds an imageset
// called name with a picture in it.
func hasImageset(t *testing.T, folder, name string) bool {
	t.Helper()
	set := filepath.Join(catalog, folder, name+".imageset")
	if _, err := os.Stat(filepath.Join(set, "Contents.json")); err != nil {
		return false
	}
	pics, err := filepath.Glob(filepath.Join(set, "*.[jp][pn]g"))
	if err != nil {
		t.Fatal(err)
	}
	return len(pics) > 0
}

func TestEveryPortraitTheGameNamesIsInTheApp(t *testing.T) {
	c, err := journey.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{journey.InnerDemon.ImagePath}
	for _, d := range c.Bestiary {
		paths = append(paths, d.ImagePath)
	}
	for _, s := range c.Soldiers {
		paths = append(paths, s.ImagePath)
	}
	for _, s := range c.Spirits {
		paths = append(paths, s.ImagePath)
	}
	for _, p := range paths {
		if name := portrait(p); name == "" || !hasImageset(t, "Portraits", name) {
			t.Errorf("no imageset Portraits/%s.imageset for %s", name, p)
		}
	}
}

func TestEveryRegionHasItsMapAndVistaInTheApp(t *testing.T) {
	c, err := journey.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range c.Regions {
		if !hasImageset(t, "Maps", "map-"+r.ID) {
			t.Errorf("no map painting for region %s", r.ID)
		}
		if !hasImageset(t, "Vistas", "vista-"+r.ID) {
			t.Errorf("no vista for region %s", r.ID)
		}
	}
}
