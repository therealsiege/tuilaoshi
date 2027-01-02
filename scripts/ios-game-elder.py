#!/usr/bin/env python3
"""Puts the older Monkey King in the built 3D game from chapter 5: thin and in
leaves after his years under the mountain, and the warrior in armour from the
moment he puts on the red clothes. His painted face, his eyes, his hair and his
tail all move. In chapters 1 to 4 he stays the small young Monkey he was, with a
gold crown in heaven (chapter 3) in place of the official's hat and softer wet
fur.

  scripts/ios-game-elder.py ART [FOLDER]     FOLDER is ios/chapter by default

ART holds the two bodies and their painted faces (elder-young*, elder-warrior*).
They stay out of git like the game itself. Run it after ios-game-sound.py;
ios-game.py does all of them when its ART variable names the folder. Every change
fits or nothing is written, and a second run changes nothing.

The moves, the words and the places stay as they were. What he wears on his head
is made to fit him, and cameras that look at his face look a little higher.
"""
import re
import shutil
import sys
from pathlib import Path

if len(sys.argv) not in (2, 3):
    sys.exit(__doc__)
here = Path(__file__).resolve().parent
art = Path(sys.argv[1])
folder = Path(sys.argv[2]) if len(sys.argv) == 3 else here.parent / 'ios' / 'chapter'
ready = {}   # path: its new text
copies = {}  # path in the game: the file in ART that goes there


def fail(why):
    sys.exit(f'ios-game-elder: {why}')


def text(f):
    if f not in ready:
        if not f.is_file():
            fail(f'no {f}')
        ready[f] = f.read_text(encoding='utf8')
    return ready[f]


def change(f, old, new):
    t = text(f)
    if t.count(old) != 1:
        fail(f'{f.name}: "{old[:80]}" is there {t.count(old)} times, not once; update this script')
    ready[f] = t.replace(old, new)


def page(n):
    return folder / f'c{n}.html'


def named(n, name):
    """Where chapter n keeps the file it calls name."""
    at = set(re.findall(rf'"(?:\./)?{re.escape(name)}":"(?:\./)?(s/[^"]+)"', text(page(n))))
    if len(at) != 1:
        fail(f'c{n}.html names {name} {len(at)} times; update this script')
    return folder / at.pop()


def add(n, names):
    """New files for chapter n, listed where the chapter and the map page look for them."""
    change(page(n), 'NAMES={', 'NAMES={' + ''.join(f'"{x}":"s/{x}",' for x in names if not x.endswith('.js')))
    change(page(n), '"imports":{', '"imports":{' + ''.join(f'"./{p}{x}":"./s/{x}",' for x in names if x.endswith('.js') for p in ('', 's/')))
    f = folder / 'index.html'
    t = text(f)
    a = t.index(f'{{"n":{n},"key"')
    b = t.find('{"n":', a + 1)
    b = len(t) if b < 0 else b
    want = f'"{named(n, "world.js").relative_to(folder).as_posix()}"'
    if t[a:b].count(want) != 1:
        fail(f'index.html lists {want} {t[a:b].count(want)} times for chapter {n}; update this script')
    ready[f] = t[:a] + t[a:b].replace(want, ','.join([want, *(f'"s/{x}"' for x in names)])) + t[b:]


if 'elder.js' in text(page(8)):
    print('ios-game-elder: already there')
    sys.exit()

# ===== His files: the body in leaves in chapter 5, the warrior's in 5 to 8.
# Chapter 3 wants only the crown, which elder.js makes
FILES = ('.js', '.jpg', '-faces.jpg', '-faces-a.jpg', '-iris.png', '-white.jpg')
for who in ('young', 'warrior'):
    for x in FILES:
        if not (art / f'elder-{who}{x}').is_file():
            fail(f'no elder-{who}{x} in {art}')
        copies[folder / 's' / f'elder-{who}{x}'] = art / f'elder-{who}{x}'
add(3, ['elder.js'])
for n in range(5, 9):
    add(n, ['elder.js', *(f'elder-{who}{x}' for who in ('young', 'warrior') if who == 'warrior' or n == 5 for x in FILES)])

