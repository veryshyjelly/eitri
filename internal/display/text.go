// Package display keeps problem and subprocess text separate from terminal markup.
package display

import (
	"strings"
	"unicode"
)

// Plain neutralizes terminal controls without changing the original judge data.
func Plain(text string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return '�'
		}
		return r
	}, strings.ReplaceAll(text, "\r\n", "\n"))
}
