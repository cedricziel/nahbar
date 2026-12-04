"""Draws the PWA icons: a white "N" on Nahbar teal.

Usage: python3 tool/generate_icons.py  (needs Pillow; run from apps/app)
"""

from PIL import Image, ImageDraw, ImageFont

TEAL = (15, 118, 110)
FONT = "assets/fonts/Roboto-Bold.ttf"


def icon(size: int, *, maskable: bool) -> Image.Image:
    scale = 4  # draw large, then shrink for smooth edges
    px = size * scale
    image = Image.new("RGBA", (px, px), (0, 0, 0, 0))
    draw = ImageDraw.Draw(image)
    if maskable:
        draw.rectangle((0, 0, px, px), fill=TEAL)
        glyph = 0.46  # inside the 80 % safe zone
    else:
        draw.rounded_rectangle((0, 0, px - 1, px - 1), radius=px // 5, fill=TEAL)
        glyph = 0.58
    font = ImageFont.truetype(FONT, int(px * glyph))
    left, top, right, bottom = draw.textbbox((0, 0), "N", font=font)
    draw.text(
        ((px - (right - left)) / 2 - left, (px - (bottom - top)) / 2 - top),
        "N",
        font=font,
        fill="white",
    )
    return image.resize((size, size), Image.LANCZOS)


for size in (192, 512):
    icon(size, maskable=False).save(f"web/icons/Icon-{size}.png")
    icon(size, maskable=True).convert("RGB").save(f"web/icons/Icon-maskable-{size}.png")
icon(32, maskable=False).save("web/favicon.png")
