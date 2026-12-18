#!/usr/bin/env python3
"""WEB-2b.3a: prepare a verified, immutable catalog snapshot without activating it."""
import argparse, hashlib, json, os, pathlib, shutil, subprocess, sys, tempfile, time
ENTITIES=('brands','materials','material-packages','material-containers','wash-media')
EXPECTED={'brands':146,'materials':16775,'material-packages':19382,'material-containers':120,'wash-media':4}

def digest(path):
    h=hashlib.sha256()
    with path.open('rb') as f:
        for block in iter(lambda:f.read(1024*1024),b''):h.update(block)
    return h.hexdigest()

def git(repo,*args):
    return subprocess.check_output(['git','-C',str(repo),*args],text=True).strip()

def prepare(repo, destination, commit, allow_count_change=False,
            source_id=None, source_repository=None, source_branch=None):
    repo=repo.resolve(); destination=destination.resolve()
    if not repo.is_dir():raise RuntimeError('catalog repository not found')
    if destination.exists():raise RuntimeError('snapshot destination already exists; refusing overwrite')
    if repo in destination.parents or destination in repo.parents:raise RuntimeError('snapshot and source must be separate')
    source_values=(source_id,source_repository,source_branch)
    if any(value is not None for value in source_values) and not all(source_values):
        raise RuntimeError('source ID, repository, and branch must be provided together')
    if git(repo,'status','--porcelain'):raise RuntimeError('catalog working tree is dirty; refusing snapshot')
    revision=git(repo,'rev-parse','HEAD')
    schema=(repo/'openprinttag'/'.schema-version').read_text().strip()
    if commit not in schema:raise RuntimeError('schema version does not match expected pinned commit')
    # Require a fresh successful run of the upstream validator in this same invocation.
    validator=repo/'scripts'/'validate_json_schema.py'
    result=subprocess.run([sys.executable,str(validator)],cwd=repo,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
    if result.returncode!=0 or 'Validation passed! No errors found.' not in result.stdout:
        raise RuntimeError('upstream validation failed:\n'+result.stdout[-3000:])
    entries=[]; counts={}
    for entity in ENTITIES:
        folder=repo/'data'/entity
        if not folder.is_dir():raise RuntimeError(f'missing source entity directory: {entity}')
        files=sorted(p for p in folder.rglob('*') if p.is_file() and p.suffix.lower() in ('.yaml','.yml'))
        counts[entity]=len(files)
        for p in files:
            if p.is_symlink():raise RuntimeError(f'symlink not supported: {p}')
            rel=p.relative_to(repo/'data')
            entries.append({'path':rel.as_posix(),'sha256':digest(p),'bytes':p.stat().st_size,'entity':entity})
    if not allow_count_change and counts!=EXPECTED:raise RuntimeError(f'counts differ from validated baseline: {counts}')
    if git(repo,'rev-parse','HEAD')!=revision or git(repo,'status','--porcelain'):
        raise RuntimeError('source revision changed during preparation')
    destination.parent.mkdir(parents=True,exist_ok=True)
    staging=pathlib.Path(tempfile.mkdtemp(prefix='.meltstock-stage-',dir=destination.parent))
    try:
        for item in entries:
            src=repo/'data'/item['path']; dst=staging/'data'/item['path']
            dst.parent.mkdir(parents=True,exist_ok=True)
            shutil.copyfile(src,dst)
            if digest(dst)!=item['sha256']:raise RuntimeError('copy verification failed: '+item['path'])
            dst.chmod(0o444)
        manifest={'format':'meltstock-catalog-snapshot-v1','canonical_model':'OpenPrintTag',
                  'database_git_commit':revision,'schema_git_commit':commit,'counts':counts,
                  'total_files':len(entries),'validation':'official-validator-passed',
                  'created_utc':time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime()),'files':entries}
        if source_id is not None:
            manifest['source']={'id':source_id,'repository':source_repository,'branch':source_branch}
        payload=(json.dumps(manifest,ensure_ascii=False,indent=2)+'\n').encode()
        (staging/'manifest.json').write_bytes(payload)
        (staging/'manifest.json').chmod(0o444)
        staging.rename(destination) # atomic publication of complete staging directory
    except BaseException:
        shutil.rmtree(staging,ignore_errors=True)
        raise
    return counts,len(entries)

def main():
    p=argparse.ArgumentParser()
    p.add_argument('--repo',required=True)
    p.add_argument('--out',required=True)
    p.add_argument('--schema-commit',default='a517652d11e7d7dda5161f4a40aa3d3e8597850d')
    p.add_argument('--allow-count-change',action='store_true')
    p.add_argument('--source-id')
    p.add_argument('--source-repository')
    p.add_argument('--source-branch')
    a=p.parse_args()
    counts,total=prepare(pathlib.Path(a.repo),pathlib.Path(a.out),a.schema_commit,a.allow_count_change,
                         a.source_id,a.source_repository,a.source_branch)
    print('Prepared, NOT activated:',a.out)
    print('Total:',total,'Counts:',counts)
    print('No Docker volume or running service was modified.')
if __name__=='__main__':
    try:main()
    except Exception as e:print('ERROR:',e,file=sys.stderr);sys.exit(1)
