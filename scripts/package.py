#!/usr/bin/env python3
"""Create uploadable sources plus an optional, separately built Linux release."""
from pathlib import Path
import argparse
import hashlib
import io
import json
import tarfile
import zipfile


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--out', default='../artifacts')
    parser.add_argument('--binary', help='optional prebuilt Linux AMD64 executable')
    parser.add_argument('--version', default='0.2.0', help='version label in the binary release notes')
    args = parser.parse_args()
    project = Path(__file__).resolve().parents[1]
    out = Path(args.out).resolve()
    out.mkdir(parents=True, exist_ok=True)
    archive = out / 'battlesnake-ifilippenkov-source.zip'
    excluded = {'bin', '.git', '.tools', '.cache', '__pycache__'}
    count = 0
    with zipfile.ZipFile(archive, 'w', zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for p in sorted(project.rglob('*')):
            if not p.is_file() or p.is_symlink() or out == p or out in p.parents:
                continue
            rel = p.relative_to(project)
            if excluded.intersection(rel.parts) or p.name == '.env' or p.suffix in {'.pyc', '.zip', '.gz'}:
                continue
            z.write(p, 'battlesnake-hillclimb/' + rel.as_posix())
            count += 1
    with zipfile.ZipFile(archive) as z:
        assert z.testzip() is None
        for name in ('go.mod', 'cmd/snake/main.go', 'render.yaml', '.github/workflows/ci.yml', 'START_HERE.md'):
            assert 'battlesnake-hillclimb/' + name in z.namelist()
    outputs = [archive]
    if args.binary:
        binary = Path(args.binary).resolve()
        release = out / 'cobalt-coil-linux-amd64.tar.gz'
        with tarfile.open(release, 'w:gz') as t:
            t.add(binary, arcname='cobalt-coil')
            t.add(project / 'configs/champion.json', arcname='configs/champion.json')
            t.add(project / 'LICENSE', arcname='LICENSE')
            notes = ('Cobalt Coil ' + args.version + ', Linux x86_64.\nRun: ./cobalt-coil\n'
                     'API: http://localhost:8080\nOptional: WEIGHTS_FILE=configs/champion.json ./cobalt-coil\n'
                     'The server uses one CPU thread. Full source and deployment steps are in the source ZIP.\n'
                     'No public server or registered Battlesnake is created by extracting this release.\n').encode()
            info = tarfile.TarInfo('RUN.txt')
            info.size = len(notes)
            t.addfile(info, io.BytesIO(notes))
        outputs.append(release)
    hashes = [hashlib.sha256(p.read_bytes()).hexdigest() + '  ' + p.name for p in outputs]
    (out / 'SHA256SUMS').write_text('\n'.join(hashes) + '\n')
    print(json.dumps({'source_files': count, 'outputs': [{'name': p.name, 'bytes': p.stat().st_size} for p in outputs]}, indent=2))


if __name__ == '__main__':
    main()
