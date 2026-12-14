package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requisitar(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, rota, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestPaginaInicial(t *testing.T) {
	rec := requisitar(t, "GET", "/", "")
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, marca := range []string{"guarita", "Livro de ocorrências", "lanterna", "471"} {
		if !strings.Contains(corpo, marca) {
			t.Fatalf("página sem %q", marca)
		}
	}
	if strings.Contains(corpo, "http://") && !strings.Contains(corpo, "127.0.0.1") {
		t.Fatal("página referencia recurso externo")
	}
	if strings.Contains(corpo, "https://") {
		t.Fatal("página referencia CDN externo")
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("faltou Cache-Control: no-store")
	}
}

func TestSaude(t *testing.T) {
	rec := requisitar(t, "GET", "/api/saude", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status": "ok"`) &&
		!strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("saúde: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoAPI(t *testing.T) {
	rec := requisitar(t, "GET", "/api/demo", "")
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	var dados struct {
		Itens []itemDemo `json:"itens"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &dados); err != nil {
		t.Fatal(err)
	}
	if len(dados.Itens) != len(exemplosDemo) {
		t.Fatalf("itens = %d", len(dados.Itens))
	}
}

func TestAnalisarAPI200SemEco(t *testing.T) {
	rec := requisitar(t, "POST", "/api/analisar", `{"senha":"Futebol2024!Xq"}`)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "Futebol") {
		t.Fatalf("API ecoou a senha: %s", rec.Body.String())
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Comprimento != 14 {
		t.Fatalf("comprimento %d", a.Comprimento)
	}
}

func TestAnalisarAPI400(t *testing.T) {
	for _, corpo := range []string{
		`{}`, `{"senha":""}`, `{"senha":123}`, `não é json`,
		`{"senha":"ok","extra":1}`,
		`{"senha":"` + strings.Repeat("a", 300) + `"}`,
	} {
		rec := requisitar(t, "POST", "/api/analisar", corpo)
		if rec.Code != 400 {
			t.Fatalf("corpo %q: status %d", corpo, rec.Code)
		}
	}
}

func TestMetodos405(t *testing.T) {
	for _, caso := range [][2]string{
		{"GET", "/api/analisar"}, {"POST", "/api/saude"},
		{"POST", "/api/demo"}, {"DELETE", "/"},
	} {
		rec := requisitar(t, caso[0], caso[1], "")
		if rec.Code != 405 {
			t.Fatalf("%s %s: status %d", caso[0], caso[1], rec.Code)
		}
	}
}

func TestRotaDesconhecida404(t *testing.T) {
	rec := requisitar(t, "GET", "/porao", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
}
