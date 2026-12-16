package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	NovoHandler().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, "GET", "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var d map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d["ok"] != true || d["agente"] != "ara164" || d["porta"] != float64(1640) {
		t.Fatalf("health inesperado: %v", d)
	}
}

func TestPagina(t *testing.T) {
	rec := pedir(t, "GET", "/", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Gestão do Tempo") {
		t.Fatalf("página falhou: %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "draggable") {
		t.Fatal("página deveria ter cartões arrastáveis")
	}
}

func TestDemoAPI(t *testing.T) {
	rec := pedir(t, "GET", "/api/demo", "")
	var p Plano
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.Agente != "ara164" || len(p.Semana) != 5 {
		t.Fatalf("demo inesperada: %+v", p)
	}
}

func TestPostPlanejar(t *testing.T) {
	corpo := `{"capacidade_dia_min":120,"tarefas":[` +
		`{"titulo":"Urgente importante","impacto":5,"urgencia":5,"minutos":60},` +
		`{"titulo":"Distração","impacto":1,"urgencia":1,"minutos":30}]}`
	rec := pedir(t, "POST", "/api/planejar", corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var p Plano
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Eliminar) != 1 || p.Semana[0].Minutos != 60 {
		t.Fatalf("plano inesperado: %+v", p)
	}
}

func TestPostInvalido(t *testing.T) {
	if rec := pedir(t, "POST", "/api/planejar", `{"tarefas":[]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, veio %d", rec.Code)
	}
	if rec := pedir(t, "GET", "/nada", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("esperava 404, veio %d", rec.Code)
	}
}
