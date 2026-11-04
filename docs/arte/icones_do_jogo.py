"""Ícones em pixel art das tags e medalhas (mod PZ API Ponte e painel).

Cada medalha, trilha, conquista e patente tem um emoji no catálogo
(internal/ranking/*.go). Este script desenha cada emoji com a fonte Noto
Color Emoji (licença SIL OFL 1.1), reduz para 16x16, limita a 10 cores e põe
um contorno escuro: vira pixel art, um ícone para cada um. Grava em 64x64
(cada pixel vira 4x4, para o jogo reduzir para 16 ou 32 sem borrar):

  - mod/.../42/media/textures/PzApiPonte/e-<código>.png
  - frontend/src/ranking/icones/e-<código>.png (prévia no painel)

O nome é "e-" + os códigos Unicode do emoji em hexa, sem o seletor FE0F
(🎯 → e-1f3af). O Go calcula o mesmo nome (ranking.PixelDoEmoji).

Rodar da raiz do repositório:  python3 docs/arte/icones_do_jogo.py
Precisa da fonte: sudo apt install fonts-noto-color-emoji
"""

import re
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

FONTE = "/usr/share/fonts/truetype/noto/NotoColorEmoji.ttf"
TAMANHO = 16
ESCALA = 4
CORES = 10
CONTORNO = (20, 20, 26, 255)


def nome_do_emoji(emoji: str) -> str:
    return "e-" + "-".join(f"{ord(c):x}" for c in emoji if ord(c) != 0xFE0F)


def emojis_do_catalogo(raiz: Path) -> list[str]:
    vistos: list[str] = []
    for arquivo in sorted((raiz / "internal/ranking").glob("*.go")):
        if arquivo.name.endswith("_test.go"):
            continue
        for m in re.finditer(r'"([^\x00-\x7f][^"]{0,6})"', arquivo.read_text(encoding="utf-8")):
            e = m.group(1)
            # só emoji (pula aspas tipográficas e textos com letras acentuadas)
            if any(ord(c) >= 0x2190 for c in e) and e not in vistos:
                vistos.append(e)
    return vistos


def pixel_art(emoji: str, fonte: ImageFont.FreeTypeFont) -> Image.Image:
    grande = Image.new("RGBA", (160, 160), (0, 0, 0, 0))
    ImageDraw.Draw(grande).text((0, 0), emoji, font=fonte, embedded_color=True)
    caixa = grande.getbbox()
    if caixa is None:
        raise ValueError(f"a fonte não desenhou {emoji!r}")
    grande = grande.crop(caixa)
    lado = max(grande.size)
    quadrado = Image.new("RGBA", (lado, lado), (0, 0, 0, 0))
    quadrado.paste(grande, ((lado - grande.width) // 2, (lado - grande.height) // 2))

    miolo = TAMANHO - 2  # 1 pixel de cada lado para o contorno
    pequeno = quadrado.resize((miolo, miolo), Image.LANCZOS)
    alfa = pequeno.getchannel("A").point(lambda a: 255 if a >= 110 else 0)
    cores = pequeno.convert("RGB").quantize(colors=CORES, method=Image.Quantize.MEDIANCUT).convert("RGBA")
    cores.putalpha(alfa)

    icone = Image.new("RGBA", (TAMANHO, TAMANHO), (0, 0, 0, 0))
    icone.paste(cores, (1, 1), cores)
    antes = icone.copy().load()
    px = icone.load()
    for y in range(TAMANHO):
        for x in range(TAMANHO):
            if antes[x, y][3] == 0 and any(
                0 <= x + dx < TAMANHO and 0 <= y + dy < TAMANHO and antes[x + dx, y + dy][3] > 0
                for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))
            ):
                px[x, y] = CONTORNO
    return icone.resize((TAMANHO * ESCALA, TAMANHO * ESCALA), Image.NEAREST)


def main() -> None:
    raiz = Path(__file__).resolve().parents[2]
    destinos = [
        raiz / "mod/PzApiPonte/Contents/mods/PzApiPonte/42/media/textures/PzApiPonte",
        raiz / "frontend/src/ranking/icones",
    ]
    for pasta in destinos:
        pasta.mkdir(parents=True, exist_ok=True)
        for velho in pasta.glob("*.png"):
            velho.unlink()
    fonte = ImageFont.truetype(FONTE, 109)
    emojis = emojis_do_catalogo(raiz)
    for e in emojis:
        img = pixel_art(e, fonte)
        for pasta in destinos:
            img.save(pasta / f"{nome_do_emoji(e)}.png", optimize=True)
    print(f"{len(emojis)} ícones gravados em {', '.join(str(d.relative_to(raiz)) for d in destinos)}")


if __name__ == "__main__":
    main()