# ===== The cast: he is made where the last close-up Monkey was. That one stays
# in chapters 1 to 4 (chapters 4 and 5 share this file).
LOAD = (
    "const EL=await import('./elder.js'),el8=async n=>{const m=await import('./elder-'+n+'.js'),pic=x=>ld.loadAsync('elder-'+n+x),"
    "[c,f,fa,iris,white]=await Promise.all(['.jpg','-faces.jpg','-faces-a.jpg','-iris.png','-white.jpg'].map(pic));"
    "for(const t of[f,fa,iris,white])t.colorSpace=T.NoColorSpace;f.anisotropy=fa.anisotropy=4;"
    "const K=await EL.kit(n,m.KINGLY,m.KINGLY_DATA,flat(c),{iris,white}),L={ms:[.5,.62,1,.2],mo:[.5,.62,.1,.9],mz:[.5,.68,.25,.15]};"
    "K.rm=EL;K.face={uFaces:{value:f},uFaceA:{value:fa},uFaceC:{value:V3(...EL.WHO[n].face)},...mouthAt(L),lips:L};smooth(K);return K};"
    "const[h8,g8]=await Promise.all(['young','warrior'].filter(n=>NAMES['elder-'+n+'.jpg']).map(el8));k[1].hero=h8;if(g8){h8.next=g8;g8.next=h8}"
)
for f in {named(n, 'people.js') for n in range(5, 9)}:
    t = text(f)
    start, end = 'k[1].rich=await RM.kit(', 'k[1].rich.face=k[1].face'
    if t.count(start) != 1 or end not in t[t.index(start):]:
        fail(f'{f.name}: no close-up Monkey; update this script')
    a = t.index(start)
    b = t.index(';', t.index(end, a)) + 1
    ready[f] = t[:a] + 'if(CH.n<5){' + t[a:b] + '}else{' + LOAD + '}' + t[b:]
    change(f, 'if(k.rich&&!far)k=k.rich;', 'if(!far)k=k.hero||k.rich||k;')
    # his own tail is longer and slimmer
    change(f, 'L=.66/N;', 'L=(o.k.rm?.girth?o.k.H.bones[0][2][1]*.0145:.66)/N;')
    change(f, 'L/.66*1.15', '1.15/N')
    change(f, 'RM.girth(u,a)', '(o.k.rm?.girth||RM.girth)(u,a)')

# ===== The small young Monkey's wet fur (chapters 1 and 3) shone like metal: as
# soft now as the older one's
for n in (1, 3):
    WET = 'a.wetU.value=ease(clamp(w*1.6,0,1));'
    change(named(n, 'monkey.js'), WET, WET[:-1] + '*.4;')

# ===== The cameras were set for a face .62 m up. Those that look at him look
# as much higher as his face is now.
SHOT = 'const shot=(p,l,o={})=>{'
LIFT = (
    "{const W8=king.k.W,y8=l[1]-pet.p.y;if(W8&&king.g.visible&&y8>.3&&y8<1&&Math.hypot(l[0]-pet.p.x,l[2]-pet.p.z)<.6){"
    "const r8=(W8.face[0]*1.05-.62)*Math.min(1,(y8-.3)*5);l=[l[0],l[1]+r8,l[2]];p=[p[0],p[1]+r8*.85,p[2]]}}"
)
HOLD = 'const h=loc(c,hr,hu,hf);hand(king'  # the staff, held at the length of his arms
games = {n: named(n, 'game.js') for n in (3, 5, 6, 7, 8)}
for n, f in games.items():
    if n < 5:
        continue
    change(f, SHOT, SHOT + LIFT)
    if HOLD in text(f):
        change(f, HOLD, 'const A8=king.k.W?.arm||1,h=loc(c,hr*A8,hu*A8,hf*A8);hand(king')


def press(x, y, kind, at, turn, r):
    """A hat (x) or a wreath (y) of this size holds down the hair in it."""
    return f'{kind}.uHold.value.set({x},{y});{kind}.uHat.value.compose({at},{turn},V3({r},{r},{r})).invert()'


