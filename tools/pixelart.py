#!/usr/bin/env python3
"""Neon Bastion pixel-art generator.

Every in-game sprite is drawn here at its true native resolution on an exact pixel
grid, using one shared master palette (see PALETTE). The game renders the arena into
a half-resolution buffer, so one sprite pixel is one buffer pixel (2x2 screen pixels).

Run:  python3 tools/pixelart.py            (writes assets/sprites/*.png)
      python3 tools/pixelart.py --sheet    (also writes build/sprite-sheet.png)
"""
import math
import os
import sys
from PIL import Image, ImageDraw

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = os.path.join(ROOT, "assets", "sprites")

# ---------------------------------------------------------------- palette
# Hue-shifted ramps: shadows lean cool/violet, highlights lean warm.
def hx(s):
    s = s.lstrip("#")
    return tuple(int(s[i:i + 2], 16) for i in (0, 2, 4))

PALETTE = {
    "metal": [hx(c) for c in ["0b0a16", "17142a", "26213e", "373452", "4f4e6a", "707086", "9e9ca8", "d6d0c8"]],
    "cyan":  [hx(c) for c in ["0c2a3a", "12506a", "1a8aa8", "3cc8e6", "9cf2ff"]],
    "red":   [hx(c) for c in ["2a0a1c", "5c1230", "a8203f", "ec3a52", "ff8a8a"]],
    "gold":  [hx(c) for c in ["3a1e08", "7a400e", "c87a14", "f4b42c", "ffe68a"]],
    "green": [hx(c) for c in ["0a2a1a", "146040", "22a860", "5ef08a", "c6ffd0"]],
    "violet": [hx(c) for c in ["1e0f3a", "42207a", "7a40c8", "b07cff", "e2c8ff"]],
    "orange": [hx(c) for c in ["3a1408", "8a3010", "e0601c", "ff9a40", "ffd2a0"]],
    "blue":  [hx(c) for c in ["0a1840", "1a3c8a", "3a78e0", "7ab8ff", "d0e8ff"]],
    "magenta": [hx(c) for c in ["2a0a2e", "5c1660", "a8289a", "ec4ad8", "ffa8f4"]],
    "white": [hx("ffffff")],
    # tinted hull ramps (steps 3-7; 0-2 are shared with metal) so enemy families read apart
    "rust":  [hx(c) for c in ["3a0e20", "7a1e3c", "b8385a", "e0708a", "f8c0cc"]],
    "plum":  [hx(c) for c in ["2a2a44", "3e3e62", "5a5a86", "8484ac", "b4b4d4"]],
    "slate": [hx(c) for c in ["1e3a1e", "2e5a2a", "4e8a3e", "82c060", "c4f0a0"]],
}
HULL = {"grunt": "rust", "bomber": "gold", "mite": "magenta", "gunner": "orange",
        "tank": "plum",                    # phaser stays neutral steel: royal blue belongs to shields
        "runner": "plum", "splitter": "slate"}    # runner indigo-grey with green lights; splitter acid green


FACED = {"grunt", "runner", "gunner", "mite", "bomber", "phaser", "juggernaut", "boss", "warden"}


def rotate_canvas(c, q):
    """Turn a canvas's geometry q quarter-turns clockwise BEFORE shading, so the
    rendered facing keeps the same top-left light instead of rotating its shadows."""
    t = {1: Image.ROTATE_270, 2: Image.ROTATE_180, 3: Image.ROTATE_90}[q]
    c.layers = [(m.transpose(t), s) for m, s in c.layers]
    c.lights = [(m.transpose(t), r, g) for m, r, g in c.lights]
    # highlight marks are painted for the top-left light: rotating them would put rim
    # light on the wrong side, so the turned facings rely on their own plane shading
    c.marks = [(m.transpose(t), col) for m, col in c.marks if col not in (M[6], M[7])]
    if q % 2:
        c.w, c.h = c.h, c.w
    return c


def tint_hull(name, img):
    """Swap metal steps 3-7 for the sprite family's tinted ramp."""
    r = HULL.get(name)
    if not r:
        return img
    mp = {M[3 + i]: PALETTE[r][i] for i in range(5)}
    px = img.load()
    for y in range(img.height):
        for x in range(img.width):
            c = px[x, y]
            if c[3] and c[:3] in mp:
                px[x, y] = mp[c[:3]] + (c[3],)
    return img
OUTLINE = PALETTE["metal"][0]
M = PALETTE["metal"]

# ---------------------------------------------------------------- canvas

