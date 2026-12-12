#!/usr/bin/env python3
"""Controlled OpenPrintTag material YAML import; standard library only.

This stage checks transport integrity and safety, NOT schema semantics.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

MAX_BYTES = 1024 * 1024

def scan(source: Path):
    if not source.is_dir():
        raise ValueError(f"source directory not found: {source}")
    results = []
    for path in sorted(source.rglob('*')):
        if path.is_symlink():
            continue
        if not path.is_file() or path.suffix.lower() not in ('.yaml', '.yml'):
            continue
        relative = path.relative_to(source)
        if any(p in ('..', '.') for p in relative.parts):
            raise ValueError('unsafe relative path')
        data = path.read_bytes()
        if not data or len(data) > MAX_BYTES:
            results.append({'file': str(relative), 'status': 'rejected', 'reason': 'empty or over size limit'})
            continue
        try:
            data.decode('utf-8')
        except UnicodeDecodeError:
            results.append({'file': str(relative), 'status': 'rejected', 'reason': 'not UTF-8'})
            continue
        digest = hashlib.sha256(data).hexdigest()
        results.append({'file': str(relative), 'sha256': digest, 'bytes': len(data), 'status': 'candidate'})
    return results

def main():
    parser = argparse.ArgumentParser(description='meltstock read-only preview / explicit import of raw material YAML')
    parser.add_argument('--source', required=True)
    parser.add_argument('--destination', required=True)
    parser.add_argument('--report', required=True)
    parser.add_argument('--commit', action='store_true', help='copy candidates exclusively; never overwrite')
    args = parser.parse_args()
    source = Path(args.source).resolve()
    dest = Path(args.destination).resolve()
    report_path = Path(args.report).resolve()
    if dest == source or source in dest.parents or dest in source.parents:
        parser.error('source and destination must be separate directories')
    if report_path.is_relative_to(source) or report_path.is_relative_to(dest):
        parser.error('report must be outside source and destination')
    entries = scan(source)
    if args.commit:
        dest.mkdir(parents=True, exist_ok=True)
        for entry in entries:
            if entry['status'] != 'candidate':
                continue
            source_file = source / entry['file']
            data = source_file.read_bytes()
            if hashlib.sha256(data).hexdigest() != entry['sha256']:
                entry['status'] = 'rejected'
                entry['reason'] = 'source changed during import'
                continue
            # Content-addressed immutable storage; this is NOT a material UUID.
            target = dest / (entry['sha256'] + '.yaml')
            try:
                fd = os.open(target, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
            except FileExistsError:
                entry['status'] = 'already_present'
                continue
            try:
                with os.fdopen(fd, 'wb') as output:
                    output.write(data)
                    output.flush()
                    os.fsync(output.fileno())
                entry['status'] = 'imported'
            except BaseException:
                target.unlink(missing_ok=True)
                raise
    report = {'mode': 'commit' if args.commit else 'preview',
              'schema_validation': 'NOT_PERFORMED',
              'canonical_model': 'OpenPrintTag', 'files': entries}
    report_path.parent.mkdir(parents=True, exist_ok=True)
    # Refuse to overwrite a previous report.
    with report_path.open('x', encoding='utf-8') as output:
        json.dump(report, output, ensure_ascii=False, indent=2)
        output.write('\n')
    print(f"{report['mode']}: {len(entries)} files; report: {report_path}")
    print('Important: full OpenPrintTag schema validation is NOT performed in WEB-2b.1.')

if __name__ == '__main__':
    try:
        main()
    except (ValueError, OSError) as exc:
        print(f'import failed: {exc}', file=sys.stderr)
        sys.exit(1)
