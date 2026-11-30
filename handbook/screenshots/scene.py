"""Zeichnet erfundene Landschaftsbilder für die Demodaten (Pillow).

Aufruf: python3 -I scene.py <datei> <art> <seed> <breite> <hoehe> [beschriftung]
Arten: sea, sunset, mountains, garden, city, night, avatar, cover
"""
import math
import random
import sys

from PIL import Image, ImageDraw, ImageFilter, ImageFont

PALETTES = {
    'sea': [(120, 180, 230), (250, 220, 190), (20, 90, 140), (230, 210, 160)],
    'sunset': [(40, 30, 80), (250, 120, 60), (60, 40, 70), (255, 200, 110)],
    'mountains': [(110, 160, 220), (230, 240, 250), (60, 80, 110), (240, 240, 245)],
    'garden': [(150, 200, 240), (240, 250, 255), (60, 130, 60), (250, 200, 50)],
    'city': [(30, 40, 80), (240, 140, 90), (25, 25, 40), (255, 210, 120)],
    'night': [(5, 10, 30), (40, 60, 120), (15, 20, 35), (240, 240, 220)],
}


def lerp(a, b, t):
    return tuple(int(a[i] + (b[i] - a[i]) * t) for i in range(3))


def vgrad(img, top, bottom, y0=0, y1=None):
    d = ImageDraw.Draw(img)
    w, h = img.size
    y1 = h if y1 is None else y1
    for y in range(y0, y1):
        d.line([(0, y), (w, y)], fill=lerp(top, bottom, (y - y0) / max(1, y1 - y0 - 1)))


def ridge(rng, w, base, rough, n=9):
    pts = [base + rng.uniform(-rough, rough) for _ in range(n)]
    out = []
    for x in range(0, w + 8, 8):
        f = x / w * (n - 1)
        i = min(int(f), n - 2)
        t = f - i
        t = t * t * (3 - 2 * t)
        out.append((x, pts[i] * (1 - t) + pts[i + 1] * t + rng.uniform(-rough * 0.08, rough * 0.08)))
    return out


def sun(img, cx, cy, r, color):
    glow = Image.new('RGBA', img.size, (0, 0, 0, 0))
    g = ImageDraw.Draw(glow)
    g.ellipse([cx - r * 3, cy - r * 3, cx + r * 3, cy + r * 3], fill=color + (90,))
    glow = glow.filter(ImageFilter.GaussianBlur(r * 1.2))
    img.alpha_composite(glow)
    ImageDraw.Draw(img).ellipse([cx - r, cy - r, cx + r, cy + r], fill=color + (255,))


def font(size):
    for name in ['NotoSans-Bold.ttf', 'DejaVuSans-Bold.ttf', '/usr/share/fonts/noto/NotoSans-Bold.ttf', '/usr/share/fonts/TTF/DejaVuSans-Bold.ttf']:
        try:
            return ImageFont.truetype(name, size)
        except OSError:
            pass
    return ImageFont.load_default()


def label(img, text, rel_y=0.78, size=None):
    if not text:
        return
    w, h = img.size
    size = size or int(min(w, h) * 0.1)
    f = font(size)
    d = ImageDraw.Draw(img)
    lines = []
    for word in text.split():
        if lines and d.textlength(lines[-1] + ' ' + word, font=f) < w * 0.86:
            lines[-1] += ' ' + word
        else:
            lines.append(word)
    y = h * rel_y - (len(lines) - 1) * size * 0.6
    for line in lines:
        tw = d.textlength(line, font=f)
        d.text(((w - tw) / 2 + 3, y + 3), line, font=f, fill=(0, 0, 0, 110))
        d.text(((w - tw) / 2, y), line, font=f, fill=(255, 255, 255, 255))
        y += size * 1.2


