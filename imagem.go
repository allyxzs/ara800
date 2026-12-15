package main

// Núcleo do ARA 800 — Estúdio de Imagens.
// Tudo com a biblioteca padrão do Go (image, image/png, image/jpeg,
// image/color): leitura, filtros, redimensionamento, paleta, histograma,
// imagem procedural e folha de contato. Nenhum byte sai da máquina.

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Cor é um pixel RGBA de 8 bits por canal, com serialização amigável.
type Cor struct {
	R uint8 `json:"r"`
	G uint8 `json:"g"`
	B uint8 `json:"b"`
	A uint8 `json:"a"`
}

func (c Cor) Hex() string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

// Luminancia percebida (Rec. 601), 0–255.
func (c Cor) Luminancia() float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}

func limitar(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}

// lerImagem abre um PNG ou JPEG do disco.
func lerImagem(caminho string) (image.Image, string, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	img, formato, err := image.Decode(f)
	if err != nil {
		return nil, "", fmt.Errorf("não consegui ler %s como PNG/JPEG: %w", caminho, err)
	}
	return img, formato, nil
}

// salvarImagem grava PNG ou JPEG conforme a extensão (.png/.jpg/.jpeg).
func salvarImagem(caminho string, img image.Image) error {
	f, err := os.Create(caminho)
	if err != nil {
		return err
	}
	defer f.Close()
	switch strings.ToLower(filepath.Ext(caminho)) {
	case ".jpg", ".jpeg":
		return jpeg.Encode(f, img, &jpeg.Options{Quality: 90})
	case ".png", "":
		return png.Encode(f, img)
	default:
		return fmt.Errorf("extensão não suportada %q (use .png ou .jpg)", filepath.Ext(caminho))
	}
}

// paraRGBA normaliza qualquer imagem para *image.RGBA com origem (0,0).
func paraRGBA(origem image.Image) *image.RGBA {
	b := origem.Bounds()
	saida := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			saida.Set(x, y, origem.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return saida
}

func pixel(img *image.RGBA, x, y int) Cor {
	i := img.PixOffset(x, y)
	return Cor{img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]}
}

func porPixel(origem image.Image, fn func(Cor) Cor) *image.RGBA {
	img := paraRGBA(origem)
	b := img.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := fn(pixel(img, x, y))
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
		}
	}
	return img
}

// --- Filtros ---------------------------------------------------------------

func filtroCinza(origem image.Image) *image.RGBA {
	return porPixel(origem, func(c Cor) Cor {
		l := limitar(c.Luminancia())
		return Cor{l, l, l, c.A}
	})
}

func filtroSepia(origem image.Image) *image.RGBA {
	return porPixel(origem, func(c Cor) Cor {
		r, g, b := float64(c.R), float64(c.G), float64(c.B)
		return Cor{
			limitar(0.393*r + 0.769*g + 0.189*b),
			limitar(0.349*r + 0.686*g + 0.168*b),
			limitar(0.272*r + 0.534*g + 0.131*b),
			c.A,
		}
	})
}

func filtroInverter(origem image.Image) *image.RGBA {
	return porPixel(origem, func(c Cor) Cor {
		return Cor{255 - c.R, 255 - c.G, 255 - c.B, c.A}
	})
}

// filtroBrilhoContraste: brilho e contraste em -100..100.
func filtroBrilhoContraste(origem image.Image, brilho, contraste float64) *image.RGBA {
	fator := (259 * (contraste + 255)) / (255 * (259 - contraste))
	if contraste == 0 {
		fator = 1
	}
	ajuste := func(v uint8) uint8 {
		return limitar(fator*(float64(v)-128) + 128 + brilho*2.55)
	}
	return porPixel(origem, func(c Cor) Cor {
		return Cor{ajuste(c.R), ajuste(c.G), ajuste(c.B), c.A}
	})
}

