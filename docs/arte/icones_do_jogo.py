"""Ícones em pixel art das tags e medalhas (mod PZ API Ponte e painel).

Cada ícone é uma grade de 16x16 desenhada à mão abaixo. O script grava:
  - mod/.../42/media/textures/PzApiPonte/<nome>.png (64x64: cada pixel vira 4x4,
    para o jogo reduzir sem borrar: 16, 32 e 64 ficam nítidos);
  - frontend/src/ranking/icones/<nome>.png (o mesmo, para a prévia no painel).

Rodar da raiz do repositório:  python3 docs/arte/icones_do_jogo.py
"""

from pathlib import Path

from PIL import Image

ESCALA = 4
TAMANHO = 16

PALETA = {
    "k": (24, 24, 30, 255),  # contorno
    "w": (245, 245, 245, 255),
    "l": (241, 227, 198, 255),  # osso / papel
    "y": (250, 204, 21, 255),  # ouro
    "Y": (202, 138, 4, 255),  # ouro escuro
    "o": (251, 146, 60, 255),
    "r": (239, 68, 68, 255),
    "d": (153, 27, 27, 255),  # sangue escuro
    "g": (74, 222, 128, 255),
    "G": (21, 128, 61, 255),
    "b": (96, 165, 250, 255),
    "B": (30, 64, 175, 255),
    "c": (34, 211, 238, 255),
    "s": (209, 213, 219, 255),  # prata
    "S": (107, 114, 128, 255),
    "p": (192, 132, 252, 255),
    "n": (146, 92, 46, 255),  # madeira
}

