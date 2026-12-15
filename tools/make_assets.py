#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara800 demo` — paleta, luminância e cores desenhadas são
as que o programa imprime, parseadas na hora. A cena é a mesa de luz:
sala escura, tiras de filme, tampo luminoso com a paisagem, lupa e
tiras de teste. No GIF a lupa varre a imagem."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, tam)


SERIF = lambda t: fonte("DejaVuSerif.ttf", t)          # noqa: E731
SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)   # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif-Italic.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)        # noqa: E731


def ler_demo():
    saida = subprocess.run(
        [str(RAIZ / "bin" / "ara800"), "demo"],
        capture_output=True, text=True, check=True, cwd=RAIZ,
    ).stdout
    paleta = [(hexa, float(pct)) for hexa, _px, pct in
              re.findall(r"(#[0-9A-F]{6}) · (\d+) pixels · ([\d.]+)%", saida)]
    m = re.search(r"(\d+) cores únicas", saida)
    lum = re.search(r"luminância média ([\d.]+)", saida)
    if len(paleta) != 6 or not m or not lum:
        sys.exit("demo inesperada: não consegui parsear paleta/cores/luminância")
    return {"paleta": paleta, "cores": m.group(1), "luminancia": lum.group(1)}


def rgb(hexa):
    return tuple(int(hexa[i:i + 2], 16) for i in (1, 3, 5))


def paisagem(d, x0, y0, x1, y1, modo="cor"):
    """Miniatura da paisagem procedural (mesma composição do Go)."""
    w, h = x1 - x0, y1 - y0
    horizonte = y0 + int(h * 0.62)
    for y in range(y0, y1):
        if y < horizonte:
            t = math.sqrt((y - y0) / max(horizonte - y0, 1))
            cor = (int(38 + 214 * t * t), int(52 + 118 * t), int(110 - 44 * t))
        elif y < y0 + h * 0.86:
            t = (y - horizonte) / max(h * 0.24, 1)
            cor = (int(24 + 30 * t), int(92 + 40 * t), int(128 + 30 * t))
        else:
            cor = (222, 182, 128)
        if modo == "cinza":
            l = int(0.299 * cor[0] + 0.587 * cor[1] + 0.114 * cor[2])
            cor = (l, l, l)
        elif modo == "sepia":
            cor = (min(255, int(0.393 * cor[0] + 0.769 * cor[1] + 0.189 * cor[2])),
                    min(255, int(0.349 * cor[0] + 0.686 * cor[1] + 0.168 * cor[2])),
                    min(255, int(0.272 * cor[0] + 0.534 * cor[1] + 0.131 * cor[2])))
        elif modo == "inverter":
            cor = tuple(255 - c for c in cor)
        d.line([(x0, y), (x1, y)], fill=cor)
    sol = (255, 214, 110) if modo == "cor" else (230, 230, 230)
    if modo == "inverter":
        sol = (0, 41, 145)
    sx, sy, sr = x0 + w * 0.68, y0 + h * 0.30, w / 11
    d.ellipse([sx - sr, sy - sr, sx + sr, sy + sr], fill=sol)
    serra = (52, 64, 92) if modo == "cor" else (70, 70, 70)
    if modo == "inverter":
        serra = (203, 191, 163)
    d.polygon([(x0 + w * 0.04, horizonte), (x0 + w * 0.22, y0 + h * 0.34),
               (x0 + w * 0.40, horizonte)], fill=serra)
    d.polygon([(x0 + w * 0.24, horizonte), (x0 + w * 0.40, y0 + h * 0.44),
               (x0 + w * 0.56, horizonte)], fill=tuple(min(255, c + 18) for c in serra))


def cena(dados, lupa_t=0.5):
    img = Image.new("RGB", (L, A), (16, 14, 12))
    d = ImageDraw.Draw(img, "RGBA")
    # placa
    d.text((34, 20), "ARA 800 — Estúdio de Imagens", font=SERIF_B(25), fill=(232, 223, 201))
    d.text((560, 28), "mesa de luz · 127.0.0.1:8000", font=MONO(12), fill=(169, 154, 125))
    d.line([(34, 58), (786, 58)], fill=(58, 51, 42), width=1)

    # tiras de filme
    modos = ["cor", "cinza", "sepia", "inverter"]
    for lado, fx in enumerate((34, 726)):
        d.rounded_rectangle([fx, 76, fx + 60, 404], 6, fill=(28, 25, 21), outline=(51, 44, 34))
        for i, modo in enumerate(modos):
            qy = 92 + i * 80
            for px in (fx + 8, fx + 44):
                d.rounded_rectangle([px, qy - 10, px + 8, qy - 4], 2, fill=(10, 9, 8))
            paisagem(d, fx + 10, qy, fx + 50, qy + 30, modos[(i + lado) % 4])
            d.text((fx + 30, qy + 34), modos[(i + lado) % 4], font=MONO(9),
                   fill=(169, 154, 125), anchor="ma")

    # tampo luminoso
    d.rounded_rectangle([112, 76, 708, 404], 14, fill=(244, 236, 216), outline=(42, 37, 30), width=8)
    for tx in (140, 616):
        d.polygon([(tx, 84), (tx + 64, 80), (tx + 64, 98), (tx, 102)], fill=(230, 220, 190, 200))
    paisagem(d, 190, 104, 630, 334)
    d.rectangle([190, 104, 630, 334], outline=(183, 166, 127), width=1)
    d.text((410, 344), "paisagem procedural da demo — 320×240", font=SERIF_I(15),
           fill=(93, 79, 51), anchor="ma")

    # lupa varrendo a imagem
    lx = 250 + lupa_t * 320
    ly = 219 + 46 * math.sin(lupa_t * math.pi * 2)
    d.line([(lx + 34, ly + 34), (lx + 72, ly + 72)], fill=(58, 51, 42), width=13)
    d.ellipse([lx - 52, ly - 52, lx + 52, ly + 52], fill=(255, 250, 230, 52),
              outline=(58, 51, 42), width=8)
    d.ellipse([lx - 44, ly - 44, lx + 44, ly + 44], outline=(201, 185, 141), width=2)

    # tiras de teste + parecer
    d.text((34, 416), "paleta dominante:", font=SERIF(14), fill=(203, 191, 163))
    x = 178
    for hexa, pct in dados["paleta"]:
        d.rounded_rectangle([x, 414, x + 62, 438], 3, fill=rgb(hexa), outline=(0, 0, 0))
        d.text((x + 31, 441), f"{hexa} {pct:.1f}%", font=MONO(8.5),
               fill=(169, 154, 125), anchor="ma")
        x += 70
    d.text((786, 418), f"{dados['cores']} cores · lum. {dados['luminancia']}",
           font=MONO(11), fill=(242, 193, 78), anchor="ra")
    return img


def main():
    dados = ler_demo()
    cena(dados, 0.5).save(RAIZ / "assets" / "print.png")
    quadros = [cena(dados, i / 11) for i in range(12)]
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, lupa em 12 quadros)")


if __name__ == "__main__":
    main()
