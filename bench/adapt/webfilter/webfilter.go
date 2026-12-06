package webfilter

import (
	"github.com/issue9/webfilter/gb11643"
	"github.com/issue9/webfilter/gb32100"
	"github.com/issue9/webfilter/luhn"

	"github.com/ZhijieGears/identifier/v3/bench/adapt/value"
)

var Prepare = value.Prepare

// issue9/webfilter v0.9.0 IsValid writes into its argument, so each call gets its own copy.
func GB11643(in any) any { return gb11643.IsValid([]byte(value.Upper(value.Of(in).Value))) }

func GB32100(in any) any { return gb32100.IsValid([]byte(value.Upper(value.Of(in).Value))) }

func Luhn(in any) any { return luhn.IsValid([]byte(value.Drop(value.Of(in).Value, " -"))) }
