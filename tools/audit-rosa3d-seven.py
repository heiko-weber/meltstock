#!/usr/bin/env python3
"""Read-only audit of the remaining seven ROSA3D ABS Matt / ABS+ Matt colors."""
import argparse, json, pathlib, sys, yaml
COLORS=('red','green','yellow','gray','white','dark-blue','juicy-orange')

def load_records(root):
    records=[]
    for f in sorted(root.rglob('*.yaml')):
        if f.is_symlink():raise ValueError('symlink refused: '+str(f))
        with f.open(encoding='utf-8') as stream:doc=yaml.safe_load(stream)
        if not isinstance(doc,dict):raise ValueError('non-mapping YAML: '+str(f))
        records.append((f,doc))
    return records

def audit(repo):
    base=repo/'data'; mats=load_records(base/'materials'); packages=load_records(base/'material-packages')
    result=[]
    for color in COLORS:
        suffixes=('abs-matt-'+color,'abs-plus-matt-'+color)
        candidates=[]
        for f,m in mats:
            slug=m.get('slug','')
            if not isinstance(slug,str) or not any(slug.endswith(s) for s in suffixes):continue
            brand=m.get('brand')
            brand_slug=brand.get('slug','') if isinstance(brand,dict) else ''
            if 'rosa3d' not in (str(f)+' '+str(brand_slug)).lower():continue
            related=[]
            for pf,pkg in packages:
                ref=pkg.get('material')
                refslug=ref.get('slug') if isinstance(ref,dict) else None
                if refslug==slug:
                    related.append({'file':str(pf.relative_to(repo)),'uuid':pkg.get('uuid'),'gtin':pkg.get('gtin'),
                                    'weight':pkg.get('nominal_netto_full_weight'),
                                    'diameter':pkg.get('filament_diameter'),
                                    'slug':pkg.get('slug'),'container':pkg.get('container'),
                                    'url':pkg.get('url')})
            candidates.append({'file':str(f.relative_to(repo)),'slug':slug,'uuid':m.get('uuid'),
                               'name':m.get('name'),'packages':related})
        pairs=[]
        for i,left in enumerate(candidates):
            for right in candidates[i+1:]:
                for a in left['packages']:
                    for b in right['packages']:
                        same_uuid=a['uuid'] is not None and a['uuid']==b['uuid']
                        same_gtin=a['gtin'] is not None and a['gtin']==b['gtin']
                        if same_uuid or same_gtin:
                            pairs.append({'left':a['file'],'right':b['file'],
                                          'same_package_uuid':same_uuid,'same_gtin':same_gtin,
                                          'same_weight':a['weight']==b['weight'],
                                          'same_diameter':a['diameter']==b['diameter']})
        result.append({'color':color,'materials':candidates,'matching_package_pairs':pairs})
    return {'purpose':'ROSA3D seven-color read-only comparison','colors':result,
            'warning':'Matching UUID/GTIN is evidence of duplication, not permission to delete records.'}

def main():
    p=argparse.ArgumentParser();p.add_argument('--repo',default='reference/openprinttag-database');p.add_argument('--out',default='rosa3d-seven-colors-review.json')
    a=p.parse_args();dest=pathlib.Path(a.out)
    if dest.exists():p.error('report already exists')
    report=audit(pathlib.Path(a.repo))
    with dest.open('x',encoding='utf-8') as f:json.dump(report,f,indent=2,ensure_ascii=False);f.write('\n')
    for c in report['colors']:
        print(c['color'], 'materials:',len(c['materials']),'packages:',sum(len(x['packages']) for x in c['materials']),
              'matching package pairs:',len(c['matching_package_pairs']))
    print('Report:',dest,'(no files modified)')
if __name__=='__main__':
    try:main()
    except (ValueError,OSError,yaml.YAMLError) as e:print('ERROR:',e,file=sys.stderr);sys.exit(1)
