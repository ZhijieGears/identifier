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
)

// testServer serves the Gear as the standalone executable does, with a fixed
// date so the birth-date cases do not depend on the day the tests run.
func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	g := New()
	g.now = func() time.Time { return time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC) }
	srv, err := Server(g)
	if err != nil {
		t.Fatal(err)
	}
	h := gearkit.Mux(gearkit.Gear{Name: "identifier", Version: "test", Manifest: Manifest, Handler: srv},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s
}

var paths = map[string]string{
	"checkCnResidentId": "/cn-resident-id/check", "checkUscc": "/uscc/check",
	"checkOrgCode": "/org-code/check", "checkBankCard": "/bank-card/check",
	"checkIban": "/iban/check", "checkBic": "/bic/check",
	"checkVin": "/vin/check", "checkContainer": "/container/check",
}

func post(t *testing.T, url string, body any) (int, string, []byte) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out
}

// TestCasesOverHTTP sends every shared case through the served contract: each
// case file as one batch, so order and batching are covered too.
func TestCasesOverHTTP(t *testing.T) {
	s := testServer(t)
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
		// Cases with their own request options go in their own batch.
		batches := map[bool][]map[string]any{}
		for _, c := range f.Cases {
			_, own := c["require_check_digit"]
			batches[own] = append(batches[own], c)
		}
		for own, cases := range batches {
			req := map[string]any{"values": []string{}}
			values := []string{}
			for _, c := range cases {
				values = append(values, c["value"].(string))
			}
			req["values"] = values
			if own {
				req["require_check_digit"] = cases[0]["require_check_digit"]
			}
			code, _, body := post(t, s.URL+paths[f.Operation], req)
			if code != 200 {
				t.Fatalf("%s: status %d %s", f.Operation, code, body)
			}
			var got struct{ Results []map[string]any }
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}
			for i, c := range cases {
				want := map[string]any{}
				for k, v := range c {
					if k != "require_check_digit" {
						want[k] = v
					}
				}
				if !reflect.DeepEqual(got.Results[i], want) {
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
		body any
	}{
		{"no values", map[string]any{}},
		{"empty batch", map[string]any{"values": []string{}}},
		{"too many", map[string]any{"values": tooMany}},
		{"too long", map[string]any{"values": []string{strings.Repeat("1", 65)}}},
		{"not json", "{"},
	}
	for _, c := range cases {
		code, ct, body := post(t, s.URL+"/uscc/check", c.body)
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
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if !bytes.Equal(b, Manifest) || !strings.Contains(string(b), "name: identifier") {
		t.Fatalf("manifest: %s", b)
	}
	for op := range paths {
		if !strings.Contains(string(b), op+":") {
			t.Errorf("manifest does not list %s", op)
		}
	}
}
