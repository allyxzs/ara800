package main

import (
	"encoding/json"
	"fmt"
	"image"
	"io"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 800 — Estúdio de Imagens
A mesa de luz acende e a foto não sai da sala: criação e edição de
imagens com direção de arte, 100% local (Go, só biblioteca padrão).

Uso:
  ara800 demo                            mesa de luz com a paisagem procedural
  ara800 serve [porta]                   interface web em http://127.0.0.1:8000
  ara800 grafico [arquivo]               histograma RGB da demo em SVG
                                         (padrão: assets/grafico.svg)
  ara800 analisar <arquivo>              parecer JSON (médias, paleta, picos)
  ara800 paleta <arquivo> [n]            cores dominantes (padrão: 6)
  ara800 filtro <tipo> <entrada> <saida> [intensidade]
                                         tipos: cinza, sepia, inverter,
                                         brilho, contraste, desfoque, bordas
  ara800 redimensionar <LxA> <metodo> <entrada> <saida>
                                         metodo: nearest ou bilinear
  ara800 gerar <saida.png> [LxA]         paisagem procedural (padrão 320x240)
  ara800 contato <saida.png> <img...>    folha de contato com as imagens
  ara800 --version                       mostra a versão
  ara800 --help                          esta ajuda

Entrada: PNG ou JPEG. Saída: PNG ou JPEG pela extensão.
Nada é enviado para a rede: o servidor escuta só em 127.0.0.1.
`

func falhar(codigo int, formato string, args ...any) {
	fmt.Fprintf(os.Stderr, "erro: "+formato+"\n", args...)
	os.Exit(codigo)
}

func dimensoes(texto string) (int, int, error) {
	partes := strings.Split(strings.ToLower(texto), "x")
	if len(partes) != 2 {
		return 0, 0, fmt.Errorf("dimensões %q inválidas (use LxA, ex.: 160x120)", texto)
	}
	l, err1 := strconv.Atoi(partes[0])
	a, err2 := strconv.Atoi(partes[1])
	if err1 != nil || err2 != nil {
		return 0, 0, fmt.Errorf("dimensões %q inválidas (use LxA, ex.: 160x120)", texto)
	}
	return l, a, nil
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 800 Estúdio de Imagens %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 8000
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				falhar(2, "porta inválida: %s", args[1])
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(1, "%v", err)
		}
	case "analisar", "analise":
		if len(args) != 2 {
			falhar(2, "uso: ara800 analisar <arquivo>")
		}
		img, formato, err := lerImagem(args[1])
		if err != nil {
			falhar(1, "%v", err)
		}
		saida := map[string]any{"arquivo": args[1], "formato": formato, "analise": analisarImagem(img)}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(saida)
	case "paleta":
		if len(args) < 2 || len(args) > 3 {
			falhar(2, "uso: ara800 paleta <arquivo> [n]")
		}
		n := 6
		if len(args) == 3 {
			v, err := strconv.Atoi(args[2])
			if err != nil || v < 1 || v > 64 {
				falhar(2, "n inválido: %s (1..64)", args[2])
			}
			n = v
		}
		img, _, err := lerImagem(args[1])
		if err != nil {
			falhar(1, "%v", err)
		}
		for _, amostra := range paleta(img, n) {
			fmt.Printf("%s · %d pixels · %.1f%%\n", amostra.Hex, amostra.Pixels, amostra.Percentual)
		}
	case "filtro":
		if len(args) < 4 || len(args) > 5 {
			falhar(2, "uso: ara800 filtro <tipo> <entrada> <saida> [intensidade]")
		}
		intensidade := 0.0
		if len(args) == 5 {
			v, err := strconv.ParseFloat(args[4], 64)
			if err != nil {
				falhar(2, "intensidade inválida: %s", args[4])
			}
			intensidade = v
		}
		img, _, err := lerImagem(args[2])
		if err != nil {
			falhar(1, "%v", err)
		}
		filtrada, err := aplicarFiltro(args[1], img, intensidade)
		if err != nil {
			falhar(2, "%v", err)
		}
		if err := salvarImagem(args[3], filtrada); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("filtro %s aplicado: %s → %s\n", args[1], args[2], args[3])
	case "redimensionar":
		if len(args) != 5 {
			falhar(2, "uso: ara800 redimensionar <LxA> <nearest|bilinear> <entrada> <saida>")
		}
		l, a, err := dimensoes(args[1])
		if err != nil {
			falhar(2, "%v", err)
		}
		img, _, err := lerImagem(args[3])
		if err != nil {
			falhar(1, "%v", err)
		}
		redimensionada, err := redimensionar(img, l, a, args[2])
		if err != nil {
			falhar(2, "%v", err)
		}
		if err := salvarImagem(args[4], redimensionada); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("redimensionada (%s): %s → %s (%dx%d)\n", args[2], args[3], args[4], l, a)
	case "gerar":
		if len(args) < 2 || len(args) > 3 {
			falhar(2, "uso: ara800 gerar <saida.png> [LxA]")
		}
		l, a := demoLargura, demoAltura
		if len(args) == 3 {
			var err error
			l, a, err = dimensoes(args[2])
			if err != nil {
				falhar(2, "%v", err)
			}
		}
		if err := salvarImagem(args[1], imagemProcedural(l, a)); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("paisagem procedural gravada em %s (%dx%d)\n", args[1], l, a)
	case "contato":
		if len(args) < 3 {
			falhar(2, "uso: ara800 contato <saida.png> <imagem...>")
		}
		var imagens []image.Image
		for _, caminho := range args[2:] {
			img, _, err := lerImagem(caminho)
			if err != nil {
				falhar(1, "%v", err)
			}
			imagens = append(imagens, img)
		}
		colunas := 3
		if len(imagens) < colunas {
			colunas = len(imagens)
		}
		folha, err := folhaContato(imagens, colunas, 200, 150)
		if err != nil {
			falhar(1, "%v", err)
		}
		if err := salvarImagem(args[1], folha); err != nil {
			falhar(1, "%v", err)
		}
		fb := folha.Bounds()
		fmt.Printf("folha de contato gravada em %s (%d quadros, %dx%d)\n", args[1], len(imagens), fb.Dx(), fb.Dy())
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}
