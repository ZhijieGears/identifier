package compare

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

type caseFile struct {
	Cases []map[string]any `json:"cases"`
}

func load(tb testing.TB, p Part) []map[string]any {
	tb.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "tests", "cases", p.File))
	if err != nil {
		tb.Fatal(err)
	}
	var f caseFile
	if err := json.Unmarshal(b, &f); err != nil {
		tb.Fatal(err)
	}
	var out []map[string]any
	for _, c := range f.Cases {
		if p.Cases(c) {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		tb.Fatalf("%s: no cases", p.Name)
	}
	return out
}

func safe(f func(string) bool, v string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	return f(v)
}

// TestCorrectness prints how many cases each candidate gets right; candidates.yaml records it as cases.
func TestCorrectness(t *testing.T) {
	for _, p := range Parts {
		cases := load(t, p)
		for _, c := range p.Candidates {
			var wrong []string
			for _, k := range cases {
				if safe(p.Input(c), k["value"].(string)) != k["valid"].(bool) {
					wrong = append(wrong, k["value"].(string))
				}
			}
			t.Logf("CASES\t%s\t%s\t%d/%d\twrong %q", p.Name, c.Name, len(cases)-len(wrong), len(cases), wrong)
		}
	}
}

func cpuTime() time.Duration {
	var u syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

// BenchmarkCheck starts every candidate from the value as written, so a library's run includes the
// normalising the Gear would do before calling it. It reports, per value: wall time, process CPU time (garbage collection included),
// bytes allocated and allocations. PARTS, one part name per line, limits it to those parts.
func BenchmarkCheck(b *testing.B) {
	var names []string
	for _, n := range strings.Split(os.Getenv("PARTS"), "\n") {
		if n != "" {
			names = append(names, n)
		}
	}
	parts, err := Find(names)
	if err != nil {
		b.Fatal(err)
	}
	for _, p := range parts {
		cases := load(b, p)
		values := make([]string, len(cases))
		for i, k := range cases {
			values[i] = k["value"].(string)
		}
		b.Run(BenchPart(p.Name), func(b *testing.B) { benchPart(b, p, values) })
	}
}

func benchPart(b *testing.B, p Part, values []string) {
	for ci, c := range p.Candidates {
		check := p.Input(c)
		b.Run(fmt.Sprintf("c%d", ci), func(b *testing.B) {
			var m0, m1 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m0)
			cpu0, wall0 := cpuTime(), time.Now()
			n := 0
			for b.Loop() {
				for _, v := range values {
					safe(check, v)
				}
				n += len(values)
			}
			wall, cpu := time.Since(wall0), cpuTime()-cpu0
			runtime.ReadMemStats(&m1)
			b.ReportMetric(0, "ns/op")
			b.ReportMetric(float64(wall.Nanoseconds())/float64(n), "ns/value")
			b.ReportMetric(float64(cpu.Nanoseconds())/float64(n), "cpu-ns/value")
			b.ReportMetric(float64(m1.TotalAlloc-m0.TotalAlloc)/float64(n), "B/value")
			b.ReportMetric(float64(m1.Mallocs-m0.Mallocs)/float64(n), "allocs/value")
		})
	}
}
