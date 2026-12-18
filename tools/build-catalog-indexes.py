#!/usr/bin/env python3
"""Build and atomically publish all derived indexes for one catalog snapshot."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

INDEX_FILES = (
    'material-uuid-index.json',
    'material-search-index.json',
    'material-details-index.json',
)


def digest(path):
    hasher = hashlib.sha256()
    with path.open('rb') as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b''):
            hasher.update(chunk)
    return hasher.hexdigest()


def build(snapshot, python, exclusions, project):
    snapshot = snapshot.resolve()
    snapshots = (project / 'catalog-snapshots').resolve()
    if not snapshot.is_dir() or snapshot.parent != snapshots:
        raise ValueError('snapshot must be a directory directly under catalog-snapshots')
    snapshot_manifest = json.loads((snapshot / 'manifest.json').read_text(encoding='utf-8'))
    if (not isinstance(snapshot_manifest, dict)
            or snapshot_manifest.get('format') != 'meltstock-catalog-snapshot-v1'):
        raise ValueError('unexpected snapshot manifest format')
    database_commit = snapshot_manifest.get('database_git_commit')
    if not isinstance(database_commit, str) or not database_commit:
        raise ValueError('snapshot manifest is missing its database commit')
    indexes = snapshot / 'indexes'
    if indexes.exists():
        raise ValueError('snapshot already has an indexes directory; refusing overwrite')
    stage = Path(tempfile.mkdtemp(prefix='.indexes-', dir=snapshot))
    try:
        uuid_index = stage / INDEX_FILES[0]
        search_index = stage / INDEX_FILES[1]
        details_index = stage / INDEX_FILES[2]
        subprocess.run(
            [str(python), str(project / 'tools/catalog-exclusions.py'),
             '--data', str(snapshot / 'data'), '--rules', str(exclusions), '--out', str(uuid_index)],
            check=True,
            cwd=project,
        )
        subprocess.run(
            [str(python), str(project / 'tools/build-search-index.py'),
             '--uuid-index', str(uuid_index), '--snapshot', str(snapshot), '--out', str(search_index)],
            check=True,
            cwd=project,
        )
        subprocess.run(
            [str(python), str(project / 'tools/build-material-details.py'),
             '--index', str(uuid_index), '--data', str(snapshot / 'data'), '--out', str(details_index)],
            check=True,
            cwd=project,
        )

        uuid_data = json.loads(uuid_index.read_text(encoding='utf-8'))
        search_data = json.loads(search_index.read_text(encoding='utf-8'))
        details_data = json.loads(details_index.read_text(encoding='utf-8'))
        if not isinstance(uuid_data, dict) or uuid_data.get('format') != 'meltstock-catalog-index-v1':
            raise ValueError('unexpected UUID index format')
        if not isinstance(search_data, dict) or search_data.get('format') != 'meltstock-material-search-v1':
            raise ValueError('unexpected search index format')
        if not isinstance(details_data, dict) or details_data.get('format') != 'meltstock-material-details-v1':
            raise ValueError('unexpected details index format')
        active = uuid_data.get('active')
        if not isinstance(active, list):
            raise ValueError('invalid UUID index entries')
        material_uuids = set()
        for entry in active:
            if not isinstance(entry, dict) or not isinstance(entry.get('entity'), str):
                raise ValueError('invalid UUID index entry')
            if entry['entity'] == 'materials':
                uid = entry.get('uuid')
                if not isinstance(uid, str):
                    raise ValueError('material UUID entry has no UUID')
                material_uuids.add(uid.lower())
        if search_data.get('database_git_commit') != database_commit:
            raise ValueError('search index belongs to a different catalog commit')
        if search_data.get('uuid_index_sha256') != digest(uuid_index):
            raise ValueError('search index was not built from this UUID index')
        search_items = search_data.get('items')
        if not isinstance(search_items, list):
            raise ValueError('invalid search index entries')
        search_uuids = set()
        for item in search_items:
            if not isinstance(item, dict) or not isinstance(item.get('uuid'), str):
                raise ValueError('invalid search index entry')
            search_uuids.add(item['uuid'].lower())
        if (search_data.get('count') != len(material_uuids)
                or len(search_items) != len(material_uuids)
                or search_uuids != material_uuids):
            raise ValueError('search index material set does not match UUID index')
        records = details_data.get('records')
        if not isinstance(records, dict) or any(not isinstance(uid, str) for uid in records):
            raise ValueError('invalid material details entries')
        detail_uuids = {uid.lower() for uid in records}
        if (details_data.get('count') != len(material_uuids)
                or detail_uuids != material_uuids):
            raise ValueError('details index material set does not match UUID index')

        files = {}
        for name in INDEX_FILES:
            path = stage / name
            if not path.is_file() or path.is_symlink():
                raise ValueError('index builder did not create a regular file: ' + name)
            files[name] = {'bytes': path.stat().st_size, 'sha256': digest(path)}
            path.chmod(0o444)
        index_manifest = {
            'format': 'meltstock-derived-indexes-v1',
            'database_git_commit': database_commit,
            'files': files,
        }
        manifest_path = stage / 'manifest.json'
        manifest_path.write_text(json.dumps(index_manifest, indent=2) + '\n', encoding='utf-8')
        manifest_path.chmod(0o444)
        stage.chmod(0o755)
        stage.rename(indexes)
    except BaseException:
        shutil.rmtree(stage, ignore_errors=True)
        raise
    print('Catalog indexes created:', indexes)
    print('Indexed materials:', len(material_uuids))


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--snapshot', required=True)
    parser.add_argument('--python', default='reference/openprinttag-database/.venv/bin/python')
    parser.add_argument('--exclusions', default='config/catalog-exclusions.json')
    args = parser.parse_args()
    project = Path.cwd().resolve()
    python = Path(args.python)
    if not python.is_absolute():
        python = project / python
    if not python.is_file():
        parser.error('catalog Python environment not found: ' + str(python))
    exclusions = Path(args.exclusions)
    if not exclusions.is_absolute():
        exclusions = project / exclusions
    build(Path(args.snapshot), python, exclusions, project)


if __name__ == '__main__':
    try:
        main()
    except (OSError, ValueError, KeyError, TypeError, json.JSONDecodeError,
            subprocess.CalledProcessError) as error:
        print('ERROR:', error, file=sys.stderr)
        sys.exit(1)
