package data

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"testing"
)

// TestEquivalentMutantPremises checks the facts of the archived PhoneNumberMetadata.xml (libphonenumber v9.0.45) that some mutants of
// ops/phone.go are equivalent by (their equivalent mutant comments): when a new libphonenumber release breaks one,
// those mutants become reachable and need cases.
func TestEquivalentMutantPremises(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("phonemeta", "sources", "PhoneNumberMetadata.xml"))
	if err != nil {
		t.Fatal(err)
	}
	territories, err := PhoneTerritories(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range territories {
		if slices.Contains(x.General.Lengths, 2) {
			t.Errorf("%s %d: a national number of 2 digits is possible", x.Region, x.CallingCode)
		}
		if x.NationalPrefixForParsing == "" || x.NationalPrefixTransformRule == "" {
			continue
		}
		groups := regexp.MustCompile(x.NationalPrefixForParsing).NumSubexp()
		if last := "$" + strconv.Itoa(groups); groups > 1 && x.NationalPrefixTransformRule != last {
			t.Errorf("%s: the transform rule %q of a national prefix with %d groups is not %s", x.Region, x.NationalPrefixTransformRule, groups, last)
		}
	}
}