ICONES = {
    "medalha": [
        "...rrrr..bbbb...",
        "...rrrr..bbbb...",
        "....rrrrbbbb....",
        ".....rrrbbb.....",
        "......rrbb......",
        "......kkkk......",
        ".....kyyyyk.....",
        "....kyywyyyk....",
        "...kyywyyyyyk...",
        "...kyywyyyyyk...",
        "...kyyyyyyyYk...",
        "...kyyyyyyYYk...",
        "....kyyyyYYk....",
        ".....kYYYYk.....",
        "......kkkk......",
    ],
    "caveira": [
        ".....kkkkkk.....",
        "...kkllllllkk...",
        "..kllllllllllk..",
        "..kllllllllllk..",
        "..klkkkllkkklk..",
        "..klkkkllkkklk..",
        "..klkkkllkkklk..",
        "..kllllkkllllk..",
        "...kllllllllk...",
        "....klkllklk....",
        "....klklklkk....",
        ".....kkkkkk.....",
        "kk............kk",
        "kllkk......kkllk",
        ".kkllkk..kkllkk.",
        "...kkllkkllkk...",
    ],
    "gota": [
        ".......kk.......",
        "......krrk......",
        "......krrk......",
        ".....krrrrk.....",
        ".....krrrrk.....",
        "....krrrrrrk....",
        "....krwrrrrk....",
        "...krwrrrrrrk...",
        "...krwrrrrrrk...",
        "..krrwrrrrrrrk..",
        "..krrrrrrrrrrk..",
        "..krrrrrrrrrdk..",
        "...krrrrrrrdk...",
        "....kddddddk....",
        ".....kkkkkk.....",
    ],
    "alvo": [
        ".....kkkkkk.....",
        "...kkrrrrrrkk...",
        "..krrwwwwwwrrk..",
        ".krwwrrrrrrwwrk.",
        ".krwrrwwwwrrwrk.",
        "krwrrwwwwwwrrwrk",
        "krwrwwrrrrwwrwrk",
        "krwrwwrkkrwwrwrk",
        "krwrwwrkkrwwrwrk",
        "krwrwwrrrrwwrwrk",
        "krwrrwwwwwwrrwrk",
        ".krwrrwwwwrrwrk.",
        ".krwwrrrrrrwwrk.",
        "..krrwwwwwwrrk..",
        "...kkrrrrrrkk...",
        ".....kkkkkk.....",
    ],
    "escudo": [
        ".kkkkkkkkkkkkkk.",
        ".kbbbbbwwbbbbbk.",
        ".kbbbbbwwbbbbbk.",
        ".kbbbbbwwbbbbbk.",
        ".kbbbbbwwbbbbbk.",
        ".kwwwwwwwwwwwwk.",
        ".kwwwwwwwwwwwwk.",
        ".kBbbbbwwbbbbBk.",
        "..kBbbbwwbbbBk..",
        "..kBbbbwwbbbBk..",
        "...kBbbwwbbBk...",
        "....kBbwwbBk....",
        ".....kBwwBk.....",
        "......kBBk......",
        ".......kk.......",
    ],
    "cruz": [
        ".....kkkkkk.....",
        ".....kwwwwk.....",
        ".....kwrrwk.....",
        ".....kwrrwk.....",
        ".kkkkkwrrwkkkkk.",
        ".kwwwwwrrwwwwwk.",
        ".kwrrrrrrrrrrwk.",
        ".kwrrrrrrrrrrwk.",
        ".kwwwwwrrwwwwwk.",
        ".kkkkkwrrwkkkkk.",
        ".....kwrrwk.....",
        ".....kwrrwk.....",
        ".....kwwwwk.....",
        ".....kkkkkk.....",
    ],
    "chave": [
        "..........kkk...",
        ".........kssk...",
        "........kssk.kk.",
        "........ksskkssk",
        "........kssssssk",
        ".......kssssssk.",
        "......ksssskkk..",
        ".....ksssk......",
        "....ksssk.......",
        "...ksssk........",
        "..ksssk.........",
        ".kSssk..........",
        "kSSSk...........",
        "kSSk............",
        ".kk.............",
    ],
    "coroa": [
        "................",
        ".k.....kk.....k.",
        "kyk...kyyk...kyk",
        "kyyk..kyyk..kyyk",
        "kyyyk.kyyk.kyyyk",
        "kyyyykyyyykyyyyk",
        "kyyyyyyyyyyyyyyk",
        "kyyyyyyyyyyyyyyk",
        "kyyrryybbyyrryyk",
        "kyyrryybbyyrryyk",
        "kYyyyyyyyyyyyyYk",
        "kYYYYYYYYYYYYYYk",
        "kkkkkkkkkkkkkkkk",
    ],
    "estrela": [
        ".......kk.......",
        "......kyyk......",
        "......kyyk......",
        ".....kyyyyk.....",
        ".....kywyyk.....",
        "kkkkkyywyyykkkkk",
        "kyyyyyyyyyyyyyyk",
        ".kyyyyyyyyyyyyk.",
        "..kyyyyyyyyyyk..",
        "...kyyyyyyyyk...",
        "...kyyyyyyyYk...",
        "..kyyyykkyyyYk..",
        "..kyyyk..kyyYk..",
        ".kyyk......kYYk.",
        ".kkk........kkk.",
    ],
    "lua": [
        ".....kkkkk......",
        "...kkllllk......",
        "..klllllk.......",
        ".kllllk.........",
        ".klllk..........",
        "kllllk......k...",
        "kllllk.....kyk..",
        "kllllk......k...",
        "klllllk.........",
        ".klllllk.....k..",
        ".kllllllkkkkklk.",
        "..klllllllllllk.",
        "...kkllllllkk...",
        ".....kkkkkk.....",
    ],
    "zumbi": [
        "....kkkkkkkk....",
        "...kggggggggk...",
        "..kgggGgggggGk..",
        "..kggggggGgggk..",
        "..kgkkkggkkkgk..",
        "..kgkrkggkrkgk..",
        "..kgkkkggkkkgk..",
        "..kggggGgggggk..",
        "..kgggggggggGk..",
        "..kggkkkkkkggk..",
        "..kggkwkwkwkgk..",
        "..kGgkkkkkkgGk..",
        "...kGggggggGk...",
        "....kkkkkkkk....",
    ],
    "carro": [
        "................",
        "....kkkkkkkk....",
        "...kbbccccbbk...",
        "..kbbccccccbbk..",
        "..kbbkkkkkkbbk..",
        ".kkkkkkkkkkkkkk.",
        "kbbbbbbbbbbbbbbk",
        "kbybbbbbbbbbbybk",
        "kbbbbbbbbbbbbbbk",
        "kBBBBBBBBBBBBBBk",
        "kkkkkkkkkkkkkkkk",
        "..kSSk....kSSk..",
        "..kSSk....kSSk..",
        "...kk......kk...",
    ],
    "faca": [
        "..............kk",
        ".............kwk",
        "............kwsk",
        "...........kwsk.",
        "..........kwsk..",
        ".........kwsk...",
        "........kwsk....",
        "...kk..kwsk.....",
        "...kykkwsk......",
        "....kyysk.......",
        "....knyyk.......",
        "...knnkyk.......",
        "..knnk.kk.......",
        ".knnk...........",
        ".kkk............",
    ],
    "relogio": [
        "..kkkkkkkkkkkk..",
        "..knnnnnnnnnnk..",
        "...kwwwwwwwwk...",
        "...kwyyyyyywk...",
        "....kwyyyywk....",
        ".....kwyywk.....",
        "......kwwk......",
        "......kwwk......",
        ".....kwwywk.....",
        "....kwwyywwk....",
        "...kwwyyyywwk...",
        "...kwyyyyyywk...",
        "..knnnnnnnnnnk..",
        "..kkkkkkkkkkkk..",
    ],
    "risada": [
        "....kkkkkkkk....",
        "...kyyyyyyyyk...",
        "..kyyyyyyyyyyk..",
        ".kyyykyyyykyyyk.",
        ".kyyykyyyykyyyk.",
        ".kyyyyyyyyyyyyk.",
        ".kyykkkkkkkkyyk.",
        ".kyykwwwwwwkyyk.",
        ".kyykrrrrrrkyyk.",
        ".kyyykrrrrkyyyk.",
        "..kyyykkkkyyyk..",
        "...kyyyyyyyyk...",
        "....kkkkkkkk....",
    ],
    "mapa": [
        "................",
        ".kkkkkkkkkkkkkk.",
        ".kllllnllllnllk.",
        ".klgllnlglnlllk.",
        ".klggnllggnlgllk",
        ".kllllnllllnllk.",
        ".kllrlnllllnrlk.",
        ".kllllnlglllnlk.",
        ".klgllnlgglnllk.",
        ".kllllnllllnllk.",
        ".kkkkkkkkkkkkkk.",
    ],
}


