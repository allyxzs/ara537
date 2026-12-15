#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) — bilheteria do ARA 537."""
from PIL import Image, ImageDraw, ImageFont
import os

ROOT = os.path.join(os.path.dirname(__file__), "..")
W, H = 820, 460

def fonte(tam, bold=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()

CARTEZES = [
    ("Maré Alta", "drama · assistindo", "5/8 ep · 9.2", (91, 35, 51)),
    ("Sinfonia em Ré", "drama · quero", "121 min · 9.4", (122, 46, 77)),
    ("Órbita Baixa", "ficção · quero", "6 ep · 8.9", (29, 58, 95)),
    ("Robôs do Quintal", "animação · quero", "95 min · 8.8", (46, 111, 94)),
]

def quadro(i):
    img = Image.new("RGB", (W, H), (36, 16, 22))
    d = ImageDraw.Draw(img)
    # letreiro
    d.rounded_rectangle([30, 18, 790, 128], 14, fill=(61, 15, 22), outline=(232, 163, 61), width=4)
    for k in range(19):
        x = 52 + k * 40
        acesa = (k + i) % 2 == 0
        cor = (255, 217, 138) if acesa else (120, 84, 40)
        for y in (34, 112):
            if acesa:
                d.ellipse([x - 10, y - 10, x + 10, y + 10], fill=(90, 64, 24))
            d.ellipse([x - 6, y - 6, x + 6, y + 6], fill=cor)
    d.text((410, 52), "C I N E M A", font=fonte(40, True), fill=(255, 217, 138), anchor="ma")
    d.text((410, 94), "ARA 537 · bilheteria pessoal local", font=fonte(15), fill=(232, 201, 160), anchor="ma")
    # cartazes
    for j, (titulo, gen, rodape, cor) in enumerate(CARTEZES):
        x = 30 + j * 150
        d.rectangle([x, 148, x + 138, 330], fill=cor, outline=(243, 226, 199), width=3)
        d.text((x + 10, 160), gen, font=fonte(11), fill=(243, 226, 199))
        palavras, linhas, atual = titulo.split(), [], ""
        for p in palavras:
            if len(atual + " " + p) > 11:
                linhas.append(atual); atual = p
            else:
                atual = (atual + " " + p).strip()
        linhas.append(atual)
        for n, linha in enumerate(linhas):
            d.text((x + 10, 196 + n * 26), linha, font=fonte(19, True), fill=(255, 244, 220))
        d.text((x + 10, 302), rodape, font=fonte(12), fill=(243, 226, 199))
    # ingresso (desliza para fora do guichê nos quadros)
    deslize = min(i, 6) * 3
    x0, y0 = 640 - deslize, 148 + deslize
    d.rounded_rectangle([x0, y0, 790, 378], 6, fill=(246, 231, 200))
    d.text(((x0 + 790) / 2, y0 + 12), "INGRESSO", font=fonte(15, True), fill=(179, 35, 42), anchor="ma")
    for x in range(x0 + 8, 786, 10):
        d.line([x, y0 + 44, x + 5, y0 + 44], fill=(179, 35, 42), width=2)
    linhas = ["Maratona 5h00", "· Cartas ao Vento", "· Risada Contida", "· Robôs do Quintal", "", "Total 300 min", "Nota somada 24.3"]
    for n, linha in enumerate(linhas):
        d.text((x0 + 14, y0 + 54 + n * 18), linha, font=fonte(13), fill=(61, 42, 20))
    d.text((30, 352), "10 títulos · 3 assistidos · nota média 8.50 · faltam 15h57", font=fonte(16), fill=(243, 226, 199))
    d.text((30, 384), "Recomendação nº 1: Sinfonia em Ré — score 9.04", font=fonte(16), fill=(255, 217, 138))
    d.text((30, 420), "127.0.0.1:5370 · só stdlib Go · nada sai da máquina", font=fonte(13), fill=(201, 169, 126))
    return img

if __name__ == "__main__":
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    quadro(6).save(os.path.join(ROOT, "assets", "print.png"))
    quadros = [quadro(i) for i in range(12)]
    quadros[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, 12 quadros)")
