# Erzeugt einen SYNTHETISCHEN Testausdruck im Stil eines Biometrieberichts (keine echten Patientendaten).
import numpy as np
from PIL import Image
from reportlab.lib.pagesizes import A4
from reportlab.pdfgen import canvas
rng=np.random.default_rng(3)
def oct_img(nuc, path):
    W,H=580,200; y,x=np.mgrid[0:H,0:W]
    v=np.full((H,W),0.08)
    dy=y-H/2; xc=40+dy**2/300
    v[np.abs(x-xc)<4]=0.85
    lens=(x>180)&(x<300); v[lens]=0.08+nuc
    v[lens&((x<184)|(x>296))]=0.6
    v[(y==H//2)|(y==H//2+1)]=0.9
    v+=0.03*rng.standard_normal(v.shape)
    Image.fromarray((np.clip(v,0,1)*255).astype(np.uint8)).save(path)
def frontal(pup_px, path):
    W,H=380,280; y,x=np.mgrid[0:H,0:W]; cx,cy=192,138; r=np.hypot(x-cx,y-cy)
    v=np.where(r<105,0.35+0.05*np.sin(r/3),0.75); v[r<pup_px/2]=0.06
    for k in range(6):
        a=k*np.pi/3; v[int(cy+12*np.sin(a))-2:int(cy+12*np.sin(a))+3,int(cx+12*np.cos(a))-2:int(cx+12*np.cos(a))+3]=1
    v+=0.03*rng.standard_normal(v.shape)
    Image.fromarray((np.clip(v,0,1)*255).astype(np.uint8)).save(path)
def fovea(path):
    W,H=125,225; y,x=np.mgrid[0:H,0:W]
    top=100+20*np.exp(-((x-62)/25)**2)
    v=np.where((y>top)&(y<top+40),0.6,0.1)+np.where((y>150)&(y<160),0.4,0)
    v+=0.05*rng.standard_normal(v.shape)
    Image.fromarray((np.clip(v,0,1)*255).astype(np.uint8)).save(path)
oct_img(0.22,'oct_od.png'); oct_img(0.07,'oct_os.png')
frontal(62,'fr_od.png'); frontal(52,'fr_os.png'); fovea('fov.png')
c=canvas.Canvas('Testausdruck_synthetisch.pdf',pagesize=A4); W,H=A4
c.setFont('Helvetica-Bold',13); c.drawString(40,H-40,'Biometrie – SYNTHETISCHES TESTDOKUMENT (keine Patientendaten)')
c.setFont('Helvetica',9)
cols=[(40,'OD','rechts','23,95','3,62','4,10','552','11,8','43,25','6','43,90','96','-0,50 D / -0,50 D @ 6°','Phak'),
      (W/2+10,'OS','links','24,40','3,55','4,25','548','11,9','43,10','172','43,40','82','-1,25 D / -0,25 D @ 172°','Phak')]
for x,eye,side,al,acd,lt,cct,wtw,k1,a1,k2,a2,ref,ls in cols:
    y=H-70
    for line in [f'{eye} {side}', f'LS: {ls}   Ref: {ref}', f'AL: {al} mm   SD: 9 µm', f'ACD: {acd} mm   LT: {lt} mm', f'CCT: {cct} µm   WTW: {wtw} mm', f'K1: {k1} D @ {a1}°   K2: {k2} D @ {a2}°']:
        c.drawString(x,y,line); y-=13
c.drawImage('oct_od.png',40,H-330,width=250,height=86); c.drawImage('oct_os.png',W/2+10,H-330,width=250,height=86)
c.drawImage('fr_od.png',40,H-480,width=160,height=118); c.drawImage('fr_os.png',W/2+10,H-480,width=160,height=118)
c.drawImage('fov.png',210,H-480,width=52,height=94); c.drawImage('fov.png',W/2+180,H-480,width=52,height=94)
c.save(); print('ok')
