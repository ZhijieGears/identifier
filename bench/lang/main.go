// Command lang compares the ways launchpad could call the Chinese resident ID check written in Go and
// in Rust (lang/rust):
//
//   - in the caller's process: Go (how a Go Gear runs); the Rust algorithm ported line for line to Go
//     (to separate language from implementation); Rust linked in with cgo; Rust compiled to
//     WebAssembly and run by wazero;
//
//   - as a server process, Go and Rust each, both without middleware: HTTP with the contract's JSON, and gRPC
//     (lang/proto/identifier.proto), each on a Unix socket (same machine) and on loopback TCP (the
//     transport another machine would need).
//
//   - the Go Gear as it is served today (gearkit's middleware included), on a Unix socket.
//
// It first checks that every path gives the same results on every Chinese case, then times calls of 1
// and of 1000 values: wall time, CPU of the caller and of the server process, per value, and each
// server's resident set size.
//
// Usage: lang -go GEAR-BINARY -rust RUST-BINARY [-samples 5] [-time 1s], after rustcall/build.sh
//
//	lang http-serve|grpc-serve unix:PATH|tcp:HOST:PORT   (the Go servers it starts itself)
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

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/ZhijieGears/identifier"
	"github.com/ZhijieGears/identifier/bench/lang/pb"
	"github.com/ZhijieGears/identifier/bench/rustcall"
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

// freePort returns a loopback TCP port nothing listens on.
func freePort() int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fail(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// start runs a server and waits until network, address accepts connections.
func start(name, network, address string, args ...string) *exec.Cmd {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		fail(err)
	}
	for i := 0; ; i++ {
		if c, err := net.Dial(network, address); err == nil {
			c.Close()
			return cmd
		}
		if i > 300 {
			fail(fmt.Errorf("%s: %s %s never opened", name, network, address))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func httpCall(network, address string) call {
	hc := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, address)
		},
		MaxIdleConnsPerHost: 4,
	}}
	client, err := gen.NewClient("http://gear", gen.WithClient(hc))
	if err != nil {
		fail(err)
	}
	return func(ctx context.Context, values []string) ([]gen.PersonalIdResult, error) {
		res, err := client.CheckPersonalId(ctx, &gen.CountryCheckRequest{Country: gen.CountryCheckRequestCountryCN, Values: values})
		if err != nil {
			return nil, err
		}
		return res.Results, nil
	}
}

// grpcCall calls the gRPC service and turns its reply into the contract's results, as launchpad would.
func grpcCall(target string) call {
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fail(err)
	}
	client := pb.NewPersonalIdServiceClient(conn)
	return func(ctx context.Context, values []string) ([]gen.PersonalIdResult, error) {
		res, err := client.Check(ctx, &pb.CheckRequest{Values: values})
		if err != nil {
			return nil, err
		}
		out := make([]gen.PersonalIdResult, len(res.Results))
		for i, r := range res.Results {
			out[i] = fromPB(r)
		}
		return out, nil
	}
}

func fromPB(r *pb.PersonalId) gen.PersonalIdResult {
	out := gen.PersonalIdResult{Value: r.Value, Valid: r.Valid, Problems: make([]gen.ValueProblem, len(r.Problems))}
	for i, p := range r.Problems {
		out.Problems[i] = gen.ValueProblem(p)
	}
	if r.Normalized != nil {
		out.Normalized = gen.NewOptString(*r.Normalized)
	}
	if r.Scheme != nil {
		out.Scheme = gen.NewOptPersonalIdResultScheme(gen.PersonalIdResultScheme(*r.Scheme))
	}
	if r.RegionCode != nil {
		out.RegionCode = gen.NewOptString(*r.RegionCode)
	}
	if r.BirthDate != nil {
		d, err := time.Parse("2006-01-02", *r.BirthDate)
		if err == nil {
			out.BirthDate = gen.NewOptDate(d)
		}
	}
	if r.Gender != nil {
		out.Gender = gen.NewOptPersonalIdResultGender(gen.PersonalIdResultGender(*r.Gender))
	}
	if r.From_15Digits != nil {
		out.From15Digits = gen.NewOptBool(*r.From_15Digits)
	}
	return out
}

