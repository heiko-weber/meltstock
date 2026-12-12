#!/usr/bin/env python3
"""Read-only end-to-end checks against the running meltstock materials container."""
import argparse, json, statistics, subprocess, sys, time
from urllib.parse import urlencode

BASE='http://127.0.0.1:8081/api/v1/materials/search'

def request(params):
    url=BASE+'?'+urlencode(params)
    start=time.perf_counter()
    proc=subprocess.run(['docker','exec','meltstock-materials-1','wget','-qO-',url],capture_output=True,text=True,timeout=30)
    ms=(time.perf_counter()-start)*1000
    if proc.returncode:raise RuntimeError(f'API request failed: {params}: {proc.stderr.strip()}')
    result=json.loads(proc.stdout)
    if not isinstance(result,dict) or not isinstance(result.get('items'),list):raise RuntimeError('invalid API response')
    return result,ms

def check(cond,message):
    if not cond:raise AssertionError(message)

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument('--expected-materials',type=int,default=16720)
    parser.add_argument('--iterations',type=int,default=10)
    args=parser.parse_args()
    if not 1<=args.iterations<=100:parser.error('iterations must be 1..100')
    tests=[]
    def run(name,params,verify):
        result,elapsed=request(params)
        verify(result)
        tests.append({'test':name,'passed':True,'elapsed_ms':round(elapsed,2),'total':result['total']})
        print(f'PASS {name}: total={result["total"]}, {elapsed:.1f} ms')
        return result
    def baseline(r):
        check(r['total']==args.expected_materials,f'expected {args.expected_materials} materials, got {r["total"]}')
        check(len(r['items'])==25,'default page size must be 25')
        check(r.get('catalog_commit')=='6a55a8c3b94752cba555f3cb7dcf0c6fed278094','unexpected catalog commit')
    first=run('baseline',{},baseline)
    second=run('page two',{'offset':25},lambda r:(check(r['total']==args.expected_materials,'page total differs'),check(not set(x['uuid'] for x in first['items']) & set(x['uuid'] for x in r['items']),'overlapping pages')))
    run('PLA type',{'type':'PLA','limit':5},lambda r:check(all(x['material_type'].lower()=='pla' for x in r['items']),'type filter mismatch'))
    run('FFF class',{'class':'FFF','limit':5},lambda r:check(all(x['material_class'].lower()=='fff' for x in r['items']),'class filter mismatch'))
    run('combined brand/type',{'brand':'123-3d','type':'PLA','limit':10},lambda r:check(all(x['brand_slug']=='123-3d' and x['material_type'].lower()=='pla' for x in r['items']),'combined filter mismatch'))
    run('tag',{'tag':'antibacterial','limit':10},lambda r:check(all('antibacterial' in [t.lower() for t in x['tags']] for x in r['items']),'tag filter mismatch'))
    run('case insensitive',{'q':'pLa','limit':5},lambda r:check(r['total']>0,'case-insensitive search returned no hits'))
    run('empty page',{'offset':1000000,'limit':2},lambda r:check(len(r['items'])==0 and r['total']==args.expected_materials,'empty page invalid'))
    run('max page',{'limit':100},lambda r:check(len(r['items'])==100,'max page size invalid'))
    # Invalid input must be rejected, not silently coerced.
    for name,params in [('invalid limit',{'limit':101}),('negative offset',{'offset':-1}),('zero limit',{'limit':0})]:
        url=BASE+'?'+urlencode(params)
        proc=subprocess.run(['docker','exec','meltstock-materials-1','wget','-S','-O-',url],capture_output=True,text=True,timeout=30)
        # BusyBox wget may differ by version; only accept an explicit HTTP 400 marker.
        text=proc.stderr+'\n'+proc.stdout
        check('400 Bad Request' in text or '400 Bad request' in text,f'{name}: expected HTTP 400, got {text[:300]}')
        tests.append({'test':name,'passed':True})
        print('PASS',name)
    samples=[]
    for _ in range(args.iterations):
        _,elapsed=request({'q':'PLA','limit':25})
        samples.append(elapsed)
    metrics={'samples':len(samples),'median_ms':round(statistics.median(samples),2),'max_ms':round(max(samples),2)}
    print('Latency (includes docker exec overhead):',metrics)
    report={'format':'meltstock-search-qa-v1','catalog_commit':first['catalog_commit'],'tests':tests,'latency':metrics,'passed':True}
    out='material-search-qa-report.json'
    with open(out,'x',encoding='utf-8') as f:json.dump(report,f,indent=2);f.write('\n')
    print('Report:',out)
if __name__=='__main__':
    try:main()
    except (RuntimeError,AssertionError,subprocess.TimeoutExpired,OSError,ValueError) as exc:
        print('FAIL:',exc,file=sys.stderr);sys.exit(1)
