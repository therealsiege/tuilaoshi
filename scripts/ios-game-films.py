#!/usr/bin/env python3
"""Plays chapter 1's two painted films of Monkey again: bursting out of the
rock, and jumping through the waterfall. The built game carries both, but shows
scenes of its own in their place; those still play where a film can't.

  scripts/ios-game-films.py [FOLDER]     default: ios/chapter

scripts/ios-game.py runs this on every game it packs. Every edit fits or nothing
is written, and a second run changes nothing.
"""
import sys
from pathlib import Path

folder = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent.parent / 'ios' / 'chapter'
MARK = 'const filmIn='


def fail(why):
    sys.exit(f'ios-game-films: {why}')


# The way in, as the film shows it. Behind the film Monkey is put where its last
# picture has him: in the great hall, turned to you, arms open. The camera stays
# on him for the question that follows (let go, it ends up behind the scribe), and
# on a wide screen it looks down a little, so the words don't cover him.
FILM_IN = '''const filmIn=K0=>{const X=CAVE,y=K0[1];return through(2,{end:FILM3,F0:LEAP.F,t:.9,next(){tall||shot([X+.35,y+1.28,K0[2]+4.9],[X+.26,y+.45,K0[2]],{t:1.6,ease:1.6,f:cam.fov})},OUT:[[X+.35,y+1.28,K0[2]+4.9],[X+.26,y+1.51,K0[2]]],stage(){
  toCave();rest(king);king.mv=null;pet.arc=null;pet.pose='idle';pet.pv=1;pet.p.set(...K0);pet.h=0;pet.stay=true;pet.open=1;me.p.set(X-.5,floorAt(X-.5,2.9,3,.1)[0],2.9);me.h=Math.PI;me.busy='look';view.d=5}})};
'''

EDITS = [
    # The rock: the film, and the game's own scene only if the film can't play.
    ("const painted=()=>location.hash=='#film';", 'const painted=()=>true;'),
    ('if(!painted())return birth(shake);if(film===null)await until(()=>film!==null);',
     'if(film===null)await until(()=>film!==null);if(!film)return birth(shake);'),
    # The bow that follows comes once the film's own screen is put away.
    ('pet.hail=pet.brim=0});await wait(.7);return}', 'pet.hail=pet.brim=0});await wait(2.7);return}'),
    ('if(!painted())await BEATS.bow();else await w', 'await BEATS.bow()'),
    # The waterfall.
    ('const theatre={clock,', FILM_IN + 'const theatre={clock,'),
    ('await wayIn(K0);', 'if(!await filmIn(K0))await wayIn(K0);'),
]

# Later chapters' game files can carry chapter 1's code too: only the one its page loads counts.
page = (folder / 'c1.html').read_text(encoding='utf8')
games = [f for f in folder.glob('s/game.*.js') if f.name in page and 'const FILM3=' in f.read_text(encoding='utf8')]
if len(games) != 1:
    fail(f"{len(games)} of the game files {folder}/c1.html loads have the waterfall film, not one")
text = games[0].read_text(encoding='utf8')
if MARK in text:
    print('ios-game-films: the films are in already')
    sys.exit()
for old, new in EDITS:
    if text.count(old) != 1:
        fail(f'{games[0].name}: "{old[:70]}" is there {text.count(old)} times, not once; update this script')
    text = text.replace(old, new)
games[0].write_text(text, encoding='utf8')
print("ios-game-films: chapter 1 plays Monkey's two films")