func toPB(r gen.PersonalIdResult) *pb.PersonalId {
	out := &pb.PersonalId{Value: r.Value, Valid: r.Valid, Problems: make([]string, len(r.Problems))}
	for i, p := range r.Problems {
		out.Problems[i] = string(p)
	}
	if v, ok := r.Normalized.Get(); ok {
		out.Normalized = &v
	}
	if v, ok := r.Scheme.Get(); ok {
		s := string(v)
		out.Scheme = &s
	}
	if v, ok := r.RegionCode.Get(); ok {
		out.RegionCode = &v
	}
	if v, ok := r.BirthDate.Get(); ok {
		s := v.Format("2006-01-02")
		out.BirthDate = &s
	}
	if v, ok := r.Gender.Get(); ok {
		s := string(v)
		out.Gender = &s
	}
	if v, ok := r.From15Digits.Get(); ok {
		out.From_15Digits = &v
	}
	return out
}

type grpcServer struct {
	pb.UnimplementedPersonalIdServiceServer
	g *identifier.Gear
}

func (s grpcServer) Check(ctx context.Context, req *pb.CheckRequest) (*pb.CheckResponse, error) {
	res, err := s.g.CheckPersonalId(ctx, &gen.CountryCheckRequest{Country: gen.CountryCheckRequestCountryCN, Values: req.Values})
	if err != nil {
		return nil, err
	}
	out := &pb.CheckResponse{Results: make([]*pb.PersonalId, len(res.Results))}
	for i, r := range res.Results {
		out.Results[i] = toPB(r)
	}
	return out, nil
}

func listen(addr string) net.Listener {
	var ln net.Listener
	var err error
	if p, ok := strings.CutPrefix(addr, "unix:"); ok {
		os.Remove(p)
		ln, err = net.Listen("unix", p)
	} else {
		ln, err = net.Listen("tcp", strings.TrimPrefix(addr, "tcp:"))
	}
	if err != nil {
		fail(err)
	}
	return ln
}

// httpServe serves the generated HTTP handler alone, without gearkit's middleware, like the bare axum
// server of the Rust version.
func httpServe(addr string) {
	srv, err := identifier.Server(identifier.New())
	if err != nil {
		fail(err)
	}
	fail(http.Serve(listen(addr), srv))
}

func grpcServe(addr string) {
	ln := listen(addr)
	s := grpc.NewServer()
	pb.RegisterPersonalIdServiceServer(s, grpcServer{g: identifier.New()})
	fail(s.Serve(ln))
}

