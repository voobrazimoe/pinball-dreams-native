"""Unpack an ISO 9660 image (2048 or raw 2352-byte sectors) into a folder.

Usage: python3 isox.py game.gog game
"""
import sys,os,struct
img,out=sys.argv[1],sys.argv[2]
f=open(img,'rb'); size=os.path.getsize(img)
def detect():
    for ss,off in ((2352,16),(2352,24),(2048,0)):
        f.seek(16*ss+off); d=f.read(6)
        if d[1:6]==b'CD001': return ss,off
    raise SystemExit('no iso')
ss,off=detect(); print('sector',ss,off)
def rd(lba,n):
    b=bytearray()
    for i in range((n+2047)//2048):
        f.seek((lba+i)*ss+off); b+=f.read(2048)
    return bytes(b[:n])
pvd=rd(16,2048); root=pvd[156:190]
def walk(rec,path):
    lba,ln=struct.unpack_from('<I',rec,2)[0],struct.unpack_from('<I',rec,10)[0]
    data=rd(lba,ln); i=0
    while i<len(data):
        l=data[i]
        if l==0: i=(i//2048+1)*2048; continue
        r=data[i:i+l]; i+=l
        nl=r[32]; name=r[33:33+nl]
        if name in (b'\0',b'\1'): continue
        name=name.decode('latin1').split(';')[0]
        p=os.path.join(path,name)
        if r[25]&2: os.makedirs(p,exist_ok=True); walk(r,p)
        else:
            flba,fl=struct.unpack_from('<I',r,2)[0],struct.unpack_from('<I',r,10)[0]
            open(p,'wb').write(rd(flba,fl))
os.makedirs(out,exist_ok=True); walk(root,out)
