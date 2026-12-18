(()=>{
    'use strict';
    const supported=['de','en','fr'];
    let lang='en',dict={},allDictionaries={};
    function detect(){
        try{
            const saved=localStorage.getItem('meltstock-language');
            if(supported.includes(saved))return saved;
        }catch(_){}
        for(const candidate of navigator.languages||[navigator.language]){
            const code=String(candidate).toLowerCase().split('-')[0];
            if(supported.includes(code))return code;
        }
        return 'en';
    }
    function t(key){return dict[key]||key}
    function replaceExact(text){
        if(!Object.keys(dict).length)return text;
        const replaceCount=(key,keySingular)=>{
            for(const catalog of Object.values(allDictionaries)){
                for(const templateKey of [keySingular,key]){
                    const template=catalog[templateKey];
                    if(!template)continue;
                    const [prefix,suffix]=template.split('{count}');
                    if(text.startsWith(prefix)&&text.endsWith(suffix)){
                        const count=text.slice(prefix.length,text.length-suffix.length||undefined);
                        if(count&&/^[\d.,]+$/.test(count)){
                            const selectedKey=count==='1'?keySingular:key;
                            return t(selectedKey).replace('{count}',count);
                        }
                    }
                }
            }
            return null;
        };
        const materialCount=replaceCount('materialCount','materialCountOne');
        if(materialCount)return materialCount;
        const instanceCount=replaceCount('instanceCount','instanceCountOne');
        if(instanceCount)return instanceCount;
        const hoursSuffixes=Object.values(allDictionaries).map(catalog=>catalog.hours).filter(Boolean);
        for(const suffix of hoursSuffixes){
            if(text.endsWith(' '+suffix))return text.slice(0,-suffix.length)+t('hours');
        }
        for(const catalog of Object.values(allDictionaries)){
            const sourcePrefix=catalog.sourceField+': ';
            if(text.startsWith(sourcePrefix))return t('sourceField')+': '+text.slice(sourcePrefix.length);
        }
        if(['matte','silk','recycled','transparent','translucent','antibacterial','abrasive','contains_carbon','contains_carbon_fiber'].includes(text))return t(text);
        const original={
            'Materialien entdecken':'title',
            'Inventory · NFC (geplant)':'inventory',
            'Durchsuche den offiziellen Materialkatalog. Alle Daten bleiben unverändert.':'intro',
            'Suche & Filter':'filters',
            'Materialien durchsuchen':'search',
            'Hersteller':'brand',
            'Materialklasse':'class',
            'Materialtyp':'type',
            'Eigenschaft (Tag)':'tag',
            'Suchen':'searchButton',
            'Zurücksetzen':'reset',
            'Materialkatalog':'catalog',
            'Pro Seite':'perPage',
            'Zurück':'previous',
            'Weiter':'next',
            'Details anzeigen':'details',
            'Schließen':'close',
            'Materialdetails':'detailTitle',
            'Grunddaten':'basic',
            'Farbe & Eigenschaften':'colorProperties',
            'Druck & Trocknung':'printDry',
            'Weitere OpenPrintTag-Felder':'advanced',
            'OpenPrintTag Catalog':'catalogEyebrow',
            'Filter anzeigen':'showFilters',
            'Filter ausblenden':'hideFilters',
            'Alle Klassen':'allClasses',
            'Hersteller eingeben oder auswählen.':'brandHelp',
            'Teilwort eingeben, z. B. usame. Auswahl mit Klick oder Pfeiltasten und Enter.':'brandHint',
            'Vorschläge nicht verfügbar; freie Herstellersuche funktioniert weiterhin.':'brandHintUnavailable',
            'Lade Materialien …':'loadingMaterials',
            'Suche läuft …':'searchingMaterials',
            'nicht angegeben':'unspecified',
            'Fehler beim Laden':'loadingError',
            'Unbekannter Hersteller':'unknownBrand',
            'Unbenannt':'unnamedMaterial',
            'Farbe nicht verfügbar':'colorUnavailable',
            'Weniger anzeigen':'lessDetails',
            'Materialdaten werden geladen …':'loadingMaterialDetails',
            'UUID stimmt nicht überein':'uuidMismatch',
            'Hersteller':'manufacturerField',
            'Material':'materialField',
            'Klasse':'classField',
            'Typ':'typeField',
            'Abkürzung':'abbreviationField',
            'UUID':'uuidField',
            'Slug':'slugField',
            'Primärfarbe':'primaryColorField',
            'Tags':'tagsField',
            'Zertifizierungen':'certificationsField',
            'Quelle':'sourceField',
            'Dichte':'density',
            'Minimale Düsentemperatur':'min_print_temperature',
            'Maximale Düsentemperatur':'max_print_temperature',
            'Minimale Betttemperatur':'min_bed_temperature',
            'Maximale Betttemperatur':'max_bed_temperature',
            'Trocknungstemperatur':'drying_temperature',
            'Trocknungsdauer':'drying_time',
            'Vorheiztemperatur':'preheat_temperature',
            'Minimale Kammertemperatur':'min_chamber_temperature',
            'Ideale Kammertemperatur':'ideal_chamber_temperature',
            'Maximale Kammertemperatur':'max_chamber_temperature',
            'Matt':'matte',
            'Seidenglänzend':'silk',
            'Recycelt':'recycled',
            'Transparent':'transparent',
            'Lichtdurchlässig':'translucent',
            'Antibakteriell':'antibacterial',
            'Kohlefaserhaltig':'contains_carbon_fiber',
            'Abrasiv':'abrasive',
            'Enthält Kohlenstoff':'contains_carbon'
        };
        if(original[text])return t(original[text]);
        const pageNumber=text.match(/^(?:Seite|Page) (\d+)$/);
        if(pageNumber)return t('pageNumber').replace('{number}',pageNumber[1]);
        if(text.startsWith('Materialsuche nicht verfügbar:'))return t('materialSearchUnavailable');
        if(text.startsWith('Materialdetails nicht verfügbar:'))return t('materialDetailsUnavailable');
        const colorLabel=text.match(/^Farbe (#[0-9a-fA-F]{6,8})$/);
        if(colorLabel)return t('colorLabel')+' '+colorLabel[1];
        const metadata=text.match(/^UUID: (.+) \| Slug: (.*) \| Farbe: (.*)$/);
        if(metadata)return `${t('uuidField')}: ${metadata[1]} | ${t('slugField')}: ${metadata[2]} | ${t('colorLabel')}: ${replaceExact(metadata[3])}`;
        if(text.startsWith('Quelle: '))return t('sourceField')+text.slice('Quelle'.length);
        for(const catalog of Object.values(allDictionaries)){
            for(const [key,value] of Object.entries(catalog)){
                if(value===text)return t(key);
            }
        }
        return text;
    }
    function translate(){
        document.documentElement.lang=lang;
        if(document.title)document.title=replaceExact(document.title);
        document.querySelectorAll('[data-i18n]').forEach(element=>{
            const value=t(element.dataset.i18n);
            if(!element.dataset.i18nLast||element.textContent===element.dataset.i18nLast){
                if(element.textContent!==value)element.textContent=value;
                element.dataset.i18nLast=value;
            }
        });
        for(const [attribute,key] of [['placeholder','i18nPlaceholder'],['aria-label','i18nAriaLabel'],['title','i18nTitle']]){
            document.querySelectorAll(`[data-i18n-${attribute}]`).forEach(element=>{
                element.setAttribute(attribute,t(element.dataset[key]));
            });
            document.querySelectorAll(`[${attribute}]`).forEach(element=>{
                const value=element.getAttribute(attribute);
                const translated=replaceExact(value);
                if(value!==translated)element.setAttribute(attribute,translated);
            });
        }
        if(document.title){
            const titleElement=document.querySelector('title[data-i18n]');
            if(titleElement)document.title=t(titleElement.dataset.i18n);
        }
        const walk=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT);
        let node;
        while(node=walk.nextNode()){
            if(!node.parentElement||node.parentElement.closest('[data-i18n]')||['SCRIPT','STYLE','TEXTAREA'].includes(node.parentElement.tagName))continue;
            const text=node.textContent.trim();
            const value=replaceExact(text);
            if(value!==text)node.textContent=node.textContent.replace(text,value);
        }
        const select=document.getElementById('meltstock-language');
        if(select)select.value=lang;
    }
    async function setLanguage(code,persist){
        if(!supported.includes(code))code='en';
        if(!allDictionaries[code])throw Error('translation unavailable');
        dict=allDictionaries[code];
        lang=code;
        if(persist){
            try{localStorage.setItem('meltstock-language',code)}catch(_){}
        }
        translate();
        window.dispatchEvent(new CustomEvent('meltstock:languagechange',{detail:{language:lang}}));
    }
    window.meltstockI18n={t,language:()=>lang};
    function setup(){
        const select=document.createElement('select');
        select.id='meltstock-language';
        select.setAttribute('aria-label','Language / Sprache / Langue');
        for(const [value,label] of [['de','Deutsch'],['en','English'],['fr','Français']]){
            const option=document.createElement('option');
            option.value=value;
            option.textContent=label;
            select.append(option);
        }
        select.style.cssText='min-height:40px;border-radius:8px;padding:6px;margin-left:auto';
        const top=document.querySelector('.top .shell')||document.body;
        top.append(select);
        select.addEventListener('change',()=>setLanguage(select.value,true).catch(console.error));
        window.addEventListener('click',event=>{
            if(!(event.target instanceof Element))return;
            const button=event.target.closest('.card button');
            if(!button||button.textContent.trim()!==t('details')||button.textContent.trim()==='Details anzeigen')return;
            // The existing materials click handler matches this German label.
            button.textContent='Details anzeigen';
            event.preventDefault();
            event.stopImmediatePropagation();
            button.click();
            if(button.isConnected)button.textContent=t('details');
        },true);
        const observer=new MutationObserver(()=>{
            observer.disconnect();
            translate();
            observer.observe(document.body,{childList:true,subtree:true});
        });
        observer.observe(document.body,{childList:true,subtree:true});
        Promise.all(supported.map(async code=>{
            const response=await fetch('/i18n/'+code+'.json',{cache:'no-store'});
            if(!response.ok)throw Error('translation unavailable');
            allDictionaries[code]=await response.json();
        })).then(()=>setLanguage(detect(),false)).catch(console.error);
    }
    if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',setup,{once:true});
    else setup();
})();
