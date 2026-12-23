package core

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Difference describes the first mismatch under the judge's comparison rules.
// Positions are one-based Unicode code points in the trimmed text, not bytes or
// terminal cells. Quote whitespace explicitly and distinguish EOF from a newline.
func (t Testcase) Difference() string {
	want, got := strings.TrimSpace(t.Answer), strings.TrimSpace(t.Output)
	if want == got {
		return ""
	}
	line, column := 1, 1
	for len(want) > 0 && len(got) > 0 {
		r, size := utf8.DecodeRuneInString(want)
		if !strings.HasPrefix(got, want[:size]) {
			break
		}
		if r == '\n' {
			line++
			column = 1
		} else {
			column++
		}
		want, got = want[size:], got[size:]
	}
	return fmt.Sprintf("line %d, column %d: expected %s, got %s", line, column, firstChar(want), firstChar(got))
}

func firstChar(text string) string {
	if text == "" {
		return "EOF"
	}
	r, n := utf8.DecodeRuneInString(text)
	if r == utf8.RuneError && n == 1 {
		return fmt.Sprintf(`\x%02x`, text[0])
	}
	return strconv.QuoteRune(r)
}
