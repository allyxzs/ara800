<p align="center">
  <img src="assets/logo.svg" width="180" alt="Mesa de luz com tiras de filme, paisagem e lupa">
</p>

<h1 align="center">ARA 800 — Estúdio de Imagens</h1>

<p align="center"><em>A mesa de luz acende e a foto não sai da sala.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="Lupa varrendo a paisagem sobre a mesa de luz, entre tiras de filme e tiras de teste da paleta">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Mesa de luz do ARA 800 com a paisagem da demo, lupa, tiras de filme e paleta dominante">
</p>

O **Estúdio de Imagens** é criação e edição de imagens com direção de
arte **100% na sua máquina**: lê PNG e JPEG, aplica filtros de
laboratório (cinza, sépia, negativo, brilho/contraste, desfoque, bordas
Sobel), redimensiona, extrai a paleta dominante, desenha o histograma
RGB, gera paisagens procedurais e monta folhas de contato — tudo com a
biblioteca padrão do Go (`image`, `image/png`, `image/jpeg`,
`image/color`), sem dependência, sem nuvem, sem conta, sem telemetria.

É o agente **800** da família ARA, abrindo a leva **8xx Criação & Mídia**.

## A mesa de demonstração

`./bin/ara800 demo` gera a paisagem procedural de 320×240 pelo próprio
código (céu em degradê, nuvens, serras, sol, mar e areia — só
aritmética, mesmos pixels em qualquer máquina), analisa e passa pelos
banhos. Valores conferidos, sempre os mesmos:

| Medida | Valor |
|---|---|
| Dimensões | 320×240 · 76.800 pixels |
| Cores únicas | 10.927 |
| Médias RGB | 122,6 / 131,2 / 110,0 |
| Luminância média | 126,2 |
| Picos do histograma | R=52 · G=64 · B=92 |
| Assinatura dos pixels (FNV-1a) | `c7e09e188b1c0cae` |
| Folha de contato (6 quadros, 3×2) | 520×270 |

Paleta dominante (quantização de 4 bits por canal, média real de cada balde):

| Cor | Pixels | Fatia |
|---|---|---|
| `#34405C` | 4.721 | 6,1% |
| `#465470` | 3.816 | 5,0% |
| `#2A7596` | 3.225 | 4,2% |
| `#236A87` | 2.774 | 3,6% |
| `#FFD66E` | 2.617 | 3,4% |
| `#D7B37B` | 2.560 | 3,3% |

Os banhos sobre a mesma imagem (luminância média resultante): cinza
126,2 · sépia 152,6 · inverter 128,8 · brilho 187,1 · contraste 125,1 ·
desfoque 126,2 · bordas 17,3 (só os contornos acesos sobre o preto).
Redimensionada para 160×120 com bilinear, a luminância fica em 126,4.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Histograma RGB da paisagem da demo, gerado pelo próprio código Go">
</p>

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara800 demo                                   # mesa de luz de demonstração
./bin/ara800 serve                                  # interface web em http://127.0.0.1:8000
./bin/ara800 analisar exemplo/paisagem-demo.png     # parecer JSON completo
./bin/ara800 paleta exemplo/paisagem-demo.png 6     # cores dominantes
./bin/ara800 filtro sepia foto.jpg foto-sepia.png   # banho de sépia
./bin/ara800 filtro desfoque foto.png suave.png 5   # box blur de raio 5
./bin/ara800 redimensionar 800x600 bilinear foto.jpg foto-800.png
./bin/ara800 gerar paisagem.png 640x480             # paisagem procedural
./bin/ara800 contato folha.png a.png b.png c.png    # folha de contato
./bin/ara800 grafico                                # regrava assets/grafico.svg
./bin/ara800 --help                                 # ajuda completa
```

O lançador `bin/ara800` compila o binário na primeira chamada (e quando
o código muda). Também dá para usar o `Makefile`: `make demo`,
`make serve`, `make test`, `make check`, `make assets`.

### Os filtros

| Filtro | O que faz |
|---|---|
| `cinza` | luminância Rec. 601 (0,299·R + 0,587·G + 0,114·B) |
| `sepia` | matriz clássica de papel envelhecido |
| `inverter` | negativo fotográfico (255 − canal) |
| `brilho` | desloca a exposição (intensidade −100..100, padrão +25) |
| `contraste` | curva em torno do cinza médio (padrão +35) |
| `desfoque` | box blur separável (raio 1..16, padrão 3) |
| `bordas` | operador de Sobel: contornos acesos sobre fundo preto |

Entrada PNG ou JPEG; a saída segue a extensão (`.png`, `.jpg`).

## A mesa de luz web

`./bin/ara800 serve` abre a sala escura em `http://127.0.0.1:8000`
(só localhost): tampo luminoso com a imagem presa por fita adesiva,
**tiras de filme** nas laterais com cada banho aplicado, **lupa** que
segue o mouse ampliando 2,4×, sliders de revelação (brilho/contraste
com a mesma fórmula do núcleo Go, aplicados no canvas), botões de
filtro que chamam a API local e a **paleta em tiras de teste**
clicáveis (copiam o hexadecimal). O parecer da mesa mostra médias,
picos do histograma e a assinatura dos pixels vindos da API.

### API JSON (local)

| Rota | Resposta |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara800",...}` |
| `GET /api/demo` | análise completa + luminância/assinatura de cada filtro |
| `GET /api/imagem.png` | a paisagem procedural da demo |
| `GET /api/filtro/<nome>.png` | a demo após o banho (`?intensidade=` opcional) |
| `GET /api/ajustar.png?brilho=20&contraste=-10` | a demo com exposição ajustada |

## Testes

```sh
make test    # go vet + go test ./... (19 testes)
make check   # testes + gráfico byte a byte + demo
```

Os testes cobrem o núcleo (luminância do cinza, sépia, inversão dupla,
clamp do brilho, degrau do desfoque, contorno do Sobel, nearest/bilinear,
paleta 70/30, histograma, folha de contato, round-trip PNG/JPEG), a
demo/gráfico determinísticos e o servidor (página, health, demo JSON,
PNGs dos filtros e erros 400/404).

## Privacidade

Local e privado por construção: nenhum byte sai da máquina, o servidor
escuta só em `127.0.0.1`, não há log de acesso, as respostas levam
`Cache-Control: no-store` e a página não carrega CDN nem fonte externa.
Suas fotos são lidas, tratadas em memória e gravadas onde você mandar.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
