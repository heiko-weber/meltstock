#!/usr/bin/env python3
"""Guarded application of reviewed ROSA3D duplicate removals in a local Git branch."""
import argparse
import json
import pathlib
import subprocess
import sys
import yaml

BRANCH = 'fix/rosa3d-abs-matt-duplicates'

def git(repo, *args):
    return subprocess.check_output(['git', '-C', str(repo), *args], text=True).strip()

def plan(repo, report):
    if git(repo, 'branch', '--show-current') != BRANCH:
        raise ValueError('wrong Git branch')
    if git(repo, 'status', '--porcelain'):
        raise ValueError('working tree is not clean')
    obj = json.loads(report.read_text(encoding='utf-8'))
    candidates = obj.get('candidates', [])
    if obj.get('candidate_count') != 17 or len(candidates) != 17:
        raise ValueError('expected exactly 17 candidates')
    removals = []
    for item in candidates:
        old = pathlib.PurePosixPath(item['delete_candidate'])
        new = pathlib.PurePosixPath(item['keep_candidate'])
        for path in (old, new):
            if path.is_absolute() or '..' in path.parts or not str(path).startswith('data/'):
                raise ValueError('unsafe candidate path')
        if old == new or old in removals:
            raise ValueError('duplicate or identical candidate')
        if item.get('external_references'):
            raise ValueError('external references require review')
        if not item.get('same_uuid') or (item.get('kind') == 'package' and not item.get('same_gtin')):
            raise ValueError('identity mismatch')
        a, b = repo / old, repo / new
        if not a.is_file() or not b.is_file() or a.is_symlink() or b.is_symlink():
            raise ValueError('missing/symlinked candidate')
        da = yaml.safe_load(a.read_text(encoding='utf-8'))
        db = yaml.safe_load(b.read_text(encoding='utf-8'))
        if not isinstance(da, dict) or not isinstance(db, dict):
            raise ValueError('invalid YAML mapping')
        if not da.get('uuid') or da.get('uuid') != db.get('uuid'):
            raise ValueError('live UUID mismatch')
        if item.get('kind') == 'package' and (not da.get('gtin') or da.get('gtin') != db.get('gtin')):
            raise ValueError('live GTIN mismatch')
        if da.get('slug') != item.get('old_slug') or db.get('slug') != item.get('new_slug'):
            raise ValueError('live slug mismatch')
        removals.append(old)
    return removals

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--repo', required=True)
    parser.add_argument('--report', required=True)
    parser.add_argument('--apply', action='store_true', help='stage removals with git rm after all checks')
    args = parser.parse_args()
    repo = pathlib.Path(args.repo).resolve()
    paths = plan(repo, pathlib.Path(args.report).resolve())
    print('Verified removal candidates:', len(paths))
    for path in paths:
        print('  ', path)
    if args.apply:
        subprocess.run(['git', '-C', str(repo), 'rm', '--', *(str(p) for p in paths)], check=True)
        print('Removals staged. NOT committed or pushed.')
    else:
        print('DRY RUN: no files changed. Add --apply only after review.')

if __name__ == '__main__':
    try: main()
    except (ValueError, OSError, KeyError, yaml.YAMLError, subprocess.CalledProcessError) as error:
        print('ERROR:', error, file=sys.stderr)
        sys.exit(1)