// filtroDesfoque é um box blur separável de raio dado (≥1).
func filtroDesfoque(origem image.Image, raio int) *image.RGBA {
	if raio < 1 {
		raio = 1
	}
	img := paraRGBA(origem)
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	tmp := image.NewRGBA(b)
	// passagem horizontal
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var sr, sg, sb, sa, n float64
			for dx := -raio; dx <= raio; dx++ {
				xx := x + dx
				if xx < 0 {
					xx = 0
				}
				if xx >= w {
					xx = w - 1
				}
				c := pixel(img, xx, y)
				sr += float64(c.R)
				sg += float64(c.G)
				sb += float64(c.B)
				sa += float64(c.A)
				n++
			}
			i := tmp.PixOffset(x, y)
			tmp.Pix[i], tmp.Pix[i+1], tmp.Pix[i+2], tmp.Pix[i+3] =
				limitar(sr/n), limitar(sg/n), limitar(sb/n), limitar(sa/n)
		}
	}
	saida := image.NewRGBA(b)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var sr, sg, sb, sa, n float64
			for dy := -raio; dy <= raio; dy++ {
				yy := y + dy
				if yy < 0 {
					yy = 0
				}
				if yy >= h {
					yy = h - 1
				}
				c := pixel(tmp, x, yy)
				sr += float64(c.R)
				sg += float64(c.G)
				sb += float64(c.B)
				sa += float64(c.A)
				n++
			}
			i := saida.PixOffset(x, y)
			saida.Pix[i], saida.Pix[i+1], saida.Pix[i+2], saida.Pix[i+3] =
				limitar(sr/n), limitar(sg/n), limitar(sb/n), limitar(sa/n)
		}
	}
	return saida
}

// filtroBordas aplica o operador de Sobel sobre a luminância:
// fundo preto, contornos acesos — como um negativo de laboratório.
func filtroBordas(origem image.Image) *image.RGBA {
	cinza := filtroCinza(origem)
	b := cinza.Bounds()
	w, h := b.Dx(), b.Dy()
	saida := image.NewRGBA(b)
	lum := func(x, y int) float64 {
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		if x >= w {
			x = w - 1
		}
		if y >= h {
			y = h - 1
		}
		return float64(pixel(cinza, x, y).R)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			gx := -lum(x-1, y-1) - 2*lum(x-1, y) - lum(x-1, y+1) +
				lum(x+1, y-1) + 2*lum(x+1, y) + lum(x+1, y+1)
			gy := -lum(x-1, y-1) - 2*lum(x, y-1) - lum(x+1, y-1) +
				lum(x-1, y+1) + 2*lum(x, y+1) + lum(x+1, y+1)
			mag := limitar(math.Hypot(gx, gy))
			i := saida.PixOffset(x, y)
			saida.Pix[i], saida.Pix[i+1], saida.Pix[i+2], saida.Pix[i+3] = mag, mag, mag, 255
		}
	}
	return saida
}

// NomesFiltro lista os filtros aceitos pela CLI e pela API.
var NomesFiltro = []string{"cinza", "sepia", "inverter", "brilho", "contraste", "desfoque", "bordas"}

// aplicarFiltro despacha pelo nome; intensidade serve a brilho/contraste
// (-100..100) e ao raio do desfoque (1..16).
func aplicarFiltro(nome string, origem image.Image, intensidade float64) (*image.RGBA, error) {
	switch strings.ToLower(nome) {
	case "cinza", "grayscale", "pb":
		return filtroCinza(origem), nil
	case "sepia", "sépia":
		return filtroSepia(origem), nil
	case "inverter", "negativo":
		return filtroInverter(origem), nil
	case "brilho":
		if intensidade == 0 {
			intensidade = 25
		}
		return filtroBrilhoContraste(origem, intensidade, 0), nil
	case "contraste":
		if intensidade == 0 {
			intensidade = 35
		}
		return filtroBrilhoContraste(origem, 0, intensidade), nil
	case "desfoque", "blur":
		raio := int(intensidade)
		if raio < 1 {
			raio = 3
		}
		if raio > 16 {
			raio = 16
		}
		return filtroDesfoque(origem, raio), nil
	case "bordas", "sobel":
		return filtroBordas(origem), nil
	default:
		return nil, fmt.Errorf("filtro desconhecido %q (use: %s)", nome, strings.Join(NomesFiltro, ", "))
	}
}

// --- Redimensionamento ------------------------------------------------------

