#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif with PIL, mirroring the dark
tactical pitch board UI (accent #4ade80). Deterministic, offline."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(ROOT, "assets")
ACCENT = (74, 222, 128)
AWAY = (56, 189, 248)
BG = (5, 15, 9)
CARD = (13, 32, 20)
LINE = (38, 92, 58)
TEXT = (234, 255, 242)
MUTED = (159, 199, 174)
FONT = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
BOLD = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"


def font(size, bold=False):
    return ImageFont.truetype(BOLD if bold else FONT, size)


def pitch(d, box, ball_t=0.5):
    x0, y0, x1, y1 = box
    w, h = x1 - x0, y1 - y0
    d.rounded_rectangle(box, radius=18, fill=(10, 46, 24), outline=LINE, width=2)
    for i in range(8):
        if i % 2 == 0:
            d.rectangle([x0 + i * w / 8, y0 + 4, x0 + (i + 0.5) * w / 8, y1 - 4],
                        fill=(13, 56, 30))
    m = 26
    d.rounded_rectangle([x0 + m, y0 + m, x1 - m, y1 - m], radius=8,
                        outline=(190, 230, 205), width=2)
    d.line([x0 + w / 2, y0 + m, x0 + w / 2, y1 - m], fill=(190, 230, 205), width=2)
    r = h * 0.16
    d.ellipse([x0 + w / 2 - r, y0 + h / 2 - r, x0 + w / 2 + r, y0 + h / 2 + r],
              outline=(190, 230, 205), width=2)
    for sx, flip in ((x0 + m, 1), (x1 - m, -1)):
        d.rectangle([min(sx, sx + flip * w * 0.14), y0 + h * 0.28,
                     max(sx, sx + flip * w * 0.14), y1 - h * 0.28],
                    outline=(190, 230, 205), width=2)

    def dots(lines, home):
        color = ACCENT if home else AWAY
        gx = x0 + w * 0.07 if home else x1 - w * 0.07
        d.ellipse([gx - 11, y0 + h / 2 - 11, gx + 11, y0 + h / 2 + 11],
                  fill=color, outline=(4, 21, 10), width=2)
        n = len(lines)
        for li, count in enumerate(lines):
            frac = 0.16 + li * (0.30 / max(1, n - 1))
            x = x0 + w * frac if home else x1 - w * frac
            for i in range(count):
                y = y0 + h / 2 if count == 1 else y0 + h * 0.16 + i * (h * 0.68 / (count - 1))
                d.ellipse([x - 11, y - 11, x + 11, y + 11],
                          fill=color, outline=(4, 21, 10), width=2)

    dots([4, 3, 3], True)
    dots([4, 2, 3, 1], False)
    bx = x0 + w * (0.32 + 0.36 * ball_t)
    by = y0 + h / 2 + math.sin(ball_t * math.pi * 2) * h * 0.18
    d.ellipse([bx - 9, by - 9, bx + 9, by + 9], fill=(255, 255, 255),
              outline=(4, 21, 10), width=2)
    d.text((x0 + 18, y1 - 34), "Verde FC 4-3-3", font=font(17, True), fill=ACCENT)
    d.text((x1 - 18, y1 - 34), "Azul EC 4-2-3-1", font=font(17, True), fill=AWAY,
           anchor="ra")


def bar(d, x, y, w, label, value, color, suffix=""):
    d.text((x, y), label, font=font(16), fill=TEXT)
    d.text((x + w, y), f"{value:.0f}{suffix}", font=font(16, True), fill=TEXT, anchor="ra")
    d.rounded_rectangle([x, y + 24, x + w, y + 38], radius=7, fill=(30, 48, 38))
    d.rounded_rectangle([x, y + 24, x + w * min(100, value) / 100, y + 38],
                        radius=7, fill=color)


def frame(w, h, t):
    img = Image.new("RGB", (w, h), BG)
    d = ImageDraw.Draw(img)
    d.ellipse([-220, -260, 520, 260], fill=(10, 42, 22))
    d.rounded_rectangle([36, 30, 104, 98], radius=18, fill=(20, 83, 45), outline=LINE)
    d.text((70, 64), "1700", font=font(21, True), fill=ACCENT, anchor="mm")
    d.text((122, 34), "Football Strategist", font=font(34, True), fill=TEXT)
    d.text((122, 76), "Game reading and strategy for those who play and those who cheer",
           font=font(17), fill=MUTED)
    for i, lang in enumerate(("EN", "PT", "ES")):
        x = w - 250 + i * 74
        fill = ACCENT if i == 0 else CARD
        d.rounded_rectangle([x, 38, x + 62, 76], radius=19, fill=fill, outline=LINE)
        d.text((x + 31, 57), lang, font=font(16, True),
               fill=(4, 21, 10) if i == 0 else MUTED, anchor="mm")
    d.rounded_rectangle([36, 118, 470, 166], radius=24, fill=CARD, outline=LINE)
    d.text((58, 142), "Verde FC  2-1  Azul EC · minute 67", font=font(19, True),
           fill=TEXT, anchor="lm")
    d.rounded_rectangle([486, 118, 920, 166], radius=24, fill=CARD, outline=LINE)
    d.text((508, 142), "Momentum: Azul EC · xG 1.84 - 1.21", font=font(19, True),
           fill=TEXT, anchor="lm")
    pw = int(w * 0.60)
    d.rounded_rectangle([36, 186, 36 + pw, h - 36], radius=24, fill=CARD, outline=LINE)
    d.text((58, 204), "TACTICAL PITCH BOARD", font=font(15, True), fill=ACCENT)
    pitch(d, (58, 238, 14 + pw, h - 110), ball_t=t)
    d.text((58, h - 88), "What-if: minute · score · formation → recalculate",
           font=font(16), fill=MUTED)
    cx = 56 + pw
    cw = w - cx - 36
    d.rounded_rectangle([cx, 186, w - 36, h - 36], radius=24, fill=CARD, outline=LINE)
    d.text((cx + 22, 204), "FINAL RESULT PROBABILITY", font=font(15, True), fill=ACCENT)
    grow = min(1.0, t * 1.6)
    d.text((cx + 22, 232), f"{74.8 * grow:.1f}%", font=font(52, True), fill=TEXT)
    y = 306
    for label, value, color in (("Verde FC win", 74.8, ACCENT), ("Draw", 19.8, (163, 163, 128)),
                                ("Azul EC win", 5.5, AWAY)):
        bar(d, cx + 22, y, cw - 44, label, value * grow, color, "%")
        y += 58
    d.text((cx + 22, y + 6), "MOMENTUM (LAST 15)", font=font(15, True), fill=ACCENT)
    bar(d, cx + 22, y + 36, cw - 44, "Verde FC", 27 * grow, ACCENT)
    bar(d, cx + 22, y + 94, cw - 44, "Azul EC", 73 * grow, AWAY)
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    frame(1280, 800, 0.75).save(os.path.join(ASSETS, "print.png"))
    frames = [frame(960, 600, i / 23) for i in range(24)]
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("wrote assets/print.png assets/demo.gif")


if __name__ == "__main__":
    main()
