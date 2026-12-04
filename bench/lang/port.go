package main

import (
	"context"

	"github.com/ZhijieGears/identifier/bench/rustcall"
	"github.com/ZhijieGears/identifier/gen"
)

// portCheck is lang/rust's check line for line in Go, filling the same Out record, so that go-port
// against rust-cgo compares the languages on one algorithm rather than two implementations.
func portCheck(value string, today uint32, o []byte) {
	clear(o)
	start, end := 0, len(value)
	for start < end && isSpace(value[start]) {
		start++
	}
	for end > start && isSpace(value[end-1]) {
		end--
	}
	v := value[start:end]
	switch {
	case v == "":
		o[0] = 1
		return
	case len(v) != 18 && len(v) != 15:
		o[0] = 2
		return
	case len(v) == 15 && !portDigits(v), len(v) == 18 && (!portDigits(v[:17]) || !(isDigit(v[17]) || v[17]|0x20 == 'x')):
		o[0] = 4
		return
	}
	from15 := len(v) == 15
	full := o[4:22]
	if from15 {
		copy(full, v[:6])
		copy(full[6:], "19")
		copy(full[8:], v[6:])
		full[17] = portCheckChar(full)
	} else {
		copy(full, v)
		if full[17] == 'x' {
			full[17] = 'X'
		}
	}
	var p byte
	if !portProvince(full[0], full[1]) {
		p |= 32
	}
	y, m, d := portNum(full[6:10]), portNum(full[10:12]), portNum(full[12:14])
	if m < 1 || m > 12 || d < 1 || d > portDays(y, m) || y < 1800 || y*10000+m*100+d > today {
		p |= 16
	}
	if !from15 && portCheckChar(full) != full[17] {
		p |= 8
	}
	o[0] = p
	if p != 0 {
		clear(full)
		return
	}
	if (full[16]-'0')%2 == 1 {
		o[1] = 1
	} else {
		o[1] = 2
	}
	if full[0] == '8' && full[1] >= '1' && full[1] <= '3' {
		o[2] = 2
	} else {
		o[2] = 1
	}
	if from15 {
		o[3] = 1
	}
}

var portWeights = [17]uint32{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}

func portCheckChar(body []byte) byte {
	var sum uint32
	for i := 0; i < 17; i++ {
		sum += uint32(body[i]-'0') * portWeights[i]
	}
	return "10X98765432"[sum%11]
}

func portProvince(a, b byte) bool {
	switch string([]byte{a, b}) {
	case "11", "12", "13", "14", "15", "21", "22", "23", "31", "32", "33", "34", "35", "36", "37", "41", "42",
		"43", "44", "45", "46", "50", "51", "52", "53", "54", "61", "62", "63", "64", "65", "71", "81", "82", "83":
		return true
	}
	return false
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == 0x0b || c == 0x0c
}
func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func portDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return s != ""
}

func portNum(s []byte) uint32 {
	var n uint32
	for _, c := range s {
		n = n*10 + uint32(c-'0')
	}
	return n
}

func portDays(y, m uint32) uint32 {
	switch m {
	case 4, 6, 9, 11:
		return 30
	case 2:
		if y%4 == 0 && (y%100 != 0 || y%400 == 0) {
			return 29
		}
		return 28
	}
	return 31
}

func portCall(_ context.Context, values []string) ([]gen.PersonalIdResult, error) {
	t := rustcall.Today()
	res := make([]gen.PersonalIdResult, len(values))
	var o [rustcall.OutSize]byte
	for i, v := range values {
		portCheck(v, t, o[:])
		res[i] = rustcall.ToResult(v, o[:])
	}
	return res, nil
}
