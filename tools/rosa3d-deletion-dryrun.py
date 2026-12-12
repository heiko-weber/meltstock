#!/usr/bin/env python3
"""Read-only assessment of 17 proposed ROSA3D ABS Matt deletions."""
import argparse
import json
from pathlib import Path
import sys
import yaml

COLORS = ('black','red','green','yellow','gray','white','dark-blue','juicy-orange')
BRAND = 'rosa3d-filaments'

def load(path):
    if path.is_symlink() or not path.is_file():
        raise ValueError(f'missing or symlinked YAML: {path}')
    with path.open(encoding='utf-8') as stream:
        doc = yaml.safe_load(stream)
    if not isinstance(doc,dict):
        raise ValueError(f'non-mapping YAML: {path}')
    return doc

def audit(repo):
    data = repo / 'data'
    materials = data / 'materials' / BRAND
    packages = data / 'material-packages' / BRAND
    if not materials.is_dir() or not packages.is_dir():
        raise ValueError('expected ROSA3D source directories missing')
    candidates=[]
    for color in COLORS:
        candidates.append(('material',materials / f'{BRAND}-abs-matt-{color}.yaml',
                           materials / f'{BRAND}-abs-plus-matt-{color}.yaml'))
        candidates.append(('package',packages / f'{BRAND}-abs-matt-{color}-1000-spool.yaml',
                           packages / f'{BRAND}-abs-plus-matt-{color}-1kg.yaml'))
    candidates.append(('package',packages / f'{BRAND}-abs-matt-black-2500-spool.yaml',
                       packages / f'{BRAND}-abs-plus-matt-black-2500g.yaml'))
    if len(candidates)!=17:raise AssertionError('unexpected candidate count')
    all_yaml=[]
    for path in sorted(data.rglob('*.yaml')):
        if path.is_symlink():raise ValueError(f'symlink in catalog: {path}')
        all_yaml.append(path)
    report=[]
    candidate_paths={old.resolve() for _,old,_ in candidates}
    for kind,old,new in candidates:
        a,b=load(old),load(new)
        oldslug=a.get('slug')
        newslug=b.get('slug')
        if not isinstance(oldslug,str) or not isinstance(newslug,str):
            raise ValueError(f'missing slug: {old} / {new}')
        identity_match = a.get('uuid')==b.get('uuid') and a.get('uuid') is not None
        gtin_match = a.get('gtin')==b.get('gtin') and a.get('gtin') is not None
        references=[]
        for path in all_yaml:
            if path.resolve()==old.resolve():continue
            with path.open(encoding='utf-8') as f:content=f.read()
            if oldslug in content:
                references.append({'path':path.relative_to(repo).as_posix(),
                                   'also_candidate_for_deletion':path.resolve() in candidate_paths})
        report.append({'kind':kind,'delete_candidate':old.relative_to(repo).as_posix(),
                       'keep_candidate':new.relative_to(repo).as_posix(),
                       'old_slug':oldslug,'new_slug':newslug,
                       'same_uuid':identity_match,'same_gtin':gtin_match,
                       'old_uuid':a.get('uuid'),'new_uuid':b.get('uuid'),
                       'old_gtin':a.get('gtin'),'new_gtin':b.get('gtin'),
                       'references':references,
                       'external_references':[r for r in references if not r['also_candidate_for_deletion']]})
    blocked=[r for r in report if not r['same_uuid'] or r['external_references'] or (r['kind']=='package' and not r['same_gtin'])]
    return {'mode':'dry-run','source_modified':False,'candidate_count':17,
            'ready_for_automatic_deletion':False,'requires_review_count':len(blocked),
            'candidates':report,
            'warning':'No files are removed. All references require review before a PR.'}

def main():
    p=argparse.ArgumentParser()
    p.add_argument('--repo',default='reference/openprinttag-database')
    p.add_argument('--out',default='rosa3d-17-deletions-dryrun.json')
    a=p.parse_args()
    dest=Path(a.out)
    if dest.exists():p.error('report exists; choose a new filename')
    result=audit(Path(a.repo))
    with dest.open('x',encoding='utf-8') as f:
        json.dump(result,f,indent=2,ensure_ascii=False)
        f.write('\n')
    print('Dry-run complete:',result['candidate_count'],'candidates')
    print('Requires review:',result['requires_review_count'])
    print('Report:',dest)
    print('No source files changed or deleted.')

if __name__=='__main__':
    try:main()
    except (ValueError,OSError,yaml.YAMLError) as e:
        print('ERROR:',e,file=sys.stderr)
        sys.exit(1)
