package main

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func imagemTeste() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 4, 2))
	img.SetRGBA(0, 0, color.RGBA{255, 0, 0, 255})
	img.SetRGBA(1, 0, color.RGBA{0, 255, 0, 255})
	img.SetRGBA(2, 0, color.RGBA{0, 0, 255, 255})
	img.SetRGBA(3, 0, color.RGBA{255, 255, 255, 255})
	for x := 0; x < 4; x++ {
		img.SetRGBA(x, 1, color.RGBA{0, 0, 0, 255})
	}
	return img
}

func TestCinzaUsaLuminancia(t *testing.T) {
	cinza := filtroCinza(imagemTeste())
	c := pixel(cinza, 0, 0) // vermelho puro: 0.299*255 ≈ 76
	if c.R != 76 || c.G != 76 || c.B != 76 {
		t.Fatalf("cinza do vermelho = %v, esperado 76/76/76", c)
	}
	if branco := pixel(cinza, 3, 0); branco.R != 255 {
		t.Fatalf("cinza do branco = %d, esperado 255", branco.R)
	}
}

func TestSepiaEsquenta(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.SetRGBA(0, 0, color.RGBA{160, 160, 160, 255})
	c := pixel(filtroSepia(img), 0, 0) // cinza vira creme: R>G>B
	if !(c.R > c.G && c.G > c.B) {
		t.Fatalf("sépia do cinza = %v, esperado R>G>B", c)
	}
}

func TestInverterDuasVezesVolta(t *testing.T) {
	original := imagemTeste()
	volta := filtroInverter(filtroInverter(original))
	if analisarImagem(original).Assinatura != analisarImagem(volta).Assinatura {
		t.Fatal("inverter duas vezes deveria restaurar os pixels")
	}
	if c := pixel(filtroInverter(original), 0, 0); c != (Cor{0, 255, 255, 255}) {
		t.Fatalf("inverso do vermelho = %v, esperado ciano", c)
	}
}

func TestBrilhoContraste(t *testing.T) {
	claro := filtroBrilhoContraste(imagemTeste(), 100, 0)
	if c := pixel(claro, 0, 1); c.R != 255 {
		t.Fatalf("brilho +100 sobre preto = %d, esperado 255 (clamp)", c.R)
	}
	neutro := filtroBrilhoContraste(imagemTeste(), 0, 0)
	if analisarImagem(neutro).Assinatura != analisarImagem(imagemTeste()).Assinatura {
		t.Fatal("brilho/contraste zerados deveriam ser identidade")
	}
}

func TestDesfoqueSuavizaDegrau(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 9, 3))
	for y := 0; y < 3; y++ {
		for x := 5; x < 9; x++ {
			img.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
		for x := 0; x < 5; x++ {
			img.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
		}
	}
	desfocada := filtroDesfoque(img, 2)
	meio := pixel(desfocada, 4, 1).R
	if meio == 0 || meio == 255 {
		t.Fatalf("pixel da borda após desfoque = %d, esperado valor intermediário", meio)
	}
	if pixel(desfocada, 0, 1).R != 0 || pixel(desfocada, 8, 1).R != 255 {
		t.Fatal("longe do degrau o desfoque não deveria mudar nada")
	}
}

func TestBordasSobelAchaContorno(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 9, 9))
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			img.SetRGBA(x, y, color.RGBA{20, 20, 20, 255})
		}
	}
	for y := 3; y < 6; y++ {
		for x := 3; x < 6; x++ {
			img.SetRGBA(x, y, color.RGBA{240, 240, 240, 255})
		}
	}
	bordas := filtroBordas(img)
	if pixel(bordas, 0, 0).R != 0 {
		t.Fatal("fundo uniforme deveria ter borda zero")
	}
	if pixel(bordas, 3, 4).R < 200 {
		t.Fatalf("contorno do quadrado = %d, esperado forte", pixel(bordas, 3, 4).R)
	}
}

func TestFiltroDesconhecido(t *testing.T) {
	if _, err := aplicarFiltro("aquarela", imagemTeste(), 0); err == nil {
		t.Fatal("filtro desconhecido deveria dar erro")
	}
	for _, nome := range NomesFiltro {
		if _, err := aplicarFiltro(nome, imagemTeste(), 0); err != nil {
			t.Fatalf("filtro %s falhou: %v", nome, err)
		}
	}
}

func TestRedimensionarNearestEBilinear(t *testing.T) {
	mini, err := redimensionar(imagemTeste(), 2, 1, "nearest")
	if err != nil {
		t.Fatal(err)
	}
	if pixel(mini, 0, 0) != (Cor{255, 0, 0, 255}) || pixel(mini, 1, 0) != (Cor{0, 0, 255, 255}) {
		t.Fatalf("nearest 2x1 = %v %v", pixel(mini, 0, 0), pixel(mini, 1, 0))
	}
	suave, err := redimensionar(imagemTeste(), 8, 4, "bilinear")
	if err != nil {
		t.Fatal(err)
	}
	if suave.Bounds().Dx() != 8 || suave.Bounds().Dy() != 4 {
		t.Fatal("bilinear não respeitou as dimensões")
	}
	if _, err := redimensionar(imagemTeste(), 0, 4, "nearest"); err == nil {
		t.Fatal("largura zero deveria dar erro")
	}
	if _, err := redimensionar(imagemTeste(), 4, 4, "lanczos"); err == nil {
		t.Fatal("método desconhecido deveria dar erro")
	}
}

