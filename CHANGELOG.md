# Changelog

## 1.0.0 — 2026-12-15

- Primeira versão do ARA 800 — Estúdio de Imagens (família 8xx Criação & Mídia).
- Núcleo Go só com biblioteca padrão: leitura PNG/JPEG, filtros (cinza,
  sépia, inverter, brilho/contraste, desfoque box blur, bordas Sobel),
  redimensionamento nearest/bilinear, paleta dominante por quantização,
  histograma RGB, imagem procedural determinística e folha de contato.
- CLI: `demo`, `grafico`, `serve`, `analisar`, `paleta`, `filtro`,
  `redimensionar`, `gerar`, `contato`.
- Interface web em mesa de luz de fotógrafo (127.0.0.1:8000): tiras de
  filme, lupa, sliders de revelação e paleta em tiras de teste.
