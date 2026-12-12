#!/usr/bin/env python3
"""Read-only audit of the five ROSA3D Black package YAML files."""
import json
from pathlib import Path
import yaml

ROOT=Path('reference/openprinttag-database/data/material-packages/rosa3d-filaments')
FILES=[
 'rosa3d-filaments-abs-matt-black-1000-spool.yaml',
 'rosa3d-filaments-abs-matt-black-2500-spool.yaml',
 'rosa3d-filaments-abs-plus-matt-black-1kg.yaml',
 'rosa3d-filaments-abs-plus-matt-black-1kg-refill.yaml',
 'rosa3d-filaments-abs-plus-matt-black-2500g.yaml',
]
def flatten(v,prefix=''):
 if isinstance(v,dict):
  out={}
  for k,x in v.items():out.update(flatten(x,f'{prefix}.{k}' if prefix else str(k)))
  return out
 return {prefix:v}
def run():
 rows=[]
 for filename in FILES:
  path=ROOT/filename
  if not path.is_file() or path.is_symlink():raise RuntimeError(f'Missing or unsafe file: {path}')
  data=yaml.safe_load(path.read_text(encoding='utf-8'))
  if not isinstance(data,dict):raise RuntimeError(f'Not a YAML mapping: {path}')
  rows.append({'file':str(path),'fields':flatten(data),'raw':data})
 keys=sorted(set().union(*(set(row['fields']) for row in rows)))
 report=['# ROSA3D ABS Matt / ABS+ Matt Black: package comparison','',
         'Read-only report. Values below come from the five local official catalog YAML files.','',
         '## Package identities and references','']
 for i,row in enumerate(rows,1):
  data=row['raw']
  report.extend([f'### {i}. `{Path(row["file"]).name}`','',
                 f'- UUID: `{data.get("uuid", "<missing>")}`',
                 f'- Slug: `{data.get("slug", "<missing>")}`',
                 f'- Material reference: `{json.dumps(data.get("material", "<missing>"),ensure_ascii=False)}`','',
                 'Full YAML:','', '```yaml', Path(row['file']).read_text(encoding='utf-8').rstrip(),'```',''])
 report.extend(['## Field-by-field comparison','',
                'Each row shows all five values in the order listed above. `<missing>` is distinct from null.',''])
 for key in keys:
  values=[r['fields'].get(key,'<missing>') for r in rows]
  if all(v==values[0] for v in values):continue
  report.append(f'### `{key}`')
  for i,v in enumerate(values,1):report.append(f'- Package {i}: `{json.dumps(v,ensure_ascii=False,default=str)}`')
  report.append('')
 report.extend(['## Review checklist','',
  '- [ ] Verify whether ABS Matt and ABS+ Matt are the same manufacturer product.','- [ ] Verify GTIN, package UUID and package/container type per SKU.',
  '- [ ] Check whether 1 kg spool and 1 kg refill are distinct physical packages.',
  '- [ ] Verify 2.5 kg package variants and any GTIN differences.',
  '- [ ] Resolve material slug references only after confirming product identity.',
  '- [ ] Run upstream schema, foreign-key and UUID validation after any proposed change.',
  '- [ ] Do not delete packages solely because material UUIDs are duplicated.',''])
 dest=Path('rosa3d-black-packages-review.md')
 with dest.open('x',encoding='utf-8') as f:f.write('\n'.join(report))
 print('Compared',len(rows),'package files; report:',dest)
 print('No source files changed.')
if __name__=='__main__':run()
