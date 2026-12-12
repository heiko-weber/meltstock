from pathlib import Path
p=Path('services/materials/main.go');q=Path('services/web/main.go')
a=p.read_text();b=q.read_text()
if 'addMaterialDetails(mux,' in a or 'addMaterialDetailsProxy(mux,' in b:
 print('Already integrated');raise SystemExit(0)
if a.count('return mux')!=1 or b.count('addMaterialsPage(mux, materials)')!=1:raise SystemExit('Router anchors differ; no files modified')
a=a.replace('return mux','addMaterialDetails(mux,os.Getenv("MATERIALS_DETAILS_INDEX"))\n return mux',1)
b=b.replace('addMaterialsPage(mux, materials)','addMaterialsPage(mux, materials)\n addMaterialDetailsProxy(mux,materials)',1)
p.write_text(a);q.write_text(b);print('Material detail routes integrated')
