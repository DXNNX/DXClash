# Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

import os
from PIL import Image, ImageDraw, ImageFont

N = 1024
S = N / 512.0

PLATE = (0x18, 0x1A, 0x1B, 255)
BORDER = (0x2E, 0x32, 0x36, 255)
SHIELD_TOP = (0x3B, 0x82, 0xF6)
SHIELD_BOTTOM = (0x2B, 0x6F, 0xE2)
ACCENT = (0xF5, 0x9E, 0x0B, 255)
INK = (0xF5, 0xF7, 0xFA, 255)


def p(x, y):
    return (x * S, y * S)


def bezier(p0, p1, p2, p3, steps=64):
    out = []
    for i in range(steps + 1):
        t = i / steps
        u = 1 - t
        out.append((
            u * u * u * p0[0] + 3 * u * u * t * p1[0] + 3 * u * t * t * p2[0] + t * t * t * p3[0],
            u * u * u * p0[1] + 3 * u * u * t * p1[1] + 3 * u * t * t * p2[1] + t * t * t * p3[1],
        ))
    return out


def shield_outline():
    pts = [p(256, 64), p(432, 128), p(432, 268)]
    pts += bezier(p(432, 268), p(432, 364), p(352, 428), p(256, 456))
    pts += bezier(p(256, 456), p(160, 428), p(80, 364), p(80, 268))
    pts += [p(80, 128)]
    return pts


def vertical_gradient(size, top, bottom):
    g = Image.new("RGB", (1, size))
    for y in range(size):
        t = y / max(size - 1, 1)
        g.putpixel((0, y), tuple(round(top[i] + (bottom[i] - top[i]) * t) for i in range(3)))
    return g.resize((size, size))


def render():
    img = Image.new("RGBA", (N, N), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([0, 0, N - 1, N - 1], radius=110 * S, fill=PLATE)
    d.rounded_rectangle([18 * S, 18 * S, 494 * S, 494 * S], radius=94 * S,
                        outline=BORDER, width=round(12 * S))

    mask = Image.new("L", (N, N), 0)
    ImageDraw.Draw(mask).polygon(shield_outline(), fill=255)
    img.paste(vertical_gradient(N, SHIELD_TOP, SHIELD_BOTTOM), (0, 0), mask)

    font = ImageFont.truetype("arialbd.ttf", round(176 * S))
    d.text(p(256, 286), "DX", font=font, fill=INK, anchor="ms")
    d.rounded_rectangle([186 * S, 326 * S, 326 * S, 346 * S], radius=10 * S, fill=ACCENT)
    return img


def main():
    here = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    out = os.path.join(here, "assets", "icon")
    img = render()
    img.resize((512, 512), Image.LANCZOS).save(os.path.join(out, "dxclash.png"))
    img.save(os.path.join(out, "dxclash.ico"),
             sizes=[(256, 256), (128, 128), (64, 64), (48, 48), (32, 32), (24, 24), (16, 16)])
    print("wrote dxclash.png and dxclash.ico")


if __name__ == "__main__":
    main()