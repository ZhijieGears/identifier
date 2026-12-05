package measure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	_ "github.com/ZhijieGears/identifier/v3/gen"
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
	report()
	runtime.KeepAlive(vs)
}

func RunPhone(check func(country, value string)) {
	b, err := os.ReadFile(filepath.Join("..", "tests", "cases", "phone.json"))
	if err != nil {
		panic(err)
	}
	var f struct {
		Cases []struct {
			Params struct {
				Country string `json:"country"`
			} `json:"params"`
			Value string `json:"value"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		panic(err)
	}
	for range 100 {
		for _, c := range f.Cases {
			func() {
				defer func() { _ = recover() }()
				check(c.Params.Country, c.Value)
			}()
		}
	}
	report()
	runtime.KeepAlive(f)
}

func report() {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("heap_bytes %d\n", m.HeapAlloc)
}
