"""Fundos em pixel art (320x180) do painel pz-api, um por faixa de horario.

Gera os arquivos de frontend/src/assets/fundos/ (<clima>-cidade|mata.gif/png)
e de internal/porteiro/fundos/ (hora-<clima>.gif/png = a versao cidade).
Precisa do Pillow (pip install pillow). Rodar com ESCALA=1 para o tamanho real:
  ESCALA=1 python3 docs/arte/fundos_por_horario.py /tmp/fundos

Cada clima gera duas cenas, como o painel ja usa:
  cidade -> porteiro, login e painel do admin
  mata   -> painel dos amigos
Saida: <clima>-<cena>.gif (animado) e .png (parado, para quem desativa animacao).
Uso: ESCALA=1 python3 fundos_por_horario.py <pasta_saida>
"""
import math
import random
import sys
from pathlib import Path

from PIL import Image, ImageDraw

W, H = 320, 180
ESCALA = int(__import__("os").environ.get("ESCALA", "3"))
QUADROS = 12


def hexa(c):
    c = c.lstrip("#")
    return tuple(int(c[i:i + 2], 16) for i in (0, 2, 4))


def mistura(a, b, t):
    return tuple(round(a[i] + (b[i] - a[i]) * t) for i in range(3))


# horario: faixa (hora local de quem abre o painel) em que o clima aparece
TEMAS = {
    "neve": {
        "nome": "Madrugada de Neve", "horario": "00h-04h59",
        "ceu": ["#1a2238", "#26304d", "#3a4566", "#55607f"],
        "astro": None, "nuvens": "#3c4663",
        "longe": "#46516f", "predio": ["#2b344d", "#323c57", "#262e45", "#38425e"],
        "janela": "#1d2438", "acesa": "#ffb85c", "chance_acesa": 0.3,
        "chao": "#c9d3e3", "faixa": "#a3b0c6", "calcada": "#dfe7f2", "grama": "#eef3fa",
        "arvore": ["#2d4a45", "#223a36"], "tronco": "#2a2422",
        "zumbi": "#1a1f2e", "olho": "#9fd8ff", "efeito": "neve",
    },
    "amanhecer": {
        "nome": "Amanhecer", "horario": "05h-08h59",
        "ceu": ["#3b2f63", "#8a4f7d", "#e0806a", "#f7c08a"],
        "astro": {"tipo": "sol", "x": 70, "y": 104, "r": 14, "cor": "#ffe2a8", "halo": "#ffb070"},
        "nuvens": "#c77a86",
        "longe": "#8a6a8f", "predio": ["#5b3f5e", "#6b4766", "#4e3653", "#77506d"],
        "janela": "#3a2840", "acesa": "#ffd28a", "chance_acesa": 0.15,
        "chao": "#4a3a48", "faixa": "#e8c79a", "calcada": "#7a6273", "grama": "#5d6f4a",
        "arvore": ["#4a5a3f", "#3b4a33"], "tronco": "#3a2a2a",
        "zumbi": "#2a1e2a", "olho": "#ff9f6b", "efeito": "nevoa",
    },
    "chuva": {
        "nome": "Chuva da Manha", "horario": "09h-11h59",
        "ceu": ["#4b5d67", "#5f7682", "#788e99", "#8fa3ad"],
        "astro": None, "nuvens": "#3f4f58",
        "longe": "#5b6d75", "predio": ["#3e4b54", "#46555e", "#36424a", "#4f5f68"],
        "janela": "#26313a", "acesa": "#d9c27a", "chance_acesa": 0.25,
        "chao": "#30393f", "faixa": "#9fb0b8", "calcada": "#4b575e", "grama": "#3f5f4f",
        "arvore": ["#2f4f46", "#24403a"], "tronco": "#2b2522",
        "zumbi": "#1f272c", "olho": "#9fd8c8", "efeito": "chuva",
    },
    "calor": {
        "nome": "Onda de Calor", "horario": "12h-14h59",
        "ceu": ["#f2b45c", "#f6cf7e", "#fbe4a6", "#fff3d1"],
        "astro": {"tipo": "sol", "x": 160, "y": 26, "r": 17, "cor": "#fffbe8", "halo": "#ffe08a"},
        "nuvens": None,
        "longe": "#e0c08f", "predio": ["#d08a5c", "#c27a4e", "#dc9b6a", "#b86b42"],
        "janela": "#6e3f2a", "acesa": None, "chance_acesa": 0,
        "chao": "#8a6a52", "faixa": "#fff0b0", "calcada": "#c9a983", "grama": "#c9b25a",
        "arvore": ["#8a8a3a", "#6f702e"], "tronco": "#5a3b2a",
        "zumbi": "#4a2a22", "olho": "#ff5a36", "efeito": "calor",
    },
    "sol": {
        "nome": "Tarde de Sol", "horario": "15h-16h59",
        "ceu": ["#5fb7ef", "#8fd0f5", "#c3e8fa", "#f3e7c4"],
        "astro": {"tipo": "sol", "x": 252, "y": 34, "r": 11, "cor": "#fff1a8", "halo": "#ffd45c"},
        "nuvens": "#fafaf5",
        "longe": "#9fb6c8", "predio": ["#b5654a", "#9a4c3a", "#c97b55", "#8c3b2e"],
        "janela": "#3b2a2a", "acesa": None, "chance_acesa": 0,
        "chao": "#5c4a42", "faixa": "#e8d9a0", "calcada": "#9c8a7c", "grama": "#7aa34a",
        "arvore": ["#4f7a33", "#3e6328"], "tronco": "#5a3b2a",
        "zumbi": "#3b2a2a", "olho": "#c0392b", "efeito": "brisa",
    },
    "tempestade": {
        "nome": "Tempestade", "horario": "17h-18h59",
        "ceu": ["#14161f", "#1f2330", "#2c3142", "#3b4154"],
        "astro": None, "nuvens": "#262a38",
        "longe": "#30364a", "predio": ["#20242f", "#262b38", "#1b1f29", "#2c3140"],
        "janela": "#141821", "acesa": "#e8d48a", "chance_acesa": 0.2,
        "chao": "#1d2028", "faixa": "#6a7088", "calcada": "#2a2e3a", "grama": "#25332c",
        "arvore": ["#1e2f2a", "#172620"], "tronco": "#151515",
        "zumbi": "#0c0e14", "olho": "#e6f0ff", "efeito": "tempestade",
    },
    "noite": {
        "nome": "Noite de Lua", "horario": "19h-23h59",
        "ceu": ["#05081a", "#0b1026", "#121a3a", "#1b2550"],
        "astro": {"tipo": "lua", "x": 60, "y": 32, "r": 12, "cor": "#f2f0d8", "halo": "#c9c6a6"},
        "nuvens": None,
        "longe": "#18213f", "predio": ["#121a33", "#162040", "#0f162c", "#1a2448"],
        "janela": "#0a0f20", "acesa": "#ffcc66", "chance_acesa": 0.25,
        "chao": "#10162a", "faixa": "#3a4670", "calcada": "#1a2340", "grama": "#13261f",
        "arvore": ["#0f1f1a", "#0b1813"], "tronco": "#0a0f14",
        "zumbi": "#05070f", "olho": "#7cff6b", "efeito": "noite",
    },
}


