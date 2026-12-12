#!/usr/bin/env python3
"""Guarded, narrowly scoped integration with current WEB-2c.2d files."""
from pathlib import Path

html=Path('services/web/static/materials.html')
search=Path('services/materials/search_routes.go')
web=Path('services/web/materials_page.go')
files={p:p.read_text(encoding='utf-8') for p in (html,search,web)}
a=files[html];b=files[search];c=files[web]
if 'brand-suggestions' in a or 'addBrandSuggestions(mux,service)' in b:
 print('Already integrated. No changes.');raise SystemExit(0)
old_label='Material oder Hersteller<input id="q"'
old_brand='Hersteller-Slug<input id="brand" name="brand" placeholder="z. B. polymaker"></label>'
old_fields="const fields=['q','brand','class','type','tag'];"
old_loop="for(const key of fields){const val=$(key).value.trim();if(val)params.set(key,val)}"
old_event="for(const key of fields){$(key).addEventListener('input',schedule);$(key).addEventListener('change',schedule)}"
old_reset="$('search-form').reset();offset=0;load()"
old_end="load()})();"
checks=[(a,old_label),(a,old_brand),(a,old_fields),(a,old_loop),(a,old_event),(a,old_reset),(a,old_end),
        (b,'service:=newSearchService(indexPath)'),(c,'mux.HandleFunc("GET /api/materials/search",')]
if any(text.count(anchor)!=1 for text,anchor in checks):
 raise SystemExit('Current source differs; no files changed. Please provide the complete current files.')
a=a.replace(old_label,'Materialien durchsuchen<input id="q"',1)
a=a.replace(old_brand,'Hersteller<input id="brand" name="brand" type="search" placeholder="Name oder Teilwort, z. B. usame" autocomplete="off" role="combobox" aria-autocomplete="list" aria-expanded="false" aria-controls="brand-suggestions"><div id="brand-suggestions" role="listbox" class="brand-suggestions" hidden></div><span id="brand-hint" class="brand-hint">Tippen und Hersteller auswählen. Ohne Auswahl wird nach dem eingegebenen Teilwort gesucht.</span></label>',1)
a=a.replace(old_fields,"const fields=['q','class','type','tag'];let selectedBrand='';let brands=[];let activeSuggestion=-1;",1)
a=a.replace(old_loop,"for(const key of fields){const val=$(key).value.trim();if(val)params.set(key,val)}const rawBrand=$('brand').value.trim();if(selectedBrand&&rawBrand===selectedBrand){params.set('brand',selectedBrand)}else if(rawBrand){params.set('brand_contains',rawBrand)}",1)
a=a.replace(old_event,old_event+"$('brand').addEventListener('input',()=>{selectedBrand='';showBrandSuggestions();schedule()});$('brand').addEventListener('focus',showBrandSuggestions);$('brand').addEventListener('keydown',handleBrandKeys);document.addEventListener('click',e=>{if(!e.target.closest('#brand-suggestions')&&e.target!==$('brand'))hideBrandSuggestions()});",1)
a=a.replace(old_reset,"$('search-form').reset();selectedBrand='';hideBrandSuggestions();offset=0;load()",1)
brand_js='''
function hideBrandSuggestions(){const list=$('brand-suggestions');list.hidden=true;$('brand').setAttribute('aria-expanded','false');activeSuggestion=-1}
function chooseBrand(value){selectedBrand=value;$('brand').value=value;hideBrandSuggestions();offset=0;load()}
function showBrandSuggestions(){const term=$('brand').value.trim().toLocaleLowerCase('de-DE');const matches=brands.filter(name=>name.toLocaleLowerCase('de-DE').includes(term)).slice(0,12);const list=$('brand-suggestions');list.replaceChildren();if(!term||!matches.length){hideBrandSuggestions();return}for(let i=0;i<matches.length;i++){const option=node('button','brand-option',matches[i]);option.type='button';option.setAttribute('role','option');option.setAttribute('aria-selected','false');option.addEventListener('click',()=>chooseBrand(matches[i]));list.append(option)}list.hidden=false;$('brand').setAttribute('aria-expanded','true');activeSuggestion=-1}
function handleBrandKeys(e){const options=[...$('brand-suggestions').querySelectorAll('button')];if(e.key==='Escape'){hideBrandSuggestions();return}if(!options.length||$('brand-suggestions').hidden)return;if(e.key==='ArrowDown'||e.key==='ArrowUp'){e.preventDefault();activeSuggestion=(activeSuggestion+(e.key==='ArrowDown'?1:-1)+options.length)%options.length;options.forEach((option,i)=>option.setAttribute('aria-selected',String(i===activeSuggestion)))}else if(e.key==='Enter'&&activeSuggestion>=0){e.preventDefault();chooseBrand(options[activeSuggestion].textContent)}}
async function loadBrands(){try{const response=await fetch('/api/materials/brands');if(!response.ok)throw Error('HTTP '+response.status);const data=await response.json();if(!Array.isArray(data.items))throw Error('invalid brands');brands=data.items.filter(x=>typeof x==='string');$('brand-hint').textContent='Teilwort eingeben, z. B. usame. Auswahl per Klick oder Pfeiltasten und Enter.'}catch(err){$('brand-hint').textContent='Herstellervorschläge momentan nicht verfügbar. Freie Suche funktioniert weiterhin.'}}
'''
a=a.replace(old_end,brand_js+'loadBrands();'+old_end,1)
css='''.brand-suggestions{position:relative;z-index:5;background:var(--panel);border:1px solid var(--line);border-radius:9px;margin-top:4px;max-height:260px;overflow:auto;box-shadow:var(--shadow)}.brand-suggestions[hidden]{display:none}.brand-option{display:block;width:100%;padding:11px;text-align:left;border:0;background:var(--panel);color:var(--ink);min-height:44px}.brand-option:hover,.brand-option[aria-selected="true"]{background:var(--soft)}.brand-hint{display:block;color:var(--muted);font-size:.72rem;font-weight:400;margin-top:6px;line-height:1.4}'''
a=a.replace('</style>',css+'</style>',1)
# Add a separate partial-brand filter to preserve independent material text queries.
old_filter='q,brand,class,typ,tag,color:=norm(values.Get("q")),norm(values.Get("brand")),norm(values.Get("class")),norm(values.Get("type")),norm(values.Get("tag")),norm(values.Get("color"))'
if b.count(old_filter)!=1 or b.count('if !matchesMaterial(m,q,brand,class,typ,tag,color){continue}')!=1:
 raise SystemExit('Search API filter anchors differ; no files changed')
