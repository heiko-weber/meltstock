#!/usr/bin/env python3
"""Read-only audit of official material identities, without inventing UUIDs."""
import argparse
import collections
import json
from pathlib import Path
import re
import sys
import yaml

UUID = re.compile(r'^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$')
ENTITY_DIRS = ('brands', 'materials', 'material-packages', 'material-containers', 'wash-media')

def inspect(root):
    result = {'canonical_model': 'OpenPrintTag', 'read_only': True, 'entities': {}}
    for entity in ENTITY_DIRS:
        folder = root / entity
        if not folder.is_dir():
            raise ValueError(f'missing catalog directory: {folder}')
        key_counts = collections.Counter()
        explicit_uuid_fields = collections.Counter()
        missing = []
        examples = []
        duplicates = collections.Counter()
        count = 0
        for file in sorted(folder.rglob('*.yaml')):
            if file.is_symlink():
                raise ValueError(f'symlink rejected: {file}')
            with file.open(encoding='utf-8') as f:
                doc = yaml.safe_load(f)
            if not isinstance(doc, dict):
                raise ValueError(f'non-mapping YAML: {file}')
            count += 1
            key_counts.update(doc.keys())
            ids = {}
            for key, value in doc.items():
                if isinstance(value, str) and ('uuid' in str(key).lower() or str(key).lower() == 'id') and UUID.fullmatch(value):
                    ids[str(key)] = value.lower()
                    explicit_uuid_fields[str(key)] += 1
                    duplicates[(str(key), value.lower())] += 1
            if not ids and len(missing) < 5:
                missing.append(file.relative_to(root).as_posix())
            if len(examples) < 5:
                examples.append({'path': file.relative_to(root).as_posix(), 'keys': sorted(str(k) for k in doc), 'explicit_uuid_fields': ids})
        result['entities'][entity] = {
            'count': count,
            'top_level_keys': dict(key_counts.most_common()),
            'explicit_uuid_field_counts': dict(explicit_uuid_fields),
            'sample_paths_without_explicit_uuid': missing,
            'sample_structures': examples,
            'duplicate_explicit_uuid_values': [
                {'field': key, 'uuid': value, 'count': occurrences}
                for (key, value), occurrences in duplicates.items() if occurrences > 1
            ][:25],
        }
    return result

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--data', required=True)
    parser.add_argument('--report', required=True)
    args = parser.parse_args()
    source = Path(args.data).resolve()
    report = Path(args.report).resolve()
    if report.exists():
        parser.error('report exists; choose a new filename')
    result = inspect(source)
    report.parent.mkdir(parents=True, exist_ok=True)
    with report.open('x', encoding='utf-8') as f:
        json.dump(result, f, indent=2, ensure_ascii=False)
        f.write('\n')
    print('Read-only identity audit saved:', report)
    for entity, info in result['entities'].items():
        print(f"{entity}: {info['count']} files, explicit UUID fields: {info['explicit_uuid_field_counts']}")
    print('No material UUIDs were generated and no Docker services were changed.')

if __name__ == '__main__':
    try: main()
    except (ValueError, OSError, yaml.YAMLError) as error:
        print('ERROR:', error, file=sys.stderr)
        sys.exit(1)
