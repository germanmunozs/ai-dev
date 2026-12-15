package report

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// powershellQuotes are the characters PowerShell takes as a single quote:
// the apostrophe and U+2018 to U+201B.
const powershellQuotes = "'‘’‚‛"

// powershellLiteral reports whether value can be passed to a native
// program as one PowerShell single-quoted literal and arrive unchanged, in
// Windows PowerShell 5.1 and PowerShell 7 (F020-FR-012, research R-13):
// valid UTF-8, no control character, and no '"' or '\', which 5.1
// re-quotes wrongly for native programs. NTFS names can hold none of them.
func powershellLiteral(value string) bool {
	if value == "" || !utf8.ValidString(value) {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f || r == '"' || r == '\\' {
			return false
		}
	}
	return true
}

// powershellQuote renders value as a PowerShell single-quoted string, in
// which nothing is expanded: each of the five single-quote characters is
// doubled.
func powershellQuote(value string) string {
	var out strings.Builder
	out.WriteByte('\'')
	for _, r := range value {
		if strings.ContainsRune(powershellQuotes, r) {
			out.WriteRune(r)
		}
		out.WriteRune(r)
	}
	out.WriteByte('\'')
	return out.String()
}

// powershellInertQuote renders an untrusted value on one line of a report
// pasted into PowerShell: Go's escapes for control and invisible
// characters, inside a single-quoted string, so nothing is expanded and the
// line cannot split. It is the PowerShell form of shellInertQuote.
func powershellInertQuote(value string) string {
	quoted := strconv.Quote(value)
	inner := strings.ReplaceAll(quoted[1:len(quoted)-1], `\"`, `"`)
	return powershellQuote(inner)
}