def ceu(img, cores, ate=H):
    d = ImageDraw.Draw(img)
    cs = [hexa(c) for c in cores]
    altura = 130
    for y in range(min(altura, ate)):
        t = y / (altura - 1) * (len(cs) - 1)
        i = min(int(t), len(cs) - 2)
        f = t - i
        for x in range(W):
            limiar = ((x & 1) * 2 + (y & 1)) / 4  # pontilhado bayer 2x2
            d.point((x, y), fill=cs[i + 1] if f > limiar else cs[i])


def nuvem(d, cx, cy, cor, grande=False):
    partes = ((0, 0, 12), (12, -4, 13), (24, 0, 11)) if grande else ((0, 0, 7), (8, -3, 8), (17, 0, 6), (9, 3, 6))
    for dx, dy, rr in partes:
        d.ellipse([cx + dx - rr, cy + dy - rr, cx + dx + rr, cy + dy + rr], fill=hexa(cor))


def astro_e_nuvens(img, tema, r):
    d = ImageDraw.Draw(img)
    a = tema["astro"]
    if tema["efeito"] in ("noite", "neve"):
        for _ in range(70 if tema["efeito"] == "noite" else 25):
            d.point((r.randint(0, W - 1), r.randint(0, 80)), fill=(200, 210, 240))
    if a:
        x, y, rr = a["x"], a["y"], a["r"]
        if a["tipo"] == "sol":
            d.ellipse([x - rr - 4, y - rr - 4, x + rr + 4, y + rr + 4], fill=hexa(a["halo"]))
            d.ellipse([x - rr, y - rr, x + rr, y + rr], fill=hexa(a["cor"]))
            for k in range(8):
                ang = k * math.pi / 4
                for t in range(rr + 8, rr + 14, 2):
                    d.point((x + round(math.cos(ang) * t), y + round(math.sin(ang) * t)), fill=hexa(a["halo"]))
        else:
            d.ellipse([x - rr, y - rr, x + rr, y + rr], fill=hexa(a["cor"]))
            d.ellipse([x - 7, y - 4, x - 3, y], fill=hexa(a["halo"]))
            d.ellipse([x + 3, y + 3, x + 7, y + 6], fill=hexa(a["halo"]))
    if tema["nuvens"]:
        if tema["efeito"] in ("chuva", "tempestade", "neve"):
            for cx in range(-10, W + 20, 28):
                nuvem(d, cx, r.randint(6, 22), tema["nuvens"], grande=True)
        else:
            for cx, cy in ((40, 30), (150, 18), (210, 70)):
                nuvem(d, cx, cy, tema["nuvens"])


