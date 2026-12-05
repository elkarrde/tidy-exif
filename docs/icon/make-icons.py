#!/usr/bin/env python3
# SPDX-License-Identifier: MPL-2.0
#
# Draws tidy-exif's icon and renders the PNG sizes tidy-exifw.exe embeds
# (cmd/tidy-exif-win/make_icon.go reads docs/icon/icon*.png):
#
#   python3 docs/icon/make-icons.py      (needs Pillow)
#
# An original design in the style of the BeOS R5 icon set (grey outline,
# dog-eared page, soft drop shadow): a picture file — sky, sun, a green hill,
# a red blob — going through a shredder bar, coming out below as strips that
# still carry the picture's colours. 16 px is drawn by hand, 32 px by p32();
# 48 and 256 px are nearest-neighbour blow-ups (16×3, 32×8) so the pixel art
# stays crisp instead of being smeared by Explorer's own scaling.
import os
from PIL import Image
OUT = os.path.dirname(os.path.abspath(__file__))

C = {
    '.': (0, 0, 0, 0),
    'O': (88, 88, 88, 255),      # outline
    'W': (255, 255, 255, 255),   # paper
    'w': (222, 222, 222, 255),   # paper, shaded left edge
    'E': (206, 206, 206, 255),   # dog-ear
    'F': (150, 150, 150, 255),   # picture frame
    'S': (116, 178, 240, 255),   # sky
    's': (176, 214, 250, 255),   # sky, lighter (top)
    'Y': (255, 200, 40, 255),    # sun
    'y': (255, 238, 150, 255),   # sun highlight
    'G': (96, 184, 76, 255),     # hill
    'g': (52, 132, 56, 255),     # hill, shade
    'R': (224, 64, 52, 255),     # red blob
    'r': (170, 40, 36, 255),     # red, shade
    'b': (128, 128, 134, 255),   # shredder bar, top light
    'B': (40, 40, 44, 255),      # shredder bar
    'K': (0, 0, 0, 255),         # shredder bar, bottom
}

# 16 px, drawn by hand. Strips below the bar: a dark separator column, then a
# fill column carrying what was in that column of the picture.
P16 = """
..OOOOOOOO......
..OwWWWWWOO.....
..OwWWWWWOEO....
..OwWWWWWOOOO...
..OwYYsssssWO...
..OwYYSSSSGWO...
..OwSSSSGGGWO...
..OwSRGGGggWO...
..OwRrGGgggWO...
.bbbbbbbbbbbbb..
.KBBBBBBBBBBBK..
..OWOSOSOGOWO...
..OWOROGOgOWO...
..OWOGO.OgOWO...
..O.OgO.O.OW....
....O...........
""".split()

def p32():
    S = 32
    g = [['.'] * S for _ in range(S)]
    x0, x1, ear = 4, 25, 6          # page columns, dog-ear size
    bar0 = 19                       # shredder bar rows 19..21
    fx0, fx1, fy0 = 8, 21, 8        # picture frame
    for y in range(0, bar0):
        for x in range(x0, x1 + 1):
            d = x - (x1 - ear)      # >0: in the corner's column range
            if d > y: continue      # cut corner
            if x == x0 or y == 0 or x == x1 or d == y: g[y][x] = 'O'; continue
            if d > 0 and y < ear:   # the folded-over corner
                g[y][x] = 'O' if x == x1 - ear else 'E'; continue
            if y == ear and d > 0: g[y][x] = 'O'; continue
            if fx0 <= x <= fx1 and fy0 <= y:
                g[y][x] = 'F' if x in (fx0, fx1) or y == fy0 else pic(x, y, fx0, fx1, fy0)
                continue
            g[y][x] = 'w' if x <= x0 + 2 else 'W'
    for x in range(x0 - 3, x1 + 4):
        g[bar0][x] = 'b'; g[bar0 + 1][x] = 'B'; g[bar0 + 2][x] = 'B'
    g[bar0 + 2][x0 - 3] = g[bar0 + 2][x1 + 3] = 'K'
    for x in range(x0 - 2, x1 + 3): g[bar0 + 2][x] = 'K' if x in (x0 - 2, x1 + 2) else g[bar0 + 2][x]
    # strips: 1 separator + 2 fill, ragged lengths
    lengths = [6, 8, 5, 8, 6, 8, 7, 5]
    for n, sx in enumerate(range(x0, x1 + 1, 3)):
        L = lengths[n % len(lengths)]
        for y in range(bar0 + 3, min(S - 1, bar0 + 3 + L)):
            g[y][sx] = 'O'
            for x in (sx + 1, sx + 2):
                if x >= x1: continue
                # a strip carries the picture's middle rows: sky, sun-less hill, red
                if fx0 < x < fx1: g[y][x] = pic(x, fy0 + 5 + (y - bar0 - 3), fx0, fx1, fy0)
                elif x in (fx0, fx1): g[y][x] = 'F'
                else: g[y][x] = 'w' if x <= x0 + 2 else 'W'
        if sx + 3 > x1:  # closing edge of the last strip
            for y in range(bar0 + 3, min(S - 1, bar0 + 3 + L)): g[y][x1] = 'O'
    return [''.join(r) for r in g]

def pic(x, y, fx0, fx1, fy0):
    u = (x - fx0) / (fx1 - fx0)
    # sun, top-left
    if (x - (fx0 + 3)) ** 2 + (y - (fy0 + 3)) ** 2 <= 5:
        return 'y' if (x, y) == (fx0 + 2, fy0 + 2) else 'Y'
    hill = fy0 + 9 - 6 * u          # rises to the right
    if y >= hill:
        if (x - (fx0 + 4)) ** 2 * 1.4 + (y - (hill + 2.5)) ** 2 <= 3:  # red blob
            return 'r' if x > fx0 + 4 else 'R'
        return 'g' if y >= hill + 4 or (u > .7 and y >= hill + 2) else 'G'
    return 's' if y < fy0 + 4 else 'S'

def render(rows):
    S = len(rows)
    im = Image.new("RGBA", (S, S))
    for y, r in enumerate(rows):
        for x, ch in enumerate(r): im.putpixel((x, y), C[ch])
    a = im.split()[3]
    sh = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    sh.paste((0, 0, 0, 64), (1, 1), a)          # soft drop shadow, as in the BeOS set
    if S > 16:
        s2 = Image.new("RGBA", (S, S), (0, 0, 0, 0)); s2.paste((0, 0, 0, 26), (2, 2), a)
        sh = Image.alpha_composite(s2, sh)
    return Image.alpha_composite(sh, im)

assert all(len(r) == 16 for r in P16) and len(P16) == 16
i16, i32 = render(P16), render(p32())
for n, im in ((16, i16), (32, i32), (48, i16.resize((48, 48), Image.NEAREST)),
              (256, i32.resize((256, 256), Image.NEAREST))):
    path = os.path.join(OUT, f"icon{n}x{n}.png")
    im.save(path, optimize=True)
    print(path)