def landscape(kind, rng, w, h):
    def jitter(c, n=34):
        return tuple(max(0, min(255, v + rng.randint(-n, n))) for v in c)
    sky_top, sky_bottom, ground, light = (jitter(c) for c in PALETTES[kind])
    img = Image.new('RGBA', (w, h))
    horizon = int(h * rng.uniform(0.52, 0.64))
    vgrad(img, sky_top, sky_bottom, 0, horizon)
    d = ImageDraw.Draw(img)
    d.rectangle([0, horizon, w, h], fill=sky_bottom)
    if kind == 'night':
        for _ in range(260):
            x, y, r = rng.uniform(0, w), rng.uniform(0, horizon), rng.choice([0.6, 0.8, 1, 1.4])
            d.ellipse([x - r, y - r, x + r, y + r], fill=(255, 255, 240, rng.randint(120, 255)))
        sun(img, w * rng.uniform(0.6, 0.85), h * 0.22, h * 0.05, light)
    else:
        sun(img, w * rng.uniform(0.2, 0.8), horizon - h * rng.uniform(0.08, 0.3), h * 0.06, light)
    d = ImageDraw.Draw(img)
    if kind in ('sea', 'sunset'):
        vgrad(img, lerp(ground, sky_bottom, 0.35), ground, horizon, h)
        d = ImageDraw.Draw(img)
        for i in range(40):
            y = horizon + (h - horizon) * (i / 40) ** 1.6
            x = rng.uniform(-w * 0.2, w)
            d.line([(x, y), (x + rng.uniform(w * 0.1, w * 0.4), y)], fill=lerp(ground, light, 0.35) + (90,), width=max(1, int(h / 300)))
        if kind == 'sea':
            d.polygon([(0, h), (0, h * 0.86)] + [(x, h * 0.86 + 30 * math.sin(x / w * 3 + 1)) for x in range(0, w + 10, 10)] + [(w, h)], fill=PALETTES['sea'][3])
    else:
        layers = 3
        for i in range(layers):
            col = lerp(lerp(sky_bottom, ground, 0.45), ground, i / (layers - 1))
            base = horizon + i * h * 0.08
            rough = h * (0.16 if kind == 'mountains' else 0.05) * (1 - i * 0.25)
            pts = ridge(rng, w, base - (h * 0.12 if kind == 'mountains' and i == 0 else 0), rough)
            d.polygon([(0, h)] + pts + [(w, h)], fill=col)
            if kind == 'mountains' and i == 0:
                for x, y in pts[::3]:
                    if y < base - rough * 0.6:
                        d.polygon([(x - 18, y + 20), (x, y), (x + 18, y + 20)], fill=(245, 248, 252))
        if kind == 'garden':
            for _ in range(160):
                x, y = rng.uniform(0, w), rng.uniform(horizon + h * 0.12, h)
                r = (y - horizon) / h * 14 + 2
                c = rng.choice([(250, 200, 50), (230, 80, 90), (250, 250, 250), (180, 90, 200)])
                d.ellipse([x - r, y - r, x + r, y + r], fill=c)
        if kind == 'city':
            x = 0
            while x < w:
                bw = rng.uniform(w * 0.04, w * 0.09)
                bh = rng.uniform(h * 0.15, h * 0.45)
                d.rectangle([x, horizon + h * 0.1 - bh, x + bw, h], fill=(20, 22, 35))
                for wy in range(int(horizon + h * 0.1 - bh + 10), h, 18):
                    for wx in range(int(x + 6), int(x + bw - 6), 14):
                        if rng.random() < 0.35:
                            d.rectangle([wx, wy, wx + 6, wy + 9], fill=(255, 210, 120))
                x += bw + rng.uniform(2, 10)
    return img


def cover(rng, w, h, text):
    a = tuple(rng.randint(20, 200) for _ in range(3))
    b = tuple(rng.randint(60, 255) for _ in range(3))
    img = Image.new('RGBA', (w, h))
    vgrad(img, a, b)
    d = ImageDraw.Draw(img)
    for _ in range(7):
        r = rng.uniform(w * 0.08, w * 0.45)
        x, y = rng.uniform(0, w), rng.uniform(0, h * 0.7)
        c = tuple(rng.randint(80, 255) for _ in range(3))
        layer = Image.new('RGBA', img.size, (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([x - r, y - r, x + r, y + r], fill=c + (rng.randint(60, 140),))
        img.alpha_composite(layer.filter(ImageFilter.GaussianBlur(r * 0.08)))
    label(img, text, 0.74, int(w * 0.09))
    return img


def avatar(rng, w, h, text):
    a = tuple(rng.randint(40, 200) for _ in range(3))
    img = Image.new('RGBA', (w, h))
    vgrad(img, a, lerp(a, (255, 255, 255), 0.35))
    d = ImageDraw.Draw(img)
    # Schlichte Figur: Kopf und Schultern
    skin = rng.choice([(240, 200, 170), (200, 150, 110), (150, 100, 70), (250, 220, 190)])
    d.ellipse([w * 0.12, h * 0.62, w * 0.88, h * 1.3], fill=lerp(a, (20, 20, 30), 0.5))
    d.ellipse([w * 0.32, h * 0.2, w * 0.68, h * 0.62], fill=skin)
    hair = rng.choice([(60, 40, 30), (200, 160, 80), (30, 30, 30), (140, 70, 40)])
    d.chord([w * 0.3, h * 0.16, w * 0.7, h * 0.5], 180, 360, fill=hair)
    return img


def main():
    path, kind, seed, w, h = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4]), int(sys.argv[5])
    text = sys.argv[6] if len(sys.argv) > 6 else ''
    rng = random.Random(seed)
    if kind == 'cover':
        img = cover(rng, w, h, text)
    elif kind == 'avatar':
        img = avatar(rng, w, h, text)
    else:
        img = landscape(kind, rng, w, h)
        label(img, text, 0.5)
    img = img.convert('RGB')
    if path.lower().endswith('.png'):
        img.save(path)
    else:
        img.save(path, quality=88)


if __name__ == '__main__':
    main()