def desenhar(grade: list[str]) -> Image.Image:
    largura = max(len(linha) for linha in grade)
    altura = len(grade)
    if largura > TAMANHO or altura > TAMANHO:
        raise ValueError(f"grade maior que {TAMANHO}x{TAMANHO}: {largura}x{altura}")
    img = Image.new("RGBA", (TAMANHO, TAMANHO), (0, 0, 0, 0))
    x0 = (TAMANHO - largura) // 2
    y0 = (TAMANHO - altura) // 2
    for y, linha in enumerate(grade):
        for x, c in enumerate(linha):
            if c != ".":
                img.putpixel((x0 + x, y0 + y), PALETA[c])
    return img.resize((TAMANHO * ESCALA, TAMANHO * ESCALA), Image.NEAREST)


def main() -> None:
    raiz = Path(__file__).resolve().parents[2]
    destinos = [
        raiz / "mod/PzApiPonte/Contents/mods/PzApiPonte/42/media/textures/PzApiPonte",
        raiz / "frontend/src/ranking/icones",
    ]
    for pasta in destinos:
        pasta.mkdir(parents=True, exist_ok=True)
    for nome, grade in ICONES.items():
        img = desenhar(grade)
        for pasta in destinos:
            img.save(pasta / f"{nome}.png", optimize=True)
    print(f"{len(ICONES)} ícones gravados em {', '.join(str(d.relative_to(raiz)) for d in destinos)}")


if __name__ == "__main__":
    main()
