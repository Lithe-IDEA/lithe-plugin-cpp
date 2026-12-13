"""Audit pinned build tool ZIPs. Pass a directory of downloads or use --fetch."""
import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import stat
import subprocess
import tempfile
from zipfile import ZipFile


ROOT = Path(__file__).resolve().parents[2]
PLATFORMS = {(os, arch) for os in ('macos', 'linux', 'windows') for arch in ('arm64', 'x86_64')}
WINDOWS = {p for p in PLATFORMS if p[0] == 'windows'}
EXPECTED = {
    'cmake': (['cmake', 'ctest'], PLATFORMS),
    'ninja': (['ninja'], PLATFORMS),
    'llvm-mingw': ([arch + '-w64-mingw32-' + cc for arch in ('x86_64', 'aarch64') for cc in ('clang', 'clang++')], WINDOWS),
    'zig': (['zig'], PLATFORMS - WINDOWS),
}


def check(condition, detail):
    if not condition:
        raise ValueError(detail)


def audit(path, installer, asset):
    size = path.stat().st_size
    check(0 < size <= 512 << 20, path)
    digest = hashlib.sha256()
    with path.open('rb') as stream:
        for chunk in iter(lambda: stream.read(1 << 20), b''):
            digest.update(chunk)
    check(digest.hexdigest() == asset['sha256'], f'digest mismatch for {path}')
    prefix = asset.get('stripPrefix', '')
    directory = PurePosixPath(prefix, installer['targets']['managed'].get('commandDirectory', ''))
    with ZipFile(path) as archive:
        entries = archive.infolist()
        expanded = sum(e.file_size for e in entries)
        check(len(entries) <= 50000 and expanded <= 4 << 30, path)
        files, dirs = set(), set()
        for entry in entries:
            name = entry.filename.rstrip('/')
            parts = name.split('/')
            check(len(name.encode()) <= 1024 and len(parts) <= 32, name)
            check(not re.search(r'[\\:\x00-\x1f\x7f]', name), name)
            for part in parts:
                check(part and not part.endswith(('.', ' ')), name)
                check(not re.fullmatch(r'con|prn|aux|nul|(?:com|lpt)[1-9]', part.split('.')[0], re.I), name)
            check(not prefix or name.startswith(prefix + '/') or (name == prefix and entry.is_dir()), name)
            mode = entry.external_attr >> 16
            check(stat.S_IFMT(mode) in (0, stat.S_IFREG, stat.S_IFDIR), name)
            key = name.lower()
            check(key not in files, name)
            if entry.is_dir():
                dirs.add(key)
            else:
                files.add(key)
            dirs.update(str(parent) for parent in PurePosixPath(key).parents if parent.parts)
        check(not files & dirs and len(files) + len(dirs) <= 50000, path)
        for command in installer['commands']:
            windows = asset['os'] == 'windows'
            exe = archive.getinfo(str(directory / (command + ('.exe' if windows else ''))))
            check(exe.file_size and (windows or exe.external_attr >> 16 & 0o111), exe.filename)
        check(archive.testzip() is None, path)
    print(path.name, size, expanded, len(entries), flush=True)


def verify(folder, fetch):
    manifest = json.loads((ROOT / 'plugin.json').read_text(encoding='utf-8'))
    check(manifest['requires']['commandInstallers'] == 1, 'installer version')
    installers = manifest['commandInstallers']
    check(len(installers) == len(EXPECTED) + 2 and {i['id'] for i in installers} == set(EXPECTED) | {'clangd', 'codelldb'}, 'installer IDs')
    for installer in installers:
        name = installer['id']
        if name not in EXPECTED:
            check('buildProvider' not in installer and installer['commands'] == [name], name)
            continue
        commands, platforms = EXPECTED[name]
        check(installer['buildProvider'] is True and installer['commands'] == commands, name)
        assets = installer['download']['artifacts']
        check(len(assets) == len(platforms) and {(a['os'], a['arch']) for a in assets} == platforms, name)
        for asset in assets:
            url = asset['url']
            check(asset['archive'] == 'zip' and url.startswith(('https://files.pythonhosted.org/packages/', 'https://github.com/')), url)
            path = folder / url.split('/')[-1]
            if fetch and not path.exists():
                subprocess.run(['curl', '-fsSL', '--proto', '=https', '--max-time', '150', '--max-filesize', str(512 << 20), '-o', str(path), url], check=True, timeout=160)
            audit(path, installer, asset)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument('--fetch', action='store_true')
    source.add_argument('--directory', type=Path)
    args = parser.parse_args()
    if args.fetch:
        with tempfile.TemporaryDirectory() as tmp:
            verify(Path(tmp), True)
    else:
        verify(args.directory, False)
