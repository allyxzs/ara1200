#!/usr/bin/env python3
"""Generate print.png and demo.gif for ARA 1200 (PIL only, offline)."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
STAGES = [("LEAD",2,"#7dd3fc"),("QUALIFIED",2,"#38bdf8"),("PROPOSAL",2,"#0ea5e9"),
          ("NEGOTIATION",2,"#2563eb"),("WON",3,"#34d399"),("LOST",2,"#64748b")]
def frame(t=0.0):
    W,H = 1200,750
    img = Image.new("RGB",(W,H),(8,17,32)); d = ImageDraw.Draw(img,"RGBA")
    for y in range(H):
        d.line([(0,y),(W,y)],fill=(8+int(6*y/H),17+int(14*y/H),32+int(24*y/H)))
    d.ellipse([-160,-240,460,300],fill=(56,189,248,42))
    d.rounded_rectangle([48,36,560,92],28,fill=(125,211,252,22),outline=(125,211,252,70))
    d.text((72,50),"ARA 1200 · Sales Manager",font=font(26,True),fill=(224,242,254))
    for i,lab in enumerate(["EN","PT","ES"]):
        x=930+i*72
        d.rounded_rectangle([x,36,x+60,92],28,fill=hx("#2563eb") if i==0 else (125,211,252,26))
        d.text((x+15,52),lab,font=font(20,True),fill=(255,255,255) if i==0 else (186,230,253))
    d.text((52,116),"Steel-blue sales office · funnel & forecast",font=font(31,True),fill=(224,242,254))
    # funnel hero (left)
    d.rounded_rectangle([48,175,720,695],32,fill=(56,189,248,16),outline=(125,211,252,60),width=2)
    for i,(lab,n,c) in enumerate(STAGES):
        y=210+i*78; w=(560-46*i)*(0.55+0.45*t)
        d.rounded_rectangle([84,y,84+w,y+58],14,fill=hx(c)+(235,))
        d.text((108,y+15),f"{lab} · {n}",font=font(22,True),fill=(8,47,73))
    # KPI cards (right)
    for i,(lab,val) in enumerate([("FORECAST","137,035"),("WEIGHTED","110,235"),("WIN RATE","60.0%"),("AVG TICKET","8,933")]):
        y=175+i*132
        d.rounded_rectangle([752,y,1152,y+112],28,fill=(56,189,248,20),outline=(125,211,252,60))
        d.text((782,y+16),lab,font=font(18,True),fill=hx("#7dd3fc"))
        d.text((782,y+46),val,font=font(40,True),fill=(255,255,255))
    return img
def main():
    os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
    frame(1.0).save(os.path.join(ROOT,"assets","print.png"))
    frames=[frame(i/11) for i in range(12)]
    frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=140,loop=0)
    print("assets ok")
if __name__=="__main__": main()
