#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif com PIL.

Cena: matriz de Eisenhower teal/vidro como herói (2x2), cartões com
minutos, neon ciano e percentual grande — espelho da UI. Dados da demo.
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 1100, 640
FUNDO = (5, 21, 23)
VIDRO = (10, 42, 44)
BORDA = (45, 150, 140)
NEON = (45, 212, 191)
CIANO = (34, 211, 238)
TEXTO = (233, 251, 247)
SUAVE = (132, 168, 163)

QUADRANTES = [
    ("1 · FAZER", "240 min", [("Entregar relatório trimestral", "120"),
                              ("Preparar apresentação de sexta", "90"),
                              ("Responder cliente insatisfeito", "30")]),
    ("2 · AGENDAR", "160 min", [("Planejar metas do trimestre", "60"),
                                ("Estudar inglês", "45"),
                                ("Revisar finanças pessoais", "40")]),
    ("3 · DELEGAR", "30 min", [("Remarcar reunião recorrente", "10"),
                               ("Comprar material de escritório", "20")]),
    ("4 · ELIMINAR", "110 min", [("Rolar rede social sem rumo", "50"),
                                 ("Reorganizar pastas antigas", "60")]),
]


def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    caminho = "/usr/share/fonts/truetype/dejavu/" + nome
    if os.path.exists(caminho):
        return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def cena(progresso):
    img = Image.new("RGB", (L, A), FUNDO)
    dr = ImageDraw.Draw(img, "RGBA")
    for i in range(40):
        r = 440 - i * 10
        dr.ellipse([L - r, -r // 2, L + r, r], fill=(11, 79, 74, 6))
    dr.rounded_rectangle([36, 30, 82, 76], 14, fill=(20, 184, 166))
    dr.text((44, 42), "164", font=fonte(20, True), fill=(4, 33, 29))
    dr.text((98, 32), "Gestão do Tempo", font=fonte(26, True), fill=TEXTO)
    dr.text((98, 64), "priorização e planejamento semanal realista — arraste os cartões",
            font=fonte(15), fill=SUAVE)
    pct = round(74 * (progresso + 1) / 12)
    dr.text((936, 24), f"{pct}%", font=fonte(46, True), fill=NEON)
    dr.text((920, 80), "do tempo no importante", font=fonte(13), fill=SUAVE)
    # matriz 2x2 (herói)
    larg, alt = 502, 216
    for qi, (titulo, total, cartoes) in enumerate(QUADRANTES):
        x = 36 + (qi % 2) * (larg + 24)
        y = 112 + (qi // 2) * (alt + 18)
        destaque = qi == 0
        dr.rounded_rectangle([x, y, x + larg, y + alt], 22,
                             fill=(13, 58, 56) if destaque else VIDRO,
                             outline=NEON if destaque and progresso > 8 else BORDA,
                             width=2 if destaque else 1)
        dr.text((x + 20, y + 16), titulo, font=fonte(17, True), fill=TEXTO)
        dr.text((x + larg - 96, y + 16), total, font=fonte(17, True), fill=NEON)
        for ki, (cartao, minutos) in enumerate(cartoes):
            if qi * 3 + ki >= progresso + 3:
                continue
            cy = y + 54 + ki * 52
            dr.rounded_rectangle([x + 16, cy, x + larg - 16, cy + 42], 12,
                                 fill=(4, 24, 26), outline=(35, 100, 96))
            dr.text((x + 30, cy + 11), cartao, font=fonte(15), fill=TEXTO)
            dr.text((x + larg - 86, cy + 11), f"{minutos} min",
                    font=fonte(14, True), fill=CIANO)
    dr.text((36, 592), "ARA 164 · 127.0.0.1:1640 · Q1 e Q2 entram na semana · nada sai da máquina",
            font=fonte(14), fill=SUAVE)
    dr.rounded_rectangle([820, 592, 1064, 604], 6, fill=(10, 42, 44))
    dr.rounded_rectangle([820, 592, 820 + round(244 * (progresso + 1) / 12), 604], 6,
                         fill=NEON)
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(11).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(i) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("print.png e demo.gif gerados (1100x640, 12 quadros)")


if __name__ == "__main__":
    main()