class Canvas:
    """A native-resolution sprite. Shapes are stacked as layers; render() shades
    each layer with a top-left light, then adds accents and a 1px outline."""

    def __init__(self, w, h=None):
        self.w, self.h = w, h or w
        self.layers = []   # (mask, base shade index into metal)
        self.lights = []   # (mask, ramp, glow)
        self.marks = []    # (mask, colour) flat detail pixels (seams, rivets)
        self.flat = set()  # layer indices that skip plane shading (recesses, sockets)

    def _mask(self):
        return Image.new("L", (self.w, self.h), 0)

    def _shape(self, kind, geom):
        m = self._mask()
        d = ImageDraw.Draw(m)
        if kind == "poly":
            d.polygon(geom, fill=255)
        elif kind == "ellipse":
            d.ellipse(geom, fill=255)
        elif kind == "rect":
            d.rectangle(geom, fill=255)
        elif kind == "line":
            d.line(geom, fill=255, width=1)
        elif kind == "points":
            for p in geom:
                d.point(p, fill=255)
        return m

    def body(self, kind, geom, shade=4, flat=False):
        self.layers.append((self._shape(kind, geom), shade))
        if flat:
            self.flat.add(len(self.layers) - 1)

    def light(self, kind, geom, ramp, glow=True):
        self.lights.append((self._shape(kind, geom), PALETTE[ramp], glow))

    def mark(self, kind, geom, col):
        self.marks.append((self._shape(kind, geom), col))

    # mirrored helpers -------------------------------------------------
    def mx(self, x):
        return self.w - 1 - x

    def render(self, lift=0):
        w, h = self.w, self.h
        img = Image.new("RGBA", (w, h), (0, 0, 0, 0))
        emi = Image.new("RGBA", (w, h), (0, 0, 0, 0))
        px, ep = img.load(), emi.load()
        solid = [[False] * w for _ in range(h)]
        for li, (m, shade) in enumerate(self.layers):
            mp = m.load()
            bb = m.getbbox() or (0, 0, w, h)
            bcx, bcy = (bb[0] + bb[2] - 1) / 2, (bb[1] + bb[3] - 1) / 2
            bhw, bhh = max(1, (bb[2] - bb[0]) / 2), max(1, (bb[3] - bb[1]) / 2)
            big = (bb[2] - bb[0]) >= 9 and (bb[3] - bb[1]) >= 9 and li not in self.flat

            def inside(x, y):
                return 0 <= x < w and 0 <= y < h and mp[x, y] >= 128
            for y in range(h):
                for x in range(w):
                    if mp[x, y] < 128:
                        continue
                    s = shade + lift
                    if big:
                        # plane shading: the form turns toward a top-left light
                        tdir = (x - bcx) / bhw + (y - bcy) / bhh
                        huge = (bb[2] - bb[0]) >= 24
                        if tdir < -0.55:
                            s += 1
                            if huge and tdir < -1.15:
                                s += 1
                        elif tdir > 0.55:
                            s -= 1
                            if huge and tdir > 1.15:
                                s -= 1
                    if not inside(x, y - 1) or not inside(x - 1, y):
                        s += 1            # lit edge (top-left light)
                    if not inside(x, y + 1) or not inside(x + 1, y):
                        s -= 1            # shadow edge
                    if not inside(x + 1, y + 1) and inside(x, y + 1) and inside(x + 1, y):
                        s -= 1            # inner bottom-right corner
                    px[x, y] = M[max(1, min(7, s))] + (255,)
                    solid[y][x] = True
        # cleanup: hull pixels that differ from all four neighbours (which agree with
        # each other) are noise from the shading passes, so they take the neighbours' value
        metal = set(M)
        for _ in range(2):
            snap = img.copy().load()
            for y in range(1, h - 1):
                for x in range(1, w - 1):
                    if not solid[y][x]:
                        continue
                    c0 = snap[x, y][:3]
                    if c0 not in metal:
                        continue
                    nb = [snap[x + 1, y], snap[x - 1, y], snap[x, y + 1], snap[x, y - 1]]
                    if any(q[3] < 128 for q in nb):
                        continue
                    cols = [q[:3] for q in nb]
                    if cols.count(cols[0]) >= 3 and cols[0] != c0 and cols[0] in metal:
                        px[x, y] = cols[0] + (255,)
        for m, col in self.marks:
            mp = m.load()
            for y in range(h):
                for x in range(w):
                    if mp[x, y] >= 128 and solid[y][x]:
                        px[x, y] = col + (255,)
        for m, ramp, glow in self.lights:
            mp = m.load()

            def lin(x, y):
                return 0 <= x < w and 0 <= y < h and mp[x, y] >= 128
            for y in range(h):
                for x in range(w):
                    if mp[x, y] < 128:
                        continue
                    # distance to the shape edge picks the ramp step: hot core, saturated rim
                    d = 0
                    while d < 4 and all(lin(x + dx, y + dy) for dx, dy in ((d + 1, 0), (-d - 1, 0), (0, d + 1), (0, -d - 1))):
                        d += 1
                    idx = min(len(ramp) - 1, 2 + d)
                    if len(ramp) == 1:
                        idx = 0
                    c = ramp[idx]
                    px[x, y] = c + (255,)
                    solid[y][x] = True
                    if glow:
                        ep[x, y] = c + (255,)
            bb = m.getbbox()
            if bb and (bb[2] - bb[0]) >= 5 and (bb[3] - bb[1]) >= 5:
                # specular glint on larger lights
                gx = bb[0] + max(1, (bb[2] - bb[0]) // 4)
                gy = bb[1] + max(1, (bb[3] - bb[1]) // 4)
                if mp[gx, gy] >= 128:
                    px[gx, gy] = PALETTE["white"][0] + (255,)
            if glow:
                # hand-pixel halo: one ring of the dark saturated step on hull pixels around the light
                for y in range(h):
                    for x in range(w):
                        if mp[x, y] >= 128 or not solid[y][x]:
                            continue
                        if any(lin(x + dx, y + dy) for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))):
                            px[x, y] = ramp[min(1, len(ramp) - 1)] + (255,)
        # pad by one pixel so shapes touching the canvas edge still get an outline
        pimg = Image.new("RGBA", (w + 2, h + 2), (0, 0, 0, 0))
        pimg.paste(img, (1, 1))
        pemi = Image.new("RGBA", (w + 2, h + 2), (0, 0, 0, 0))
        pemi.paste(emi, (1, 1))
        img, emi = pimg, pemi
        solid = [[False] * (w + 2)] + [[False] + row + [False] for row in solid] + [[False] * (w + 2)]
        w, h = w + 2, h + 2
        # outline
        out = img.copy()
        op = out.load()
        for y in range(h):
            for x in range(w):
                if solid[y][x]:
                    continue
                def sol(dx, dy):
                    return 0 <= x + dx < w and 0 <= y + dy < h and solid[y + dy][x + dx]
                if sol(1, 0) or sol(-1, 0) or sol(0, 1) or sol(0, -1):
                    # selective outline: the lit (top-left) rim is a lighter metal step,
                    # the shadow side stays near-black
                    lit = (sol(1, 0) or sol(0, 1)) and not (sol(-1, 0) or sol(0, -1))
                    col = M[2] if lit else OUTLINE
                    op[x, y] = col + (255,)
        return out, emi


def mirror_pts(c, pts):
    return [(c.mx(x), y) for x, y in pts]


def poly_sym(c, half, shade=4):
    """half: points on the left side (x <= centre), listed top to bottom."""
    pts = half + list(reversed(mirror_pts(c, half)))
    c.body("poly", pts, shade)

# ---------------------------------------------------------------- sprites
# All sprites face UP (toward -y); the game rotates them on load (RotSprite).

def pulse(f):
    """Ramp slice for a 4-frame light pulse: bright, mid, dim, mid."""
    return [None, -1, -2, -1][f % 4]


