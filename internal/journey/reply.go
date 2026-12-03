package journey

import "strings"

// ReplyField reads a line of a reply that Claude was asked to label, such as
// "EN: Hello", however the label is dressed: "**EN:** Hello", "en：Hello".
// ok is false when the line doesn't carry that label.
func ReplyField(line, label string) (value string, ok bool) {
	i := strings.IndexAny(line, ":：")
	if i < 0 || !strings.EqualFold(strings.Trim(line[:i], "*# \t"), label) {
		return "", false
	}
	value = strings.TrimPrefix(strings.TrimPrefix(line[i:], ":"), "：")
	return strings.Trim(value, "* \t\r"), true
}
