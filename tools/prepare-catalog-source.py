#!/usr/bin/env python3
"""WEB-2d.1: verify a pinned fork checkout and prepare an inactive snapshot."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import sys


def git(path, *args):
    return subprocess.check_output(['git', '-C', str(path), *args], text=True).strip()


def check_source(config, project):
    if config.get('format') != 'meltstock-catalog-source-v1':
        raise ValueError('unsupported source config')
    checkout = (project / config['local_checkout']).resolve()
    if not checkout.is_dir() or not checkout.is_relative_to(project.resolve()):
        raise ValueError('checkout must exist inside meltstock')
    if git(checkout, 'status', '--porcelain'):
        raise ValueError('source checkout has uncommitted changes')
    branch = git(checkout, 'branch', '--show-current')
    if branch != config['branch']:
        raise ValueError(f'wrong branch: {branch}')
    remote = git(checkout, 'remote', 'get-url', 'origin')
    expected = config['repository']
    ssh = 'git@github.com:heiko-weber/openprinttag-database.git'
    if remote not in (expected, ssh):
        raise ValueError(f'unexpected origin remote: {remote}')
    schema_conf = (checkout / 'schema_version.conf').read_text(encoding='utf-8')
    if config['schema_commit'] not in schema_conf:
        raise ValueError('pinned schema commit mismatch')
    revision = git(checkout, 'rev-parse', 'HEAD')
    counts = {}
    for entity, expected_count in config['expected_counts'].items():
        folder = checkout / 'data' / entity
        if not folder.is_dir():
            raise ValueError(f'missing {entity} directory')
        counts[entity] = sum(1 for p in folder.rglob('*.yaml') if p.is_file() and not p.is_symlink())
        if counts[entity] != expected_count:
            raise ValueError(f'{entity}: {counts[entity]} != {expected_count}')
    return checkout, revision, counts


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--config', default='config/catalog-source.json')
    parser.add_argument('--out', help='new snapshot directory; no activation')
    parser.add_argument('--python', default='reference/openprinttag-database/.venv/bin/python')
    parser.add_argument('--prepare', action='store_true')
    args = parser.parse_args()
    project = Path.cwd().resolve()
    config = json.loads(Path(args.config).read_text(encoding='utf-8'))
    checkout, revision, counts = check_source(config, project)
    print('Source verified:', checkout)
    print('Commit:', revision)
    print('Counts:', counts)
    if not args.prepare:
        print('DRY RUN: no snapshot created or activated.')
        return
    if not args.out:
        parser.error('--out is required with --prepare')
    dest = (project / args.out).resolve()
    snapshots = (project / 'catalog-snapshots').resolve()
    if not dest.is_relative_to(snapshots) or dest == snapshots or dest.exists():
        raise ValueError('output must be a new directory under catalog-snapshots')
    script = project / 'tools' / 'prepare-catalog.py'
    interpreter = project / args.python
    if not script.is_file() or not interpreter.is_file():
        raise ValueError('existing snapshot builder or venv missing')
    # Existing builder reruns the official validator and checks the pinned schema.
    command = [str(interpreter), str(script), '--repo', str(checkout), '--out', str(dest),
               '--schema-commit', config['schema_commit'], '--allow-count-change']
    subprocess.run(command, check=True)
    manifest = json.loads((dest / 'manifest.json').read_text(encoding='utf-8'))
    if manifest['counts'] != counts or manifest['database_git_commit'] != revision:
        raise ValueError('snapshot manifest differs from verified source')
    # mkdtemp in the original builder creates 0700. Allow read-only container traversal.
    dest.chmod(0o755)
    print('Prepared inactive snapshot:', dest)
    print('No Docker volume, current symlink or running container changed.')


if __name__ == '__main__':
    try:
        main()
    except (ValueError, OSError, subprocess.CalledProcessError, KeyError) as error:
        print('ERROR:', error, file=sys.stderr)
        sys.exit(1)