// redimensionar escala para largura×altura com "nearest" (vizinho mais
// próximo, pixel art fiel) ou "bilinear" (interpolação suave).
func redimensionar(origem image.Image, largura, altura int, metodo string) (*image.RGBA, error) {
	if largura < 1 || altura < 1 || largura > 8192 || altura > 8192 {
		return nil, fmt.Errorf("dimensões inválidas %dx%d (1..8192)", largura, altura)
	}
	img := paraRGBA(origem)
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	saida := image.NewRGBA(image.Rect(0, 0, largura, altura))
	switch strings.ToLower(metodo) {
	case "nearest", "vizinho", "":
		for y := 0; y < altura; y++ {
			sy := y * sh / altura
			for x := 0; x < largura; x++ {
				sx := x * sw / largura
				c := pixel(img, sx, sy)
				i := saida.PixOffset(x, y)
				saida.Pix[i], saida.Pix[i+1], saida.Pix[i+2], saida.Pix[i+3] = c.R, c.G, c.B, c.A
			}
		}
	case "bilinear":
		for y := 0; y < altura; y++ {
			fy := (float64(y)+0.5)*float64(sh)/float64(altura) - 0.5
			y0 := int(math.Floor(fy))
			ty := fy - float64(y0)
			for x := 0; x < largura; x++ {
				fx := (float64(x)+0.5)*float64(sw)/float64(largura) - 0.5
				x0 := int(math.Floor(fx))
				tx := fx - float64(x0)
				amostra := func(xx, yy int) Cor {
					if xx < 0 {
						xx = 0
					}
					if yy < 0 {
						yy = 0
					}
					if xx >= sw {
						xx = sw - 1
					}
					if yy >= sh {
						yy = sh - 1
					}
					return pixel(img, xx, yy)
				}
				c00, c10 := amostra(x0, y0), amostra(x0+1, y0)
				c01, c11 := amostra(x0, y0+1), amostra(x0+1, y0+1)
				mistura := func(a, b, c, d uint8) uint8 {
					topo := float64(a)*(1-tx) + float64(b)*tx
					baixo := float64(c)*(1-tx) + float64(d)*tx
					return limitar(topo*(1-ty) + baixo*ty)
				}
				i := saida.PixOffset(x, y)
				saida.Pix[i] = mistura(c00.R, c10.R, c01.R, c11.R)
				saida.Pix[i+1] = mistura(c00.G, c10.G, c01.G, c11.G)
				saida.Pix[i+2] = mistura(c00.B, c10.B, c01.B, c11.B)
				saida.Pix[i+3] = mistura(c00.A, c10.A, c01.A, c11.A)
			}
		}
	default:
		return nil, fmt.Errorf("método desconhecido %q (use nearest ou bilinear)", metodo)
	}
	return saida, nil
}

// --- Paleta e histograma ----------------------------------------------------

// AmostraPaleta é uma cor dominante com sua fatia da imagem.
type AmostraPaleta struct {
	Cor        Cor     `json:"cor"`
	Hex        string  `json:"hex"`
	Pixels     int     `json:"pixels"`
	Percentual float64 `json:"percentual"`
}

// paleta extrai as n cores dominantes por quantização de 4 bits/canal
// (4096 baldes), reportando a média real dos pixels de cada balde.
// Ordenação determinística: pixels desc, hex asc no empate.
func paleta(origem image.Image, n int) []AmostraPaleta {
	if n < 1 {
		n = 1
	}
	img := paraRGBA(origem)
	b := img.Bounds()
	type balde struct{ sr, sg, sb, conta int }
	baldes := map[int]*balde{}
	total := b.Dx() * b.Dy()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := pixel(img, x, y)
			chave := int(c.R>>4)<<8 | int(c.G>>4)<<4 | int(c.B>>4)
			bd, ok := baldes[chave]
			if !ok {
				bd = &balde{}
				baldes[chave] = bd
			}
			bd.sr += int(c.R)
			bd.sg += int(c.G)
			bd.sb += int(c.B)
			bd.conta++
		}
	}
	amostras := make([]AmostraPaleta, 0, len(baldes))
	for _, bd := range baldes {
		cor := Cor{uint8(bd.sr / bd.conta), uint8(bd.sg / bd.conta), uint8(bd.sb / bd.conta), 255}
		amostras = append(amostras, AmostraPaleta{
			Cor: cor, Hex: cor.Hex(), Pixels: bd.conta,
			Percentual: math.Round(1000*float64(bd.conta)/float64(total)) / 10,
		})
	}
	sort.Slice(amostras, func(i, j int) bool {
		if amostras[i].Pixels != amostras[j].Pixels {
			return amostras[i].Pixels > amostras[j].Pixels
		}
		return amostras[i].Hex < amostras[j].Hex
	})
	if len(amostras) > n {
		amostras = amostras[:n]
	}
	return amostras
}

