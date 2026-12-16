#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x520) a partir da saída
REAL de `./bin/ara936 demo` — ranking, escores, carimbos e alertas
parseados na hora. Cena: caderneta de fiado de mercearia, papel
pautado, espiral e carimbos de confiança tortos."""
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 520
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, tam)


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)  # noqa: E731
MONO_B = lambda t: fonte("DejaVuSansMono-Bold.ttf", t)  # noqa: E731

CORES = {"CONFIO": (46, 125, 70), "PODE FIAR": (74, 125, 46),
         "DE OLHO": (176, 125, 30), "NÃO FIO": (176, 58, 46),
         "SEM HISTÓRICO": (119, 119, 119)}


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara936"), "demo"],
                           capture_output=True, text=True, check=True, cwd=RAIZ).stdout
    linhas = []
    for m in re.finditer(
            r"^(\d+)\.\s+(\S+)\s+escore\s+([\d.]+) carimbo (.+?)\s+eventos\s+\d+ "
            r"validos\s+(\d+) no_prazo\s+([\d.]+)% nota_media ([\d.]+) alertas (\d+)",
            saida, re.M):
        linhas.append({"pos": int(m.group(1)), "nome": m.group(2),
                       "escore": float(m.group(3)), "carimbo": m.group(4).strip(),
                       "validos": int(m.group(5)), "no_prazo": float(m.group(6)),
                       "nota": float(m.group(7)), "alertas": int(m.group(8))})
    if len(linhas) != 5:
        sys.exit(f"demo inesperada: {len(linhas)} linhas parseadas")
    return linhas


def carimbo(img, texto, cx, cy, escala=1.0):
    cor = CORES[texto]
    w, h = int(150 * escala), int(40 * escala)
    selo = Image.new("RGBA", (w + 8, h + 8), (0, 0, 0, 0))
    d = ImageDraw.Draw(selo)
    d.rounded_rectangle([4, 4, w + 4, h + 4], 6, outline=cor + (225,), width=max(2, int(3 * escala)))
    d.text(((w + 8) / 2, (h + 8) / 2), texto, font=MONO_B(max(10, int(17 * escala))),
           fill=cor + (225,), anchor="mm")
    selo = selo.rotate(7 if texto == "DE OLHO" else -6, expand=True,
                       resample=Image.BICUBIC)
    img.paste(selo, (int(cx - selo.width / 2), int(cy - selo.height / 2)), selo)


def cena(linhas, reveladas=5, carimbos=5, escala_selo=1.0):
    img = Image.new("RGB", (L, A), (91, 70, 50))  # balcão de madeira
    d = ImageDraw.Draw(img, "RGBA")
    for x in range(0, L, 90):  # tábuas
        d.line([(x, 0), (x + 14, A)], fill=(0, 0, 0, 36), width=3)
    d.rounded_rectangle([26, 18, L - 18, A - 18], 12, fill=(122, 46, 42))  # capa
    d.rounded_rectangle([44, 30, L - 30, A - 30], 8, fill=(247, 239, 219))  # página
    for y in range(74, A - 44, 31):  # pautas
        d.line([(44, y), (L - 30, y)], fill=(185, 203, 224), width=1)
    d.line([(112, 30), (112, A - 30)], fill=(217, 138, 128), width=2)  # margem
    for y in range(66, A - 50, 62):  # furos + espiral
        d.ellipse([58, y - 9, 76, y + 9], fill=(233, 220, 188), outline=(201, 185, 141), width=2)
        d.arc([40, y - 16, 92, y + 6], 180, 360, fill=(138, 122, 82), width=4)
    d.text((128, 46), "Caderneta de Fiado · ARA 936", font=SERIF_B(25), fill=(58, 46, 28))
    d.text((128, 80), "Reputação de Agentes — agentes fictícios, simulação",
           font=SERIF_I(14), fill=(122, 106, 74))
    for i, f in enumerate(linhas[:reveladas]):
        y = 122 + i * 66
        d.text((128, y), f"{f['pos']}. {f['nome']}", font=SERIF_B(20), fill=(58, 46, 28))
        d.text((128, y + 28),
               f"{f['validos']} entregas · {f['no_prazo']:.0f}% no prazo · nota {f['nota']:.1f}"
               + (f" · {f['alertas']} alertas!" if f["alertas"] else ""),
               font=MONO(12), fill=(176, 58, 46) if f["alertas"] else (51, 80, 122))
        # barra do escore
        bx0, bx1 = 412, 552
        d.rounded_rectangle([bx0, y + 4, bx1, y + 20], 3,
                            fill=(232, 220, 192), outline=(201, 185, 141))
        d.rounded_rectangle([bx0, y + 4, bx0 + (bx1 - bx0) * f["escore"] / 100, y + 20], 3,
                            fill=CORES[f["carimbo"]])
        d.text((bx1 + 8, y + 3), f"{f['escore']:.1f}",
               font=MONO_B(14), fill=(58, 46, 28))
    for i, f in enumerate(linhas[:carimbos]):
        carimbo(img, f["carimbo"], 692, 140 + i * 66,
                escala_selo if i == carimbos - 1 else 1.0)
    d.text((128, A - 74), "CONFIO ≥85 · PODE FIAR ≥70 · DE OLHO ≥50 · NÃO FIO <50",
           font=MONO(12), fill=(122, 106, 74))
    d.text((128, A - 52), "decaimento temporal · autoavaliação riscada · 127.0.0.1:9360",
           font=MONO(12), fill=(122, 106, 74))
    return img


def main():
    linhas = ler_demo()
    cena(linhas).save(RAIZ / "assets" / "print.png")
    quadros = []
    for i in range(5):  # anota linha a linha
        quadros.append(cena(linhas, reveladas=i + 1, carimbos=i))
    for i in range(5):  # carimba um a um, com o baque do selo
        quadros.append(cena(linhas, reveladas=5, carimbos=i + 1, escala_selo=1.35))
        quadros.append(cena(linhas, reveladas=5, carimbos=i + 1, escala_selo=1.0))
    quadros.append(cena(linhas))
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print(f"assets gerados: print.png e demo.gif ({len(quadros)} quadros)")


if __name__ == "__main__":
    main()
