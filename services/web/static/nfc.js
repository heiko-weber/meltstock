(()=>{
'use strict';
const mimeType='application/vnd.openprinttag';
const $=id=>document.getElementById(id);
const t=key=>window.meltstockI18n?.t(key)||key;
const uuidPattern=/^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
const namespaces={
  brand:'5269dfb7-1559-440a-85be-aba5f3eff2d2',
  material:'616fc86d-7d99-4953-96c7-46d2836b9be9',
  package:'6f7d485e-db8d-4979-904e-a231cd6602b2',
  instance:'31062f81-b5bd-4f86-a5f8-46367e841508'
};
let activeController=null,statusKey='';

function fail(code){const error=new Error(code);error.code=code;throw error}
function asBytes(data){
  if(data instanceof Uint8Array)return new Uint8Array(data.buffer,data.byteOffset,data.byteLength);
  if(data instanceof ArrayBuffer)return new Uint8Array(data);
  if(data instanceof DataView)return new Uint8Array(data.buffer,data.byteOffset,data.byteLength);
  fail('nfcInvalidTag');
}
function readArgument(bytes,cursor,additional){
  const readByte=()=>{if(cursor.offset>=cursor.limit)fail('nfcInvalidTag');return bytes[cursor.offset++]};
  const readNumber=count=>{if(cursor.offset+count>cursor.limit)fail('nfcInvalidTag');let value=0;for(let i=0;i<count;i++)value=value*256+readByte();return value};
  if(additional<24)return additional;
  if(additional===24)return readNumber(1);
  if(additional===25)return readNumber(2);
  if(additional===26)return readNumber(4);
  if(additional===27){
    if(cursor.offset+8>cursor.limit)fail('nfcInvalidTag');
    let value=0n;for(let i=0;i<8;i++)value=(value<<8n)|BigInt(readByte());
    return value<=BigInt(Number.MAX_SAFE_INTEGER)?Number(value):value;
  }
  if(additional===31)return null;
  fail('nfcInvalidTag');
}
function safeLength(value,cursor){
  if(typeof value==='bigint'||!Number.isSafeInteger(value)||value<0||value>cursor.limit-cursor.offset)fail('nfcInvalidTag');
  return value;
}
function halfFloat(bits){
  const sign=bits&0x8000?-1:1,exponent=(bits>>10)&31,fraction=bits&1023;
  if(exponent===0)return sign*Math.pow(2,-14)*(fraction/1024);
  if(exponent===31)return fraction?NaN:sign*Infinity;
  return sign*Math.pow(2,exponent-15)*(1+fraction/1024);
}
function decodeItem(bytes,cursor,depth=0){
  if(depth>32||cursor.offset>=cursor.limit)fail('nfcInvalidTag');
  const initial=bytes[cursor.offset++],major=initial>>5,additional=initial&31;
  const argumentOffset=cursor.offset;
  const argument=readArgument(bytes,cursor,additional);
  if(major===0)return argument;
  if(major===1)return typeof argument==='bigint'?-1n-argument:-1-argument;
  if(major===2||major===3){
    const chunks=[];
    if(argument===null){
      while(cursor.offset<cursor.limit&&bytes[cursor.offset]!==0xff){
        const chunkInitial=bytes[cursor.offset++],chunkMajor=chunkInitial>>5,chunkAdditional=chunkInitial&31;
        if(chunkMajor!==major||chunkAdditional===31)fail('nfcInvalidTag');
        const length=safeLength(readArgument(bytes,cursor,chunkAdditional),cursor);
        if(cursor.offset+length>cursor.limit)fail('nfcInvalidTag');
        chunks.push(bytes.subarray(cursor.offset,cursor.offset+length));cursor.offset+=length;
      }
      if(cursor.offset>=cursor.limit)fail('nfcInvalidTag');
      cursor.offset++;
    }else{
      const length=safeLength(argument,cursor);
      if(cursor.offset+length>cursor.limit)fail('nfcInvalidTag');
      chunks.push(bytes.subarray(cursor.offset,cursor.offset+length));cursor.offset+=length;
    }
    const length=chunks.reduce((total,chunk)=>total+chunk.length,0),joined=new Uint8Array(length);
    let offset=0;for(const chunk of chunks){joined.set(chunk,offset);offset+=chunk.length}
    if(major===2)return joined;
    try{return new TextDecoder('utf-8',{fatal:true}).decode(joined)}catch{fail('nfcInvalidTag')}
  }
  if(major===4){
    const values=[];
    if(argument===null){
      while(cursor.offset<cursor.limit&&bytes[cursor.offset]!==0xff)values.push(decodeItem(bytes,cursor,depth+1));
      if(cursor.offset>=cursor.limit)fail('nfcInvalidTag');
      cursor.offset++;
    }else{
      const count=safeLength(argument,cursor);
      for(let i=0;i<count;i++)values.push(decodeItem(bytes,cursor,depth+1));
    }
    return values;
  }
  if(major===5){
    const values=new Map();
    const pair=()=>{
      const key=decodeItem(bytes,cursor,depth+1);
      if(!Number.isSafeInteger(key))fail('nfcInvalidTag');
      if(values.has(key))fail('nfcInvalidTag');
      values.set(key,decodeItem(bytes,cursor,depth+1));
    };
    if(argument===null){
      while(cursor.offset<cursor.limit&&bytes[cursor.offset]!==0xff)pair();
      if(cursor.offset>=cursor.limit)fail('nfcInvalidTag');
      cursor.offset++;
    }else{
      const count=safeLength(argument,cursor);
      for(let i=0;i<count;i++)pair();
    }
    return values;
  }
  if(major===6)return {tag:argument,value:decodeItem(bytes,cursor,depth+1)};
  if(major===7){
    if(additional===20)return false;
    if(additional===21)return true;
    if(additional===22)return null;
    if(additional===23)return undefined;
    if(additional===24)return argument;
    if(additional===25)return halfFloat(argument);
    if(additional===26)return new DataView(bytes.buffer,bytes.byteOffset+argumentOffset,4).getFloat32(0,false);
    if(additional===27)return new DataView(bytes.buffer,bytes.byteOffset+argumentOffset,8).getFloat64(0,false);
  }
  fail('nfcInvalidTag');
}
function parseUUID(value){
  if(!(value instanceof Uint8Array)||value.length!==16)fail('nfcInvalidTag');
  const hex=[...value].map(byte=>byte.toString(16).padStart(2,'0')).join('');
  return hex.slice(0,8)+'-'+hex.slice(8,12)+'-'+hex.slice(12,16)+'-'+hex.slice(16,20)+'-'+hex.slice(20);
}
function uuidBytes(uuid){
  if(!uuidPattern.test(uuid))fail('nfcInvalidTag');
  return new Uint8Array(uuid.replaceAll('-','').match(/../g).map(pair=>parseInt(pair,16)));
}
function asUUID(map,key){
  if(!map.has(key))return null;
  return parseUUID(map.get(key));
}
function asText(map,key){
  if(!map.has(key))return null;
  const value=map.get(key);if(typeof value!=='string')fail('nfcInvalidTag');return value;
}
function asInteger(map,key){
  if(!map.has(key))return null;
  const value=map.get(key);
  if(typeof value==='bigint')return value;
  if(!Number.isSafeInteger(value))fail('nfcInvalidTag');
  return value;
}
function uuidText(bytes){return parseUUID(bytes)}
async function uuidV5(namespace,parts){
  if(!window.crypto?.subtle?.digest)return null;
  const prefix=uuidBytes(namespace),size=parts.reduce((sum,part)=>sum+part.length,0),input=new Uint8Array(prefix.length+size);
  input.set(prefix);let offset=prefix.length;
  for(const part of parts){input.set(part,offset);offset+=part.length}
  const digest=new Uint8Array(await window.crypto.subtle.digest('SHA-1',input));
  digest[6]=(digest[6]&0x0f)|0x50;digest[8]=(digest[8]&0x3f)|0x80;
  return digest.slice(0,16);
}
function tagUID(serialNumber){
  if(typeof serialNumber!=='string')return null;
  const hex=serialNumber.replace(/^0x/i,'').replace(/[\s:-]/g,'');
  if(!/^[0-9a-f]{16}$/i.test(hex))return null;
  const bytes=new Uint8Array(hex.match(/../g).map(pair=>parseInt(pair,16)));
  if(bytes[0]===0xe0)return bytes;
  if(bytes[7]===0xe0)return bytes.reverse();
  return null;
}
function regionInteger(meta,key,fallback){
  if(!meta.has(key))return fallback;
  const value=meta.get(key);
  if(!Number.isSafeInteger(value)||value<0)fail('nfcInvalidTag');
  return value;
}
async function decodePayload(data,serialNumber){
  const bytes=asBytes(data);
  if(bytes.length===0||bytes.length>4096)fail('nfcInvalidTag');
  const cursor={offset:0,limit:bytes.length},meta=decodeItem(bytes,cursor);
  if(!(meta instanceof Map))fail('nfcInvalidTag');
  const mainOffset=regionInteger(meta,0,cursor.offset),mainSize=regionInteger(meta,1,null),auxOffset=regionInteger(meta,2,null);
  const mainEnd=mainSize===null?(auxOffset!==null&&auxOffset>mainOffset?auxOffset:bytes.length):mainOffset+mainSize;
  if(mainOffset<cursor.offset||mainOffset>=bytes.length||mainEnd<=mainOffset||mainEnd>bytes.length)fail('nfcInvalidTag');
  const mainCursor={offset:mainOffset,limit:mainEnd},main=decodeItem(bytes,mainCursor);
  if(!(main instanceof Map))fail('nfcInvalidTag');
  const brandName=asText(main,11),materialName=asText(main,10),gtin=asInteger(main,4);
  if(gtin!==null&&(typeof gtin==='bigint'?gtin<0n:gtin<0))fail('nfcInvalidTag');
  const explicitBrandUUID=asUUID(main,3),explicitMaterialUUID=asUUID(main,2),explicitPackageUUID=asUUID(main,1),explicitInstanceUUID=asUUID(main,0);
  let brandUUID=explicitBrandUUID?uuidBytes(explicitBrandUUID):null;
  if(!brandUUID&&brandName!==null)brandUUID=await uuidV5(namespaces.brand,[new TextEncoder().encode(brandName)]);
  let materialUUID=explicitMaterialUUID?uuidBytes(explicitMaterialUUID):null;
  if(!materialUUID&&brandUUID&&materialName!==null)materialUUID=await uuidV5(namespaces.material,[brandUUID,new TextEncoder().encode(materialName)]);
  let packageUUID=explicitPackageUUID?uuidBytes(explicitPackageUUID):null;
  if(!packageUUID&&brandUUID&&gtin!==null)packageUUID=await uuidV5(namespaces.package,[brandUUID,new TextEncoder().encode(String(gtin))]);
  let instanceUUID=explicitInstanceUUID?uuidBytes(explicitInstanceUUID):null;
  if(!instanceUUID){
    const uid=tagUID(serialNumber);
    if(uid)instanceUUID=await uuidV5(namespaces.instance,[uid]);
  }
  const fields={
    brandName,
    materialName,
    brandUUID:brandUUID?uuidText(brandUUID):null,
    materialUUID:materialUUID?uuidText(materialUUID):null,
    packageUUID:packageUUID?uuidText(packageUUID):null,
    instanceUUID:instanceUUID?uuidText(instanceUUID):null,
    instanceUUIDSource:explicitInstanceUUID?'tag':instanceUUID?'uid':'',
    materialClass:asInteger(main,8)
  };
  return fields;
}
let statusKind='';
function setStatus(key,kind=''){
  statusKey=key;statusKind=kind;
  const status=$('nfc-status');
  status.dataset.key=key;
  status.textContent=key?t(key):'';
  status.className='form-message'+(kind?' '+kind:'');
}
function setMaterialSearch(value){
  const input=$('material-search');
  input.value=value;
  input.dispatchEvent(new Event('input',{bubbles:true}));
}
function renderFields(fields){
  $('nfc-tag-brand').textContent=fields.brandName||t('notAvailable');
  $('nfc-tag-material').textContent=fields.materialName||t('notAvailable');
  $('nfc-tag-instance').textContent=fields.instanceUUID||t('notAvailable');
  $('nfc-tag-material-uuid').textContent=fields.materialUUID||t('notAvailable');
  $('nfc-tag-package').textContent=fields.packageUUID||t('notAvailable');
  $('nfc-details').hidden=false;
}
function stopScan(){
  if(activeController)activeController.abort();
  activeController=null;
  $('read-nfc').disabled=false;
  $('stop-nfc').hidden=true;
}
function scanErrorKey(error){
  if(error?.name==='NotAllowedError')return 'nfcPermissionDenied';
  if(error?.name==='NotSupportedError')return 'nfcUnsupported';
  return 'nfcReadFailed';
}
async function isInstanceRegistered(uuid){
  let response;
  try{response=await fetch('/api/inventory/instances/'+encodeURIComponent(uuid),{headers:{Accept:'application/json'}})}
  catch(error){console.error('OpenPrintTag inventory lookup failed',error);fail('nfcInventoryLookupFailed')}
  if(response.status===404)return false;
  if(!response.ok)fail('nfcInventoryLookupFailed');
  let instance;
  try{instance=await response.json()}catch{fail('nfcInventoryLookupFailed')}
  if(String(instance.instance_uuid||'').toLowerCase()!==uuid.toLowerCase())fail('nfcInventoryLookupFailed');
  return true;
}
async function handleReading(event){
  try{
    const records=Array.from(event.message?.records||[]);
    const record=records.find(item=>String(item.mediaType||'').toLowerCase()===mimeType);
    if(!record)fail('nfcUnsupportedTag');
    const fields=await decodePayload(record.data,event.serialNumber);
    renderFields(fields);
    if(fields.instanceUUID&&await isInstanceRegistered(fields.instanceUUID)){
      const focused=await window.meltstockInventory?.focusInstanceByUUID(fields.instanceUUID);
      if(!focused)fail('nfcInventoryFocusFailed');
      setStatus('nfcInstanceAlreadyRegistered','success');
      return;
    }
    $('instance-uuid').value=fields.instanceUUID||'';
    $('package-uuid').value=fields.packageUUID||'';
    setMaterialSearch('');
    let materialSelected=false;
    let lookupFailed=false;
    if(fields.materialUUID&&window.meltstockInventory?.selectMaterialByUUID){
      try{materialSelected=await window.meltstockInventory.selectMaterialByUUID(fields.materialUUID)}
      catch(error){console.error('OpenPrintTag material lookup failed',error);lookupFailed=true}
    }
    if(!materialSelected)setMaterialSearch([fields.brandName,fields.materialName].filter(Boolean).join(' '));
    if(!fields.instanceUUID)setStatus('nfcInstanceUuidMissing','error');
    else if(lookupFailed)setStatus('nfcMaterialLookupFailed','error');
    else if(fields.materialUUID&&!materialSelected)setStatus('nfcMaterialNotInCatalog');
    else setStatus('nfcTagRead','success');
  }catch(error){
    console.error('OpenPrintTag read failed',error);
    setStatus(error?.code||'nfcInvalidTag','error');
  }
}
async function startScan(){
  if(!window.isSecureContext){setStatus('nfcSecureContext','error');return}
  if(typeof window.NDEFReader!=='function'){setStatus('nfcUnsupported','error');return}
  const controller=new AbortController();
  try{
    const reader=new window.NDEFReader();
    activeController=controller;
    $('read-nfc').disabled=true;
    $('stop-nfc').hidden=false;
    $('nfc-details').hidden=true;
    setStatus('nfcScanning');
    reader.addEventListener('reading',event=>{
      stopScan();
      void handleReading(event);
    },{once:true,signal:controller.signal});
    reader.addEventListener('readingerror',()=>{
      stopScan();
      setStatus('nfcReadFailed','error');
    },{once:true,signal:controller.signal});
    await reader.scan({signal:controller.signal});
  }
  catch(error){
    if(error?.name==='AbortError')return;
    stopScan();
    setStatus(scanErrorKey(error),'error');
  }
}
function initialize(){
  $('read-nfc').addEventListener('click',startScan);
  $('stop-nfc').addEventListener('click',()=>{stopScan();setStatus('nfcStopped')});
  if(!window.isSecureContext){$('read-nfc').disabled=true;setStatus('nfcSecureContext')}
  else if(typeof window.NDEFReader!=='function'){$('read-nfc').disabled=true;setStatus('nfcUnsupported')}
  else setStatus('nfcReady');
  window.addEventListener('meltstock:languagechange',()=>{if(statusKey)setStatus(statusKey,statusKind)});
}
window.MeltstockNFC={decodePayload};
if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',initialize,{once:true});
else initialize();
})();
