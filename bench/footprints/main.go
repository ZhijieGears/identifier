// Command footprints prints the footprint programs (under footprint/) that measure the candidates of
// the named parts, one per line, the baseline first; with no names, those of every part. run.sh builds
// and runs only these.
package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/ZhijieGears/identifier/bench/compare"
)

func main() {
	parts, err := compare.Find(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	names := []string{"baseline"}
	for _, p := range parts {
		for _, c := range p.Candidates {
			if !slices.Contains(names, c.Footprint) {
				names = append(names, c.Footprint)
			}
		}
	}
	for _, n := range names {
		fmt.Println(n)
	}
}
