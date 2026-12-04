package ops

import "github.com/ZhijieGears/identifier/gen"

func isbn10Check(nine string) byte {
	sum := 0
	for i := 0; i < 9; i++ {
		sum += (10 - i) * int(nine[i]-'0')
	}
	c := (11 - sum%11) % 11
	if c == 10 {
		return 'X'
	}
	return byte('0' + c)
}

func ean13Check(twelve string) byte {
	sum := 0
	for i := 0; i < 12; i++ {
		d := int(twelve[i] - '0')
		if i%2 == 1 {
			d *= 3
		}
		sum += d
	}
	return byte('0' + (10-sum%10)%10)
}

// Isbn checks an ISBN-10 or ISBN-13. A valid EAN-13 outside the book prefixes 978 and 979 is reported as
// category: a number, but not an ISBN.
func Isbn(value string) gen.IsbnResult {
	r := gen.IsbnResult{Value: value}
	v := compact(value, " -")
	var ps problems
	switch {
	case v == "":
		ps.add(ProblemEmpty)
	case len(v) != 10 && len(v) != 13:
		ps.add(ProblemLength)
	case len(v) == 10 && (!allDigits(v[:9]) || !(v[9] == 'X' || v[9] >= '0' && v[9] <= '9')),
		len(v) == 13 && !allDigits(v):
		ps.add(ProblemCharset)
	case len(v) == 10 && isbn10Check(v[:9]) != v[9],
		len(v) == 13 && ean13Check(v[:12]) != v[12]:
		ps.add(ProblemChecksum)
	case len(v) == 13 && v[:3] != "978" && v[:3] != "979":
		ps.add(ProblemCategory)
	}
	isbn13 := v
	if len(ps) == 0 && len(v) == 10 {
		isbn13 = "978" + v[:9]
		isbn13 += string(ean13Check(isbn13))
	}
	r.Normalized, r.Problems, r.Valid = result(isbn13, ps)
	if !r.Valid {
		return r
	}
	r.Prefix = gen.NewOptString(isbn13[:3])
	r.FromIsbn10 = gen.NewOptBool(len(v) == 10)
	if isbn13[:3] == "978" {
		r.Isbn10 = gen.NewOptString(isbn13[3:12] + string(isbn10Check(isbn13[3:12])))
	}
	return r
}
