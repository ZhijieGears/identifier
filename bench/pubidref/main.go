// Command pubidref compares the standard designation check with pubid's canonical forms, the reference: the pass
// lists of pubid-testsuite (https://github.com/pubid/pubid-testsuite, reference-docs/<body>/identifiers/pass/*.txt,
// at commit 0fe86cf for results/2026-12-05-pubid) downloaded into the directory given as the argument. A line is a
// canonical designation, or !input!canonical. It prints per file the lines, how many the own check reads, how many
// it writes as the canonical form, and every one it writes differently.
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ZhijieGears/identifier/v3/ops"
)

func main() {
	files, _ := filepath.Glob(os.Args[1] + "/*.txt")
	for _, f := range files {
		fh, _ := os.Open(f)
		sc := bufio.NewScanner(fh)
		n, valid, same := 0, 0, 0
		var bad []string
		for sc.Scan() {
			l := strings.TrimSpace(sc.Text())
			if l == "" || strings.HasPrefix(l, "#") {
				continue
			}
			in, want := l, l
			if strings.HasPrefix(l, "!") {
				p := strings.Split(l[1:], "!")
				in, want = p[0], p[len(p)-1]
			}
			n++
			r := ops.Standard(in, time.Now(), nil)
			if r.Normalized.Set || r.Valid {
				valid++
			}
			if r.Normalized.Value == want {
				same++
			} else if r.Normalized.Set {
				bad = append(bad, fmt.Sprintf("%q->%q", in, r.Normalized.Value))
			}
		}
		fmt.Println(filepath.Base(f), n, "parsed", valid, "same", same, bad)
	}
}
