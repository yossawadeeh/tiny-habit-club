package utils

import (
	"net/mail"
	"strings"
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
