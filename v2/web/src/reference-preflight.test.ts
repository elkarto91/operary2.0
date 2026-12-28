import {describe,it,expect} from 'vitest'
import {preflightReferenceBundle} from './reference-preflight'
const enc=(x:string)=>new TextEncoder().encode(x)
const digest='a'.repeat(64)
const hash=async()=>digest
const common={source_id:'public',source_record_key:'1',source_locator:'line 1',attributes:{}}
const a={...common,entity_key:'public:a',entity_type:'equipment',label:'Synthetic A'}
const b={...common,entity_key:'public:b',entity_type:'application',label:'Synthetic B'}
const e={...common,relationship_key:'public:e1',from_key:'public:a',to_key:'public:b',relation_type:'SENDS_DATA_TO'}
const jsonl=(rows:unknown[])=>enc(rows.map(x=>JSON.stringify(x)).join('\n')+'\n')
function manifest(ents:number,rels:number,checksum=digest){return enc(JSON.stringify({contract_version:1,batch_key:'example-v1',classification:'REFERENCE_ONLY',sources:{public:{title:'Synthetic test',url:'https://example.invalid/demo',revision:'1',license:'synthetic',attribution:'Operary test'}},files:{'entities.jsonl':{sha256:checksum,rows:ents},'relationships.jsonl':{sha256:digest,rows:rels}}}))}
describe('reference-only browser preflight',()=>{
 it('checks valid record linkage and shows counts without posting',async()=>{
  const r=await preflightReferenceBundle(manifest(2,1),jsonl([a,b]),jsonl([e]),hash)
  expect(r.ok).toBe(true);expect(r.entities).toBe(2);expect(r.relationships).toBe(1);expect(r.sources).toBe(1)
 })
 it('rejects changed bytes, duplicate entity key and wrong endpoint',async()=>{
  const r=await preflightReferenceBundle(manifest(2,1,'b'.repeat(64)),jsonl([a,a]),jsonl([e]),hash)
  expect(r.ok).toBe(false);expect(r.errors.join(' ')).toMatch(/checksum/);expect(r.errors.join(' ')).toMatch(/duplicate/);expect(r.errors.join(' ')).toMatch(/unresolved/)
 })
 it('rejects cross-source ID without registration',async()=>{
  const r=await preflightReferenceBundle(manifest(2,1),jsonl([a,{...b,source_id:'other'}]),jsonl([e]),hash)
  expect(r.ok).toBe(false);expect(r.errors.join(' ')).toMatch(/source lineage/)
 })
})
