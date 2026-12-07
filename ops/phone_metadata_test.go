package ops

import "testing"

// The formats of PhoneNumberMetadata.xml are Java replacement strings, whose group references are $0 to $9 (Java 21
// Matcher.appendReplacement); Go's Regexp.Expand reads $1x as a group named 1x (https://pkg.go.dev/regexp#Regexp.Expand),
// so every reference becomes ${n}, wherever it stands, and the rest stays as it is.
func TestGoTemplate(t *testing.T) {
	for in, want := range map[string]string{
		"$1x$2":      "${1}x${2}",
		"$0":         "${0}",
		"$9-$1":      "${9}-${1}",
		"($1) $2":    "(${1}) ${2}",
		"x$":         "x$",
		"$a $1":      "$a ${1}",
		"no groups":  "no groups",
		"8 ($1) $2$": "8 (${1}) ${2}$",
	} {
		if got := goTemplate(in); got != want {
			t.Errorf("goTemplate(%q) = %q, want %q", in, got, want)
		}
	}
}