// Histograma conta pixels por valor (0–255) em cada canal.
type Histograma struct {
	R [256]int `json:"-"`
	G [256]int `json:"-"`
	B [256]int `json:"-"`
}

func histograma(origem image.Image) Histograma {
	img := paraRGBA(origem)
	b := img.Bounds()
	var h Histograma
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := pixel(img, x, y)
			h.R[c.R]++
			h.G[c.G]++
			h.B[c.B]++
		}
	}
	return h
}

// Pico devolve o valor mais frequente de um canal ("r", "g" ou "b").
func (h Histograma) Pico(canal string) (valor, conta int) {
	var arr [256]int
	switch canal {
	case "g":
		arr = h.G
	case "b":
		arr = h.B
	default:
		arr = h.R
	}
	for v, c := range arr {
		if c > conta {
			valor, conta = v, c
		}
	}
	return valor, conta
}

// Analise é o parecer da mesa de luz sobre uma imagem.
type Analise struct {
	Largura         int             `json:"largura"`
	Altura          int             `json:"altura"`
	Pixels          int             `json:"pixels"`
	MediaR          float64         `json:"mediaR"`
	MediaG          float64         `json:"mediaG"`
	MediaB          float64         `json:"mediaB"`
	LuminanciaMedia float64         `json:"luminanciaMedia"`
	CoresUnicas     int             `json:"coresUnicas"`
	Paleta          []AmostraPaleta `json:"paleta"`
	PicoR           int             `json:"picoR"`
	PicoG           int             `json:"picoG"`
	PicoB           int             `json:"picoB"`
	Assinatura      string          `json:"assinatura"` // FNV-1a dos pixels, hex
}

func analisarImagem(origem image.Image) Analise {
	img := paraRGBA(origem)
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	var sr, sg, sb, sl float64
	unicas := map[uint32]bool{}
	hash := fnv.New64a()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := pixel(img, x, y)
			sr += float64(c.R)
			sg += float64(c.G)
			sb += float64(c.B)
			sl += c.Luminancia()
			unicas[uint32(c.R)<<16|uint32(c.G)<<8|uint32(c.B)] = true
			_, _ = hash.Write([]byte{c.R, c.G, c.B, c.A})
		}
	}
	n := float64(w * h)
	arred := func(v float64) float64 { return math.Round(v*10) / 10 }
	hist := histograma(img)
	pr, _ := hist.Pico("r")
	pg, _ := hist.Pico("g")
	pb, _ := hist.Pico("b")
	return Analise{
		Largura: w, Altura: h, Pixels: w * h,
		MediaR: arred(sr / n), MediaG: arred(sg / n), MediaB: arred(sb / n),
		LuminanciaMedia: arred(sl / n),
		CoresUnicas:     len(unicas),
		Paleta:          paleta(img, 6),
		PicoR:           pr, PicoG: pg, PicoB: pb,
		Assinatura: fmt.Sprintf("%016x", hash.Sum64()),
	}
}

// --- Imagem procedural e folha de contato -----------------------------------

