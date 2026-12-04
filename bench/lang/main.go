// Command lang compares the ways launchpad could call the Chinese resident ID check written in Go and
// in Rust (lang/rust): Go in the same process (how a Go Gear runs); Rust linked in with cgo; Rust
// compiled to WebAssembly and run in the same process by wazero; and the Go and the Rust version each as
// its own process over a Unix socket (how a compiled Gear runs).
// It first checks that all three give the same results on every Chinese case, then times calls of 1
// and of 1000 values: wall time, CPU of the caller and of the server process, per value, and the
// server's resident set size.
//
// Usage: lang -go GEAR-BINARY -rust RUST-BINARY -wasm RUST-WASM [-samples 5] [-time 1s]
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ZhijieGears/identifier"
	"github.com/ZhijieGears/identifier/gen"
)

type call func(ctx context.Context, values []string) ([]gen.PersonalIdResult, error)

type path struct {
	name   string
	call   call
	server *exec.Cmd
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func cnValues() []string {
	b, err := os.ReadFile("../tests/cases/personal-id.json")
	if err != nil {
		fail(err)
	}
	var f struct {
		Cases []struct {
			Value  string
			Params map[string]any
		}
	}
	if err := json.Unmarshal(b, &f); err != nil {
		fail(err)
	}
	var out []string
	for _, c := range f.Cases {
		if c.Params["country"] == "CN" {
			out = append(out, c.Value)
		}
	}
	return out
}

func serve(dir, name string, args ...string) (*exec.Cmd, call) {
	sock := filepath.Join(dir, name+".sock")
	cmd := exec.Command(args[0], append(args[1:], sock)...)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		fail(err)
	}
	for i := 0; ; i++ {
		if c, err := net.Dial("unix", sock); err == nil {
			c.Close()
			break
		}
		if i > 200 {
			fail(fmt.Errorf("%s: socket never opened", name))
		}
		time.Sleep(10 * time.Millisecond)
	}
	hc := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", sock)
		},
		MaxIdleConnsPerHost: 4,
	}}
	client, err := gen.NewClient("http://gear", gen.WithClient(hc))
	if err != nil {
		fail(err)
	}
	return cmd, func(ctx context.Context, values []string) ([]gen.PersonalIdResult, error) {
		res, err := client.CheckPersonalId(ctx, &gen.CountryCheckRequest{Country: gen.CountryCheckRequestCountryCN, Values: values})
		if err != nil {
			return nil, err
		}
		return res.Results, nil
	}
}

func selfCPU() time.Duration {
	var u syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

// procCPU reads a process's time on the CPU from /proc/PID/schedstat, in nanoseconds.
func procCPU(pid int) time.Duration {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/schedstat", pid))
	if err != nil {
		return 0
	}
	f := strings.Fields(string(b))
	var total time.Duration
	// The task's own line covers only its main thread; sum every thread.
	tasks, _ := filepath.Glob(fmt.Sprintf("/proc/%d/task/*/schedstat", pid))
	for _, t := range tasks {
		tb, err := os.ReadFile(t)
		if err != nil {
			continue
		}
		n, _ := strconv.ParseInt(strings.Fields(string(tb))[0], 10, 64)
		total += time.Duration(n)
	}
	if len(tasks) == 0 && len(f) > 0 {
		n, _ := strconv.ParseInt(f[0], 10, 64)
		total = time.Duration(n)
	}
	return total
}

func rss(pid int) string {
	f, err := os.Open(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return "-"
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.HasPrefix(sc.Text(), "VmRSS:") {
			return strings.Join(strings.Fields(sc.Text())[1:], " ")
		}
	}
	return "-"
}

func main() {
	goBin := flag.String("go", "", "the gear-identifier binary")
	rustBin := flag.String("rust", "", "the identifier-rs binary")
	wasm := flag.String("wasm", "", "identifier_rs.wasm")
	samples := flag.Int("samples", 5, "samples per path and batch size")
	dur := flag.Duration("time", time.Second, "length of one sample")
	flag.Parse()
	if *goBin == "" || *rustBin == "" || *wasm == "" {
		flag.Usage()
		os.Exit(2)
	}
	dir, err := os.MkdirTemp("", "lang")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(dir)
	g := identifier.New()
	inproc := func(ctx context.Context, values []string) ([]gen.PersonalIdResult, error) {
		res, err := g.CheckPersonalId(ctx, &gen.CountryCheckRequest{Country: gen.CountryCheckRequestCountryCN, Values: values})
		if err != nil {
			return nil, err
		}
		return res.Results, nil
	}
	goSrv, goCall := serve(dir, "go", *goBin, "serve", "--socket")
	rustSrv, rustCall := serve(dir, "rust", *rustBin)
	defer goSrv.Process.Kill()
	defer rustSrv.Process.Kill()
	paths := []path{
		{"go-in-process", inproc, nil},
		{"go-port", portCall, nil},
		{"rust-cgo", cgoCall, nil},
		{"rust-wasm", wasmCaller(*wasm, 1000, 64*1000), nil},
		{"go-socket", goCall, goSrv},
		{"rust-socket", rustCall, rustSrv},
	}

	ctx := context.Background()
	cases := cnValues()
	want, err := inproc(ctx, cases)
	if err != nil {
		fail(err)
	}
	for _, p := range paths[1:] {
		got, err := p.call(ctx, cases)
		if err != nil {
			fail(fmt.Errorf("%s: %w", p.name, err))
		}
		a, _ := json.Marshal(got)
		b, _ := json.Marshal(want)
		var x, y any
		_ = json.Unmarshal(a, &x)
		_ = json.Unmarshal(b, &y)
		if !reflect.DeepEqual(x, y) {
			fail(fmt.Errorf("%s differs from in-process on the Chinese cases:\n%s\n%s", p.name, a, b))
		}
	}
	fmt.Printf("# %d Chinese cases agree on all %d paths\n", len(cases), len(paths))

	for _, batch := range []int{1, 1000} {
		values := make([]string, batch)
		for i := range values {
			values[i] = cases[i%len(cases)]
		}
		for _, p := range paths {
			for s := 0; s < *samples; s++ {
				srvPid := 0
				if p.server != nil {
					srvPid = p.server.Process.Pid
				}
				srv0, cpu0, wall0 := procCPU(srvPid), selfCPU(), time.Now()
				n := 0
				for time.Since(wall0) < *dur {
					if _, err := p.call(ctx, values); err != nil {
						fail(fmt.Errorf("%s: %w", p.name, err))
					}
					n += batch
				}
				wall, cpu := time.Since(wall0), selfCPU()-cpu0
				srv := time.Duration(0)
				if srvPid != 0 {
					srv = procCPU(srvPid) - srv0
				}
				fmt.Printf("lang %s batch %d ns/value %.1f caller-cpu-ns/value %.1f server-cpu-ns/value %.1f\n",
					p.name, batch, float64(wall.Nanoseconds())/float64(n), float64(cpu.Nanoseconds())/float64(n), float64(srv.Nanoseconds())/float64(n))
			}
		}
	}
	fmt.Printf("rss caller %s\n", rss(os.Getpid()))
	for _, p := range paths {
		if p.server != nil {
			fmt.Printf("rss %s %s\n", p.name, rss(p.server.Process.Pid))
		}
	}
}
