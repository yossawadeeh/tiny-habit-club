package utils

import "testing"

// TrimText trims the same characters as JavaScript's String.prototype.trim
// plus U+0085, so the web and the API agree on what "the same name" is ([C #39]).
func TestTrimTextMatchesTheWebTrim(t *testing.T) {
	cases := map[string]string{
		"  วิ่งเช้า 3 กม.  ":         "วิ่งเช้า 3 กม.",
		"\uFEFFวิ่งเช้า\uFEFF":       "วิ่งเช้า", // BOM / zero-width no-break space
		"\u00A0\u3000วิ่ง\u2028\t\n": "วิ่ง",     // NBSP, ideographic space, line separator
		"\u0085วิ่ง\u0085":           "วิ่ง",
		"วิ่ง  เช้า":                 "วิ่ง  เช้า", // inside is kept
		"\u200Bวิ่ง":                 "\u200Bวิ่ง", // zero-width space is not white space in either
		"":                           "",
	}
	for in, want := range cases {
		if got := TrimText(in); got != want {
			t.Errorf("TrimText(%q) = %q, want %q", in, got, want)
		}
	}
}