// imagemProcedural desenha a paisagem da demo: céu em degradê, sol,
// duas serras, mar com brilho e uma faixa de areia. Determinística:
// mesmos pixels em qualquer máquina (só aritmética inteira/float fixa).
func imagemProcedural(largura, altura int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, largura, altura))
	por := func(frac float64) int { return int(frac * float64(altura)) }
	horizonte := por(0.62)
	solX, solY, solR := largura*68/100, por(0.30), largura/11
	for y := 0; y < altura; y++ {
		for x := 0; x < largura; x++ {
			var c color.RGBA
			switch {
			case y < horizonte: // céu: índigo → âmbar (raiz: esquenta cedo)
				t := math.Sqrt(float64(y) / float64(horizonte))
				brisa := 6 * math.Sin(float64(x)/37+float64(y)/11)
				c = color.RGBA{
					limitar(38 + 214*t*t + brisa),
					limitar(52 + 118*t + brisa),
					limitar(110 - 44*t),
					255,
				}
			case y < por(0.86): // mar
				t := float64(y-horizonte) / float64(por(0.86)-horizonte)
				onda := 10 * math.Sin(float64(x)/9+float64(y)/3)
				c = color.RGBA{
					limitar(24 + 30*t + onda),
					limitar(92 + 40*t + onda),
					limitar(128 + 30*t),
					255,
				}
			default: // areia
				t := float64(y-por(0.86)) / float64(altura-por(0.86))
				c = color.RGBA{limitar(232 - 30*t), limitar(198 - 34*t), limitar(140 - 30*t), 255}
			}
			// nuvens achatadas sobre o céu
			for _, nuvem := range [][3]int{{18, 16, 15}, {52, 10, 11}, {86, 22, 13}} {
				cx, cy := largura*nuvem[0]/100, altura*nuvem[1]/100
				raio := float64(largura * nuvem[2] / 100)
				dx := float64(x-cx) / raio
				dy := float64(y-cy) / (raio * 0.32)
				if dx*dx+dy*dy < 1 {
					mistura := 0.55 * (1 - (dx*dx + dy*dy))
					c = color.RGBA{
						limitar(float64(c.R)*(1-mistura) + 252*mistura),
						limitar(float64(c.G)*(1-mistura) + 240*mistura),
						limitar(float64(c.B)*(1-mistura) + 222*mistura),
						255,
					}
				}
			}
			// serras (triângulos sobre o céu)
			serra := func(centro, base, topo int, cor color.RGBA) {
				if y >= topo && y <= base {
					meia := (base - topo) * 2
					limite := meia * (y - topo) / (base - topo)
					if x >= centro-limite && x <= centro+limite {
						c = cor
					}
				}
			}
			serra(largura*22/100, horizonte, por(0.34), color.RGBA{52, 64, 92, 255})
			serra(largura*40/100, horizonte, por(0.44), color.RGBA{70, 84, 112, 255})
			// sol com halo
			d := math.Hypot(float64(x-solX), float64(y-solY))
			if d < float64(solR) {
				c = color.RGBA{255, 214, 110, 255}
			} else if d < float64(solR)*1.7 {
				mistura := 0.45 * (1 - (d-float64(solR))/(float64(solR)*0.7))
				c = color.RGBA{
					limitar(float64(c.R)*(1-mistura) + 255*mistura),
					limitar(float64(c.G)*(1-mistura) + 196*mistura),
					limitar(float64(c.B)*(1-mistura) + 110*mistura),
					255,
				}
			}
			// reflexo do sol no mar
			if y >= horizonte && y < por(0.86) && math.Abs(float64(x-solX)) < float64(largura)/22 {
				c = color.RGBA{limitar(float64(c.R) + 90), limitar(float64(c.G) + 70), limitar(float64(c.B) + 30), 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// folhaContato monta uma grade de miniaturas com moldura escura,
// como a folha de contato que o fotógrafo marca com caneta graxa.
func folhaContato(imagens []image.Image, colunas, miniLargura, miniAltura int) (*image.RGBA, error) {
	if len(imagens) == 0 {
		return nil, fmt.Errorf("folha de contato precisa de ao menos uma imagem")
	}
	if colunas < 1 {
		colunas = 1
	}
	linhas := (len(imagens) + colunas - 1) / colunas
	const moldura, respiro = 6, 10
	largura := colunas*miniLargura + (colunas+1)*respiro
	altura := linhas*miniAltura + (linhas+1)*respiro
	folha := image.NewRGBA(image.Rect(0, 0, largura, altura))
	fundo := color.RGBA{24, 22, 20, 255}
	for y := 0; y < altura; y++ {
		for x := 0; x < largura; x++ {
			folha.SetRGBA(x, y, fundo)
		}
	}
	for i, origem := range imagens {
		mini, err := redimensionar(origem, miniLargura-2*moldura, miniAltura-2*moldura, "bilinear")
		if err != nil {
			return nil, err
		}
		ox := respiro + (i%colunas)*miniLargura + moldura
		oy := respiro + (i/colunas)*miniAltura + moldura
		mb := mini.Bounds()
		for y := 0; y < mb.Dy(); y++ {
			for x := 0; x < mb.Dx(); x++ {
				folha.Set(ox+x, oy+y, mini.At(x, y))
			}
		}
	}
	return folha, nil
}
