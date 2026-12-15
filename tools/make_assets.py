#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 553 (prateleira) com PIL."""
import os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif%s.ttf"
MARROM = (74, 54, 32)
VERMELHO = (179, 64, 46)
CREME = (253, 248, 236)


def fonte(tam, negrito=False):
    return ImageFont.truetype(SERIF % ("-Bold" if negrito else ""), tam)


PRODUTOS = [
    ("Arroz 5 kg", "R$ 24,90", "18 un", None),
    ("Leite 1 L", "R$ 5,49", "42 un · vence 4d", "vence já"),
    ("Queijo muçarela", "R$ 36,46", "7 un · repor 13", "-15%"),
    ("Iogurte natural", "R$ 3,43", "25 un · vence 2d", "-20%"),
    ("Café 500 g", "R$ 19,71", "9 un · repor 15", "-10%"),
    ("Biscoito recheado", "R$ 3,99", "60 un", "VENCIDO"),
    ("Azeite 500 ml", "R$ 39,90", "5 un · repor 7", None),
    ("Ovos (dúzia)", "R$ 13,50", "33 un", None),
]
FIADO = [("Seu Jorge", "R$ 243,90 / 200", True),
         ("Dona Marta", "R$ 186,40 / 200", False),
         ("Rafael", "R$ 129,00 / 120", True),
         ("Paula", "R$ 58,20 / 150", False)]


def desenhar(quadro=99):
    img = Image.new("RGB", (1200, 750), (232, 220, 196))
    d = ImageDraw.Draw(img)
    d.text((600, 44), "ARA 553 · MERCADOS DE BAIRRO", font=fonte(32, True),
           fill=MARROM, anchor="mm")
    # prateleiras (esquerda)
    d.rounded_rectangle([40, 80, 780, 700], 8, fill=(166, 124, 82),
                        outline=(122, 86, 54), width=8)
    for i, (nome, preco, rotulo, selo) in enumerate(PRODUTOS):
        if i >= quadro:
            break
        cx = 145 + (i % 4) * 180
        cy = 150 + (i // 4) * 250
        d.rounded_rectangle([cx - 78, cy, cx + 78, cy + 168], 5, fill=CREME,
                            outline=(150, 120, 85), width=2)
        d.text((cx, cy + 34), nome, font=fonte(17, True), fill=MARROM,
               anchor="mm")
        promo = selo and selo.startswith("-")
        d.rounded_rectangle([cx - 56, cy + 62, cx + 56, cy + 102], 4,
                            fill=(255, 143, 163) if promo else (255, 210, 63),
                            outline=VERMELHO if promo else (184, 134, 11),
                            width=2)
        d.text((cx, cy + 82), preco, font=fonte(21, True), fill=MARROM,
               anchor="mm")
        d.text((cx, cy + 128), rotulo, font=fonte(15),
               fill=(122, 95, 61), anchor="mm")
        if selo:
            d.rounded_rectangle([cx + 8, cy - 14, cx + 82, cy + 12], 10,
                                fill=VERMELHO)
            d.text((cx + 45, cy - 1), selo, font=fonte(14, True),
                   fill=(255, 255, 255), anchor="mm")
    for y in (336, 586):
        d.rectangle([52, y, 768, y + 16], fill=(122, 86, 54))
    # caderneta (direita)
    d.rounded_rectangle([810, 80, 1160, 700], 6, fill=(255, 253, 244),
                        outline=(138, 106, 69), width=3)
    d.rectangle([810, 80, 826, 700], fill=VERMELHO)
    for y in range(150, 700, 28):
        d.line([(826, y), (1160, y)], fill=(207, 223, 240), width=1)
    d.text((985, 118), "FIADO", font=fonte(26, True), fill=MARROM, anchor="mm")
    y = 176
    for i, (cliente, valor, vermelho) in enumerate(FIADO):
        if i + 4 >= quadro:
            break
        cor = VERMELHO if vermelho else MARROM
        d.text((845, y), cliente, font=fonte(20, vermelho), fill=cor)
        d.text((1145, y), valor, font=fonte(18, vermelho), fill=cor,
               anchor="ra")
        y += 56
    if quadro >= 8:
        d.text((845, y + 10), "total R$ 617,50", font=fonte(21, True),
               fill=MARROM)
        d.text((845, 640), "estoque R$ 1.455,10", font=fonte(19), fill=MARROM)
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    desenhar().save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [desenhar(q) for q in (2, 4, 6, 8, 99)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"),
                    save_all=True, append_images=quadros[1:],
                    duration=[500] * 4 + [1600], loop=0)
    print("assets/print.png e assets/demo.gif gerados")


if __name__ == "__main__":
    main()
