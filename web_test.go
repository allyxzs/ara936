package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health = %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["status"] != "ok" || corpo["agente"] != "ara936" ||
		corpo["porta"] != float64(9360) {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaEDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Caderneta de Fiado") {
		t.Errorf("página = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "agentes fictícios") ||
		!strings.Contains(rec.Body.String(), "CONFIO") {
		t.Error("página sem rótulo de simulação ou carimbos")
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Ranking) != 5 || r.Ranking[0].Nome != "Prumo" || !r.Simulacao {
		t.Errorf("demo inesperada: %+v", r.Ranking)
	}
}

func TestAvaliarViaAPI(t *testing.T) {
	corpo := `{"data_referencia":"2026-12-15","agentes":[{"nome":"A"},{"nome":"B"}],
		"eventos":[{"agente":"A","avaliador":"x","data":"2026-12-15","resultado":"no_prazo","nota":5},
		           {"agente":"B","avaliador":"x","data":"2026-12-15","resultado":"falha","nota":1}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/avaliar", strings.NewReader(corpo))
	novoHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("avaliar = %d: %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Ranking[0].Nome != "A" || r.Ranking[0].Escore != 100 || r.Ranking[1].Escore != 0 {
		t.Errorf("ranking da API errado: %+v", r.Ranking)
	}
}

func TestAvaliarInvalido(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/avaliar", strings.NewReader(`{"agentes":[]}`))
	novoHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, veio %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("esperado 404, veio %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/avaliar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("esperado 405, veio %d", rec.Code)
	}
}
