package main

import (
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, nil)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestPaginaMesaDeLuz(t *testing.T) {
	rec := pedir(t, "GET", "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{"mesa de luz", "lupa", "Tiras de teste", "filme"} {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(corpo, "http://") && !strings.Contains(corpo, "127.0.0.1") {
		t.Fatal("página referencia recurso externo")
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("faltou Cache-Control: no-store")
	}
}

func TestHealth(t *testing.T) {
	rec := pedir(t, "GET", "/api/health")
	var dados map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &dados); err != nil {
		t.Fatal(err)
	}
	if dados["ok"] != true || dados["agente"] != "ara800" {
		t.Fatalf("health = %v", dados)
	}
}

func TestAPIDemo(t *testing.T) {
	rec := pedir(t, "GET", "/api/demo")
	var dados struct {
		Analise Analise           `json:"analise"`
		Filtros []resultadoFiltro `json:"filtros"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &dados); err != nil {
		t.Fatal(err)
	}
	if dados.Analise.Largura != 320 || len(dados.Analise.Paleta) != 6 {
		t.Fatalf("análise inesperada: %+v", dados.Analise)
	}
	if len(dados.Filtros) != len(NomesFiltro) {
		t.Fatalf("filtros = %d, esperado %d", len(dados.Filtros), len(NomesFiltro))
	}
}

func TestAPIImagemEFiltroPNG(t *testing.T) {
	for _, caminho := range []string{"/api/imagem.png", "/api/filtro/sepia.png", "/api/filtro/bordas.png", "/api/ajustar.png?brilho=20&contraste=10"} {
		rec := pedir(t, "GET", caminho)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", caminho, rec.Code)
		}
		img, err := png.Decode(rec.Body)
		if err != nil {
			t.Fatalf("GET %s não é PNG: %v", caminho, err)
		}
		if img.Bounds().Dx() != 320 || img.Bounds().Dy() != 240 {
			t.Fatalf("GET %s = %v", caminho, img.Bounds())
		}
	}
	if rec := pedir(t, "GET", "/api/filtro/aquarela.png"); rec.Code != http.StatusBadRequest {
		t.Fatalf("filtro inválido = %d, esperado 400", rec.Code)
	}
	if rec := pedir(t, "GET", "/api/ajustar.png?brilho=abc"); rec.Code != http.StatusBadRequest {
		t.Fatalf("brilho inválido = %d, esperado 400", rec.Code)
	}
	if rec := pedir(t, "GET", "/nada"); rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida = %d, esperado 404", rec.Code)
	}
}