def ramp_for(name, f):
    r = PALETTE[name]
    cut = pulse(f)
    return r if cut is None else r[:cut]


def grunt(f=0, side_view=False):
    """Crab drone: a pointed hull with two pincers that snap open and shut as it walks."""
    c = Canvas(20)
    o = [0, 1, 2, 2, 2, 1][f % 6]                         # pincer opening per frame (2px max: wider tips broke into hairs when turned)
    ly = [0, 1, 2, 0, 1, 2][f % 6]                        # hull dips on each contact frame: a step, not a slide
    for side in (0, 1):
        X = (lambda x: x) if side == 0 else c.mx
        def R(x0, y0, x1, y1):
            xa, xb = sorted((X(x0), X(x1)))
            c.body("rect", (xa, y0, xb, y1), 3)
        # blocky pincer built from 2px-wide parts so every facing keeps solid clusters
        c.body("poly", [(X(7), 8), (X(6), 11), (X(3), 10), (X(3), 6), (X(5), 6)], 3)   # arm
        R(3 - o, 1 + o // 2, 4 - o, 6)                    # outer prong swings out as it opens
        R(5 - o, 0 + o // 2, 5 - o, 1 + o // 2)           # hooked tip curls inward: a claw, not a bar
        R(5, 4, 6, 6)                                     # shorter inner prong
    # three 2px leg stubs per side step in alternating tripods (1px per frame), under the hull
    for side in (0, 1):
        # side facings show one clean leg per side: two pairs rotated into a stack of
        # short strokes read as a red smear at 1x
        for k, ly0 in enumerate((11,) if side_view else (9, 14)):
            # two clean legs per side, each a staircase of two 2x2 blocks (thigh by the
            # shell with a 1px gap, foot stepping out and down); the pairs step in turn
            st = [0, 1, 2, 1, 0, -1][(f + 3 * ((k + side) % 2)) % 6]   # 3px stride: the gait reads at 1x
            X = (lambda x: x) if side == 0 else c.mx
            sh = 4 if k == 0 else 3                     # lit hull-coloured legs, rear one value darker
            def B(x0, y0):
                xa, xb = sorted((X(x0), X(x0 + 1)))
                c.body("rect", (xa, y0, xb, y0 + 1), sh)
                # one solid tone per leg: edge shading split each 2px block into a light and
                # a dark 1px dash, which read as broken scratches side-on
                c.mark("rect", (xa, y0, xb, y0 + 1), M[5] if k == 0 else M[4])
            B(3, ly0 + (1 if st > 1 else 0) - (1 if st < 0 else 0))   # thigh swings with the stride at the hip
            B(1, ly0 + 1 + st)                          # shin sweeps fore and aft, one bend
            # knee bridge: at full stride the shin would detach from the thigh, so fill the
            # joint column between them (side facings read as dashes without it)
            ya, yb = sorted((ly0 + 1, ly0 + 1 + st))
            kx = X(2)
            c.body("rect", (kx, ya, kx, yb + 1), sh)
            c.mark("rect", (kx, ya, kx, yb + 1), M[5] if k == 0 else M[4])
    c.body("poly", [(10, 2 + ly), (14, 7 + ly), (14, 14 + ly), (10, 17), (9, 17), (5, 14 + ly), (5, 7 + ly), (9, 2 + ly)], 4)
    c.body("poly", [(10, 6 + ly), (12, 9 + ly), (12, 12 + ly), (10, 14 + ly), (9, 14 + ly), (7, 12 + ly), (7, 9 + ly), (9, 6 + ly)], 3, flat=True)
    c.lights.append((c._shape("ellipse", (8, 8 + ly, 11, 11 + ly), ), ramp_for("red", f), True))
    c.mark("points", [(9, 3 + ly), (8, 4 + ly), (6, 8 + ly)], M[7])   # bright top-left rim
    fl = [1, 2, 3, 2, 1, 2][f % 6]
    c.light("rect", (9, 18, 10, 17 + fl), "orange", False)  # exhaust flicker
    return c


def runner(f=0):
    c = Canvas(16, 20)
    # banking cycle: the left wing lifts while the right one dips, then they swap
    lf = [0, 2, 4, 4, 2, 0][f % 6]                       # 4px swing: the bank reads at 1x
    rf = [4, 2, 0, 0, 2, 4][f % 6]
    left = [(7, 0), (5, 7), (0 + lf // 4, 13 - lf), (3, 15 - lf), (6, 12)]          # the lifting wing also tucks in 1px
    right = [(c.mx(x), y) for x, y in [(7, 0), (5, 7), (0 + rf // 4, 13 - rf), (3, 15 - rf), (6, 12)]]
    c.body("poly", left + list(reversed(right)), 4)
    roll = (lf - rf) // 4                                # the spine rolls a pixel toward the lifting wing
    c.body("poly", [(7 + roll, 3), (8 + roll, 3), (9 + roll, 11), (6 + roll, 11)], 5)
    # wing lights chase with the bank: the lifting wing's strip runs hot, the other dims
    hotl = f % 6 in (1, 2, 3)
    c.lights.append((c._shape("line", [(4, 9), (1, 13 - lf // 2)]), PALETTE["green"] if hotl else M[2:5], False))      # off = unlit steel: a real blink
    c.lights.append((c._shape("line", [(11, 9), (14, 13 - rf // 2)]), M[2:5] if hotl else PALETTE["green"], False))
    c.light("rect", (7, 12, 8, 15), "green")
    c.light("rect", (7, 5, 8, 6), "green")
    return c


def runner_flame(f):
    return [2, 3, 1, 3][f]


def tank(f=0):
    c = Canvas(28)
    c.body("rect", (0, 2, 2, 25), 2)                    # side treads, fully exposed
    c.body("rect", (25, 2, 27, 25), 2)
    for y in range(2 + f, 26, 8):
        c.mark("line", [(0, y), (2, y)], M[5])          # tread links scroll 1px per frame (8-frame loop)
        c.mark("line", [(25, y), (27, y)], M[5])
    c.body("rect", (3, 1, 24, 26), 3)
    c.body("rect", (5, 4, 22, 23), 4)
    c.body("rect", (9, 8, 18, 19), 3)
    op = [0, 1, 2, 2, 2, 1, 0, 0][f % 8]               # corner plates slide 2px open and shut
    for i in range(4):
        x = (3 - op) if i % 2 == 0 else (19 + op)
        y = (1 - op) if i < 2 else (21 + op)
        c.body("rect", (x, y, x + 5, y + 5), 5)
    sides = [(12, 1, 15, 3), (22, 12, 24, 15), (12, 24, 15, 26), (3, 12, 5, 15)]
    for i, r in enumerate(sides):                       # lights chase clockwise
        c.lights.append((c._shape("rect", r), PALETTE["blue"] if i == f // 2 else PALETTE["blue"][:-2], i == f // 2))
    c.mark("line", [(10, 10), (17, 10)], PALETTE["blue"][1])   # core glow spills onto the socket rim
    c.mark("line", [(10, 10), (10, 17)], PALETTE["blue"][1])
    ci = 1 - op                                         # the core iris opens with the plates: 4px -> 6px -> 8px
    c.lights.append((c._shape("rect", (11 + ci, 11 + ci, 16 - ci, 16 - ci)), ramp_for("blue", f), True))
    c.mark("line", [(5, 4), (21, 4)], M[6])             # lit upper and left bevel
    c.mark("line", [(5, 5), (5, 22)], M[6])
    c.mark("line", [(6, 23), (22, 23)], M[2])           # deep lower and right bevel
    c.mark("line", [(22, 5), (22, 22)], M[2])
    # a 2x2 spark runs along the lit top bevel and down the left one: light catching an
    # edge, never a diagonal hairline across the plate (which read as a scratch)
    path = [(7, 4), (10, 4), (13, 4), (16, 4), (19, 4), (5, 7), (5, 12), (5, 17)]
    sx, sy = path[f % 8]
    c.mark("rect", (sx, sy, sx + 1, sy + 1), PALETTE["blue"][4])   # ice-blue spark: white is reserved
    return c

def gunner(f=0):
    c = Canvas(20)
    dip = 1 if f == 4 else 0                            # the hull squashes down 1px as it fires
    pts = [(10 + 9 * math.cos(math.radians(a)), 11 + dip + 9 * math.sin(math.radians(a))) for a in range(-90, 270, 72)]
    c.body("poly", pts, 4)
    recoil = f >= 4                                     # frames 4-5: the kick after a shot
    c.body("rect", (9, 2 if recoil else 0, 10, 9 if recoil else 8), 5)   # barrel slides back 2px
    c.body("ellipse", (5, 6, 14, 15), 3)
    c.lights.append((c._shape("ellipse", (7, 8, 12, 13)), ramp_for("gold", f), True))
    if recoil:
        if f == 4:
            c.light("rect", (8, 0, 11, 1), "orange", True)  # muzzle flash: pale orange, white is reserved
    else:
        charge = [1, 3, 5, 7][f]                        # barrel charges up (same hue every frame)
        c.light("rect", (9, 8 - charge, 10, 8), "gold", True)
    c.light("points", [(3, 15 + dip), (16, 15 + dip)], "gold" if f < 4 else "orange")   # side pods flare on recoil
    c.mark("line", [(4, 17 + dip), (15, 17 + dip)], PALETTE["red"][2])   # hostile red keel: never reads as a friendly turret
    return c


def mite(f=0):
    c = Canvas(14)
    for s in (-1, 1):
        for k, y in enumerate((5, 9)):
            # two thick legs per side, the pairs stepping in turn: a compact scuttler,
            # not a splat of hairline legs
            phase = (k + (0 if s < 0 else 1)) % 2
            dy = [0, -1, -2, -1, 0, 1, 2, 1][(f + 4 * phase) % 8]   # 2px leg stride: the scuttle reads at 1x
            x0, x1 = 7 + s * 2, 7 + s * 6
            c.body("line", [(x0, y), (x1, y + dy + (k * 2 - 1))], 4)
            c.body("line", [(x0, y + 1), (x1, y + 1 + dy + (k * 2 - 1))], 4)
    sq = [0, 0, 1, 1, 0, 0, 1, 1][f % 8]               # body squashes (4px wider, 3px flatter) as the legs push; one pose family, no pops
    c.body("ellipse", (4 - sq, 2 + sq * 3 // 2, 9 + sq, 12 - sq * 3 // 2 + (sq > 1)), 5)
    c.body("ellipse", (5, 0, 8, 4), 6)
    c.lights.append((c._shape("rect", (6, 1, 7, 2)), ramp_for("orange", f), True))
    c.light("points", [(6, 7), (7, 8), (6, 9)], "orange", False)
    c.mark("points", [(5, 4), (5, 5), (6, 0)], M[7])     # bright top-left rim
    return c


def overlord(f=0):
    c = Canvas(52)
    cx = cy = 25.5
    for i in range(8):
        a = math.radians(i * 45 - 90)
        b1 = math.radians(i * 45 - 90 - 12)
        b2 = math.radians(i * 45 - 90 + 12)
        c.body("poly", [(cx + 17 * math.cos(b1), cy + 17 * math.sin(b1)), (cx + 25 * math.cos(a), cy + 25 * math.sin(a)), (cx + 17 * math.cos(b2), cy + 17 * math.sin(b2))], 3)
    oct_ = [(cx + 20 * math.cos(math.radians(i * 45 - 67.5)), cy + 20 * math.sin(math.radians(i * 45 - 67.5))) for i in range(8)]
    c.body("poly", oct_, 4)
    c.body("ellipse", (12, 12, 39, 39), 3)
    c.body("ellipse", (16, 16, 35, 35), 5)
    c.lights.append((c._shape("ellipse", (19, 19, 32, 32)), ramp_for("red", f), True))
    for i in range(8):                                  # chase lights around the ring
        a = math.radians(i * 45 - 90)
        x, y = cx + 15 * math.cos(a), cy + 15 * math.sin(a)
        hot = (i % 4) == f
        c.light("rect", (round(x) - 1, round(y) - 1, round(x), round(y)), "red" if hot else "orange", hot)
    c.mark("points", [(int(cx + 22 * math.cos(math.radians(i * 45 - 67.5))), int(cy + 22 * math.sin(math.radians(i * 45 - 67.5)))) for i in range(8)], M[6])
    return c


def splitter(f=0):
    c = Canvas(24)
    cx, cy = 12, 12
    # the three pods orbit 15 degrees per frame: 8 frames make a seamless 120-degree turn,
    # and each pod breathes in and out on its own phase
    # (pods now sway a few degrees and breathe 1px instead of orbiting: rounding made the orbit jump)
    sway = [0, 4, 8, 4, 0, -4, -8, -4][f % 8]
    # the whole cluster squashes wide then stretches tall (2px each way), so the cycle
    # reads at 1x instead of near-identical frames
    st = [0, 1, 1, 0, 0, -1, -1, 0][f % 8]
    rx, ry = 5.5 + st, 5.5 - st
    pods = [(round(cx + rx * math.cos(math.radians(-90 + 120 * i + sway))),
             round(cy + ry * math.sin(math.radians(-90 + 120 * i + sway)))) for i in range(3)]
    c.body("ellipse", (cx - 4, cy - 4, cx + 4, cy + 4), 3)
    for i, (x, y) in enumerate(pods):
        c.body("ellipse", (x - 5, y - 5, x + 5, y + 5), 5)
        c.body("ellipse", (x - 3, y - 3, x + 3, y + 3), 4)
        c.mark("points", [(x - 3, y - 3), (x - 2, y - 4), (x - 4, y - 2), (x - 3, y - 2), (x - 2, y - 3)], M[7])   # hard top-left specular cluster
        c.mark("points", [(x - 3, y - 3)], PALETTE["white"][0])   # one near-white hot pixel per pod
        # (the 3 loose dark shadow pixels per pod were removed: they read as dirt specks)
        hot = i == (f * 3 // 8) % 3                     # pods pulse in sequence
        c.lights.append((c._shape("rect", (x - 1, y, x + 1, y)), PALETTE["red"] if hot else PALETTE["red"][:-2], True))   # slit eye, not a medkit cross
    c.light("rect", (11, 11, 12, 12), "red")            # hostile red cores: steel+cyan is the tower's
    return c

def bomber(f=0):
    c = Canvas(18, 20)
    flex = [0, 2, 3, 4, 3, 2][f % 6]                     # wings beat deeply as it dives
    poly_sym(c, [(8, 0), (5, 8), (0, 13 - flex), (2, 16 - flex), (6, 14)], 4)
    c.body("ellipse", (5, 7, 12, 14), 3)
    # the core keeps its shape every frame and pulses in value only
    c.lights.append((c._shape("ellipse", (6, 8, 11, 13)), ramp_for("red", f), True))
    c.light("rect", (6, 15, 11, 15), "gold", False)
    c.mark("line", [(6, 7), (11, 7)], M[2])             # dark hazard band over the core: a bomb, not a gunner
    sy = [1, 2, 3, 5, 6, 7][f % 6]                       # fuse spark runs down the spine
    c.light("rect", (8, sy, 9, sy + 1), "gold")
    return c


def phaser(f=0):
    c = Canvas(20)
    for ang in (45 + f * 11.25, 135 + f * 11.25, 225 + f * 11.25, 315 + f * 11.25):   # arms spin: 8 in-betweens per quarter turn
        a = math.radians(ang)
        b = math.radians(ang + 25)
        d = math.radians(ang - 25)
        c.body("poly", [(10 + 4 * math.cos(d), 10 + 4 * math.sin(d)), (10 + 10 * math.cos(a), 10 + 10 * math.sin(a)), (10 + 4 * math.cos(b), 10 + 4 * math.sin(b))], 4)
        c.light("points", [(round(10 + 8 * math.cos(a)), round(10 + 8 * math.sin(a)))], "violet")
    c.body("poly", [(10, 0), (13, 6), (7, 6)], 5)
    c.body("ellipse", (5, 5, 14, 14), 3)
    # the crystal core turns: diamond, wide, square, tall
    shapes = [[(10, 6), (13, 10), (10, 13), (7, 10)], [(9, 7), (13, 9), (11, 13), (7, 11)],
              [(8, 7), (12, 7), (12, 12), (8, 12)], [(11, 7), (13, 11), (9, 13), (7, 9)]]
    c.light("poly", shapes[0], "violet")                 # one core shape: the arms carry the spin
    return c


def juggernaut(f=0):
    c = Canvas(52)
    c.body("rect", (2, 12, 11, 50), 2)
    c.body("rect", (40, 12, 49, 50), 2)
    for y in range(14 + f, 50, 4):                      # treads scroll
        c.mark("line", [(3, y), (10, y)], M[5])         # bright links so the treads read
        c.mark("line", [(41, y), (48, y)], M[5])
    poly_sym(c, [(25, 1), (12, 16), (12, 48)], 4)
    c.body("poly", [(25, 4), (37, 16), (25, 22), (14, 16)], 5)
    c.body("rect", (17, 26, 34, 44), 3)
    c.lights.append((c._shape("ellipse", (21, 30, 30, 39)), ramp_for("orange", f), True))
    c.light("rect", (15, 28, 15, 42), "orange", False)
    c.light("rect", (36, 28, 36, 42), "orange", False)
    c.light("poly", [(25, 2), (27, 7), (23, 7)], "gold")
    # panel lines: seams down the hull and across the wedge give the big planes some scale
    c.mark("line", [(20, 23), (13, 30)], M[2])
    c.mark("line", [(31, 23), (38, 30)], M[2])
    c.mark("line", [(14, 46), (37, 46)], M[2])
    c.mark("points", [(16, 20), (35, 20), (16, 44), (35, 44)], M[6])   # rivets
    flare = [1, 2, 3, 2][f]                             # exhaust vents flare
    c.light("rect", (19, 46, 22, 46 + flare), "orange")
    c.light("rect", (29, 46, 32, 46 + flare), "orange")
    return c


def warden(f=0):
    c = Canvas(52)
    cx = cy = 25.5
    hexp = [(cx + 24 * math.cos(math.radians(60 * i - 90)), cy + 24 * math.sin(math.radians(60 * i - 90))) for i in range(6)]
    c.body("poly", hexp, 3)
    for i in range(6):
        a0, a1 = math.radians(60 * i - 90 + 5), math.radians(60 * i - 30 - 5)
        p = [(cx + 10 * math.cos(a0), cy + 10 * math.sin(a0)), (cx + 21 * math.cos(a0), cy + 21 * math.sin(a0)),
             (cx + 21 * math.cos(a1), cy + 21 * math.sin(a1)), (cx + 10 * math.cos(a1), cy + 10 * math.sin(a1))]
        c.body("poly", p, 4 + i % 2)
    for i, (x, y) in enumerate(hexp):
        c.body("ellipse", (x - 3, y - 3, x + 3, y + 3), 5)
        hot = i % 4 == f or (i + 2) % 4 == f            # emitters cycle in opposite pairs
        c.lights.append((c._shape("rect", (round(x) - 1, round(y) - 1, round(x), round(y))), PALETTE["blue"] if hot else PALETTE["blue"][:-2], hot))
    c.body("ellipse", (15, 15, 36, 36), 2)
    c.lights.append((c._shape("ellipse", (18, 18, 33, 33)), ramp_for("blue", f), True))
    return c


def tower_base():
    c = Canvas(64)
    cx = cy = 31.5
    hexp = [(cx + 31 * math.cos(math.radians(60 * i - 90)), cy + 31 * math.sin(math.radians(60 * i - 90))) for i in range(6)]
    c.body("poly", hexp, 2)
    hex2 = [(cx + 26 * math.cos(math.radians(60 * i - 90)), cy + 26 * math.sin(math.radians(60 * i - 90))) for i in range(6)]
    c.body("poly", hex2, 3)
    for i in range(6):                               # armour panels
        a0, a1 = math.radians(60 * i - 90 + 7), math.radians(60 * i - 30 - 7)
        p = [(cx + 16 * math.cos(a0), cy + 16 * math.sin(a0)), (cx + 25 * math.cos(a0), cy + 25 * math.sin(a0)),
             (cx + 25 * math.cos(a1), cy + 25 * math.sin(a1)), (cx + 16 * math.cos(a1), cy + 16 * math.sin(a1))]
        c.body("poly", p, 5)
    for i in range(6):                               # conduit lights between panels
        a = math.radians(60 * i - 60)
        x, y = cx + 21 * math.cos(a), cy + 21 * math.sin(a)
        c.light("rect", (round(x) - 1, round(y) - 1, round(x), round(y)), "cyan")
    for (x, y) in hexp:
        c.mark("points", [(round(x + (cx - x) * 0.12), round(y + (cy - y) * 0.12))], M[6])
    c.body("ellipse", (15, 15, 48, 48), 1, flat=True)   # recessed turret socket
    c.body("ellipse", (19, 19, 44, 44), 2, flat=True)
    return c


def core():
    c = Canvas(28)
    c.body("poly", [(14, 1), (26, 14), (14, 26), (1, 14)], 3)
    c.light("poly", [(14, 4), (23, 14), (14, 23), (4, 14)], "cyan")
    c.light("rect", (13, 9, 14, 18), "white", False)
    c.light("rect", (9, 13, 18, 14), "white", False)
    return c


def turret():
    c = Canvas(44)
    c.body("rect", (12, 2, 17, 26), 4)               # twin barrels
    c.body("rect", (26, 2, 31, 26), 4)
    c.body("rect", (11, 0, 18, 3), 5)                # muzzle brakes
    c.body("rect", (25, 0, 32, 3), 5)
    c.light("rect", (14, 5, 15, 22), "cyan", False)
    c.light("rect", (28, 5, 29, 22), "cyan", False)
    poly_sym(c, [(15, 18), (6, 26), (6, 36), (14, 42)], 4)  # turret body
    c.body("ellipse", (12, 22, 31, 41), 3)
    c.body("ellipse", (16, 26, 27, 37), 5)
    c.light("ellipse", (19, 29, 24, 34), "cyan")
    c.light("points", [(8, 31), (35, 31)], "cyan")
    c.mark("line", [(10, 39), (14, 41)], M[2])
    c.mark("line", [(33, 39), (29, 41)], M[2])
    return c


def plate():
    c = Canvas(14, 8)
    c.body("poly", [(1, 0), (12, 0), (13, 3), (11, 7), (2, 7), (0, 3)], 4)
    c.light("rect", (5, 2, 8, 3), "cyan")
    return c


def coin():
    c = Canvas(9)
    c.body("ellipse", (0, 0, 8, 8), 3)
    c.light("ellipse", (1, 1, 7, 7), "gold")
    c.mark("rect", (4, 2, 4, 6), PALETTE["gold"][1])
    return c


def bolt():
    c = Canvas(6, 12)
    c.light("poly", [(2, 0), (3, 0), (5, 6), (3, 11), (2, 11), (0, 6)], "cyan")
    return c


def cache():
    c = Canvas(16)
    c.body("rect", (1, 2, 14, 14), 4)
    c.body("rect", (3, 4, 12, 12), 3)
    c.light("rect", (1, 7, 14, 8), "gold", False)
    c.light("rect", (7, 4, 8, 12), "gold")
    c.mark("points", [(2, 3), (13, 3), (2, 13), (13, 13)], M[7])
    return c


SPRITES = {
    "grunt": grunt, "runner": runner, "tank": tank, "gunner": gunner, "mite": mite,
    "boss": overlord, "splitter": splitter, "bomber": bomber, "phaser": phaser,
    "juggernaut": juggernaut, "warden": warden,
    "base": tower_base, "core": core, "turret": turret, "plate": plate,
    "coin": coin, "bolt": bolt, "cache": cache,
}
# sprites that get a second idle frame (accent lights pulse a ramp step)
FRAMES = 4
FRAMES_OF = {"grunt": 6, "runner": 6, "bomber": 6,   # lead units get longer cycles
             "splitter": 8, "phaser": 8,               # spinners get in-between frames
             "tank": 8, "mite": 8,                     # heavy treads and legs too
             "gunner": 6}                              # charge 0-3, recoil + muzzle flash 4-5

# Hand-placed pixel fixes, applied to every frame after rendering. Each entry replaces a
# row with a hand-cleaned version (same legend as the debug dump: digits are metal ramp
# steps, letters are accent ramps, '.' keeps the original pixel transparent).
HAND = {}
LEGEND = {}


def _legend():
    if LEGEND:
        return LEGEND
    for i, c in enumerate(PALETTE["metal"]):
        LEGEND[str(i)] = c
    for name, ch in [("red", "abcde"), ("orange", "fghij"), ("gold", "klmno"), ("green", "pqrst"),
                     ("cyan", "uvwxy"), ("violet", "ABCDE"), ("blue", "FGHIJ"), ("magenta", "KLMNO")]:
        for i, c in enumerate(PALETTE[name]):
            LEGEND[ch[i]] = c
    LEGEND["W"] = PALETTE["white"][0]
    return LEGEND


def hand_fix(name, img):
    fixes = HAND.get(name)
    if not fixes:
        return img
    px = img.load()
    for y, row in fixes.items():
        for x, ch in enumerate(row):
            if ch == ".":
                continue
            px[x + 1, y + 1] = _legend()[ch] + (255,)   # +1: rendered sprites carry a 1px pad
    return img
ANIMATED = {"grunt", "runner", "tank", "gunner", "mite", "boss", "splitter", "bomber", "phaser", "juggernaut", "warden"}


def dim_frame(c):
    """Frame B: accents drop one ramp step (a 2-frame idle pulse)."""
    for i, (m, ramp, glow) in enumerate(c.lights):
        if len(ramp) > 2:
            c.lights[i] = (m, ramp[:-1], glow)
    return c


# ---------------------------------------------------------------- floor

def floor():
    """Quiet hex-plate floor for the 420x336 arena buffer: low contrast so actors pop."""
    W, H = 420, 336
    img = Image.new("RGBA", (W, H), M[0] + (255,))
    px = img.load()
    R = 16                      # hex radius (pointy-top), in buffer pixels
    hw = math.sqrt(3) * R
    rows = int(H / (1.5 * R)) + 3
    cols = int(W / hw) + 3
    import random
    rnd = random.Random(7)
    centres = []
    for r in range(-1, rows):
        for q in range(-1, cols):
            x = q * hw + (r % 2) * hw / 2
            y = r * 1.5 * R
            centres.append((x, y, rnd.random()))
    # assign every pixel to its nearest hex centre (Voronoi == hex grid)
    near = {}
    for y in range(H):
        for x in range(W):
            best, bd, b2 = None, 1e9, 1e9
            cyi = int(y / (1.5 * R)) + 1
            for (cx, cy, v) in centres:
                if abs(cy - y) > 2 * R or abs(cx - x) > 2 * R:
                    continue
                d = (cx - x) ** 2 + (cy - y) ** 2
                if d < bd:
                    b2, bd, best = bd, d, (cx, cy, v)
                elif d < b2:
                    b2 = d
            edge = math.sqrt(b2) - math.sqrt(bd)
            cx, cy, v = best
            if edge < 1.2:
                col = M[0]                       # seam
            elif edge < 2.2:
                # bevel: lit on the top-left side of each plate
                col = M[1] if (x - cx) + (y - cy) < 0 else M[0]   # bevel one step quieter
            else:
                col = M[1]                       # plates one step below every actor's hull
            px[x, y] = col + (255,)
    # sparse circuit marks in dim cyan so the floor has texture, not noise
    cdim = PALETTE["cyan"][0]
    for (cx, cy, v) in centres:
        if False and v > 0.93 and 0 <= cx < W and 0 <= cy < H:   # (circuit dashes read as stray specks)
            for k in range(-3, 4):
                xx, yy = int(cx + k), int(cy)
                if 0 <= xx < W and 0 <= yy < H:
                    px[xx, yy] = cdim + (255,)
    # depth: the outermost ring of plates steps down one palette value as whole plates,
    # a clean stepped vignette with no dither grain behind the units
    for y in range(H):
        for x in range(W):
            if px[x, y][:3] != M[1]:
                continue
            best, bd = None, 1e9
            for (cx, cy, v) in centres:
                if abs(cy - y) > 2 * R or abs(cx - x) > 2 * R:
                    continue
                dd = (cx - x) ** 2 + (cy - y) ** 2
                if dd < bd:
                    bd, best = dd, (cx, cy)
            cx, cy = best
            if min(cx, cy, W - 1 - cx, H - 1 - cy) < 8:
                px[x, y] = M[0] + (255,)
    return img


def explosion(size, seed):
    """Six-frame explosion: flash -> fireball -> breakup -> smoke -> fade."""
    import random
    rnd = random.Random(seed)
    frames = []
    cx = cy = (size - 1) / 2
    # one dominant puff near the centre plus three half-size satellites: a shaped fireball, not a lumpy blob
    blobs = [(rnd.uniform(-0.05, 0.05) * size, rnd.uniform(-0.05, 0.05) * size, 0.36 * size)]
    blobs += [(0.24 * size, -0.18 * size, 0.16 * size), (0.30 * size, 0.06 * size, 0.12 * size)]   # two satellites off one side: a clear dominant shape
    W = PALETTE["white"][0]
    G, O, R, Mt = PALETTE["gold"], PALETTE["orange"], PALETTE["red"], PALETTE["metal"]
    for f in range(6):
        img = Image.new("RGBA", (size, size), (0, 0, 0, 0))
        px = img.load()
        for y in range(size):
            for x in range(size):
                d = math.hypot(x - cx, y - cy) / (size / 2)
                # union of blobs that drift outward as the frame advances
                bd = 9
                for (bx, by, br) in blobs:
                    grow = [0.7, 0.95, 1.05, 1.0, 0.8, 0.6][f]
                    ex = cx + bx * (1 + f * 0.15)
                    ey = cy + by * (1 + f * 0.15) - f * size * 0.03
                    ang = math.atan2(y - ey, x - ex)
                    lobe = 1 + 0.18 * math.sin(ang * 5 + br) + 0.08 * math.sin(ang * 9 + f)   # irregular, lobed edge
                    bd = min(bd, math.hypot(x - ex, y - ey) / (br * grow * lobe))
                col = None
                if f == 0:
                    if d < 0.18:
                        col = W
                    elif d < 0.34:
                        col = G[4]
                    elif d < 0.46:
                        col = O[3]
                elif f == 1:
                    # a real value ramp: white heart, pale gold, orange body, red-orange rim,
                    # so overlapping blasts keep their edges
                    if bd < 0.22:
                        col = W
                    elif bd < 0.5:
                        col = G[4]
                    elif bd < 0.75:
                        col = O[3]
                    elif bd < 1.0:
                        col = R[3]                    # (no ring yet: the shockwave is the next beat)
                elif f == 2:
                    # the fireball opens into a hot ring around a still-bright core, with a
                    # thin shockwave racing ahead of it: a shape with falloff, not a stain
                    if bd < 0.22:
                        col = W
                    elif bd < 0.45:
                        col = G[4]
                    elif bd < 0.68:
                        col = O[3]
                    elif bd < 0.82:
                        col = R[3]
                    elif abs(d - 0.92) < 0.08 and math.sin(math.atan2(y - cy, x - cx) * 6) > -0.4:
                        col = G[3]                    # broken shockwave arcs, clear of the fireball
                elif f == 3:
                    # breakup: sparse dark-red embers on a 2px lattice, no solid fill
                    # a few large ember clusters (4px cells) that cool outward: no confetti
                    hsh = ((x // 4) * 73856093 ^ (y // 4) * 19349663) % 5
                    lx, lyy = x % 4, y % 4
                    if lx == 3 or lyy == 3 or (lx == 0 and lyy == 0):
                        col = None                    # 3x3 rounded clusters with a gap between
                    elif True:
                        # decide per cluster (from its centre) so no cluster is clipped to a lone pixel
                        dc = math.hypot((x // 4) * 4 + 1 - cx, (y // 4) * 4 + 1 - cy) / (size / 2)
                        if not ((dc < 0.35 and hsh < 3) or (dc < 0.7 and hsh < 2)):
                            continue
                        hot = dc < 0.35               # embers centred on the blast, not on the drifting puffs
                        if lx + lyy >= 3:
                            col = R[2]                # shaded bottom-right of each ember
                        elif lx + lyy == 1 and hot:
                            col = G[4]                # hot embers keep a yellow top-left core
                        else:
                            col = O[3] if hot else O[2]
                elif f == 4:
                    if bd < 0.3 and rnd.random() < 0.5:
                        col = O[2]
                    elif bd < 0.85:
                        col = Mt[3]
                    elif bd < 1.0:
                        col = Mt[2]
                else:
                    if bd < 0.9 and (x + y) % 2 == 0:
                        col = Mt[2]
                if col:
                    px[x, y] = col + (255,)
        frames.append(img)
    return frames


def main():
    os.makedirs(OUT, exist_ok=True)
    sheet_items = []
    # engine flames drawn per frame below the sprite's exhaust (x0, x1, y), length cycles
    flames = {"runner": ((7, 8, 16), [2, 3, 4, 3, 1, 2]), "bomber": ((7, 10, 16), [1, 3, 2, 4, 3, 2])}
    for name, fn in SPRITES.items():
        lift = 1 if name in ANIMATED else 0
        if name in ("base", "turret", "core"):
            lift = 1                                     # the tower is the focal point: one step brighter than the floor-level grey
        if name == "bomber":
            lift = 2                                     # bombers pushed to bright yellow-gold: apart from gunner orange
        if name in ("gunner", "runner", "phaser"):
            lift = 3 if name == "runner" else 2   # the smallest grey hull gets one more step                                     # small grey hulls one step brighter on the dark floor
        if name not in ANIMATED:
            img, emi = fn().render(lift)
            img.save(os.path.join(OUT, name + ".png"))
            emi.save(os.path.join(OUT, name + "_e.png"))
            sheet_items.append(img)
            continue
        for f in range(FRAMES_OF.get(name, FRAMES)):
            c = fn(f)
            if name in flames:
                (x0, x1, y0), lens = flames[name]
                c.light("rect", (x0, y0, x1, y0 + lens[f] - 1), "orange" if f % 2 else "gold")
            img, emi = c.render(lift)
            img = tint_hull(name, hand_fix(name, img))
            img.save(os.path.join(OUT, "%s_f%d.png" % (name, f)))
            emi.save(os.path.join(OUT, "%s_f%de.png" % (name, f)))
            if name in FACED:
                for q in (1, 2, 3):                          # pre-shaded facings: light stays top-left
                    c2 = fn(f, side_view=True) if name == "grunt" and q in (1, 3) else fn(f)
                    if name in flames:
                        (x0, x1, y0), lens = flames[name]
                        c2.light("rect", (x0, y0, x1, y0 + lens[f] - 1), "orange" if f % 2 else "gold")
                    ri, re = rotate_canvas(c2, q).render(lift)
                    tint_hull(name, ri).save(os.path.join(OUT, "%s_f%d_r%d.png" % (name, f, q)))
                    re.save(os.path.join(OUT, "%s_f%d_r%de.png" % (name, f, q)))
            if f == 0:
                img.save(os.path.join(OUT, name + ".png"))
                sheet_items.append(img)
    floor().save(os.path.join(OUT, "floor.png"))
    for tag, size, seed in (("s", 18, 3), ("l", 32, 5)):   # ~1.5x the unit footprint
        for i, fr in enumerate(explosion(size, seed)):
            fr.save(os.path.join(OUT, "boom_%s_%d.png" % (tag, i)))
    if "--sheet" in sys.argv:
        scale = 4
        wsum = sum(i.width * scale + 8 for i in sheet_items)
        hmax = max(i.height for i in sheet_items) * scale
        sheet = Image.new("RGBA", (wsum, hmax + 8), M[1] + (255,))
        x = 4
        for i in sheet_items:
            sheet.paste(i.resize((i.width * scale, i.height * scale), Image.NEAREST), (x, 4), i.resize((i.width * scale, i.height * scale), Image.NEAREST))
            x += i.width * scale + 8
        sheet.save(os.path.join(ROOT, "build", "sprite-sheet.png"))
        sheet.save("/tmp/claude-0/-home-user/efb14e0d-def6-594a-bafa-87e958f2959a/scratchpad/sheet.png")


if __name__ == "__main__":
    main()
