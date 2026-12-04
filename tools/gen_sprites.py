import math, sys
from PIL import Image, ImageDraw, ImageFilter

N = 64
OUT = (8, 8, 12, 255)
G = [(20, 21, 26), (36, 38, 45), (56, 59, 68), (84, 88, 99), (126, 131, 143)]  # gunmetal ramp

class Spr:
    def __init__(s):
        s.layers = []  # (mask, shade)
        s.acc = []     # (mask, color, glow)
    def mask(s):
        return Image.new('L', (N, N), 0)
    def poly(s, pts, shade=2):
        m = s.mask(); ImageDraw.Draw(m).polygon(pts, fill=255); s.layers.append((m, shade)); return m
    def ellipse(s, box, shade=2):
        m = s.mask(); ImageDraw.Draw(m).ellipse(box, fill=255); s.layers.append((m, shade)); return m
    def rect(s, box, shade=2):
        m = s.mask(); ImageDraw.Draw(m).rectangle(box, fill=255); s.layers.append((m, shade)); return m
    def light(s, kind, box_or_pts, col, glow=True):
        m = s.mask(); d = ImageDraw.Draw(m)
        if kind == 'e': d.ellipse(box_or_pts, fill=255)
        elif kind == 'r': d.rectangle(box_or_pts, fill=255)
        elif kind == 'p': d.polygon(box_or_pts, fill=255)
        elif kind == 'l': d.line(box_or_pts, fill=255, width=1)
        s.acc.append((m, col, glow))
    def rivets(s, pts):
        for (x, y) in pts:
            m = s.mask(); ImageDraw.Draw(m).point((x, y), fill=255); s.layers.append((m, 4))
    def seam(s, pts):
        m = s.mask(); ImageDraw.Draw(m).line(pts, fill=255, width=1); s.layers.append((m, -1))

    def render(s):
        img = Image.new('RGBA', (N, N), (0, 0, 0, 0))
        px = img.load()
        solid = [[False]*N for _ in range(N)]
        for m, shade in s.layers:
            mp = m.load()
            for y in range(N):
                for x in range(N):
                    if mp[x, y] < 128: continue
                    if shade == -1:
                        if solid[y][x]: px[x, y] = OUT
                        continue
                    inside = lambda xx, yy: 0 <= xx < N and 0 <= yy < N and mp[xx, yy] >= 128
                    sh = shade
                    if not inside(x, y-1) or not inside(x-1, y): sh += 1
                    if not inside(x, y+1) or not inside(x+1, y): sh -= 1
                    if not inside(x, y-2) and inside(x, y-1): sh += 0
                    sh = max(0, min(4, sh))
                    # subtle dither for large flat areas
                    px[x, y] = G[sh] + (255,)
                    solid[y][x] = True
        # accents with glow halo
        halo = Image.new('RGBA', (N, N), (0, 0, 0, 0))
        for m, col, glow in s.acc:
            mp = m.load()
            for y in range(N):
                for x in range(N):
                    if mp[x, y] >= 128:
                        # bright centre pixels go hot white
                        d = 0
                        while d < 6 and all(0<=x+dx<N and 0<=y+dy<N and mp[x+dx, y+dy] >= 128 for dx, dy in ((d+1,0),(-d-1,0),(0,d+1),(0,-d-1))):
                            d += 1
                        if d == 0:
                            c = tuple(int(v*0.62) for v in col)
                        elif d == 1:
                            c = col
                        elif d == 2:
                            c = tuple(min(255, int(v*0.7+255*0.3)) for v in col)
                        else:
                            c = tuple(min(255, int(v*0.35+255*0.65)) for v in col)
                        px[x, y] = c + (255,)
                        solid[y][x] = True
            if glow:
                g = Image.new('RGBA', (N, N), col + (0,))
                g.putalpha(m.filter(ImageFilter.GaussianBlur(2.2)).point(lambda v: int(min(255, v*1.1))))
                halo = Image.alpha_composite(halo, g)
        # outline
        out = img.copy(); op = out.load()
        for y in range(N):
            for x in range(N):
                if solid[y][x]: continue
                if any(0<=x+dx<N and 0<=y+dy<N and solid[y+dy][x+dx] for dx,dy in ((1,0),(-1,0),(0,1),(0,-1))):
                    op[x, y] = OUT
        # halo under everything for glow spill outside the hull
        base = Image.new('RGBA', (N, N), (0, 0, 0, 0))
        base = Image.alpha_composite(base, halo)
        base = Image.alpha_composite(base, out)
        return base.resize((256, 256), Image.NEAREST)

def splitter():
    s = Spr(); A = (255, 170, 64)
    c = 32
    pods = [(c, 16), (c-14, 41), (c+14, 41)]
    s.poly([(c, 22), (c+9, 36), (c-9, 36)], 1)
    for (x, y) in pods:
        s.ellipse((x-12, y-12, x+12, y+12), 2)
        s.ellipse((x-7, y-7, x+7, y+7), 1)
        s.light('e', (x-3, y-3, x+3, y+3), A)
        s.light('r', (x-1, y-11, x+1, y-9), A, False)
    s.seam([(c, 28), (c, 34)]); s.seam([(c-6, 34), (c-10, 37)]); s.seam([(c+6, 34), (c+10, 37)])
    s.ellipse((c-5, 28, c+5, 38), 3)
    s.light('e', (c-2, 31, c+2, 35), A)
    for (x, y) in pods:
        s.light('l', [(x-9, y+4), (x-6, y+8)], A, False)
        s.light('l', [(x+9, y+4), (x+6, y+8)], A, False)
        s.rivets([(x-8, y-4), (x+8, y-4)])
    return s

