package ops

import "strings"

// Province letters of RGV annex XVIII II.A, with those replaced before 2000 (GE, OR, PM).
var esProvinces = map[string]bool{
	"VI": true, "AB": true, "A": true, "AL": true, "O": true, "AV": true, "BA": true, "B": true, "BU": true,
	"CC": true, "CA": true, "S": true, "CS": true, "CR": true, "CO": true, "C": true, "CU": true, "GI": true,
	"GR": true, "GU": true, "SS": true, "H": true, "HU": true, "IB": true, "J": true, "LE": true, "L": true,
	"LU": true, "M": true, "MA": true, "MU": true, "NA": true, "OU": true, "P": true, "GC": true, "PO": true,
	"LO": true, "SA": true, "TF": true, "SG": true, "SE": true, "SO": true, "T": true, "TE": true, "TO": true,
	"V": true, "VA": true, "BI": true, "ZA": true, "Z": true, "CE": true, "ML": true,
	"GE": true, "OR": true, "PM": true,
}

// Province letters used only before 1971.
var esProvincesNumeric = map[string]bool{"ALB": true, "CAC": true, "CAS": true, "SEG": true, "TER": true, "PA": true}

// The type letter before the number of the national-format plates other than ordinary ones (annex XVIII).
var esTypes = map[byte]string{
	'E': PlateEsSpecial, 'R': PlateEsTrailer, 'C': PlateEsMoped, 'T': PlateEsTourist, 'H': PlateEsHistoric,
	'P': PlateEsTemporaryPrivate, 'S': PlateEsTemporaryCompany, 'V': PlateEsTemporaryCompany,
}

// esSplit splits a compacted plate into up to three leading letters, one to six digits and up to three
// trailing letters; ok is false for any other shape.
func esSplit(v string) (prefix, number, letters string, ok bool) {
	i := 0
	for i < len(v) && v[i] >= 'A' && v[i] <= 'Z' {
		i++
	}
	j := i
	for j < len(v) && digit(v[j]) {
		j++
	}
	k := j
	for k < len(v) && v[k] >= 'A' && v[k] <= 'Z' {
		k++
	}
	if k != len(v) || i > 3 || j == i || j-i > 6 || k-j > 3 {
		return "", "", "", false
	}
	return v[:i], v[i:j], v[j:], true
}

// Consonants of the national format: no vowels, Ñ or Q.
func esConsonants(s string) bool {
	for i := 0; i < len(s); i++ {
		if strings.IndexByte("BCDFGHJKLMNPRSTVWXYZ", s[i]) < 0 {
			return false
		}
	}
	return true
}

// esProvincialLetters: Ñ, Q and R never ended a provincial plate; the second letter was never A, E, I or O;
// WC was not issued.
func esProvincialLetters(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == 'Q' || s[i] == 'R' || i == 1 && strings.IndexByte("AEIO", s[i]) >= 0 {
			return false
		}
	}
	return s != "WC"
}

func esPlate(v string) (scheme, region, serial string, ps problems) {
	prefix, number, letters, ok := esSplit(v)
	if !ok {
		return "", "", "", problems{ProblemCharset}
	}
	switch {
	case prefix == "" && len(number) == 4 && len(letters) == 3:
		if !esConsonants(letters) {
			return "", "", "", problems{ProblemCharset}
		}
		return PlateEsOrdinary, "", number + letters, nil
	case len(prefix) == 1 && len(number) == 4 && len(letters) == 3 && esTypes[prefix[0]] != "":
		if !esConsonants(letters) {
			return "", "", "", problems{ProblemCharset}
		}
		return esTypes[prefix[0]], "", number + letters, nil
	case prefix != "" && len(number) == 4 && (len(letters) == 1 || len(letters) == 2):
		if !esProvinces[prefix] {
			return "", "", "", problems{ProblemRegionCode}
		}
		if !esProvincialLetters(letters) {
			return "", "", "", problems{ProblemCharset}
		}
		return PlateEsProvincial, prefix, number + letters, nil
	case prefix != "" && letters == "" && number[0] != '0':
		if !esProvinces[prefix] && !esProvincesNumeric[prefix] {
			return "", "", "", problems{ProblemRegionCode}
		}
		return PlateEsProvincialNumeric, prefix, number, nil
	}
	return "", "", "", problems{ProblemLength}
}