def predios(d, r, tema, cores, base, alt, larg, janelas):
    neve = tema["efeito"] == "neve"
    x = -5
    while x < W:
        lw, lh = r.randint(*larg), r.randint(*alt)
        cor = hexa(r.choice(cores))
        d.rectangle([x, base - lh, x + lw, base], fill=cor)
        if r.random() < 0.4:
            d.rectangle([x + 3, base - lh - 4, x + 6, base - lh], fill=cor)
        if neve:
            d.rectangle([x, base - lh - 1, x + lw, base - lh + 1], fill=hexa("#eef3fa"))
        if janelas:
            for wy in range(base - lh + 4, base - 4, 6):
                for wx in range(x + 3, x + lw - 3, 5):
                    acesa = tema["acesa"] and r.random() < tema["chance_acesa"]
                    d.rectangle([wx, wy, wx + 1, wy + 2], fill=hexa(tema["acesa"] if acesa else tema["janela"]))
        x += lw + r.randint(0, 3)


def arvore(d, x, y, tema, r):
    d.rectangle([x, y - 10, x + 1, y], fill=hexa(tema["tronco"]))
    for _ in range(14):
        cx, cy, rr = x + r.randint(-6, 6), y - 12 + r.randint(-6, 3), r.randint(3, 5)
        d.ellipse([cx - rr, cy - rr, cx + rr, cy + rr], fill=hexa(r.choice(tema["arvore"])))
    if tema["efeito"] == "neve":
        d.ellipse([x - 6, y - 22, x + 7, y - 15], fill=hexa("#eef3fa"))


