# Moissanite Tuner glyph: the front of a turbofan - nacelle lip, swept fan blades, spinner
# with its spiral mark. Centre 512,512, fits 170–854.
import math, sys
from shapely.geometry import Polygon, Point
from shapely.ops import unary_union
P=dict(R=342, lip=46, gap=22, blades=18, hub=92, sweep=38, chord=0.62, bgap=10, spin=70, swirl=1)
for a in sys.argv[2:]:
    k,v=a.split('='); P[k]=float(v)
cx=cy=512
def pol(r,a): return (cx+r*math.cos(a), cy+r*math.sin(a))
R=P['R']; lip=Point(cx,cy).buffer(R,256).difference(Point(cx,cy).buffer(R-P['lip'],256))
rt=R-P['lip']-P['gap']                       # blade tips
rh=P['hub']                                  # blade roots
n=int(P['blades']); pitch=2*math.pi/n
blades=[]
for i in range(n):
    a0=i*pitch
    lead=[];trail=[]
    for k in range(25):
        t=k/24; r=rh+(rt-rh)*t
        sw=math.radians(P['sweep'])*t**1.4          # swept towards the tip
        w=pitch*P['chord']*(0.75+0.25*t)             # a bit wider at the tip
        lead.append(pol(r,a0+sw)); trail.append(pol(r,a0+sw+w))
    blades.append(Polygon(lead+trail[::-1]).buffer(-P['bgap']/2,join_style=2))
fan=unary_union(blades)
spinner=Point(cx,cy).buffer(P['spin'],128)
fan=fan.difference(spinner.buffer(P['gap']*0.8))
parts=[lip,fan,spinner]
shape=unary_union(parts)
if P['swirl']:
    # the spinner's spiral mark, cut out
    pts=[]
    for k in range(60):
        t=k/59; a=-math.pi/2+t*1.6*math.pi; r=P['spin']*(0.08+0.78*t)
        pts.append(pol(r,a))
    sw=Polygon([pol(0,0)]+pts).buffer(0) if False else None
    from shapely.geometry import LineString
    line=LineString(pts)
    cut=line.buffer(P['spin']*0.13,cap_style=1)
    shape=shape.difference(cut)
def r2d(c):
    pts=list(c.coords)[:-1]; return "M"+" L".join(f"{x:.1f},{y:.1f}" for x,y in pts)+" Z"
gs=getattr(shape,'geoms',[shape])
open(sys.argv[1],'w').write(" ".join(r2d(g.exterior)+" "+" ".join(r2d(h) for h in g.interiors) for g in gs))
print(len(gs),"parts",[round(b) for b in shape.bounds])
