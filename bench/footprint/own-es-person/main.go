package main

import (
	"github.com/ZhijieGears/identifier/v3/bench/adapt/own"
	"github.com/ZhijieGears/identifier/v3/bench/footprint/measure"
)

func main() { measure.Run("西班牙 DNI 与 NIE", own.Prepare, own.PersonalID) }
