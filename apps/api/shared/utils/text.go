package utils

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// CharCount counts user-perceived characters (grapheme clusters), so a Thai
// letter with its marks or a multi-codepoint emoji counts as one.
func CharCount(s string) int {
	return uniseg.GraphemeClusterCount(s)
}

// RuneCount counts Unicode code points.
func RuneCount(s string) int {
	return utf8.RuneCountInString(s)
}

// TrimText trims white space from both ends: what JavaScript's trim() removes
// (which includes U+FEFF) plus U+0085, the one extra in unicode.IsSpace. The
// web trims the same set (apps/web/src/lib/text.ts), so both agree on what a
// typed club name is ([C #39]).
func TrimText(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
}

// NormalizeEmail trims and lowercases an email address.
func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// IsValidEmail reports whether s is a bare email address ("a@b.c"),
// rejecting display-name forms like "Mind <a@b.c>".
func IsValidEmail(s string) bool {
	if s == "" || len(s) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return false
	}
	at := strings.LastIndex(s, "@")
	return at > 0 && strings.Contains(s[at+1:], ".")
}
