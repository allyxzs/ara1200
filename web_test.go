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

func TestHealthAndDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1200"`) ||
		!strings.Contains(rec.Body.String(), `"porta":12000`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var s Summary
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil || s.Count != 13 {
		t.Fatalf("demo %v %+v", err, s)
	}
}

func TestAnalyzeEndpoint(t *testing.T) {
	body := `{"deals":[{"name":"A","stage":"won","value":100},{"name":"B","stage":"lead","value":200}]}`
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("analyze %d %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(`{"deals":[]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty analyze should be 400, got %d", rec.Code)
	}
}

func dictKeys(lang string) map[string]bool {
	start := strings.Index(Page, "\n"+lang+":{")
	if start < 0 {
		return nil
	}
	block := Page[start:]
	for _, sep := range []string{"},\n", "}};"} {
		if end := strings.Index(block, sep); end >= 0 {
			block = block[:end]
		}
	}
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)(?:^|[,{])([a-z_]+):"`).FindAllStringSubmatch(block, -1) {
		keys[m[1]] = true
	}
	return keys
}

func TestPageTrilingual(t *testing.T) {
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1200-lang")`, `||"en"`, `localStorage.setItem("ara1200-lang"`} {
		if !strings.Contains(Page, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	en, pt, es := dictKeys("en"), dictKeys("pt"), dictKeys("es")
	if len(en) < 20 {
		t.Fatalf("en keys %v", en)
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	if len(pt) != len(en) || len(es) != len(en) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	pt, err := os.ReadFile("README.pt-BR.md")
	if err != nil {
		t.Fatal(err)
	}
	es, err := os.ReadFile("README.es.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, other := range []string{"README.pt-BR.md", "README.es.md"} {
		if !strings.Contains(string(en), other) {
			t.Fatalf("README.md must link %s", other)
		}
	}
	if !strings.Contains(string(pt), "README.md") || !strings.Contains(string(pt), "README.es.md") {
		t.Fatal("pt README links")
	}
	if !strings.Contains(string(es), "README.md") || !strings.Contains(string(es), "README.pt-BR.md") {
		t.Fatal("es README links")
	}
	for _, doc := range []string{string(en), string(pt), string(es)} {
		if !strings.Contains(doc, "assets/demo.gif") || !strings.Contains(doc, "127.0.0.1:12000") {
			t.Fatal("README missing demo.gif or port")
		}
	}
}
