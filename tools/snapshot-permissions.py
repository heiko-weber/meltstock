#!/usr/bin/env python3
"""Audit/fix traversal rights on a prepared, immutable meltstock snapshot."""
import argparse
import json
import os
from pathlib import Path
import stat
import sys

def audit(root: Path, apply: bool = False):
    root = root.resolve(strict=True)
    manifest = root / 'manifest.json'
    if not manifest.is_file() or manifest.is_symlink():
        raise ValueError('snapshot manifest missing or symlinked')
    metadata = json.loads(manifest.read_text(encoding='utf-8'))
    if metadata.get('format') != 'meltstock-catalog-snapshot-v1':
        raise ValueError('unrecognized snapshot format')
    dirs = [root]
    for folder, names, files in os.walk(root, followlinks=False):
        current = Path(folder)
        for name in names:
            item = current / name
            if item.is_symlink():
                raise ValueError(f'symlink directory rejected: {item}')
            dirs.append(item)
    issues = []
    for folder in dirs:
        mode = stat.S_IMODE(folder.stat().st_mode)
        if mode & 0o022:
            raise ValueError(f'group/other-writable snapshot directory: {folder}')
        if mode & 0o005 != 0o005:
            issues.append({'path': str(folder), 'before': oct(mode), 'after': oct(mode | 0o005)})
            if apply:
                folder.chmod(mode | 0o005)
    return issues

def main():
    p = argparse.ArgumentParser()
    p.add_argument('--snapshot', required=True)
    p.add_argument('--apply', action='store_true')
    a = p.parse_args()
    issues = audit(Path(a.snapshot), a.apply)
    print(json.dumps({'mode': 'apply' if a.apply else 'audit', 'directories_requiring_traversal': issues}, indent=2))
    print('Material YAML files and manifest contents were not changed.')
if __name__ == '__main__':
    try: main()
    except (ValueError, OSError, json.JSONDecodeError) as e:
        print('ERROR:', e, file=sys.stderr)
        sys.exit(1)
