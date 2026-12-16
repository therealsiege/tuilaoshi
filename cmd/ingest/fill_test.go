package main

import (
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/pinyin"
)

// A 儿 read as erhua joins the syllable before it, and one that starts a
// word is read ér, however the dictionary learned it (#645).
func TestDictPinyinWritesErhuaOnTheSyllable(t *testing.T) {
	d := pinyin.NewDict()
	d.AddText("这儿好", "zhèr hǎo")
	d.AddText("一点儿", "yìdiǎnr")
	d.AddText("子", "zi")
	for chinese, want := range map[string]string{
		"这儿好。": "zhèr hǎo.",
		"一点儿":  "yì diǎnr",
		"儿子":   "ér zi",
	} {
		if got := dictPinyin(d, chinese); got != want {
			t.Errorf("dictPinyin(%s) = %q, want %q", chinese, got, want)
		}
	}
}
