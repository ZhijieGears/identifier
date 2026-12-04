// Command lukasaron-isbn measures the resident memory of one candidate (package measure).
package main

import (
	lukasisbn "github.com/lukasaron/isbn"

	"github.com/ZhijieGears/identifier/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { lukasisbn.NewISBN(v).IsValid() }) }
