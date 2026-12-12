#!/usr/bin/env python3
import argparse,json,re,sys
from pathlib import Path
import yaml
UUID=re.compile(r"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$")
def build(root):
    entries=[]; seen=set()
    for entity in ('materials','brands'):
        folder=root/entity
        if not folder.is_dir():raise ValueError('missing '+str(folder))
        for file in sorted(folder.rglob('*.yaml')):
            if file.is_symlink():raise ValueError('symlink '+str(file))
            with file.open(encoding='utf-8') as f: data=yaml.safe_load(f)
            if not isinstance(data,dict):raise ValueError('invalid mapping '+str(file))
            uid=data.get('uuid')
            if not isinstance(uid,str) or not UUID.fullmatch(uid):raise ValueError('invalid explicit uuid '+str(file))
            key=(entity,uid.lower())
            if key in seen:raise ValueError('duplicate uuid '+uid)
            seen.add(key)
            entries.append({'entity':entity,'uuid':uid.lower(),'path':file.relative_to(root).as_posix()})
    return {'format':'meltstock-uuid-index-v1','records':entries}
if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('--data',required=True);parser.add_argument('--out',required=True)
    a=parser.parse_args()
    try:
        index=build(Path(a.data))
        with open(a.out,'x',encoding='utf-8') as f:json.dump(index,f,indent=2);f.write('\n')
        print('UUID index generated:',len(index['records']),'entries')
    except (ValueError,OSError,yaml.YAMLError) as e:print('ERROR:',e,file=sys.stderr);sys.exit(1)
