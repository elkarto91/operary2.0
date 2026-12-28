/** Client-only preflight. This does not replace the authoritative Python importer. */
export const MAX_REFERENCE_BYTES = 32 * 1024 * 1024
export const MAX_REFERENCE_ROWS = 100_000
export type ReferencePreflight = {
  ok: boolean; errors: string[]; issueCount: number
  entities: number; relationships: number; sources: number; batch: string
  entityTypes: Record<string, number>; relationTypes: Record<string, number>
}
type Hash = (data: Uint8Array) => Promise<string>
const asObject = (v: unknown): Record<string, unknown> | null =>
  v !== null && typeof v === 'object' && !Array.isArray(v) ? v as Record<string, unknown> : null
const text = (v: unknown, limit = 512): v is string => typeof v === 'string' && !!v.trim() && v.length <= limit && !v.includes('\0')
const id = (v: unknown): v is string => typeof v === 'string' && /^[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}$/.test(v)
const kind = (v: unknown): v is string => typeof v === 'string' && /^[a-z][a-z0-9_]{0,63}$/.test(v)
const relation = (v: unknown): v is string => typeof v === 'string' && /^[A-Z][A-Z0-9_]{0,63}$/.test(v)
const decode = (b: Uint8Array) => new TextDecoder('utf-8', { fatal: true }).decode(b)
const strict = (o: Record<string, unknown>, required: string[], optional: string[] = []) => required.every(k => Object.hasOwn(o,k)) && Object.keys(o).every(k => required.includes(k) || optional.includes(k))
const hashBytes: Hash = async bytes => {
  if (!globalThis.crypto?.subtle) throw new Error('Local checksum unavailable')
  const copy = new Uint8Array(bytes)
  const digest = await crypto.subtle.digest('SHA-256', copy.buffer)
  return Array.from(new Uint8Array(digest), b => b.toString(16).padStart(2,'0')).join('')
}
const timestamp = (v: unknown) => typeof v === 'string' && /(?:Z|[+-]\d{2}:\d{2})$/.test(v) && Number.isFinite(Date.parse(v))
export async function preflightReferenceBundle(manifest:Uint8Array, entityBytes:Uint8Array, relBytes:Uint8Array, hash:Hash = hashBytes):Promise<ReferencePreflight> {
  const result:ReferencePreflight={ok:false,errors:[],issueCount:0,entities:0,relationships:0,sources:0,batch:'',entityTypes:Object.create(null),relationTypes:Object.create(null)}
  const fail=(s:string)=>{result.issueCount++;if(result.errors.length<20)result.errors.push(s)}
  if ([manifest,entityBytes,relBytes].some(b=>b.byteLength>MAX_REFERENCE_BYTES)){fail('One or more files exceed the 32 MiB limit.');return result}
  let m:Record<string,unknown> | null
  try {m=asObject(JSON.parse(decode(manifest)))} catch {fail('manifest.json: invalid UTF-8 or JSON.');return result}
  if (!m || !strict(m,['contract_version','batch_key','classification','sources','files'])) {fail('Manifest fields do not match contract v1.');return result}
  if (m.contract_version!==1 || m.classification!=='REFERENCE_ONLY' || !id(m.batch_key)) fail('Manifest must declare v1, REFERENCE_ONLY and a valid batch key.')
  if (id(m.batch_key)) result.batch=m.batch_key
  const sources=asObject(m.sources)
  if(!sources || !Object.keys(sources).length)fail('At least one source registration is required.')
  else {
    result.sources=Object.keys(sources).length
    for (const [key, raw] of Object.entries(sources)) {
      const s=asObject(raw)
      if (!id(key)||!s||!strict(s,['title','url','revision','license','attribution'])||
          !['title','url','revision','license','attribution'].every(k=>text(s[k],2048))||
          typeof s.url!=='string'||!/^https?:\/\//.test(s.url)) fail('A source definition is incomplete or malformed.')
    }
  }
  const files=asObject(m.files)
  if(!files||!strict(files,['entities.jsonl','relationships.jsonl'])){fail('Manifest must declare both JSONL files.');return result}
  const entityKeys=new Set<string>(), relationKeys=new Set<string>()
  const common=['source_id','source_record_key','source_locator','attributes']
  for(const [name,bytes] of [['entities.jsonl',entityBytes],['relationships.jsonl',relBytes]] as const) {
    const e=asObject(files[name])
    if(!e||!strict(e,['sha256','rows'])||typeof e.sha256!=='string'||!/^[a-f0-9]{64}$/.test(e.sha256)||
       typeof e.rows!=='number'||!Number.isInteger(e.rows)||e.rows<0||e.rows>MAX_REFERENCE_ROWS){
      fail(name+': manifest checksum or row count is invalid.');continue
    }
    try {if(await hash(bytes)!==e.sha256)fail(name+': checksum differs from the manifest.')} catch {fail(name+': cannot compute local SHA-256.')}
    let lines:string[]
    try {const raw=decode(bytes);lines=raw.length?raw.split(/\r?\n/):[];if(lines.at(-1)==='')lines.pop()} catch {fail(name+': invalid UTF-8.');continue}
    if(name==='entities.jsonl')result.entities=lines.length
    else result.relationships=lines.length
    if(lines.length>MAX_REFERENCE_ROWS){fail(name+': row limit exceeded.');continue}
    if(lines.length!==e.rows)fail(name+': row count differs from the manifest.')
    for(let i=0;i<lines.length;i++){
      const at=name+':'+(i+1)+': '
      let row:Record<string,unknown> | null
      try {row=asObject(JSON.parse(lines[i]))} catch {fail(at+'invalid JSON.');continue}
      if(!row){fail(at+'expected an object.');continue}
      if(!id(row.source_id)||!sources||!Object.hasOwn(sources,row.source_id)||!text(row.source_record_key,2048)||!text(row.source_locator,2048)||!asObject(row.attributes)){
        fail(at+'missing or invalid source lineage/attributes.');continue
      }
      if(name==='entities.jsonl'){
        if(!strict(row,[...common,'entity_key','entity_type','label'])||!text(row.entity_key)||!kind(row.entity_type)||!text(row.label)){
          fail(at+'invalid entity fields.');continue
        }
        if(entityKeys.has(row.entity_key)){fail(at+'duplicate entity key.');continue}
        entityKeys.add(row.entity_key);result.entityTypes[row.entity_type]=(result.entityTypes[row.entity_type]||0)+1
      }else{
        if(!strict(row,[...common,'relationship_key','from_key','to_key','relation_type'],['purpose','protocol','payload','frequency','owner_ref','valid_from','valid_until'])||
           !text(row.relationship_key)||!text(row.from_key)||!text(row.to_key)||!relation(row.relation_type)){
          fail(at+'invalid relationship fields.');continue
        }
        if(relationKeys.has(row.relationship_key)){fail(at+'duplicate relationship key.');continue}
        relationKeys.add(row.relationship_key)
        if(row.from_key===row.to_key||!entityKeys.has(row.from_key)||!entityKeys.has(row.to_key))fail(at+'self link or unresolved endpoint.')
        if(['purpose','protocol','payload','frequency','owner_ref'].some(k=>row![k]!=null&&!text(row![k],2048)))fail(at+'invalid relationship metadata.')
        const from=row.valid_from,to=row.valid_until
        if((from!=null&&!timestamp(from))||(to!=null&&!timestamp(to))||
          (timestamp(from)&&timestamp(to)&&Date.parse(String(to))<=Date.parse(String(from))))fail(at+'invalid validity interval.')
        result.relationTypes[row.relation_type]=(result.relationTypes[row.relation_type]||0)+1
      }
    }
  }
  result.ok=result.issueCount===0
  return result
}