# ===== What he wears on his head
# chapter 3: no official's cap for him but a small gold crown, which flies off
# when he gets angry. The officials of heaven keep their caps
change(games[3], "HV.cap=wear(king,capGeo(.92,'#3a2a34'))", 'HV.cap=crowned(king)')
change(games[3], "const hat=mesh(capGeo(.92,'#3a2a34'),P.mPlain,scene,1),", 'const hat=EL.crown(scene);hat.scale.setScalar(1.3);const ')
change(games[3], "import*as T from'three';", "import*as T from'three';import*as EL from'./elder.js';")
change(games[3], 'function hatStep(){', 'function crowned(a){const h=wear(a,new T.BufferGeometry());scene.remove(h.o);h.o=EL.crown(scene);return h}\nfunction hatStep(){')
UP = 'if(h.up)h.o.position.add(V3(0,h.up,0))'
change(games[3], UP, UP + ';if(h.a==king){const o=h.o,R=EL.uWorn;o.position.add(V3(0,.128,.006).applyQuaternion(o.quaternion));o.scale.multiplyScalar(1.3);EL.sway(o);'
       + press(1, 0, 'R', 'V3(0,-.142,0).applyQuaternion(o.quaternion).add(o.position)', 'o.quaternion', '.15').replace('V3(.15,.15,.15)', 'V3(.29,.172,.29)') + '}')
# chapter 5: the village hat and the gold band. His own red scarf
# is painted on, so the loose one stays away
g = games[5]
change(g, 'r.m.visible=!!W.red&&on;if(!W.red||!on)continue;', 'const red=W.red&&on&&!king.k.W;r.m.visible=!!red;if(!red)continue;')
change(g, 'const HATY=[.17,-.01,.92],BANDY=[.165,-.01,.62];', 'const HATY=[.185,.05,.56],BANDY=[.170,.045,.41];')
ON = '.add(V3(Math.sin(pet.h)*y[1],0,Math.cos(pet.h)*y[1]))'
change(g, ON + ';const q=king', ';const q=king')
change(g, ';o.quaternion.copy(q);o.scale.setScalar(y[2]*(k==',
       ';o.position.add(king.hq?V3(0,0,y[1]).applyQuaternion(q):V3(Math.sin(pet.h)*y[1],0,Math.cos(pet.h)*y[1]));o.quaternion.copy(q);o.scale.setScalar(y[2]*(k==')
change(g, '*9)):1))}', '*9)):1));if(R8){if(k==\'hat\'){' + press(1, 0, 'R8', 'o.position', 'o.quaternion', '.172') + '}else{o.scale.x*=.87;o.scale.z*=.86;'
       + press(0, 1, 'R8', 'o.position', 'o.quaternion', '.107').replace('V3(.107,.107,.107)', 'V3(.093,.107,.092)') + '}}}')
# and the red clothes make him the warrior
change(g, 'HV.worn=dt=>{', "HV.worn=dt=>{if(king.k.next&&king.k.who!=(HV.wear.red?'warrior':'young'))king.k.rm.become(king,king.k.next);"
       'const R8=king.k.rm?.uWorn;R8?.uHold.value.set(0,0);')
# chapter 7: the bride's hair, veil and dress
g = games[7]
SIZE = 'H.scale.setScalar(o.hs||1);'
change(g, SIZE, SIZE + 'if(king.k.W){const R=king.k.rm.uWorn;H.scale.setScalar(.74);veil.scale.set(1.24,1.04,1.16);H.quaternion.multiply(king.hq);'
       'H.position.add(V3(0,-.012,.034).applyQuaternion(H.quaternion));'
       + press('hair.visible?1:0', 0, 'R', 'V3(0,.10,-.02).applyQuaternion(H.quaternion).add(H.position)', 'H.quaternion', '.15') + '}')
change(g, 'king.tail.m.forEach(q=>q.visible=!o.on||!!o.tail);if(!G.visible)return;',
       'king.tail.m.forEach(q=>q.visible=!o.on||!!o.tail);if(!G.visible){king.k.rm?.uWorn.uHold.value.set(0,0);return}')
change(g, 'V3(0,.085*U1,0)', 'V3(0,(king.k.W?.15:.085)*U1,0)')
change(g, 'lerp(.150,.27+gap*.32,k)', 'lerp(king.k.W?.185:.150,.27+gap*.32,k)')
change(g, 'lerp(.128,.235,k)', 'lerp(king.k.W?.180:.128,king.k.W?.30:.235,k)')

for f, t in ready.items():
    f.write_text(t, encoding='utf8')
for to, f in copies.items():
    shutil.copyfile(f, to)
shutil.copyfile(here / 'ios-game-elder.js', folder / 's' / 'elder.js')
print(f'ios-game-elder: {len(copies) + 1} files put in {folder}')
