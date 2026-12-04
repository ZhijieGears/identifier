// Command summary reads the output of run.sh and prints, per part and candidate, the median of each
// metric in every round: wall and CPU nanoseconds per value, bytes allocated per value, and resident
// bytes (Go heap after collection, less the baseline program's).
package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ZhijieGears/identifier/bench/compare"
)

var (
	benchLine = regexp.MustCompile(`^BenchmarkCheck/p(\d+)c(\d+)-\d+\s`)
	memLine   = regexp.MustCompile(`^footprint (\S+) heap_bytes (\d+)$`)
	metric    = regexp.MustCompile(`([\d.]+) (ns/value|cpu-ns/value|B/value)`)
)

type round struct {
	samples map[[2]int]map[string][]float64
	heap    map[string]float64
}

func read(path string) round {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	r := round{samples: map[[2]int]map[string][]float64{}, heap: map[string]float64{}}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if m := benchLine.FindStringSubmatch(line); m != nil {
			p, _ := strconv.Atoi(m[1])
			c, _ := strconv.Atoi(m[2])
			k := [2]int{p, c}
			if r.samples[k] == nil {
				r.samples[k] = map[string][]float64{}
			}
			for _, mm := range metric.FindAllStringSubmatch(line, -1) {
				v, _ := strconv.ParseFloat(mm[1], 64)
				r.samples[k][mm[2]] = append(r.samples[k][mm[2]], v)
			}
		} else if m := memLine.FindStringSubmatch(line); m != nil {
			v, _ := strconv.ParseFloat(m[2], 64)
			r.heap[m[1]] = v
		}
	}
	return r
}

func median(vs []float64) float64 {
	if len(vs) == 0 {
		return -1
	}
	s := slices.Clone(vs)
	slices.Sort(s)
	return s[len(s)/2]
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: summary round-file...")
		os.Exit(2)
	}
	var rounds []round
	for _, p := range os.Args[1:] {
		rounds = append(rounds, read(p))
	}
	fmt.Println("part\tcandidate\tns\tcpu\talloc\tmem")
	for pi, p := range compare.Parts {
		for ci, c := range p.Candidates {
			cols := make([][]string, 4)
			for _, r := range rounds {
				s := r.samples[[2]int{pi, ci}]
				cols[0] = append(cols[0], strconv.FormatFloat(median(s["ns/value"]), 'f', 0, 64))
				cols[1] = append(cols[1], strconv.FormatFloat(median(s["cpu-ns/value"]), 'f', 0, 64))
				cols[2] = append(cols[2], strconv.FormatFloat(median(s["B/value"]), 'f', 0, 64))
				cols[3] = append(cols[3], strconv.FormatFloat(max(0, r.heap[c.Footprint]-r.heap["baseline"]), 'f', 0, 64))
			}
			row := []string{p.Name, c.Name}
			for _, col := range cols {
				row = append(row, strings.Join(col, ","))
			}
			fmt.Println(strings.Join(row, "\t"))
		}
	}
}
