#!/usr/bin/env python3
"""Read-only conflict review from meltstock's filtered UUID index."""
import argparse
import json
from pathlib import Path
import sys
import yaml


def flatten(value, prefix=''):
    result = {}
    if isinstance(value, dict):
        for key, item in value.items():
            result.update(flatten(item, f'{prefix}.{key}' if prefix else str(key)))
    else:
        result[prefix] = value
    return result


def analyze(index_path, data_root):
    index = json.loads(index_path.read_text(encoding='utf-8'))
    if index.get('format') != 'meltstock-catalog-index-v1':
        raise ValueError('unexpected index format')
    output = []
    for conflict in index.get('conflicts', []):
        records = []
        for relative in conflict['paths']:
            path = Path(relative)
            if path.is_absolute() or '..' in path.parts or path.parts[0] != conflict['entity']:
                raise ValueError(f'unsafe path {relative}')
            source = data_root / path
            if source.is_symlink():
                raise ValueError(f'symlink not allowed: {source}')
            with source.open(encoding='utf-8') as stream:
                value = yaml.safe_load(stream)
            if not isinstance(value, dict) or str(value.get('uuid', '')).lower() != conflict['uuid'].lower():
                raise ValueError(f'UUID or YAML mismatch: {relative}')
            records.append({'path': relative, 'slug': value.get('slug'), 'name': value.get('name'), 'flat': flatten(value)})
        keys = sorted(set().union(*(set(r['flat']) for r in records)))
        differences = []
        for key in keys:
            values = [r['flat'].get(key, '<MISSING>') for r in records]
            if any(v != values[0] for v in values[1:]):
                differences.append({'field': key, 'values': values})
        output.append({'entity': conflict['entity'], 'uuid': conflict['uuid'], 'records': records, 'differences': differences})
    return output


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--index', default='material-uuid-index-filtered.json')
    parser.add_argument('--data', default='catalog-snapshots/current/data')
    parser.add_argument('--out', default='uuid-conflicts-review.md')
    args = parser.parse_args()
    dest = Path(args.out)
    if dest.exists():
        parser.error('report already exists; choose a new name')
    conflicts = analyze(Path(args.index), Path(args.data))
    lines = ['# meltstock: OpenPrintTag UUID conflict review', '',
             f'**Unresolved UUID groups:** {len(conflicts)}', '',
             'Read-only analysis. No automatic preference, merge, or deletion.', '',
             'Review each group against manufacturer or upstream evidence before proposing a change.', '']
    for i, item in enumerate(conflicts, 1):
        lines += [f"## {i}. {item['uuid']}", '',
                  f"Entity: `{item['entity']}`", '', '**Source records**', '']
        for rec in item['records']:
            lines.append(f"- `{rec['path']}` | slug: `{rec['slug']}` | name: `{rec['name']}`")
        lines += ['', f"**Different fields:** {len(item['differences'])}", '']
        for diff in item['differences']:
            lines.append(f"- `{diff['field']}`")
            for rec, value in zip(item['records'], diff['values']):
                lines.append(f"  - `{rec['path']}`: `{json.dumps(value, ensure_ascii=False)}`")
        lines += ['', '**Review decision:** Pending', '', '**Evidence / upstream link:** Pending', '', '---', '']
    with dest.open('x', encoding='utf-8') as output:
        output.write('\n'.join(lines) + '\n')
    print(f'Report created: {dest}; conflicts: {len(conflicts)}')
    print('Official catalog and Docker containers unchanged.')

if __name__ == '__main__':
    try:
        main()
    except (ValueError, OSError, KeyError, yaml.YAMLError) as exc:
        print('ERROR:', exc, file=sys.stderr)
        sys.exit(1)
