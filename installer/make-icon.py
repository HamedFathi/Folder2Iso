"""Regenerates ../folder2iso/folder2iso.ico (embedded in the exe): a folder with an optical disc. Needs Pillow: python make-icon.py"""
import math
from pathlib import Path
from PIL import Image, ImageDraw, ImageFilter, ImageChops

S = 1024  # drawn large, then downsampled per icon size for clean edges


def vgradient(size, top, bottom):
    g = Image.new("RGBA", size)
    d = ImageDraw.Draw(g)
    for y in range(size[1]):
        t = y / max(1, size[1] - 1)
        d.line([(0, y), (size[0], y)], fill=tuple(int(a + (b - a) * t) for a, b in zip(top, bottom)))
    return g


def mask_shape(draw_fn):
    m = Image.new("L", (S, S), 0)
    draw_fn(ImageDraw.Draw(m))
    return m


def paste(base, fill, mask):
    layer = fill if fill.size == (S, S) else fill.resize((S, S))
    base.alpha_composite(Image.composite(layer, Image.new("RGBA", (S, S)), mask))


img = Image.new("RGBA", (S, S))

# soft drop shadow under the whole glyph
shadow = mask_shape(lambda d: d.rounded_rectangle([90, 330, 934, 930], 90, fill=150))
img.alpha_composite(Image.merge("RGBA", [Image.new("L", (S, S), 0)] * 3 + [shadow.filter(ImageFilter.GaussianBlur(28))]).transform((S, S), Image.AFFINE, (1, 0, 0, 0, 1, -22)))

# folder back with tab
back = mask_shape(lambda d: (d.rounded_rectangle([80, 230, 944, 900], 80, fill=255),
                             d.rounded_rectangle([80, 170, 450, 330], 60, fill=255)))
paste(img, vgradient((S, S), (230, 150, 20), (190, 105, 10)), back)

# disc rising out of the folder
cx, cy, r = 600, 360, 300
disc = mask_shape(lambda d: d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=255))
sheen = Image.new("RGBA", (S, S))
px = sheen.load()
for y in range(cy - r, cy + r):
    for x in range(cx - r, cx + r):
        a = math.atan2(y - cy, x - cx)
        rad = math.hypot(x - cx, y - cy) / r
        base = 205 + 40 * math.cos(2 * a)  # brushed-metal highlights
        hue = [math.sin(3 * a + k) for k in (0, 2.1, 4.2)]  # faint rainbow diffraction
        px[x, y] = tuple(int(max(0, min(255, base + 28 * h * rad))) for h in hue) + (255,)
paste(img, sheen, disc)
ring = mask_shape(lambda d: d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=255, width=14))
paste(img, Image.new("RGBA", (S, S), (120, 130, 150, 255)), ring)
hub = mask_shape(lambda d: d.ellipse([cx - 95, cy - 95, cx + 95, cy + 95], fill=255))
paste(img, Image.new("RGBA", (S, S), (175, 185, 200, 255)), hub)
hole = mask_shape(lambda d: d.ellipse([cx - 42, cy - 42, cx + 42, cy + 42], fill=255))
img = Image.composite(Image.new("RGBA", (S, S)), img, hole)

# folder front, slightly lower so the disc sits inside
front = mask_shape(lambda d: d.rounded_rectangle([60, 400, 964, 920], 80, fill=255))
paste(img, vgradient((S, S), (255, 200, 70), (240, 150, 25)), front)
gloss = ImageChops.multiply(front, mask_shape(lambda d: d.rectangle([0, 400, S, 470], fill=110)))
paste(img, Image.new("RGBA", (S, S), (255, 240, 190, 255)), gloss)

# "ISO" label badge on the front
badge = mask_shape(lambda d: d.rounded_rectangle([300, 590, 724, 790], 50, fill=255))
paste(img, vgradient((S, S), (40, 90, 200), (25, 55, 150)), badge)
d = ImageDraw.Draw(img)
try:
    from PIL import ImageFont
    font = ImageFont.truetype("arialbd.ttf", 150)
except OSError:
    font = ImageFont.load_default(150)
d.text((512, 690), "ISO", font=font, fill=(255, 255, 255, 255), anchor="mm")

sizes = [16, 20, 24, 32, 40, 48, 64, 96, 128, 256]
out = Path(__file__).parent.parent / "folder2iso" / "folder2iso.ico"
img.resize((256, 256), Image.LANCZOS).save(out, sizes=[(s, s) for s in sizes])
print("wrote", out)