b=b.replace(old_filter,old_filter+'\n  brandContains:=norm(values.Get("brand_contains"))',1)
b=b.replace('if !matchesMaterial(m,q,brand,class,typ,tag,color){continue}', 'if !matchesMaterial(m,q,brand,class,typ,tag,color)|| (brandContains!="" && !strings.Contains(strings.ToLower(m.BrandSlug),brandContains)){continue}',1)
b=b.replace('len(color)>100{', 'len(color)>100||len(brandContains)>100{',1)
b=b.replace('service:=newSearchService(indexPath)','service:=newSearchService(indexPath)\n addBrandSuggestions(mux,service)',1)
# Same-origin proxy; no direct access to the internal materials service from browser.
proxy='''mux.HandleFunc("GET /api/materials/brands",func(w http.ResponseWriter,r *http.Request){
  req,err:=http.NewRequestWithContext(r.Context(),http.MethodGet,strings.TrimRight(materialsBase,"/")+"/api/v1/materials/brands",nil)
  if err!=nil{http.Error(w,"backend unavailable",502);return}
  resp,err:=client.Do(req)
  if err!=nil{http.Error(w,"material service unavailable",502);return}
  defer resp.Body.Close()
  w.Header().Set("Content-Type","application/json; charset=utf-8")
  w.Header().Set("Cache-Control","no-store")
  w.WriteHeader(resp.StatusCode)
  _,_=io.Copy(w,io.LimitReader(resp.Body,1<<20))
 })
 '''
c=c.replace('"tag":true,"color":true', '"tag":true,"color":true,"brand_contains":true')
c=c.replace('mux.HandleFunc("GET /api/materials/search",',proxy+'mux.HandleFunc("GET /api/materials/search",',1)
for p,s in ((html,a),(search,b),(web,c)):p.write_text(s,encoding='utf-8')
print('Autocomplete integrated in current HTML, materials API and same-origin web proxy.')
