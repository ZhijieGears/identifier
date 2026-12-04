// Package measure is shared by the footprint programs: each imports one candidate only, runs it
// over every case value and prints the Go heap that stays after garbage collection. The baseline
// program imports the generated contract types only, which every implementation needs, so a
// candidate's resident memory is its heap minus the baseline's.
package measure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	_ "github.com/ZhijieGears/identifier/gen"
)

func values() []string {
	files, _ := filepath.Glob(filepath.Join("..", "tests", "cases", "*.json"))
	var out []string
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		var f struct {
			Cases []struct {
				Value string `json:"value"`
			} `json:"cases"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			panic(err)
		}
		for _, c := range f.Cases {
			out = append(out, strings.ToUpper(strings.TrimSpace(c.Value)))
		}
	}
	return out
}

// Run calls check on every case value 100 times and prints the heap in use after two collections.
func Run(check func(string)) {
	vs := values()
	for range 100 {
		for _, v := range vs {
			func() {
				defer func() { _ = recover() }()
				check(v)
			}()
		}
	}
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("heap_bytes %d\n", m.HeapAlloc)
	runtime.KeepAlive(vs)
}
