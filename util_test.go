package main

import (
	"strings"
	"testing"
)

// bs replaces '#' in s with a backslash, so that Unicode escapes in test
// data are written without backslashes.
func bs(s string) string {
	return strings.ReplaceAll(s, "#", `\`)
}

func TestUnescapeUnicode(t *testing.T) {
	for _, test := range []struct {
		data     string
		expected string
	}{
		{"abcde", "abcde"},
		{bs("#u0020"), " "},
		{bs("ab#u0020cd"), "ab cd"},
		{bs("#uuu0041"), "A"},
		{bs("##u0041"), bs("##u0041")},
		{bs("###u0041"), bs("##A")},
		// A backslash produced by a Unicode escape can't begin another
		// Unicode escape.
		{bs("#u005Cu0041"), bs("#u0041")},
		// The second raw backslash is preceded by "c", not by the produced
		// backslash, so it begins a Unicode escape.
		{bs("#u005c#u005c"), bs("##")},
	} {
		result := unescapeUnicode(test.data)

		if result != test.expected {
			t.Errorf("unescapeUnicode(%q) is %q, but want %q\n",
				test.data, result, test.expected)
		}
	}
}

// TestUnescapeUnicodeInProperties is a regression test for a line of
// java/util/Properties.java, which made oak exit with "expected integer".
func TestUnescapeUnicodeInProperties(t *testing.T) {
	data := bs("     * {@code #u005Cu}<i>xxxx</i> for their appropriate unicode")
	expected := bs("     * {@code #u}<i>xxxx</i> for their appropriate unicode")
	if result := unescapeUnicode(data); result != expected {
		t.Errorf("unescapeUnicode(%q) is %q, but want %q\n", data, result, expected)
	}
}
