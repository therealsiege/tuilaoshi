package pinyin

import (
	"slices"
	"testing"
)

func TestAFieldsReadingsAreSplit(t *testing.T) {
	for field, want := range map[string][]string{
		"tán/dàn": {"tán", "dàn"},
		"jiě (solve/understand) / jiè (escort) / xiè (surname)": {"jiě", "jiè", "xiè"},
		"hǎo, hào":    {"hǎo", "hào"},
		"zhǒng；zhòng": {"zhǒng", "zhòng"},
		"le or liǎo":  {"le", "liǎo"},
		"nǐ hǎo":      {"nǐ hǎo"},
		"(to) look":   {"look"},
		"":            nil,
	} {
		if got := Readings(field); !slices.Equal(got, want) {
			t.Errorf("Readings(%q) = %q, want %q", field, got, want)
		}
	}
}
