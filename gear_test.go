package identifier

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/identifier/v3/data"
)

func dataDir(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	if err := build.Run(Manifest, data.Recipes(), []string{"build", "phonemeta", filepath.Join("data", "phonemeta", "sources"), dir}, io.Discard); err != nil {
		t.Fatal(err)
	}
	return dir
}

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	return serverWith(t, dataDir(t), loadModes[0].c)
}

// loadModes are gearkit's two load times; the functional tests run in both (launchpad
// docs/platform/performance.md section 2).
var loadModes = []struct {
	name string
	c    gearkit.Config
}{{"lazy", gearkit.LoadModes()["lazy"]}, {"eager", gearkit.LoadModes()["eager"]}}

func serverWith(t *testing.T, dir string, c gearkit.Config) *httptest.Server {
	t.Helper()
	g, _, err := New(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	g.now = func() time.Time { return time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC) }
	srv, err := Handler(g)
	if err != nil {
		t.Fatal(err)
	}
	h := gearkit.Mux(gearkit.Gear{Name: "identifier", Version: "test", Manifest: Manifest, Handler: srv},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s
}

func paths(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	path := ""
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "  /") && strings.HasSuffix(line, ":") {
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		} else if id, ok := strings.CutPrefix(strings.TrimSpace(line), "operationId: "); ok {
			out[id] = path
		}
	}
	return out
}

func params(c map[string]any) map[string]any {
	p := map[string]any{}
	if m, ok := c["params"].(map[string]any); ok {
		for k, v := range m {
			p[k] = v
		}
	}
	return p
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func results(c map[string]any) map[string]any {
	r := map[string]any{}
	for k, v := range c {
		if k != "params" {
			r[k] = v
		}
	}
	return r
}

func post(t *testing.T, url string, body any) (int, string, []byte) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out
}

func TestCasesOverHTTP(t *testing.T) {
	dir := dataDir(t)
	for _, m := range loadModes {
		t.Run(m.name, func(t *testing.T) { casesOverHTTP(t, serverWith(t, dir, m.c)) })
	}
}

func casesOverHTTP(t *testing.T, s *httptest.Server) {
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	if len(files) != len(paths) {
		t.Fatalf("%d case files for %d operations", len(files), len(paths))
	}
	for _, path := range files {
		raw, _ := os.ReadFile(path)
		var f struct {
			Operation string           `json:"operation"`
			Cases     []map[string]any `json:"cases"`
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		batches := map[string][]map[string]any{}
		var order []string
		for _, c := range f.Cases {
			key, _ := json.Marshal(params(c))
			if _, ok := batches[string(key)]; !ok {
				order = append(order, string(key))
			}
			batches[string(key)] = append(batches[string(key)], c)
		}
		for _, key := range order {
			cases := batches[key]
			req := params(cases[0])
			values := []string{}
			for _, c := range cases {
				values = append(values, str(c["value"]))
			}
			req["values"] = values
			code, _, body := post(t, s.URL+paths[f.Operation], req)
			if code != 200 {
				t.Fatalf("%s: status %d %s", f.Operation, code, body)
			}
			var got struct{ Results []map[string]any }
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}
			for i, c := range cases {
				if want := results(c); !reflect.DeepEqual(got.Results[i], want) {
					t.Errorf("%s %q:\n got  %v\n want %v", f.Operation, c["value"], got.Results[i], want)
				}
			}
		}
	}
}

func TestRejectedRequests(t *testing.T) {
	s := testServer(t)
	tooMany := make([]string, 1001)
	cases := []struct {
		name string
		path string
		body any
	}{
		{"no values", "/business-id/check", map[string]any{"country": "CN"}},
		{"empty batch", "/business-id/check", map[string]any{"country": "CN", "values": []string{}}},
		{"too many", "/business-id/check", map[string]any{"country": "CN", "values": tooMany}},
		{"too long", "/business-id/check", map[string]any{"country": "CN", "values": []string{strings.Repeat("1", 65)}}},
		{"no country", "/business-id/check", map[string]any{"values": []string{"x"}}},
		{"country without rules", "/business-id/check", map[string]any{"country": "FR", "values": []string{"x"}}},
		{"not json", "/business-id/check", "{"},
		{"phone country in lower case", "/phone/check", map[string]any{"country": "ch", "values": []string{"044 668 18 00"}}},
		{"phone value too long", "/phone/check", map[string]any{"values": []string{"+" + strings.Repeat("1", 64)}}},
	}
	for _, c := range cases {
		code, ct, body := post(t, s.URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != 400 || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
	code, _, body := post(t, s.URL+"/nope", map[string]any{"values": []string{"x"}})
	if code != 404 || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s", code, body)
	}
}

func TestManifest(t *testing.T) {
	s := testServer(t)
	resp, err := http.Get(s.URL + "/manifest")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	if !bytes.Equal(b, Manifest) || !strings.Contains(string(b), "name: identifier") {
		t.Fatalf("manifest: %s", b)
	}
	for op := range paths(t) {
		if !strings.Contains(string(b), op+":") {
			t.Errorf("manifest does not list %s", op)
		}
	}
}

func TestWithoutPhoneData(t *testing.T) {
	for _, m := range loadModes {
		t.Run(m.name, func(t *testing.T) { withoutPhoneData(t, serverWith(t, t.TempDir(), m.c)) })
	}
}

func withoutPhoneData(t *testing.T, s *httptest.Server) {
	code, _, body := post(t, s.URL+"/phone/check", map[string]any{"values": []string{"+41 44 668 18 00"}})
	if code != 503 || !strings.Contains(string(body), gearkit.CodeDataMissing) {
		t.Errorf("phone without its data package: %d %s", code, body)
	}
	code, _, body = post(t, s.URL+"/imei/check", map[string]any{"values": []string{"490154203237518"}})
	if code != 200 {
		t.Errorf("imei without data packages: %d %s", code, body)
	}
}

func TestUnits(t *testing.T) {
	_, units, err := New(dataDir(t), loadModes[0].c)
	if err != nil {
		t.Fatal(err)
	}
	if got := units.Names(); !reflect.DeepEqual(got, []string{"phonemeta"}) {
		t.Fatalf("units %v, want [phonemeta]", got)
	}
	if err := units.Load("phonemeta"); err != nil {
		t.Fatal(err)
	}
}

func TestManifestListsTheBuiltPackage(t *testing.T) {
	dir := dataDir(t)
	if err := build.Run(Manifest, data.Recipes(), []string{"release", "phonemeta", filepath.Join(dir, "phonemeta.gpk")}, io.Discard); err != nil {
		t.Error(err)
	}
}