func TestPaletaDominante(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			if x < 7 {
				img.SetRGBA(x, y, color.RGBA{200, 30, 30, 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{30, 30, 200, 255})
			}
		}
	}
	p := paleta(img, 2)
	if len(p) != 2 || p[0].Hex != "#C81E1E" || p[0].Percentual != 70 {
		t.Fatalf("paleta = %+v, esperado #C81E1E com 70%% primeiro", p)
	}
	if p[1].Hex != "#1E1EC8" || p[1].Percentual != 30 {
		t.Fatalf("segunda cor = %+v", p[1])
	}
}

func TestHistogramaEPicos(t *testing.T) {
	h := histograma(imagemTeste())
	if h.R[255] != 2 || h.R[0] != 6 {
		t.Fatalf("histograma R: 255→%d 0→%d, esperado 2 e 6", h.R[255], h.R[0])
	}
	if v, c := h.Pico("r"); v != 0 || c != 6 {
		t.Fatalf("pico R = %d (%d), esperado 0 (6)", v, c)
	}
}

func TestProceduralDeterministica(t *testing.T) {
	a := analisarImagem(imagemDemo())
	b := analisarImagem(imagemDemo())
	if a.Assinatura != b.Assinatura {
		t.Fatal("imagem procedural não é determinística")
	}
	if a.Largura != 320 || a.Altura != 240 || a.Pixels != 76800 {
		t.Fatalf("demo = %dx%d (%d px)", a.Largura, a.Altura, a.Pixels)
	}
	if a.CoresUnicas < 500 {
		t.Fatalf("cores únicas = %d, paisagem pobre demais", a.CoresUnicas)
	}
	if len(a.Paleta) != 6 {
		t.Fatalf("paleta com %d amostras, esperado 6", len(a.Paleta))
	}
}

func TestFolhaContato(t *testing.T) {
	img := imagemTeste()
	folha, err := folhaContato([]image.Image{img, img, img, img, img, img}, 3, 160, 120)
	if err != nil {
		t.Fatal(err)
	}
	b := folha.Bounds()
	if b.Dx() != 520 || b.Dy() != 270 {
		t.Fatalf("folha 3x2 = %dx%d, esperado 520x270", b.Dx(), b.Dy())
	}
	if _, err := folhaContato(nil, 3, 160, 120); err == nil {
		t.Fatal("folha vazia deveria dar erro")
	}
}

func TestSalvarELerPNGeJPEG(t *testing.T) {
	dir := t.TempDir()
	pngPath := filepath.Join(dir, "teste.png")
	if err := salvarImagem(pngPath, imagemTeste()); err != nil {
		t.Fatal(err)
	}
	lida, formato, err := lerImagem(pngPath)
	if err != nil || formato != "png" {
		t.Fatalf("ler PNG: formato=%q err=%v", formato, err)
	}
	if analisarImagem(lida).Assinatura != analisarImagem(imagemTeste()).Assinatura {
		t.Fatal("PNG não fez round-trip fiel")
	}
	jpgPath := filepath.Join(dir, "teste.jpg")
	if err := salvarImagem(jpgPath, imagemDemo()); err != nil {
		t.Fatal(err)
	}
	if _, formato, err := lerImagem(jpgPath); err != nil || formato != "jpeg" {
		t.Fatalf("ler JPEG: formato=%q err=%v", formato, err)
	}
	if err := salvarImagem(filepath.Join(dir, "x.gif"), imagemTeste()); err == nil {
		t.Fatal("extensão .gif deveria dar erro")
	}
	if _, _, err := lerImagem(filepath.Join(dir, "nada.png")); err == nil {
		t.Fatal("arquivo ausente deveria dar erro")
	}
	lixo := filepath.Join(dir, "lixo.png")
	_ = os.WriteFile(lixo, []byte("não é imagem"), 0o644)
	if _, _, err := lerImagem(lixo); err == nil {
		t.Fatal("conteúdo inválido deveria dar erro")
	}
}

func TestDemoDeterministica(t *testing.T) {
	uma, outra := rodarDemo(), rodarDemo()
	if uma != outra {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"320×240", "paleta dominante", "folha de contato", "assinatura"} {
		if !strings.Contains(uma, trecho) {
			t.Fatalf("demo sem %q", trecho)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("gráfico não é determinístico")
	}
	svg := graficoSVG()
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "Histograma RGB") {
		t.Fatal("gráfico inesperado")
	}
}
