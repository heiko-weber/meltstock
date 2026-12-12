#!/usr/bin/env python3
"""Read-only ROSA3D ABS+ Matt duplicate and reference audit."""
import argparse, json, pathlib, sys, yaml
COLORS=['black','red','green','yellow','gray','white','dark-blue','juicy-orange']
def audit(repo):
    data=repo/'data'
    materials=data/'materials'
    if not materials.is_dir(): raise ValueError(f'missing materials directory: {materials}')
    # Resolve filenames by slug from parsed YAML rather than assuming a filename prefix.
    found={}
    for f in sorted(materials.rglob('*.yaml')):
        if f.is_symlink(): raise ValueError(f'symlink refused: {f}')
        with f.open(encoding='utf-8') as h: doc=yaml.safe_load(h)
        if not isinstance(doc,dict): continue
        slug=doc.get('slug')
        if isinstance(slug,str): found.setdefault(slug,[]).append((f,doc))
    pairs=[]
    for color in COLORS:
        # Actual slugs may omit the brand prefix; report all candidate matches, never guess a winner.
        candidates={}
        for label,tail in [('short','abs-matt-'+color),('plus','abs-plus-matt-'+color)]:
            matches=[(slug,files) for slug,files in found.items() if (slug==tail or slug.endswith('-'+tail)) and any('rosa3d' in f.relative_to(materials).parts[0].lower() for f,_ in files)]
            candidates[label]=[{'slug':slug,'paths':[str(f.relative_to(repo)) for f,_ in files],
                                'uuids':[d.get('uuid') for _,d in files]} for slug,files in matches]
        pairs.append({'color':color,'candidates':candidates})
    # Search *all* catalog YAML for exact slug references, including package definitions.
    slugs={item['slug'] for pair in pairs for matches in pair['candidates'].values() for item in matches}
    references={slug:[] for slug in slugs}
    for f in sorted(data.rglob('*.yaml')):
        if f.is_symlink():raise ValueError(f'symlink refused: {f}')
        rel=str(f.relative_to(repo))
        with f.open(encoding='utf-8') as h: content=h.read()
        for slug in slugs:
            if slug in content:
                references[slug].append(rel)
    return {'purpose':'read-only upstream reference audit','pairs':pairs,'references':references,
            'note':'Textual matches include defining material files. Inspect references before editing.'}
def main():
    p=argparse.ArgumentParser();p.add_argument('--repo',default='reference/openprinttag-database');p.add_argument('--out',default='rosa3d-abs-matt-audit.json')
    a=p.parse_args();dest=pathlib.Path(a.out)
    if dest.exists():p.error('report already exists')
    result=audit(pathlib.Path(a.repo))
    with dest.open('x',encoding='utf-8') as f:json.dump(result,f,indent=2,ensure_ascii=False);f.write('\n')
    for pair in result['pairs']:
        print(pair['color'], 'short:',len(pair['candidates']['short']),'plus:',len(pair['candidates']['plus']))
    print('Report:',dest,'(read-only; no files modified)')
if __name__=='__main__':
    try:main()
    except (ValueError,OSError,yaml.YAMLError) as e:print('ERROR:',e,file=sys.stderr);sys.exit(1)
