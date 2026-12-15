package main

import (
	"fmt"
	"image"
	"strings"
)

// A demo gera a paisagem procedural 320×240, analisa, passa pelos filtros
// e monta a folha de contato — tudo offline e determinístico: mesmos
// valores em qualquer máquina, clone ou checkout.

const demoLargura, demoAltura = 320, 240

func imagemDemo() *image.RGBA { return imagemProcedural(demoLargura, demoAltura) }

type resultadoFiltro struct {
	Nome        string  `json:"nome"`
	Luminancia  float64 `json:"luminanciaMedia"`
	CoresUnicas int     `json:"coresUnicas"`
	Assinatura  string  `json:"assinatura"`
}

func rodarDemo() string {
	img := imagemDemo()
	a := analisarImagem(img)
	var b strings.Builder
	b.WriteString("ARA 800 — Estúdio de Imagens · mesa de luz de demonstração\n")
	b.WriteString("Paisagem procedural gerada pelo próprio código; nada sai da máquina.\n\n")
	fmt.Fprintf(&b, "imagem demo: %d×%d · %d pixels · %d cores únicas\n",
		a.Largura, a.Altura, a.Pixels, a.CoresUnicas)
	fmt.Fprintf(&b, "médias RGB: %.1f / %.1f / %.1f · luminância média %.1f\n",
		a.MediaR, a.MediaG, a.MediaB, a.LuminanciaMedia)
	fmt.Fprintf(&b, "picos do histograma: R=%d G=%d B=%d\n", a.PicoR, a.PicoG, a.PicoB)
	fmt.Fprintf(&b, "assinatura dos pixels (FNV-1a): %s\n\n", a.Assinatura)
	b.WriteString("paleta dominante (quantização 4 bits/canal):\n")
	for _, amostra := range a.Paleta {
		fmt.Fprintf(&b, "  %s · %d pixels · %.1f%%\n", amostra.Hex, amostra.Pixels, amostra.Percentual)
	}
	b.WriteString("\nfiltros sobre a mesma imagem:\n")
	for _, nome := range NomesFiltro {
		filtrada, err := aplicarFiltro(nome, img, 0)
		if err != nil {
			continue
		}
		fa := analisarImagem(filtrada)
		fmt.Fprintf(&b, "  %-10s luminância %.1f · %d cores · assinatura %s\n",
			nome, fa.LuminanciaMedia, fa.CoresUnicas, fa.Assinatura)
	}
	mini, _ := redimensionar(img, 160, 120, "bilinear")
	ma := analisarImagem(mini)
	fmt.Fprintf(&b, "\nredimensionada (bilinear): 160×120 · luminância %.1f · assinatura %s\n",
		ma.LuminanciaMedia, ma.Assinatura)
	versoes := []image.Image{img}
	for _, nome := range []string{"cinza", "sepia", "inverter", "bordas", "desfoque"} {
		f, _ := aplicarFiltro(nome, img, 0)
		versoes = append(versoes, f)
	}
	folha, _ := folhaContato(versoes, 3, 160, 120)
	fb := folha.Bounds()
	fmt.Fprintf(&b, "folha de contato: 6 quadros em grade 3×2 · %d×%d\n", fb.Dx(), fb.Dy())
	return b.String()
}
