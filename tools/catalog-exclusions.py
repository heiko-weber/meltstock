#!/usr/bin/env python3
"""Build an exclusion-aware, conflict-reporting index; never alter source YAML."""
import argparse
import json
import pathlib
import re
import sys
from collections import defaultdict

import yaml

UUID = re.compile(r'^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$')

def build(data_dir, rules_path):
    data_dir = pathlib.Path(data_dir)
    config = json.loads(pathlib.Path(rules_path).read_text(encoding='utf-8'))
    if config.get('format') != 'meltstock-catalog-exclusions-v1':
        raise ValueError('unknown exclusion configuration format')
    rules = {}
    for rule in config['rules']:
        if rule['entity'] != 'materials' or rule['action'] != 'exclude_from_active_index':
            raise ValueError('unsupported exclusion rule')
        path = rule['path']
        if not isinstance(path, str) or not path.startswith('materials/') or '..' in pathlib.PurePosixPath(path).parts:
            raise ValueError('unsafe exclusion path')
        if path in rules:
            raise ValueError('duplicate exclusion rule')
        rules[path] = rule
    groups = defaultdict(list)
    for entity in ('materials', 'brands', 'material-packages'):
        for path in sorted((data_dir / entity).rglob('*.yaml')):
            if path.is_symlink():
                raise ValueError('symlink not supported')
            relative = path.relative_to(data_dir).as_posix()
            with path.open(encoding='utf-8') as f:
                doc = yaml.safe_load(f)
            if not isinstance(doc, dict):
                raise ValueError('non-mapping YAML: ' + relative)
            if entity == 'material-packages' and 'uuid' not in doc:
                # Packages without UUIDs cannot be resolved by an instance reference.
                continue
            uid = doc.get('uuid')
            if not isinstance(uid, str) or not UUID.fullmatch(uid):
                raise ValueError('missing or invalid UUID: ' + relative)
            groups[(entity, uid.lower())].append((relative, doc))
    excluded = []
    active = []
    conflicts = []
    matched = set()
    for (entity, uid), sources in sorted(groups.items()):
        remaining = []
        for path, doc in sources:
            rule = rules.get(path)
            if rule is None:
                remaining.append(path)
                continue
            if uid != rule['uuid'].lower() or doc.get('slug') != rule['slug']:
                raise ValueError('exclusion rule does not match UUID/slug: ' + path)
            matched.add(path)
            excluded.append({'entity': entity, 'uuid': uid, 'path': path, 'reason': rule['reason']})
        if len(remaining) == 1:
            active.append({'entity': entity, 'uuid': uid, 'path': remaining[0]})
        elif len(remaining) > 1:
            conflicts.append({'entity': entity, 'uuid': uid, 'paths': remaining})
    unmatched = set(rules) - matched
    if unmatched:
        raise ValueError('unmatched exclusion rule(s): ' + ', '.join(sorted(unmatched)))
    return {'format': 'meltstock-catalog-index-v1', 'active': active,
            'excluded': excluded, 'conflicts': conflicts,
            'counts': {'active': len(active), 'excluded': len(excluded), 'conflicts': len(conflicts)}}

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--data', required=True)
    parser.add_argument('--rules', default='config/catalog-exclusions.json')
    parser.add_argument('--out', required=True)
    args = parser.parse_args()
    result = build(args.data, args.rules)
    with open(args.out, 'x', encoding='utf-8') as f:
        json.dump(result, f, indent=2, ensure_ascii=False)
        f.write('\n')
    print('Index written:', args.out)
    print('Counts:', result['counts'])
    print('Original catalog unchanged; unresolved conflicts are not indexed as active.')

if __name__ == '__main__':
    try:
        main()
    except (ValueError, OSError, yaml.YAMLError) as exc:
        print('ERROR:', exc, file=sys.stderr)
        sys.exit(1)
