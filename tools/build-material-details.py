#!/usr/bin/env python3
"""Generate a read-only material detail projection from validated official YAML."""
import argparse,json,re,sys
from pathlib import Path
import yaml
UUID=re.compile(r'^[0-9a-fA-F-]{36}$')
def build(index_path,data_root):
 idx=json.loads(index_path.read_text(encoding='utf-8'))
 if idx.get('format')!='meltstock-catalog-index-v1':raise ValueError('unexpected index format')
 records={}
 for entry in idx['active']:
  if entry['entity']!='materials':continue
  uid=entry['uuid'].lower();rel=Path(entry['path'])
  if not UUID.fullmatch(uid) or rel.is_absolute() or '..' in rel.parts or rel.parts[0]!='materials':raise ValueError('invalid index entry')
  path=data_root/rel
  if path.is_symlink():raise ValueError('symlink rejected')
  with path.open(encoding='utf-8') as f:doc=yaml.safe_load(f)
  if not isinstance(doc,dict) or str(doc.get('uuid','')).lower()!=uid:raise ValueError('UUID mismatch: '+str(rel))
  if uid in records:raise ValueError('duplicate UUID')
  records[uid]={'source':rel.as_posix(),'material':doc}
 return {'format':'meltstock-material-details-v1','count':len(records),'records':records}
def main():
 p=argparse.ArgumentParser();p.add_argument('--index',required=True);p.add_argument('--data',required=True);p.add_argument('--out',required=True)
 a=p.parse_args();dest=Path(a.out)
 if dest.exists():p.error('output exists')
 result=build(Path(a.index),Path(a.data))
 with dest.open('x',encoding='utf-8') as f:json.dump(result,f,ensure_ascii=False,separators=(',',':'));f.write('\n')
 print('Material details indexed:',result['count'],'Output:',dest)
if __name__=='__main__':
 try:main()
 except (OSError,ValueError,yaml.YAMLError) as e:print('ERROR:',e,file=sys.stderr);sys.exit(1)
