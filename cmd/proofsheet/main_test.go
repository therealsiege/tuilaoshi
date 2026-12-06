package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheSheetPairsChineseWithItsEnglish(t *testing.T) {
	dir := t.TempDir()
	content := `- text: 一位大娘站在家门口。
  english: An auntie stands at her door.
  choices: [请给一点儿斋饭。, 喂！]
  english_choices: [Please spare a little food., Hey!]
  thanks: 大娘笑了。
  thanks_english: The auntie smiles.
  origin: Seven sisters of Silk Cave (盘丝洞).
`
	if err := os.WriteFile(filepath.Join(dir, "alms.yaml"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	n, err := write(&b, dir)
	if err != nil || n != 4 {
		t.Fatalf("%d lines %v:\n%s", n, err, b.String())
	}
	for _, want := range []string{
		"| [0].text | 一位大娘站在家门口。 |  | An auntie stands at her door. | |",
		"| [0].choices[0] | 请给一点儿斋饭。 |  | Please spare a little food. | |",
		"| [0].thanks | 大娘笑了。 |  | The auntie smiles. | |",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("sheet lacks %q:\n%s", want, b.String())
		}
	}
	if strings.Contains(b.String(), "Silk Cave") {
		t.Error("an English sentence quoting Chinese is not a line to proofread")
	}
}

func TestTheSheetHasPlainListsTileSentencesAndPinyin(t *testing.T) {
	dir := t.TempDir()
	content := `scenes:
  - title: 满月抛江 Cast into the River
    text:
      - 孩子满一个月了。
      - 江水带着孩子走了。
    english: The baby was a month old. The river carried him off.
    speaker: 唐僧
    line: 我是唐僧。
    pinyin: Wǒ shì Táng Sēng.
    translation: I am Tang Seng.
    sentences:
      - {words: [母亲, 把, 孩子, 放在, 木盆里], english: "Mother put the baby in a wooden tub."}
`
	if err := os.WriteFile(filepath.Join(dir, "scenes.yaml"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	n, err := write(&b, dir)
	if err != nil || n != 6 {
		t.Fatalf("%d lines %v:\n%s", n, err, b.String())
	}
	for _, want := range []string{
		"| scenes[0].title | 满月抛江 Cast into the River |  | The baby was a month old. The river carried him off. | |",
		"| scenes[0].text[0] | 孩子满一个月了。 |  | The baby was a month old. The river carried him off. | |",
		"| scenes[0].text[1] | 江水带着孩子走了。 |  |  | |",
		"| scenes[0].speaker | 唐僧 |  |  | |",
		"| scenes[0].line | 我是唐僧。 | Wǒ shì Táng Sēng. | I am Tang Seng. | |",
		"| scenes[0].sentences[0].words | 母亲把孩子放在木盆里 |  | Mother put the baby in a wooden tub. | |",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("sheet lacks %q:\n%s", want, b.String())
		}
	}
}

// Answer choices with no English of their own are still on the sheet, each
// on its line with the English left empty.
func TestChoicesWithoutEnglishAreOnTheSheet(t *testing.T) {
	dir := t.TempDir()
	content := `quests:
  - question: 这个工作每天给多少钱？
    choices: [三十个铜钱, 五个铜钱, 不给钱，只包午饭]
`
	if err := os.WriteFile(filepath.Join(dir, "towns.yaml"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	n, err := write(&b, dir)
	if err != nil || n != 4 {
		t.Fatalf("%d lines %v:\n%s", n, err, b.String())
	}
	for _, want := range []string{
		"| quests[0].choices[0] | 三十个铜钱 |  |  | |",
		"| quests[0].choices[2] | 不给钱，只包午饭 |  |  | |",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("sheet lacks %q:\n%s", want, b.String())
		}
	}
}