def bomber():
    s = Spr(); A = (255, 90, 50)
    s.poly([(32, 4), (46, 34), (40, 52), (24, 52), (18, 34)], 2)
    s.poly([(18, 34), (6, 46), (8, 52), (24, 46)], 1)
    s.poly([(46, 34), (58, 46), (56, 52), (40, 46)], 1)
    s.poly([(32, 10), (38, 26), (26, 26)], 3)
    s.ellipse((23, 26, 41, 44), 1)
    s.light('e', (26, 29, 38, 41), A)
    for i, y in enumerate(range(47, 53, 3)):
        s.light('r', (25, y, 39, y+1), A if i % 2 == 0 else (255, 200, 60), False)
    s.light('r', (7, 49, 9, 51), A); s.light('r', (55, 49, 57, 51), A)
    s.light('p', [(32, 6), (34, 11), (30, 11)], (255, 200, 60), False)
    s.light('l', [(22, 30), (19, 36)], A, False); s.light('l', [(42, 30), (45, 36)], A, False)
    s.rivets([(28, 18), (36, 18), (22, 44), (42, 44)])
    return s

def phaser():
    s = Spr(); A = (200, 120, 255)
    for ang in (45, 135, 225, 315):
        a = math.radians(ang); b = math.radians(ang+22); cc = math.radians(ang-22)
        p = [(32+math.cos(cc)*10, 32+math.sin(cc)*10), (32+math.cos(a)*29, 32+math.sin(a)*29), (32+math.cos(b)*10, 32+math.sin(b)*10)]
        s.poly(p, 2)
        q = [(32+math.cos(cc)*14, 32+math.sin(cc)*14), (32+math.cos(a)*20, 32+math.sin(a)*20), (32+math.cos(b)*14, 32+math.sin(b)*14)]
        s.poly(q, 3)
        tip = (32+math.cos(a)*24, 32+math.sin(a)*24)
        s.light('e', (tip[0]-1.5, tip[1]-1.5, tip[0]+1.5, tip[1]+1.5), A)
    s.poly([(32, 8), (38, 22), (32, 26), (26, 22)], 3)
    s.ellipse((20, 20, 44, 44), 1)
    s.poly([(32, 21), (42, 32), (32, 43), (22, 32)], 2)
    s.light('p', [(32, 24), (39, 32), (32, 40), (25, 32)], A)
    s.light('l', [(32, 10), (32, 20)], A, False)
    return s

def juggernaut():
    s = Spr(); A = (255, 150, 40)
    s.rect((4, 14, 15, 58), 1); s.rect((49, 14, 60, 58), 1)
    for y in range(16, 58, 5):
        s.seam([(5, y), (14, y)]); s.seam([(50, y), (59, y)])
    s.poly([(14, 18), (32, 2), (50, 18), (50, 56), (14, 56)], 2)
    s.poly([(18, 18), (32, 6), (46, 18), (32, 24)], 3)
    s.rect((20, 28, 44, 50), 1)
    s.light('e', (26, 32, 38, 44), A)
    for x in (18, 44):
        s.light('r', (x-1, 30, x+1, 46), A, False)
    s.light('p', [(32, 3), (35, 9), (29, 9)], (255, 220, 120))
    s.light('r', (22, 53, 26, 55), A); s.light('r', (38, 53, 42, 55), A)
    s.seam([(20, 26), (44, 26)]); s.rivets([(21, 52), (43, 52), (17, 22), (47, 22)])
    s.light('l', [(26, 14), (30, 10)], A, False); s.light('l', [(38, 14), (34, 10)], A, False)
    return s

def warden():
    s = Spr(); A = (90, 180, 255)
    hexp = [(32+28*math.cos(math.radians(60*i-90)), 32+28*math.sin(math.radians(60*i-90))) for i in range(6)]
    s.poly(hexp, 1)
    for i in range(6):
        a0 = math.radians(60*i-90+6); a1 = math.radians(60*i-30-6)
        p = [(32+12*math.cos(a0), 32+12*math.sin(a0)), (32+25*math.cos(a0), 32+25*math.sin(a0)), (32+25*math.cos(a1), 32+25*math.sin(a1)), (32+12*math.cos(a1), 32+12*math.sin(a1))]
        s.poly(p, 2 + (i % 2))
    for (x, y) in hexp:
        s.ellipse((x-4, y-4, x+4, y+4), 3)
        s.light('e', (x-1.5, y-1.5, x+1.5, y+1.5), A)
    s.ellipse((20, 20, 44, 44), 1)
    s.light('e', (24, 24, 40, 40), A)
    s.light('e', (29, 29, 35, 35), (230, 245, 255), False)
    for i in range(6):
        a = math.radians(60*i-60)
        s.light('l', [(32+14*math.cos(a), 32+14*math.sin(a)), (32+22*math.cos(a), 32+22*math.sin(a))], A, False)
    return s

for name, f in [('splitter', splitter), ('bomber', bomber), ('phaser', phaser), ('juggernaut', juggernaut), ('warden', warden)]:
    f().render().save(name + '.png')
ims = [Image.open(n + '.png') for n in ['splitter', 'bomber', 'phaser', 'juggernaut', 'warden']] + [Image.open('/home/user/towerdefense/assets/sprites/' + n + '.png').convert('RGBA') for n in ['grunt', 'boss']]
sheet = Image.new('RGBA', (256*len(ims), 256), (20, 20, 30, 255))
for i, im in enumerate(ims): sheet.paste(im, (256*i, 0), im)
sheet.save('sheet.png')
