#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara471 demo` — os números desenhados são os que o
programa imprime, parseados na hora. A cena é a mesma da guarita web:
noite, guarita de tábuas, lanterna e o livro de ocorrências."""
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
        [str(RAIZ / "bin" / "ara471"), "demo"],
        capture_output=True, text=True, check=True, cwd=RAIZ,
    ).stdout
    itens = []
    padrao = re.compile(
        r"\[\d+\] (.+?) — \"(.+?)\" \(fictícia\)\n"
        r"\s+nota (\d+)/100 · (.+?) · ([\d.]+) bits efetivos"
    )
    for rotulo, senha, nota, classe, bits in padrao.findall(saida):
        itens.append({
            "rotulo": rotulo, "senha": senha, "nota": int(nota),
            "classe": classe, "bits": float(bits),
        })
    if len(itens) != 8:
        sys.exit(f"demo inesperada: {len(itens)} itens parseados")
    return itens


def cor_nota(nota):
    if nota < 25:
        return (228, 87, 46)
    if nota < 50:
        return (242, 160, 61)
    if nota < 75:
        return (232, 195, 60)
    if nota < 90:
        return (155, 197, 61)
    return (91, 192, 167)


def cena(itens, revelados, balanco=0.0, destaque=None):
    """Desenha um quadro: guarita à esquerda, livro à direita com as
    primeiras `revelados` ocorrências da ronda."""
    img = Image.new("RGB", (L, A), (13, 22, 38))
    d = ImageDraw.Draw(img, "RGBA")
    # céu em degradê + estrelas + lua
    for y in range(A):
        t = y / A
        d.line([(0, y), (L, y)], fill=(int(13 + 16 * t), int(22 + 22 * t), int(38 + 30 * t)))
    for x, y in [(40, 30), (120, 58), (700, 30), (640, 66), (300, 24), (470, 44), (60, 120), (790, 120), (180, 16), (560, 18)]:
        d.ellipse([x - 2, y - 2, x + 2, y + 2], fill=(207, 227, 255))
    d.ellipse([742, 18, 786, 62], fill=(244, 234, 210))
    d.ellipse([730, 12, 772, 54], fill=(16, 28, 48))

    # placa de madeira
    d.rounded_rectangle([26, 22, 372, 84], 5, fill=(107, 74, 47), outline=(61, 40, 18), width=3)
    for y in (38, 54, 70):
        d.line([(30, y), (368, y)], fill=(84, 56, 31), width=2)
    d.text((42, 30), "ARA 471 · Vigia de Senhas", font=SERIF_B(21), fill=(255, 233, 196))
    d.text((42, 58), "A lanterna acende, a senha não sai da guarita.", font=SERIF_I(12.5), fill=(243, 217, 174))

    # guarita
    d.polygon([(168, 118), (292, 196), (44, 196)], fill=(138, 75, 56))
    d.polygon([(168, 118), (292, 196), (262, 196), (168, 134)], fill=(122, 64, 48))
    d.rectangle([66, 196, 270, 392], fill=(107, 74, 47), outline=(61, 40, 18), width=3)
    for x in range(96, 270, 30):
        d.line([(x, 198), (x, 390)], fill=(84, 56, 31), width=3)
    # janela acesa + silhueta do vigia
    nota_atual = itens[destaque]["nota"] if destaque is not None else 55
    brilho = 0.25 + nota_atual / 100 * 0.75
    for r in range(70, 0, -10):
        d.ellipse([168 - r, 252 - r, 168 + r, 252 + r],
                  fill=(255, 184, 77, int(16 * brilho)))
    d.rectangle([112, 214, 224, 292], fill=(247, 185, 85), outline=(61, 40, 18), width=6)
    d.ellipse([150, 226, 186, 264], fill=(74, 44, 20))
    d.polygon([(142, 240), (168, 222), (194, 240), (200, 246), (136, 246)], fill=(51, 32, 14))
    d.polygon([(128, 292), (140, 262), (196, 262), (208, 292)], fill=(74, 44, 20))
    d.line([(168, 214), (168, 292)], fill=(61, 40, 18), width=5)
    d.line([(112, 253), (224, 253)], fill=(61, 40, 18), width=5)
    d.rounded_rectangle([74, 206, 108, 230], 3, fill=(246, 238, 216), outline=(61, 40, 18), width=2)
    d.text((78, 210), "471", font=SERIF_B(13), fill=(61, 40, 18))
    # porta
    d.rounded_rectangle([132, 322, 204, 392], 30, fill=(93, 66, 38), outline=(61, 40, 18), width=3)
    d.ellipse([186, 356, 198, 368], fill=(217, 164, 65), outline=(61, 40, 18), width=2)
    # chão e cerca
    d.ellipse([-40, 388, 380, 470], fill=(29, 47, 30))
    for x in (30, 66, 262, 298):
        d.rounded_rectangle([x, 398, x + 9, 438], 4, fill=(84, 56, 31))

    # poste + lanterna balançando
    d.rectangle([316, 128, 326, 400], fill=(74, 53, 32))
    d.rectangle([262, 128, 326, 136], fill=(74, 53, 32))
    ang = math.radians(balanco)
    px, py = 272, 136
    lx, ly = px + 34 * math.sin(ang), py + 34 * math.cos(ang)
    d.line([(px, py), (lx, ly)], fill=(34, 34, 34), width=3)
    cor = cor_nota(nota_atual)
    for r in range(52, 0, -8):
        d.ellipse([lx - r, ly + 22 - r, lx + r, ly + 22 + r],
                  fill=cor + (int(20 * brilho),))
    d.rounded_rectangle([lx - 15, ly, lx + 15, ly + 44], 5,
                        fill=(255, 227, 168), outline=(34, 34, 34), width=4)
    d.polygon([(lx, ly + 10), (lx + 7, ly + 26), (lx, ly + 36), (lx - 7, ly + 26)], fill=cor)
    d.rectangle([lx - 15, ly, lx + 15, ly + 8], fill=(34, 34, 34))
    d.rectangle([lx - 15, ly + 36, lx + 15, ly + 44], fill=(34, 34, 34))

    # livro de ocorrências
    bx, by, bw, bh = 356, 104, 438, 330
    d.rounded_rectangle([bx + 6, by + 8, bx + bw + 6, by + bh + 8], 10, fill=(0, 0, 0, 110))
    d.rounded_rectangle([bx, by, bx + bw, by + bh], 10, fill=(246, 238, 216))
    for y in range(by + 30, by + bh - 8, 26):
        d.line([(bx + 14, y), (bx + bw - 12, y)], fill=(170, 182, 205), width=1)
    d.line([(bx + 44, by + 8), (bx + 44, by + bh - 8)], fill=(176, 58, 46), width=2)
    for y in range(by + 26, by + bh - 16, 42):
        d.ellipse([bx + 12, y, bx + 26, y + 14], fill=(13, 22, 38), outline=(185, 166, 120), width=2)
    d.text((bx + 58, by + 12), "Livro de ocorrências — ronda da noite",
           font=SERIF_B(16.5), fill=(51, 61, 94))

    y = by + 48
    for i, item in enumerate(itens[:revelados]):
        cor_i = cor_nota(item["nota"])
        fundo = (255, 243, 214) if i == destaque else None
        if fundo:
            d.rounded_rectangle([bx + 52, y - 3, bx + bw - 14, y + 30], 5, fill=fundo)
        d.text((bx + 58, y), f"{item['rotulo']}", font=SERIF(13.5), fill=(44, 53, 80))
        d.text((bx + 58, y + 16), item["senha"][:26] + ("…" if len(item["senha"]) > 26 else ""), font=MONO(11), fill=(122, 45, 32))
        # barra de nota
        barra_x, barra_w = bx + 268, 96
        d.rounded_rectangle([barra_x, y + 4, barra_x + barra_w, y + 16], 6,
                            fill=(227, 213, 174), outline=(138, 109, 63), width=1)
        if item["nota"] > 0:
            d.rounded_rectangle([barra_x, y + 4, barra_x + max(8, barra_w * item["nota"] / 100), y + 16],
                                6, fill=cor_i)
        d.text((barra_x + barra_w + 8, y + 1), f"{item['nota']}/100",
               font=SERIF_B(13.5), fill=(44, 53, 80))
        d.text((barra_x, y + 18),
               f"{item['classe']} · {str(item['bits']).replace('.', ',')} bits",
               font=SERIF_I(11), fill=(90, 99, 126))
        y += 34

    d.text((26, A - 26), "100% local · 127.0.0.1:4710 · a senha nunca é gravada nem devolvida",
           font=SERIF_I(12.5), fill=(159, 180, 216))
    return img


def main():
    itens = ler_demo()
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)

    print_png = cena(itens, revelados=len(itens), balanco=3, destaque=6)
    print_png.save(assets / "print.png")

    quadros = []
    # A ronda: cada ocorrência entra no livro, a lanterna balança e
    # muda de cor conforme a nota da senha examinada.
    for i in range(len(itens)):
        for passo in range(3):
            quadros.append(cena(itens, revelados=i + 1,
                                balanco=5 * math.sin((i * 3 + passo) * 0.9),
                                destaque=i))
    for passo in range(4):  # respiro final com o livro completo
        quadros.append(cena(itens, revelados=len(itens),
                            balanco=5 * math.sin(passo * 0.9), destaque=7))
    quadros[0].save(
        assets / "demo.gif", save_all=True, append_images=quadros[1:],
        duration=420, loop=0, optimize=True,
    )
    print(f"print.png e demo.gif gerados ({len(quadros)} quadros) a partir da demo real")
    for item in itens:
        print(f"  {item['rotulo']}: nota {item['nota']}/100 · {item['bits']} bits")


if __name__ == "__main__":
    main()
