#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACC = (34, 211, 238)
BG, PANEL, LINE, TXT, MUT = (11,15,23), (22,32,47), (38,52,76), (232,237,245), (159,176,199)
TITLE = 'Kids Cooking Planner'
SUB = 'Age-appropriate tasks and safety, planned before the aprons.'
STATS = [('Age band', '6-8'), ('Kids / adult', 2), ('Session (min)', 45), ('Cook block (min)', 20)]
N = 1988

def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        p = base + name
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()

def motif(d, cx, cy, s, phase=0.0):
    d.rectangle([cx-150*s, cy-78*s, cx+150*s, cy-66*s], fill=ACC)
    d.pieslice([cx+58*s, cy-116*s, cx+142*s, cy-32*s], 0, 180, fill=PANEL, outline=ACC, width=4)
    for j in range(5):
        x = cx+(76+j*13)*s; y = cy-(82+(j%2)*8)*s
        d.ellipse([x-8*s,y-7*s,x+8*s,y+7*s], fill=(248,113,113) if j%2 else (250,204,21))
    for i in range(3):
        x0 = cx+(-140+i*62)*s; y0 = cy+(66-i*40)*s
        d.rounded_rectangle([x0, y0, x0+118*s, y0+20*s], radius=7*s, fill=PANEL, outline=ACC, width=3)
        d.rectangle([x0+10*s, y0+20*s, x0+22*s, cy+88*s], fill=LINE)
        d.rectangle([x0+96*s, y0+20*s, x0+108*s, cy+88*s], fill=LINE)
    bob = 3*math.sin(phase)
    d.ellipse([cx-96*s, cy-(6+bob)*s, cx-64*s, cy+(26-bob)*s], fill=ACC)

def frame(wpx, hpx, phase=0.0, full=True):
    img = Image.new("RGB", (wpx, hpx), BG)
    d = ImageDraw.Draw(img)
    for i in range(160):
        d.line([(wpx-i*3, 0), (wpx, i*2)], fill=tuple(int(BG[c]+(ACC[c]-BG[c])*0.10*(1-i/160)) for c in range(3)))
    d.text((48, 40), f"ara{N}", font=font(30, True), fill=ACC)
    d.text((48, 82), TITLE, font=font(44 if full else 34, True), fill=TXT)
    d.text((48, 140 if full else 128), SUB[:74], font=font(21), fill=MUT)
    for i, lab in enumerate(("EN", "PT", "ES")):
        x = wpx-250+i*66
        d.rounded_rectangle([x, 44, x+56, 84], radius=20, fill=ACC if i == 0 else PANEL, outline=LINE)
        d.text((x+14, 54), lab, font=font(19, True), fill=BG if i == 0 else MUT)
    motif(d, wpx//2, int(hpx*0.52), 1.45 if full else 1.05, phase)
    if full:
        cw = (wpx-96-3*16)//4
        for i, (lab, val) in enumerate(STATS[:4]):
            x = 48+i*(cw+16); y = hpx-168
            d.rounded_rectangle([x, y, x+cw, y+118], radius=18, fill=PANEL, outline=LINE, width=2)
            d.text((x+20, y+18), str(val), font=font(38, True), fill=ACC)
            d.text((x+20, y+72), lab.upper()[:26], font=font(16, True), fill=MUT)
    return img

def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1280, 800).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(800, 500, phase=i*0.45, full=False) for i in range(14)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("assets ok")

if __name__ == "__main__":
    main()
