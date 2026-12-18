#!/usr/bin/env python3
"""Update a configured catalog source and prepare a validated inactive snapshot."""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time

SOURCE_ID = re.compile(r'^[a-z0-9][a-z0-9-]{0,40}$')
SNAPSHOT_NAME = re.compile(r'^[A-Za-z0-9][A-Za-z0-9._-]{0,100}$')
BRANCH = re.compile(r'^[A-Za-z0-9][A-Za-z0-9._/-]{0,100}$')
GITHUB_REPOSITORY = re.compile(r'^https://github\.com/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+(?:\.git)?$')
ENTITIES = ('brands', 'materials', 'material-packages', 'material-containers', 'wash-media')

def git(path, *args):
    return subprocess.check_output(['git', '-C', str(path), *args], text=True).strip()

def canonical_repository(value):
    value = value.strip()
    if value.startswith('git@github.com:'):
        value = 'https://github.com/' + value[len('git@github.com:'):]
    if value.endswith('.git'):
        value = value[:-4]
    if not GITHUB_REPOSITORY.fullmatch(value):
        raise ValueError('catalog sources must use a GitHub repository URL')
    return value.rstrip('/')

def load_source(config_path, source_id):
    registry = json.loads(config_path.read_text(encoding='utf-8'))
    if not isinstance(registry, dict):
        raise ValueError('catalog sources config must be an object')
    if registry.get('format') != 'meltstock-catalog-sources-v1':
        raise ValueError('unsupported catalog sources config')
    sources = registry.get('sources')
    if not isinstance(sources, dict) or not sources:
        raise ValueError('catalog source registry is empty')
    default_source = registry.get('default_source')
    if not isinstance(default_source, str):
        raise ValueError('catalog sources config has no valid default source')
    selected = source_id or default_source
    if not isinstance(selected, str) or selected not in sources or not SOURCE_ID.fullmatch(selected):
        raise ValueError('unknown catalog source: ' + str(selected))
    source = sources[selected]
    required = ('label', 'repository', 'branch', 'local_checkout', 'schema_commit')
    if not isinstance(source, dict) or any(not isinstance(source.get(key), str) or not source[key] for key in required):
        raise ValueError('invalid catalog source entry: ' + selected)
    if not BRANCH.fullmatch(source['branch']) or source['branch'].startswith('-'):
        raise ValueError('invalid source branch: ' + selected)
    if not re.fullmatch(r'[0-9a-f]{40}', source['schema_commit']):
        raise ValueError('invalid schema commit: ' + selected)
    canonical_repository(source['repository'])
    return selected, source

def check_source(config, project):
    checkout_rel = Path(config['local_checkout'])
    if checkout_rel.is_absolute() or '..' in checkout_rel.parts:
        raise ValueError('checkout must be a relative path inside meltstock')
    checkout = (project / checkout_rel).resolve()
    if not checkout.is_dir() or not checkout.is_relative_to(project.resolve()):
        raise ValueError('checkout must exist inside meltstock')
    if git(checkout, 'status', '--porcelain'):
        raise ValueError('source checkout has uncommitted changes')
    branch = git(checkout, 'branch', '--show-current')
    if branch != config['branch']:
        raise ValueError(f'wrong branch: {branch}')
    remote = git(checkout, 'remote', 'get-url', 'origin')
    if canonical_repository(remote) != canonical_repository(config['repository']):
        raise ValueError(f'unexpected origin remote: {remote}')
    schema_conf = (checkout / 'schema_version.conf').read_text(encoding='utf-8')
    if config['schema_commit'] not in schema_conf:
        raise ValueError('pinned schema commit mismatch')
    revision = git(checkout, 'rev-parse', 'HEAD')
    counts = {}
    for entity in ENTITIES:
        folder = checkout / 'data' / entity
        if not folder.is_dir():
            raise ValueError(f'missing {entity} directory')
        counts[entity] = sum(1 for p in folder.rglob('*.yaml') if p.is_file() and not p.is_symlink())
        if counts[entity] == 0:
            raise ValueError(f'empty catalog entity: {entity}')
    return checkout, revision, counts

