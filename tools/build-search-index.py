#!/usr/bin/env python3
"""Build an immutable search projection from the active UUID index and official YAML."""
import argparse
import hashlib
import json
from pathlib import Path
import sys
import yaml

FORMAT = 'meltstock-material-search-v1'

def build(index_path, data_root, manifest_path):
    source = index_path.read_bytes()
    index = json.loads(source)
    if index.get('format') != 'meltstock-catalog-index-v1':
        raise ValueError('unexpected UUID index format')
    manifest = json.loads(manifest_path.read_text(encoding='utf-8'))
    if manifest.get('format') != 'meltstock-catalog-snapshot-v1':
        raise ValueError('unexpected snapshot manifest')
    entries = []
    seen = set()
    for entry in index['active']:
        if entry['entity'] != 'materials':
            continue
        relative = Path(entry['path'])
        if relative.is_absolute() or '..' in relative.parts or relative.parts[0] != 'materials':
            raise ValueError('unsafe material path')
        file = data_root / relative
        if file.is_symlink():
            raise ValueError('symlink not allowed')
        with file.open(encoding='utf-8') as f:
            material = yaml.safe_load(f)
        if not isinstance(material, dict):
            raise ValueError('invalid material mapping')
        uid = str(material.get('uuid', '')).lower()
        if uid != entry['uuid'].lower() or uid in seen:
            raise ValueError('material UUID mismatch or duplicate')
        seen.add(uid)
        brand = material.get('brand') or {}
        color = material.get('primary_color') or {}
        if not isinstance(brand, dict) or not isinstance(color, dict):
            raise ValueError('invalid brand/color mapping')
        tags = material.get('tags') or []
        if not isinstance(tags, list) or any(not isinstance(t, str) for t in tags):
            raise ValueError('invalid tags')
        entries.append({
            'uuid': uid, 'path': relative.as_posix(),
            'name': material.get('name') or '',
            'slug': material.get('slug') or '',
            'brand_slug': brand.get('slug') or '',
            'material_class': material.get('class') or '',
            'material_type': material.get('type') or '',
            'color_rgba': color.get('color_rgba') or '',
            'tags': tags,
        })
    entries.sort(key=lambda x: (str(x['brand_slug']).casefold(), str(x['name']).casefold(), x['uuid']))
    expected = sum(1 for e in index['active'] if e['entity'] == 'materials')
    if len(entries) != expected:
        raise ValueError('search index count mismatch')
    return {
        'format': FORMAT,
        'database_git_commit': manifest['database_git_commit'],
        'schema_git_commit': manifest['schema_git_commit'],
        'uuid_index_sha256': hashlib.sha256(source).hexdigest(),
        'count': len(entries), 'items': entries,
    }

def main():
    p = argparse.ArgumentParser()
    p.add_argument('--uuid-index', required=True)
    p.add_argument('--snapshot', required=True)
    p.add_argument('--out', required=True)
    args = p.parse_args()
    snap = Path(args.snapshot).resolve()
    out = Path(args.out)
    if out.exists():
        p.error('output already exists; refusing overwrite')
    result = build(Path(args.uuid_index), snap / 'data', snap / 'manifest.json')
    with out.open('x', encoding='utf-8') as f:
        json.dump(result, f, ensure_ascii=False, separators=(',', ':'))
        f.write('\n')
    print('Search index created:', out)
    print('Indexed materials:', result['count'])
    print('Catalog commit:', result['database_git_commit'])
    print('No Docker service or catalog data changed.')
if __name__ == '__main__':
    try: main()
    except (ValueError, OSError, KeyError, TypeError, yaml.YAMLError) as e:
        print('ERROR:', e, file=sys.stderr)
        sys.exit(1)
