package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Servidor da mesa de luz: escuta SÓ em 127.0.0.1, sem log de acesso,
// Cache-Control: no-store. As imagens filtradas são geradas em memória.

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/imagem.png", apiImagem)
	mux.HandleFunc("/api/filtro/", apiFiltro)
	mux.HandleFunc("/api/ajustar.png", apiAjustar)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 800 — mesa de luz acesa em http://127.0.0.1:%d (só nesta máquina; Ctrl+C apaga a luz)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada nesta mesa de luz")
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "use GET nesta rota")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara800", "nome": "Estúdio de Imagens", "versao": versao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	img := imagemDemo()
	filtros := make([]resultadoFiltro, 0, len(NomesFiltro))
	for _, nome := range NomesFiltro {
		filtrada, err := aplicarFiltro(nome, img, 0)
		if err != nil {
			continue
		}
		fa := analisarImagem(filtrada)
		filtros = append(filtros, resultadoFiltro{nome, fa.LuminanciaMedia, fa.CoresUnicas, fa.Assinatura})
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"analise": analisarImagem(img),
		"filtros": filtros,
	})
}

func enviarPNG(w http.ResponseWriter, codificar func(*bytes.Buffer) error) {
	var buf bytes.Buffer
	if err := codificar(&buf); err != nil {
		erroJSON(w, http.StatusInternalServerError, "falha ao codificar PNG")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	_, _ = w.Write(buf.Bytes())
}

func apiImagem(w http.ResponseWriter, r *http.Request) {
	enviarPNG(w, func(buf *bytes.Buffer) error { return png.Encode(buf, imagemDemo()) })
}

// GET /api/filtro/<nome>.png — a demo passada pelo banho pedido.
func apiFiltro(w http.ResponseWriter, r *http.Request) {
	nome := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/filtro/"), ".png")
	intensidade := 0.0
	if v := r.URL.Query().Get("intensidade"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			erroJSON(w, http.StatusBadRequest, "intensidade inválida")
			return
		}
		intensidade = f
	}
	filtrada, err := aplicarFiltro(nome, imagemDemo(), intensidade)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	enviarPNG(w, func(buf *bytes.Buffer) error { return png.Encode(buf, filtrada) })
}

// GET /api/ajustar.png?brilho=20&contraste=-10
func apiAjustar(w http.ResponseWriter, r *http.Request) {
	ler := func(chave string) (float64, error) {
		v := r.URL.Query().Get(chave)
		if v == "" {
			return 0, nil
		}
		return strconv.ParseFloat(v, 64)
	}
	brilho, err1 := ler("brilho")
	contraste, err2 := ler("contraste")
	if err1 != nil || err2 != nil {
		erroJSON(w, http.StatusBadRequest, "brilho/contraste devem ser números")
		return
	}
	ajustada := filtroBrilhoContraste(imagemDemo(), brilho, contraste)
	enviarPNG(w, func(buf *bytes.Buffer) error { return png.Encode(buf, ajustada) })
}