def pinheiro(d, x, base, alt, cor, cor2, neve=False):
    for i in range(alt // 3):
        y = base - alt + i * 3
        meia = 1 + i * 6 // (alt // 3)
        d.rectangle([x - meia, y, x + meia, y + 2], fill=cor if i % 2 else cor2)
        if neve and i % 3 == 0:
            d.rectangle([x - meia, y, x + meia, y], fill=hexa("#eef3fa"))
    d.rectangle([x, base - 2, x + 1, base + 3], fill=cor2)


def zumbi(d, x, y, cor, olho, passo, braco):
    c = hexa(cor)
    d.rectangle([x + 1, y, x + 3, y + 2], fill=c)
    d.rectangle([x, y + 3, x + 4, y + 8], fill=c)
    d.rectangle([x + 4, y + 4 + braco, x + 8, y + 4 + braco], fill=c)
    d.rectangle([x + 4, y + 6 + braco, x + 7, y + 6 + braco], fill=c)
    pernas = ((0, 1, 3, 4), (1, 2, 3, 4))[0 if passo else 1]
    d.rectangle([x + pernas[0], y + 9, x + pernas[1], y + 12], fill=c)
    d.rectangle([x + pernas[2], y + 9, x + pernas[3], y + 12 - (1 if passo else 0)], fill=c)
    d.point((x + 3, y + 1), fill=hexa(olho))


def cena_cidade(tema, semente=42):
    r = random.Random(semente)
    img = Image.new("RGB", (W, H))
    ceu(img, tema["ceu"])
    astro_e_nuvens(img, tema, r)
    d = ImageDraw.Draw(img)
    predios(d, r, tema, [tema["longe"]], 118, (20, 48), (14, 26), False)
    predios(d, r, tema, tema["predio"], 128, (26, 62), (18, 34), True)
    d.rectangle([0, 128, W, 136], fill=hexa(tema["calcada"]))
    d.rectangle([0, 136, W, H], fill=hexa(tema["chao"]))
    for x in range(0, W, 24):
        d.rectangle([x, 157, x + 11, 158], fill=hexa(tema["faixa"]))
    d.rectangle([0, 126, W, 128], fill=hexa(tema["grama"]))
    for x in (14, 40, 290, 306):
        arvore(d, x, 128, tema, r)
    cc = mistura(hexa(tema["predio"][0]), (40, 40, 40), 0.3)  # carro abandonado
    d.rectangle([196, 140, 230, 148], fill=cc)
    d.rectangle([203, 134, 223, 140], fill=cc)
    for wx0 in (206, 215):
        d.rectangle([wx0, 135, wx0 + 6, 139], fill=hexa(tema["janela"]))
    if tema["efeito"] == "neve":
        d.rectangle([196, 139, 230, 140], fill=hexa("#eef3fa"))
        d.rectangle([203, 133, 223, 134], fill=hexa("#eef3fa"))
    for wx in (201, 224):
        d.ellipse([wx - 3, 146, wx + 3, 152], fill=(20, 20, 20))
    return img


def cena_mata(tema, semente=11):
    r = random.Random(semente)
    img = Image.new("RGB", (W, H))
    ceu(img, tema["ceu"])
    astro_e_nuvens(img, tema, r)
    d = ImageDraw.Draw(img)
    neve = tema["efeito"] == "neve"
    a1, a2 = hexa(tema["arvore"][0]), hexa(tema["arvore"][1])
    morro = mistura(hexa(tema["longe"]), a2, 0.4)
    for x in range(W):
        y = 100 + int(8 * math.sin(x / 23) + 5 * math.sin(x / 9 + 1))
        d.line([x, y, x, 130], fill=morro)
        if neve:
            d.line([x, y, x, y + 1], fill=hexa("#dfe7f2"))
    for x in range(-4, W + 8, 9):
        pinheiro(d, x + r.randint(-2, 2), 124, r.randint(18, 30), mistura(a1, morro, 0.5), mistura(a2, morro, 0.5), neve)
    d.rectangle([0, 124, W, H], fill=hexa(tema["grama"]))
    madeira = mistura(hexa(tema["tronco"]), hexa(tema["predio"][0]), 0.5)
    d.rectangle([228, 112, 270, 134], fill=madeira)
    d.polygon([(222, 113), (249, 96), (276, 113)], fill=hexa("#eef3fa") if neve else mistura(madeira, (0, 0, 0), 0.35))
    d.rectangle([236, 118, 244, 125], fill=hexa(tema["acesa"] or tema["janela"]))
    d.rectangle([254, 120, 262, 134], fill=mistura(madeira, (0, 0, 0), 0.5))
    if neve:  # fumaca da chamine
        d.rectangle([262, 98, 265, 106], fill=mistura(madeira, (0, 0, 0), 0.4))
    terra = hexa(tema["chao"])
    for y in range(134, H):
        meia = 10 + (y - 134) * 2
        cx = 150 + int(10 * math.sin(y / 9))
        d.line([cx - meia, y, cx + meia, y], fill=terra)
    for x in list(range(-6, 110, 16)) + list(range(205, W + 10, 16)):
        pinheiro(d, x + r.randint(-3, 3), 150 + r.randint(0, 20), r.randint(36, 52), a1, a2, neve)
    return img


ZUMBIS = [(30, 138, 0.35), (88, 146, 0.25), (130, 140, 0.3), (262, 150, 0.2)]


def camada(img, desenhar):
    """Desenha com transparencia por cima da imagem."""
    cam = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    desenhar(ImageDraw.Draw(cam))
    return Image.alpha_composite(img.convert("RGBA"), cam).convert("RGB")


def quadro(base, tema, f, cena):
    img = base.copy()
    d = ImageDraw.Draw(img)
    for i, (x0, y0, vel) in enumerate(ZUMBIS):
        x = (x0 + f * vel * 2) % (W + 10) - 5
        zumbi(d, int(x), y0, tema["zumbi"], tema["olho"], (f + i) % 2 == 0, (f // 3 + i) % 2)
    ef = tema["efeito"]
    if ef in ("chuva", "tempestade"):
        r = random.Random(7)
        gota = hexa("#b8d0dc") if ef == "chuva" else hexa("#8a94b0")
        inclina = 1 if ef == "chuva" else 4
        for _ in range(140 if ef == "chuva" else 230):
            x, y = r.randint(0, W + 20), (r.randint(0, H) + f * 15) % H
            d.line([x, y, x - inclina, y + 5], fill=gota)
        for px in (40, 120, 180, 270):
            raio = (f % 4) + 1
            d.ellipse([px - raio * 2, 168 - raio // 2, px + raio * 2, 168 + raio // 2], outline=hexa("#7f9aa8"))
        if ef == "tempestade" and f in (5, 6):  # relampago
            img = camada(img, lambda c: c.rectangle([0, 0, W, H], fill=(220, 230, 255, 70 if f == 5 else 30)))
            d = ImageDraw.Draw(img)
            if f == 5:
                pts, x, y = [], 205, 0
                rr = random.Random(5)
                while y < 95:
                    pts.append((x, y))
                    x += rr.randint(-7, 7)
                    y += rr.randint(8, 14)
                d.line(pts, fill=(245, 248, 255), width=2)
    elif ef == "neve":
        r = random.Random(9)
        for _ in range(110):
            x0, y0, v = r.randint(0, W), r.randint(0, H), r.choice((1, 2))
            y = (y0 + f * v * 3) % H
            x = (x0 + round(math.sin((y + x0) / 12) * 2)) % W
            d.point((x, y), fill=(245, 248, 255))
            if v == 2:
                d.point((x + 1, y), fill=(220, 228, 245))
        if cena == "mata":  # fumaca subindo da chamine
            for k in range(4):
                fy = 96 - ((f * 2 + k * 6) % 24)
                img = camada(img, lambda c, fy=fy, k=k: c.ellipse([262 + k, fy - 3, 268 + k, fy + 2], fill=(200, 205, 220, 110)))
    elif ef == "noite":
        r = random.Random(3)
        for _ in range(6):
            x, y = r.randint(0, W - 1), r.randint(0, 70)
            if (f + x) % 4 < 2:
                d.point((x, y), fill=(255, 255, 255))
        img = camada(img, lambda c: [c.ellipse([(k * 80 + f * 3) % (W + 80) - 80, 150, (k * 80 + f * 3) % (W + 80) + 30, 172],
                                               fill=(60, 80, 120, 60)) for k in range(5)])
    elif ef == "nevoa":
        img = camada(img, lambda c: [c.rectangle([(k * 90 + f * 2) % (W + 120) - 120, 112 + k * 6, (k * 90 + f * 2) % (W + 120) - 10, 118 + k * 6],
                                                 fill=(255, 210, 200, 55)) for k in range(6)])
    elif ef == "calor":  # ar tremendo sobre o chao
        img = camada(img, lambda c: [c.line([(x, 132 + round(math.sin((x + f * 6) / 7) * 1.5)) for x in range(0, W, 2)],
                                            fill=(255, 240, 200, 90)) for _ in (0,)])
        d = ImageDraw.Draw(img)
        for k in range(3):
            y = 145 + k * 10
            off = round(math.sin(f / 2 + k) * 3)
            d.line([60 + off, y, 90 + off, y], fill=mistura(hexa(tema["chao"]), (255, 230, 180), 0.35))
    elif ef == "brisa":
        r = random.Random(4)
        for _ in range(5):  # folhas voando
            x = (r.randint(0, W) + f * 6) % W
            y = r.randint(100, 150) + round(math.sin((x + f) / 8) * 2)
            d.point((x, y), fill=hexa(tema["arvore"][0]))
    return img


def gerar(tema, cena, saida):
    base = cena_cidade(tema) if cena == "cidade" else cena_mata(tema)
    qs = [quadro(base, tema, f, cena).resize((W * ESCALA, H * ESCALA), Image.NEAREST) for f in range(QUADROS)]
    nome = saida / f"{tema['chave']}-{cena}.gif"
    qs[0].save(nome, save_all=True, append_images=qs[1:], duration=110, loop=0, optimize=True)
    qs[0].save(str(nome).replace(".gif", ".png"))
    return qs[5 if tema["efeito"] == "tempestade" else 0]


def main():
    saida = Path(sys.argv[1] if len(sys.argv) > 1 else "saida")
    saida.mkdir(parents=True, exist_ok=True)
    stills = []
    for chave, tema in TEMAS.items():
        tema["chave"] = chave
        stills.append((gerar(tema, "cidade", saida), gerar(tema, "mata", saida)))
    fw, fh = W * 2, H * 2
    folha = Image.new("RGB", (fw * 2 + 30, fh * len(stills) + 10 * (len(stills) + 1)), (20, 20, 24))
    for i, (c, m) in enumerate(stills):
        y = 10 + i * (fh + 10)
        folha.paste(c.resize((fw, fh), Image.NEAREST), (10, y))
        folha.paste(m.resize((fw, fh), Image.NEAREST), (20 + fw, y))
    folha.save(saida / "temas-do-dia.png")
    print("ok:", len(list(saida.iterdir())), "arquivos")


if __name__ == "__main__":
    main()
