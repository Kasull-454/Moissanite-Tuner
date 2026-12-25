# Moissanite Tuner glyph: a gear in the manner of the Trinity Desktop logo, with an M
# in Alegreya Sans (wght, interpolated between the two nearest static weights); the gear is cut where the
# M overlaps it. Coordinates y down, gear centre at 0,0; output fitted to 170–854.
import math, sys, os
from fontTools.ttLib import TTFont
from fontTools.pens.recordingPen import RecordingPen
from shapely.geometry import Polygon
from shapely.ops import unary_union
from shapely import affinity
FONTS=os.environ.get("ALEGREYA", os.path.expanduser("~/.local/share/fonts/Alegreya Sans_de64e603-925b-4c74-b1b0-b669c48296c8"))
P=dict(rin=220, rout=340, rt=430, teeth=8, tin=15, tout=10, skip=90, mtop=-470, mh=600, gap=34, wght=600, sliver=0.05)
for a in sys.argv[2:]:
    k,v=a.split('='); P[k]=float(v)

def contours(w):
    f=TTFont(f"{FONTS}/AlegreyaSans-{w}.ttf"); gs=f.getGlyphSet()
    p=RecordingPen(); gs[f.getBestCmap()[ord('M')]].draw(p); return p.value
W={100:"Thin",300:"Light",400:"Regular",500:"Medium",700:"Bold"}
ws=sorted(W); wg=P['wght']
lo=max(w for w in ws if w<=wg); hi=min(w for w in ws if w>=wg)
med,bold=contours(W[lo]),contours(W[hi])
assert [o for o,_ in med]==[o for o,_ in bold]
t=0 if hi==lo else (wg-lo)/(hi-lo)
polys=[];cur=[]
for (op,a),(_,b) in zip(med,bold):
    pts=[(x1+(x2-x1)*t, y1+(y2-y1)*t) for (x1,y1),(x2,y2) in zip(a,b)]
    if op=='moveTo': cur=[pts[0]]
    elif op in('lineTo',): cur.append(pts[0])
    elif op in('qCurveTo','curveTo'):
        p0=cur[-1]
        for i in range(1,9):  # flatten (good enough for straight-sided M)
            s=i/8; cur.append(pts[-1] if i==8 else tuple(p0[k]+(pts[-1][k]-p0[k])*s for k in (0,1)))
    elif op in('closePath','endPath'): polys.append(Polygon(cur))
M=unary_union(polys)
x0,y0,x1,y1=M.bounds
s=P['mh']/(y1-y0)
M=affinity.scale(M,s,-s,origin=(0,0))            # y down
x0,y0,x1,y1=M.bounds
M=affinity.translate(M,-(x0+x1)/2,P['mtop']-y0)
if P.get('mw'):                                    # width of its own (stylised)
    x0,y0,x1,y1=M.bounds; M=affinity.scale(M,P['mw']/(x1-x0),1,origin=(0,0))

def pt(r,deg): a=math.radians(deg); return (r*math.cos(a), -r*math.sin(a))
ring=Polygon([pt(P['rout'],i*360/240) for i in range(240)],[[pt(P['rin'],i*360/240) for i in range(240)]])
teeth=[]
for k in range(int(P['teeth'])):
    a=k*360/P['teeth']
    if abs(((a-P['skip'])+180)%360-180)<1: continue
    teeth.append(Polygon([pt(P['rout']-8,a-P['tin']),pt(P['rt'],a-P['tout']),pt(P['rt'],a+P['tout']),pt(P['rout']-8,a+P['tin'])]))
gear=unary_union([ring]+teeth).difference(M.buffer(P['gap'],join_style=2))
# drop the slivers the cut leaves (the bit of ring inside the M's V)
parts=getattr(gear,'geoms',[gear]); big=max(p.area for p in parts)
# ...but keep what pokes out beside the M (the tips of the teeth it covers)
hull=M.convex_hull
gear=unary_union([p for p in parts if p.area>P['sliver']*big or not hull.contains(p.centroid)])
shape=unary_union([gear,M])
# the gear's centre on 512,512; scale so the whole fits in 684
x0,y0,x1,y1=shape.bounds
sc=342/max(-x0,x1,-y0,y1)
shape=affinity.translate(affinity.scale(shape,sc,sc,origin=(0,0)),512,512)
def r2d(c):
    pts=list(c.coords)[:-1]; return "M"+" L".join(f"{x:.1f},{y:.1f}" for x,y in pts)+" Z"
gs=getattr(shape,'geoms',[shape])
open(sys.argv[1],'w').write(" ".join(r2d(g.exterior)+" "+" ".join(r2d(h) for h in g.interiors) for g in gs))
print(len(gs),"parts",[round(b) for b in shape.bounds])
