#!/usr/bin/env python3
"""Verify and atomically switch a versioned, read-only catalog pointer."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import sys
import tempfile

ENTITIES = {'brands', 'materials', 'material-packages', 'material-containers', 'wash-media'}
NAME = re.compile(r'^[a-zA-Z0-9][a-zA-Z0-9._-]{0,100}$')

def digest(path):
    h = hashlib.sha256()
    with path.open('rb') as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()

def snapshot(root, name):
    if not NAME.fullmatch(name) or name in ('.', '..', 'current', 'previous'):
        raise ValueError('invalid snapshot name')
    path = root / name
    if not path.is_dir() or path.is_symlink() or path.resolve().parent != root.resolve():
        raise ValueError('snapshot must be a real immediate child directory')
    return path

def verify_indexes(path, database_commit):
    directory = path / 'indexes'
    if not directory.is_dir() or directory.is_symlink():
        raise ValueError('snapshot has no derived indexes')
    manifest_path = directory / 'manifest.json'
    if not manifest_path.is_file() or manifest_path.is_symlink():
        raise ValueError('derived index manifest missing or unsafe')
    manifest = json.loads(manifest_path.read_text(encoding='utf-8'))
    if not isinstance(manifest, dict):
        raise ValueError('invalid derived index manifest')
    required = {'material-uuid-index.json', 'material-search-index.json', 'material-details-index.json'}
    files = manifest.get('files')
    if (manifest.get('format') != 'meltstock-derived-indexes-v1'
            or manifest.get('database_git_commit') != database_commit
            or not isinstance(files, dict) or set(files) != required):
        raise ValueError('derived index manifest does not match snapshot')
    loaded = {}
    for name in required:
        entry = files[name]
        if not isinstance(entry, dict):
            raise ValueError('invalid derived index entry: ' + name)
        file = directory / name
        if not file.is_file() or file.is_symlink():
            raise ValueError('missing or unsafe derived index: ' + name)
        if file.stat().st_size != entry.get('bytes') or digest(file) != entry.get('sha256'):
            raise ValueError('derived index checksum mismatch: ' + name)
        loaded[name] = json.loads(file.read_text(encoding='utf-8'))

    uuid_index = loaded['material-uuid-index.json']
    search_index = loaded['material-search-index.json']
    details_index = loaded['material-details-index.json']
    if not isinstance(uuid_index, dict):
        raise ValueError('invalid UUID index')
    active = uuid_index.get('active')
    if uuid_index.get('format') != 'meltstock-catalog-index-v1' or not isinstance(active, list):
        raise ValueError('invalid UUID index')
    material_uuids = set()
    for entry in active:
        if not isinstance(entry, dict) or not isinstance(entry.get('entity'), str):
            raise ValueError('invalid UUID index entry')
        if entry['entity'] == 'materials':
            uid = entry.get('uuid')
            if not isinstance(uid, str):
                raise ValueError('material UUID entry has no UUID')
            material_uuids.add(uid.lower())
    if not isinstance(search_index, dict):
        raise ValueError('invalid material search index')
    if search_index.get('format') != 'meltstock-material-search-v1':
        raise ValueError('invalid material search index')
    if (search_index.get('database_git_commit') != database_commit
            or search_index.get('uuid_index_sha256') != digest(directory / 'material-uuid-index.json')):
        raise ValueError('search index does not match catalog snapshot')
    search_items = search_index.get('items')
    if not isinstance(search_items, list):
        raise ValueError('search index material set mismatch')
    search_uuids = set()
    for item in search_items:
        if not isinstance(item, dict) or not isinstance(item.get('uuid'), str):
            raise ValueError('invalid search index entry')
        search_uuids.add(item['uuid'].lower())
    if (search_index.get('count') != len(material_uuids)
            or len(search_items) != len(material_uuids)
            or search_uuids != material_uuids):
        raise ValueError('search index material set mismatch')
    if not isinstance(details_index, dict):
        raise ValueError('invalid material details index')
    records = details_index.get('records')
    if (details_index.get('format') != 'meltstock-material-details-v1'
            or not isinstance(records, dict) or any(not isinstance(uid, str) for uid in records)
            or details_index.get('count') != len(material_uuids)
            or len(records) != len(material_uuids)
            or {uid.lower() for uid in records} != material_uuids):
        raise ValueError('details index material set mismatch')

def verify(root, name):
    path = snapshot(root, name)
    manifest_path = path / 'manifest.json'
    if manifest_path.is_symlink():
        raise ValueError('manifest symlink refused')
    manifest = json.loads(manifest_path.read_text(encoding='utf-8'))
    if (not isinstance(manifest, dict)
            or manifest.get('format') != 'meltstock-catalog-snapshot-v1'
            or manifest.get('validation') != 'official-validator-passed'):
        raise ValueError('manifest format or validation marker invalid')
    counts = manifest.get('counts')
    if not isinstance(counts, dict) or set(counts) != ENTITIES:
        raise ValueError('invalid entity count groups')
    files = manifest.get('files')
    if not isinstance(files, list) or manifest.get('total_files') != len(files):
        raise ValueError('manifest file count mismatch')
    actual_counts = {name: 0 for name in ENTITIES}
    seen = set()
    for entry in files:
        if not isinstance(entry, dict):
            raise ValueError('invalid manifest file entry')
        rel = entry.get('path')
        if not isinstance(rel, str):
            raise ValueError('invalid manifest path')
        relpath = Path(rel)
        if relpath.is_absolute() or '..' in relpath.parts or not relpath.parts or relpath.parts[0] not in ENTITIES:
            raise ValueError('unsafe catalog path: ' + rel)
        if rel in seen:
            raise ValueError('duplicate catalog path')
        seen.add(rel)
        if entry.get('entity') != relpath.parts[0]:
            raise ValueError('entity mismatch')
        f = path / 'data' / relpath
        if not f.is_file() or f.is_symlink() or f.resolve().is_relative_to(path.resolve()) is False:
            raise ValueError('missing or unsafe file: ' + rel)
        if f.stat().st_size != entry.get('bytes') or digest(f) != entry.get('sha256'):
            raise ValueError('checksum mismatch: ' + rel)
        actual_counts[entry['entity']] += 1
    if actual_counts != counts:
        raise ValueError('entity totals mismatch')
    # Reject extra YAML files not covered by the manifest.
    actual_files = set()
    for f in (path / 'data').rglob('*'):
        if f.is_symlink():
            raise ValueError('symlink in snapshot data')
        if f.is_file() and f.suffix.lower() in ('.yaml', '.yml'):
            actual_files.add(f.relative_to(path / 'data').as_posix())
    if actual_files != seen:
        raise ValueError('unlisted YAML files in snapshot')
    verify_indexes(path, manifest.get('database_git_commit'))
    return manifest

def pointer(root, name):
    link = root / name
    if not link.is_symlink():
        if link.exists():
            raise ValueError(name + ' exists but is not a symlink')
        return None
    target = os.readlink(link)
    if '/' in target or not NAME.fullmatch(target):
        raise ValueError('unsafe ' + name + ' pointer')
    snapshot(root, target)
    return target

def replace_link(root, linkname, target):
    fd, tmp = tempfile.mkstemp(prefix='.switch-', dir=root)
    os.close(fd)
    os.unlink(tmp)
    try:
        os.symlink(target, tmp)
        os.replace(tmp, root / linkname)
    finally:
        if os.path.lexists(tmp):
            os.unlink(tmp)
    # Best effort durability of directory entry.
    fd = os.open(root, os.O_RDONLY)
    try: os.fsync(fd)
    finally: os.close(fd)

def activate(root, name):
    verify(root, name)
    old = pointer(root, 'current')
    pointer(root, 'previous')
    if old == name:
        return old, name
    if old is not None:
        replace_link(root, 'previous', old)
    replace_link(root, 'current', name)
    return old, name

def rollback(root):
    old = pointer(root, 'current')
    previous = pointer(root, 'previous')
    if previous is None:
        raise ValueError('no previous snapshot available')
    verify(root, previous)
    if old is not None:
        replace_link(root, 'previous', old)
    replace_link(root, 'current', previous)
    return old, previous

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('action', choices=['verify', 'activate', 'rollback', 'status'])
    parser.add_argument('--root', default='catalog-snapshots')
    parser.add_argument('--name')
    a = parser.parse_args()
    root = Path(a.root).resolve()
    if not root.is_dir():
        parser.error('catalog snapshot root not found')
    if a.action == 'status':
        print(json.dumps({'current': pointer(root, 'current'), 'previous': pointer(root, 'previous')}))
    elif a.action == 'rollback':
        print('Rollback:', rollback(root))
    else:
        if not a.name:
            parser.error('--name required')
        if a.action == 'verify':
            manifest = verify(root, a.name)
            print('Verified:', a.name, manifest['total_files'], 'files')
        else:
            print('Activated:', activate(root, a.name))
if __name__ == '__main__':
    try: main()
    except (ValueError, OSError, KeyError, json.JSONDecodeError) as exc:
        print('ERROR:', exc, file=sys.stderr)
        sys.exit(1)
