package ops

import "strings"

// Province letters of RGV annex XVIII II.A, with those replaced before 2000 (GE, OR, PM).
func esProvince(p string) bool {
	switch p {
	case "VI", "AB", "A", "AL", "O", "AV", "BA", "B", "BU", "CC", "CA", "S", "CS", "CR", "CO", "C", "CU", "GI",
		"GR", "GU", "SS", "H", "HU", "IB", "J", "LE", "L", "LU", "M", "MA", "MU", "NA", "OU", "P", "GC", "PO",
		"LO", "SA", "TF", "SG", "SE", "SO", "T", "TE", "TO", "V", "VA", "BI", "ZA", "Z", "CE", "ML",
		"GE", "OR", "PM":
		return true
	}
	return false
}

// Province letters used only before 1971 (es.wikipedia, Matrículas automovilísticas de España).
func esProvinceNumeric(p string) bool {
	switch p {
	case "ALB", "CAC", "CAS", "SEG", "TER", "PA":
		return true
	}
	return false
}

// The type letter before the number of the national-format plates other than ordinary ones (annex XVIII).
func esType(c byte) string {
	switch c {
	case 'E':
		return PlateEsSpecial
	case 'R':
		return PlateEsTrailer
	case 'C':
		return PlateEsMoped
	case 'T':
		return PlateEsTourist
	case 'H':
		return PlateEsHistoric
	case 'P':
		return PlateEsTemporaryPrivate
	case 'S', 'V':
		return PlateEsTemporaryCompany
	}
	return ""
}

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

// RGV annex XVIII: the letters of the national format leave out the vowels, Ñ and Q.
func esConsonants(s string) bool {
	for i := 0; i < len(s); i++ {
		if strings.IndexByte("BCDFGHJKLMNPRSTVWXYZ", s[i]) < 0 {
			return false
		}
	}
	return true
}

// Ñ, Q and R never ended a provincial plate, the second letter was never A, E, I or O, and WC was not
// issued (es.wikipedia, Matrículas automovilísticas de España).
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
	case len(prefix) == 1 && len(number) == 4 && len(letters) == 3 && esType(prefix[0]) != "":
		if !esConsonants(letters) {
			return "", "", "", problems{ProblemCharset}
		}
		return esType(prefix[0]), "", number + letters, nil
	case prefix != "" && len(number) == 4 && (len(letters) == 1 || len(letters) == 2):
		if !esProvince(prefix) {
			return "", "", "", problems{ProblemRegionCode}
		}
		if !esProvincialLetters(letters) {
			return "", "", "", problems{ProblemCharset}
		}
		return PlateEsProvincial, prefix, number + letters, nil
	case prefix != "" && letters == "" && number[0] != '0':
		if !esProvince(prefix) && !esProvinceNumeric(prefix) {
			return "", "", "", problems{ProblemRegionCode}
		}
		return PlateEsProvincialNumeric, prefix, number, nil
	}
	return "", "", "", problems{ProblemLength}
}
