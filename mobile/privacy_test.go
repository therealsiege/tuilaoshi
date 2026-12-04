package mobile

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// App Store Connect refuses an upload whose code uses user defaults without
// the privacy manifest declaring them.
func TestPrivacyManifestDeclaresUserDefaults(t *testing.T) {
	manifest, err := os.ReadFile("../ios/App/PrivacyInfo.xcprivacy")
	if err != nil {
		t.Fatal(err)
	}
	declared := strings.Contains(string(manifest), "<string>NSPrivacyAccessedAPICategoryUserDefaults</string>")

	files, err := filepath.Glob("../ios/App/*.swift")
	if err != nil || len(files) == 0 {
		t.Fatalf("no Swift files: %v", err)
	}
	uses := regexp.MustCompile(`UserDefaults\b|@AppStorage\b`)
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if uses.Match(src) && !declared {
			t.Errorf("%s uses user defaults, which the privacy manifest doesn't declare", f)
		}
	}
}
