package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha o histograma RGB da imagem demo (32 faixas por
// canal, curvas translúcidas sobre a mesa de luz), gerado pelo próprio
// código e determinístico byte a byte.
func graficoSVG() string {
	const (
		largura = 820
		altura  = 460
		margemE = 64
		margemD = 36
		topo    = 104
		base    = 392
		faixas  = 32
	)
	hist := histograma(imagemDemo())
	agrupar := func(arr [256]int) [faixas]int {
		var saida [faixas]int
		for v, c := range arr {
			saida[v*faixas/256] += c
		}
		return saida
	}
	canais := []struct {
		nome  string
		cor   string
		dados [faixas]int
	}{
		{"vermelho", "#e4572e", agrupar(hist.R)},
		{"verde", "#3f9d63", agrupar(hist.G)},
		{"azul", "#3d6fb4", agrupar(hist.B)},
	}
	maximo := 0
	for _, canal := range canais {
		for _, v := range canal.dados {
			if v > maximo {
				maximo = v
			}
		}
	}
	util := float64(largura - margemE - margemD)
	passo := util / faixas

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Histograma RGB da imagem de demonstração do ARA 800">`+"\n", largura, altura, largura, altura)
	fmt.Fprintf(&b, `  <rect width="%d" height="%d" fill="#171512"/>`+"\n", largura, altura)
	// brilho da mesa de luz
	fmt.Fprintf(&b, `  <rect x="40" y="84" width="%d" height="%d" rx="10" fill="#f4ecd8"/>`+"\n", largura-80, base-topo+34)
	b.WriteString(`  <text x="40" y="44" font-family="Georgia, serif" font-size="27" font-weight="bold" fill="#f4ecd8">ARA 800 · Estúdio de Imagens</text>` + "\n")
	b.WriteString(`  <text x="40" y="70" font-family="Georgia, serif" font-size="16" fill="#cbbfa3">Histograma RGB da paisagem procedural da demo (320×240) — 32 faixas por canal</text>` + "\n")
	// grade horizontal
	for i := 0; i <= 4; i++ {
		y := float64(base) - float64(base-topo)*float64(i)/4
		fmt.Fprintf(&b, `  <line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#d8cbae" stroke-width="1"/>`+"\n",
			margemE, y, largura-margemD, y)
		fmt.Fprintf(&b, `  <text x="%d" y="%.1f" text-anchor="end" font-family="monospace" font-size="11" fill="#6b5f45">%d</text>`+"\n",
			margemE-8, y+4, maximo*i/4)
	}
	for _, canal := range canais {
		var pontos strings.Builder
		fmt.Fprintf(&pontos, "%.1f,%d ", float64(margemE), base)
		for i, v := range canal.dados {
			x := float64(margemE) + (float64(i)+0.5)*passo
			y := float64(base) - float64(base-topo)*float64(v)/float64(maximo)
			fmt.Fprintf(&pontos, "%.1f,%.1f ", x, y)
		}
		fmt.Fprintf(&pontos, "%.1f,%d", float64(largura-margemD), base)
		fmt.Fprintf(&b, `  <polygon points="%s" fill="%s" fill-opacity="0.38" stroke="%s" stroke-width="2"/>`+"\n",
			pontos.String(), canal.cor, canal.cor)
	}
	for _, v := range []int{0, 64, 128, 192, 255} {
		x := float64(margemE) + util*float64(v)/255
		fmt.Fprintf(&b, `  <text x="%.1f" y="%d" text-anchor="middle" font-family="monospace" font-size="11" fill="#6b5f45">%d</text>`+"\n", x, base+20, v)
	}
	// legenda como tiras de teste
	for i, canal := range canais {
		x := margemE + i*150
		fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="26" height="14" fill="%s"/>`+"\n", x, altura-34, canal.cor)
		fmt.Fprintf(&b, `  <text x="%d" y="%d" font-family="Georgia, serif" font-size="14" fill="#f4ecd8">%s</text>`+"\n", x+34, altura-22, canal.nome)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
