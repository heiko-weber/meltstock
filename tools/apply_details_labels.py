#!/usr/bin/env python3
"""Narrow, guarded WEB-2c.2g patch: only presentation of material details."""
from pathlib import Path
p=Path('services/web/static/materials.html')
s=p.read_text(encoding='utf-8')
if 'function prettyProperties(' in s:
 print('WEB-2c.2g already integrated; no changes')
 raise SystemExit(0)
anchor='async function show(uid)'
old="content.append(section('Druck & Trocknung',m.properties||{}));"
tags="Tags:m.tags?.join(', ')"
if s.count(anchor)!=1 or s.count(old)!=1 or s.count(tags)!=1:
 raise SystemExit('Current detail HTML differs; no files changed')
formatters='''const fieldLabels={density:['Dichte','g/cm³'],min_print_temperature:['Minimale Düsentemperatur','°C'],max_print_temperature:['Maximale Düsentemperatur','°C'],preheat_temperature:['Vorheiztemperatur','°C'],min_bed_temperature:['Minimale Betttemperatur','°C'],max_bed_temperature:['Maximale Betttemperatur','°C'],drying_temperature:['Trocknungstemperatur','°C'],drying_time:['Trocknungsdauer','min'],min_chamber_temperature:['Minimale Kammertemperatur','°C'],ideal_chamber_temperature:['Ideale Kammertemperatur','°C'],max_chamber_temperature:['Maximale Kammertemperatur','°C']};const tagLabels={contains_carbon_fiber:'Kohlefaserhaltig',contains_carbon:'Enthält Kohlenstoff',abrasive:'Abrasiv',matte:'Matt',silk:'Seidenglänzend',recycled:'Recycelt',transparent:'Transparent',translucent:'Lichtdurchlässig',antibacterial:'Antibakteriell'};function localizedNumber(value){return typeof value==='number'?value.toLocaleString('de-DE',{maximumFractionDigits:6}):String(value)}function prettyProperties(properties){const out={};for(const [key,value] of Object.entries(properties||{})){if(value===null||value===undefined)continue;const [label,unit]=fieldLabels[key]||[key,''];let formatted=localizedNumber(value);if(key==='drying_time'&&typeof value==='number'&&value>=60&&value%60===0){formatted=localizedNumber(value/60)+' Stunden'}else if(unit){formatted+=' '+unit}out[label]=formatted}return out}function prettyTags(tags){return Array.isArray(tags)?tags.map(tag=>tagLabels[tag]||tag.replaceAll('_',' ')).join(', '):''}'''
s=s.replace(anchor,formatters+anchor,1)
s=s.replace(old,"content.append(section('Druck & Trocknung',prettyProperties(m.properties||{})));",1)
s=s.replace(tags,'Tags:prettyTags(m.tags)',1)
p.write_text(s,encoding='utf-8')
print('WEB-2c.2g labels and units integrated; no API or catalog changes')
