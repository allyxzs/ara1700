package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHealth(t *testing.T) {
	rec := get(t, "/api/health")
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != true || body["agente"] != "ara1700" || body["porta"] != float64(17000) {
		t.Fatalf("health = %v", body)
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := get(t, "/api/demo")
	var r Report
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Home.Name != "Verde FC" || r.Minute != 67 || len(r.Recommendations) == 0 {
		t.Fatalf("demo report: %+v", r.Home)
	}
}

func TestAnalyzeEndpoint(t *testing.T) {
	raw, _ := json.Marshal(DemoMatch())
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/analyze", strings.NewReader(string(raw))))
	if rec.Code != 200 {
		t.Fatalf("POST /api/analyze = %d: %s", rec.Code, rec.Body)
	}
	bad := httptest.NewRecorder()
	handler().ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/api/analyze", strings.NewReader(`{"minute":999}`)))
	if bad.Code != 400 {
		t.Fatalf("invalid match = %d, want 400", bad.Code)
	}
	notPost := get(t, "/api/analyze")
	if notPost.Code != 405 {
		t.Fatalf("GET /api/analyze = %d, want 405", notPost.Code)
	}
}

// i18nKeys extracts dictionary keys from one language block of the page.
func i18nKeys(t *testing.T, start, end string) map[string]bool {
	t.Helper()
	i := strings.Index(pageHTML, start)
	j := strings.Index(pageHTML, end)
	if i < 0 || j < 0 || j <= i {
		t.Fatalf("dictionary block %q..%q not found", start, end)
	}
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^([a-zA-Z_]+):"`).FindAllStringSubmatch(pageHTML[i:j], -1) {
		keys[m[1]] = true
	}
	return keys
}

func TestPageTrilingual(t *testing.T) {
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1700-lang")||"en"`, `localStorage.setItem("ara1700-lang"`,
		`document.documentElement.lang`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	en := i18nKeys(t, "\nen:{\n", "\n},\npt:{")
	pt := i18nKeys(t, "\npt:{\n", "\n},\nes:{")
	es := i18nKeys(t, "\nes:{\n", "\n}};")
	if len(en) < 40 {
		t.Fatalf("only %d EN keys", len(en))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Errorf("key %q missing in pt=%v es=%v", k, pt[k], es[k])
		}
	}
	if len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	// Every recommendation code the core can emit must be translated.
	for _, code := range []string{"protect_lead", "manage_clock", "chase_game", "raise_tempo",
		"ride_momentum", "stem_momentum", "attack_channel", "fresh_legs", "pressing_fade",
		"shot_selection", "finishing_variance", "discipline_risk", "set_pieces",
		"midfield_overload", "slow_tempo", "decide_risk", "hold_shape"} {
		if !en["rec_"+code] {
			t.Errorf("missing translation for rec_%s", code)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	files := map[string][]string{
		"README.md":       {"README.pt-BR.md", "README.es.md", "assets/demo.gif"},
		"README.pt-BR.md": {"README.md", "README.es.md", "assets/demo.gif"},
		"README.es.md":    {"README.md", "README.pt-BR.md", "assets/demo.gif"},
	}
	for name, needles := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, n := range needles {
			if !strings.Contains(string(raw), n) {
				t.Errorf("%s missing link to %s", name, n)
			}
		}
	}
}
