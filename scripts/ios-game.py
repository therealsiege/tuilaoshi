#!/usr/bin/env python3
"""Puts the 3D game (every chapter, its map and its films) in ios/chapter, for
the app to carry. The files stay out of git; the app plays them with no network.

  scripts/ios-game.py PATH_TO_WHOLE_GAME [OUT]

PATH_TO_WHOLE_GAME holds game/ (the built pages), sites/N/ (the chapters'
films) and films.json (which film each /_blob/ address is). OUT is ios/chapter
unless you name another folder. Needs npm, for three.js.
ART=FOLDER in the environment names the new people, houses and props; see
ios-game-art.py and ios-game-elder.py.
"""
import hashlib, json, os, re, shutil, subprocess, sys, tempfile
from pathlib import Path

THREE = '0.187.0'
CDN = f'https://cdn.jsdelivr.net/npm/three@{THREE}/'
MARK = 'game.json'  # only a folder with this in it is ever replaced


def fail(why):
    sys.exit(f'ios-game: {why}')


def swap(text, old, new, where):
    if text.count(old) != 1:
        fail(f'{where}: "{old[:60]}" is there {text.count(old)} times, not once; update this script')
    return text.replace(old, new)


def films(src, out, text):
    """Puts each film a page asks the asset store for beside the game."""
    by_id = {v: k for k, v in json.loads((src / 'films.json').read_text()).items()}
    if not films.files:
        for f in (src / 'sites').glob('*/*.mp4'):
            films.files[hashlib.sha256(f.read_bytes()).hexdigest()[:8]] = f

    def local(m):
        key = by_id.get(m[1])
        if key not in films.files:
            fail(f'no film in sites/ for /_blob/{m[1]}')
        f = films.files[key]
        name = f'film.{key}.mp4'
        if not (out / 's' / name).exists():
            shutil.copyfile(f, out / 's' / name)
        return f's/{name}'
    return re.sub(r'/_blob/([0-9a-f]+)', local, text)


films.files = {}


def three(out):
    """three.js itself, and the add-ons the game loads with what they load."""
    with tempfile.TemporaryDirectory() as tmp:
        subprocess.run(['npm', 'pack', '--silent', f'three@{THREE}'], cwd=tmp, check=True, stdout=subprocess.DEVNULL)
        subprocess.run(['tar', '-xzf', f'three-{THREE}.tgz'], cwd=tmp, check=True)
        pkg = Path(tmp) / 'package'
        to = out / 'three'
        to.mkdir()
        for f in ('three.module.js', 'three.core.js'):
            shutil.copyfile(pkg / 'build' / f, to / f)
        shutil.copyfile(pkg / 'LICENSE', to / 'LICENSE')
        jsm = pkg / 'examples' / 'jsm'
        want = set()
        for f in (out / 's').glob('*.js'):
            want |= set(re.findall(r'''three/addons/([\w./-]+\.js)''', f.read_text(encoding='utf8')))
        done = set()
        while want:
            f = want.pop()
            done.add(f)
            code = (jsm / f).read_text(encoding='utf8')
            (to / 'jsm' / f).parent.mkdir(parents=True, exist_ok=True)
            (to / 'jsm' / f).write_text(code, encoding='utf8')
            for g in re.findall(r'''(?:from|import)\s*\(?\s*['"](\.[^'"]+)['"]''', code):
                g = os.path.normpath(os.path.join(os.path.dirname(f), g))
                if g not in done:
                    want.add(g)
        # The packed pictures' unpacker, which KTX2Loader finds beside itself.
        if 'loaders/KTX2Loader.js' in done:
            shutil.copytree(jsm / 'libs' / 'basis', to / 'jsm' / 'libs' / 'basis',
                            ignore=lambda d, names: [n for n in names if n not in ('basis_transcoder.js', 'basis_transcoder.wasm')])
        return sorted(done)


def main():
    if len(sys.argv) not in (2, 3):
        sys.exit(__doc__)
    src = Path(sys.argv[1]).resolve()
    out = Path(sys.argv[2]).resolve() if len(sys.argv) == 3 else Path(__file__).resolve().parent.parent / 'ios' / 'chapter'
    if not (src / 'game' / 'index.html').is_file():
        fail(f'{src} has no game/index.html')
    if out.exists():
        ours = (out / MARK).is_file() or (out / 'three' / 'three.module.js').is_file()
        if any(out.iterdir()) and not ours:
            fail(f"{out} holds files this script didn't put there; move them first")
        shutil.rmtree(out)
    shutil.copytree(src / 'game', out)

    pages = sorted(out.glob('c*.html'), key=lambda p: int(re.sub(r'\D', '', p.stem)))
    for page in pages:
        t = films(src, out, page.read_text(encoding='utf8'))
        t = swap(t, CDN + 'build/three.module.js', './three/three.module.js', page.name)
        t = swap(t, CDN + 'examples/jsm/', './three/jsm/', page.name)
        page.write_text(t, encoding='utf8')

    # The shell speaks of a web page's troubles; the app has none of them.
    shell = out / 'index.html'
    t = shell.read_text(encoding='utf8')
    t = re.sub(r'<meta name="claude:search"[^>]*>\n?', '', t)
    t = swap(t, 'This is taking a while. Check the connection, or go back and try again.',
             'This is taking a while. Go back and try again.', 'index.html')
    t = swap(t, 'The road goes on. The next chapters are still being painted.', 'The road goes on to the west.', 'index.html')
    shell.write_text(t, encoding='utf8')

    # The top bar already keeps clear of the notch. Its book and sound buttons
    # did so again, which put them under the map button on an upright iPhone.
    for f in out.glob('s/look.*.css'):
        t = swap(f.read_text(encoding='utf8'), 'top:max(8px,env(safe-area-inset-top))', 'top:8px', f.name)
        f.write_text(t, encoding='utf8')

    # The clean look goes in here, since the game's source isn't in this repo.
    subprocess.run([sys.executable, Path(__file__).with_name('ios-game-look.py'), out], check=True)
    if os.environ.get('ART'):
        subprocess.run([sys.executable, Path(__file__).with_name('ios-game-art.py'), os.environ['ART'], out], check=True)
    else:
        print('ios-game: no ART folder named, so the old people and houses stay')
    subprocess.run([sys.executable, Path(__file__).with_name('ios-game-scenery.py'), out], check=True)
    subprocess.run([sys.executable, Path(__file__).with_name('ios-game-sound.py'), out], check=True)
    if os.environ.get('ART'):
        subprocess.run([sys.executable, Path(__file__).with_name('ios-game-elder.py'), os.environ['ART'], out], check=True)
    subprocess.run([sys.executable, Path(__file__).with_name('ios-game-films.py'), out], check=True)

    addons = three(out)
    (out / MARK).write_text(json.dumps({'chapters': len(pages), 'three': THREE}) + '\n')

    # A comment may name an address; nothing may load from one.
    for f in [*out.glob('*.html'), *out.glob('s/*.js'), *out.glob('s/*.css')]:
        if re.search(r'''(?:src|href|from|import|url|fetch)\s*[=(:]*\s*["'`]?(?:https?:)?//[a-z]''', f.read_text(encoding='utf8')) or '/_blob/' in f.read_text(encoding='utf8'):
            fail(f'{f.name} still loads something from the network')
    size = sum(f.stat().st_size for f in out.rglob('*') if f.is_file())
    print(f'{out}: {len(pages)} chapters, {len(list(out.glob("s/film.*")))} films, {len(addons)} three.js add-ons, {size / 1e6:.0f} MB')


main()