func selfCPU() time.Duration {
	var u syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

// procCPU sums the time every thread of a process has spent on a CPU (/proc/PID/task/*/schedstat).
func procCPU(pid int) time.Duration {
	tasks, _ := filepath.Glob(fmt.Sprintf("/proc/%d/task/*/schedstat", pid))
	var total time.Duration
	for _, t := range tasks {
		b, err := os.ReadFile(t)
		if err != nil {
			continue
		}
		n, _ := strconv.ParseInt(strings.Fields(string(b))[0], 10, 64)
		total += time.Duration(n)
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
	if len(os.Args) == 3 && os.Args[1] == "grpc-serve" {
		grpcServe(os.Args[2])
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "http-serve" {
		httpServe(os.Args[2])
		return
	}
	goBin := flag.String("go", "", "the gear-identifier binary")
	rustBin := flag.String("rust", "", "the identifier-rs binary")
	samples := flag.Int("samples", 5, "samples per path and batch size")
	dur := flag.Duration("time", time.Second, "length of one sample")
	flag.Parse()
	if *goBin == "" || *rustBin == "" {
		flag.Usage()
		os.Exit(2)
	}
	self, err := os.Executable()
	if err != nil {
		fail(err)
	}
	dir, err := os.MkdirTemp("", "lang")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(dir)
	wasmCall, err := rustcall.Wasm(1000, 64*1000)
	if err != nil {
		fail(err)
	}
	g := identifier.New()
	inproc := func(ctx context.Context, values []string) ([]gen.PersonalIdResult, error) {
		res, err := g.CheckPersonalId(ctx, &gen.CountryCheckRequest{Country: gen.CountryCheckRequestCountryCN, Values: values})
		if err != nil {
			return nil, err
		}
		return res.Results, nil
	}
	paths := []path{
		{"go-in-process", inproc, nil},
		{"go-port", portCall, nil},
		{"rust-cgo", rustcall.Cgo, nil},
		{"rust-wasm", wasmCall, nil},
	}
	sock := func(n string) string { return filepath.Join(dir, n+".sock") }
	servers := []struct {
		name   string
		listen func() (network, address string, args []string)
		client func(network, address string) call
	}{
		{"go-gear-http-unix", func() (string, string, []string) {
			return "unix", sock("go-gear"), []string{*goBin, "serve", "--socket", sock("go-gear")}
		}, httpCall},
		{"go-http-unix", func() (string, string, []string) {
			return "unix", sock("go-http"), []string{self, "http-serve", "unix:" + sock("go-http")}
		}, httpCall},
		{"rust-http-unix", func() (string, string, []string) {
			return "unix", sock("rust-http"), []string{*rustBin, "http", "unix:" + sock("rust-http")}
		}, httpCall},
		{"go-grpc-unix", func() (string, string, []string) {
			return "unix", sock("go-grpc"), []string{self, "grpc-serve", "unix:" + sock("go-grpc")}
		}, func(_, a string) call { return grpcCall("unix:" + a) }},
		{"rust-grpc-unix", func() (string, string, []string) {
			return "unix", sock("rust-grpc"), []string{*rustBin, "grpc", "unix:" + sock("rust-grpc")}
		}, func(_, a string) call { return grpcCall("unix:" + a) }},
		{"go-http-tcp", func() (string, string, []string) {
			a := fmt.Sprintf("127.0.0.1:%d", freePort())
			return "tcp", a, []string{self, "http-serve", "tcp:" + a}
		}, httpCall},
		{"rust-http-tcp", func() (string, string, []string) {
			a := fmt.Sprintf("127.0.0.1:%d", freePort())
			return "tcp", a, []string{*rustBin, "http", "tcp:" + a}
		}, httpCall},
		{"go-grpc-tcp", func() (string, string, []string) {
			a := fmt.Sprintf("127.0.0.1:%d", freePort())
			return "tcp", a, []string{self, "grpc-serve", "tcp:" + a}
		}, func(_, a string) call { return grpcCall(a) }},
		{"rust-grpc-tcp", func() (string, string, []string) {
			a := fmt.Sprintf("127.0.0.1:%d", freePort())
			return "tcp", a, []string{*rustBin, "grpc", "tcp:" + a}
		}, func(_, a string) call { return grpcCall(a) }},
	}
	for _, s := range servers {
		network, address, args := s.listen()
		cmd := start(s.name, network, address, args...)
		defer cmd.Process.Kill()
		paths = append(paths, path{s.name, s.client(network, address), cmd})
	}

	ctx := context.Background()
	cases := cnValues()
	want, err := inproc(ctx, cases)
	if err != nil {
		fail(err)
	}
	wantJSON, _ := json.Marshal(want)
	var wantAny any
	_ = json.Unmarshal(wantJSON, &wantAny)
	for _, p := range paths[1:] {
		got, err := p.call(ctx, cases)
		if err != nil {
			fail(fmt.Errorf("%s: %w", p.name, err))
		}
		gotJSON, _ := json.Marshal(got)
		var gotAny any
		_ = json.Unmarshal(gotJSON, &gotAny)
		if !reflect.DeepEqual(gotAny, wantAny) {
			fail(fmt.Errorf("%s differs from in-process on the Chinese cases:\n%s\n%s", p.name, gotJSON, wantJSON))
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
