"""Draw the built-in companion from simple shapes, without input files."""
from pathlib import Path
from PIL import Image, ImageDraw
import json

out = Path(".build/sprout")
out.mkdir(exist_ok=True, parents=True)
(out / "pet.json").write_text(json.dumps({"id": "sprout", "displayName": "芽芽"}))
ink, cream, leaf, peach = "#293f3c", "#fff6d9", "#88db8e", "#ff9283"
for i in range(24):
    im = Image.new("RGBA", (384, 416))
    d = ImageDraw.Draw(im)
    y = {15: 12, 16: -42, 17: -18, 18: 30, 19: 36, 20: 24, 7: 22}.get(i, 0)
    stride = [0, -12, -6, 0, 12, 6][i-9] if 9 <= i <= 14 else 0
    def oval(x, cy, w, h, fill, border=8):
        cy += y
        d.ellipse((x-w, cy-h, x+w, cy+h), fill, ink, border)
    def line(points, width=8, color=ink):
        d.line([(x, cy+y) for x,cy in points], color, width, joint="curve")
    d.ellipse((56, 361, 328, 388), (28, 58, 53, 42))
    oval(135, 342+stride, 42, 28, "#f9b260")
    oval(249, 342-stride, 42, 28, "#f9b260")
    line([(193,161), (193+stride,105), (208+stride,76)], 11)
    oval(152+stride, 91, 46, 25, leaf)
    oval(234+stride, 76, 47, 28, "#45be88")
    oval(192, 230, 136, 124, cream)
    oval(108, 236, 24, 13, peach, 0)
    oval(276, 236, 24, 13, peach, 0)
    for x in (137,247):
        if i in (1, 6, 7):
            line([(x-15,205),(x+15,205)])
        elif i in (2,5,8,16):
            line([(x-15,211),(x,197),(x+15,211)])
        else:
            oval(x,204,14,21,ink,0)
            oval(x-3,196,5,6,"white",0)
    if i in (2, 6, 16):
        oval(192,239,17,17,peach,6)
    else:
        line([(177,228),(192,239),(207,228)],6)
    for side in (-1,1):
        x,cy=192+side*117,275
        if i in (18,19,20):
            x,cy=192+side*54,205+(i-18)*12
        if i in (3,4,5) and side==1:
            x,cy=328,178+(i%2)*32
        if i in (8,21,22,23):
            x,cy=192+side*54,298
        oval(x,cy,29,33,cream)
    if i==8:
        oval(176,278,19,19,peach,0)
        oval(208,278,19,19,peach,0)
        d.polygon([(158,285),(226,285),(192,320)],peach)
    if i>=21:
        line([(190,325),(225+8*(i-21),263)],18,ink)
        line([(194,318),(225+8*(i-21),263)],10,"#ffa84a")
    im.save(out/f"{i}.png")