def fetch_source(config, project):
    checkout, _, _ = check_source(config, project)
    fetch_env = os.environ.copy()
    fetch_env['GIT_TERMINAL_PROMPT'] = '0'
    fetch_env['GIT_SSH_COMMAND'] = 'ssh -oBatchMode=yes'
    subprocess.run(
        ['git', '-C', str(checkout), 'fetch', '--no-tags', 'origin', config['branch']],
        check=True,
        env=fetch_env,
        stdin=subprocess.DEVNULL,
    )
    fetched = git(checkout, 'rev-parse', 'FETCH_HEAD')
    schema_conf = subprocess.check_output(
        ['git', '-C', str(checkout), 'show', f'{fetched}:schema_version.conf'],
        text=True,
    )
    if config['schema_commit'] not in schema_conf:
        raise ValueError('upstream schema changed; update the pinned schema only after review')
    ancestry = subprocess.run(
        ['git', '-C', str(checkout), 'merge-base', '--is-ancestor', 'HEAD', fetched],
        check=False,
    )
    if ancestry.returncode != 0:
        raise ValueError('source branch is not a fast-forward; refusing to alter the checkout')
    if git(checkout, 'rev-parse', 'HEAD') != fetched:
        subprocess.run(
            ['git', '-C', str(checkout), 'merge', '--ff-only', fetched],
            check=True,
        )
    return check_source(config, project)

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--config', default='config/catalog-sources.json', help='trusted source registry')
    parser.add_argument('--source', help='source ID from the registry; defaults to its configured source')
    parser.add_argument('--fetch', action='store_true', help='fast-forward the clean local checkout from origin')
    parser.add_argument('--out', help='new snapshot directory; no activation')
    parser.add_argument('--python', default='reference/openprinttag-database/.venv/bin/python')
    parser.add_argument('--prepare', action='store_true')
    args = parser.parse_args()
    project = Path.cwd().resolve()
    config_path = (project / args.config).resolve()
    source_id, config = load_source(config_path, args.source)
    checkout, revision, counts = fetch_source(config, project) if args.fetch else check_source(config, project)
    print('Source selected:', source_id, '-', config['label'])
    print('Repository:', config['repository'], 'branch:', config['branch'])
    print('Checkout verified:', checkout)
    print('Commit:', revision)
    print('Counts:', counts)
    if not args.prepare:
        print('DRY RUN: no snapshot created or activated.')
        return
    snapshots = (project / 'catalog-snapshots').resolve()
    name = args.out or f'catalog-{source_id}-{time.strftime("%Y%m%dT%H%M%SZ", time.gmtime())}-{revision[:8]}'
    dest = (snapshots / name).resolve()
    if dest.parent != snapshots or not SNAPSHOT_NAME.fullmatch(name) or dest.exists():
        raise ValueError('output must be a new, directly named directory under catalog-snapshots')
    script = project / 'tools' / 'prepare-catalog.py'
    interpreter = Path(args.python)
    if not interpreter.is_absolute():
        interpreter = project / interpreter
    if not script.is_file() or not interpreter.is_file():
        raise ValueError('existing snapshot builder or venv missing')
    command = [str(interpreter), str(script), '--repo', str(checkout), '--out', str(dest),
               '--schema-commit', config['schema_commit'], '--allow-count-change',
               '--source-id', source_id, '--source-repository', config['repository'],
               '--source-branch', config['branch']]
    subprocess.run(command, check=True)
    manifest = json.loads((dest / 'manifest.json').read_text(encoding='utf-8'))
    if manifest['counts'] != counts or manifest['database_git_commit'] != revision:
        raise ValueError('snapshot manifest differs from verified source')
    dest.chmod(0o755)
    index_builder = project / 'tools' / 'build-catalog-indexes.py'
    subprocess.run(
        [sys.executable, str(index_builder), '--snapshot', str(dest),
         '--python', str(interpreter), '--exclusions', str(project / 'config/catalog-exclusions.json')],
        check=True,
        cwd=project,
    )
    switcher = project / 'tools' / 'catalog-switch.py'
    subprocess.run(
        [sys.executable, str(switcher), 'verify', '--root', str(snapshots), '--name', dest.name],
        check=True,
        cwd=project,
    )
    print('Prepared inactive, validated snapshot:', dest)
    print('Activate only after review with tools/catalog-switch.py; recreate the materials service afterwards.')

if __name__ == '__main__':
    try:
        main()
    except (ValueError, OSError, subprocess.CalledProcessError, KeyError, json.JSONDecodeError) as error:
        print('ERROR:', error, file=sys.stderr)
        sys.exit(1)
