import { ApiError, validateTenant, type AuthContext, type Fetch } from './api'

export interface Page<T> { records: T[]; next?: string }
export interface Batch {
 batch_key: string; contract_version: number; digest: string; received_at: string
 manifest_classification: string|null; expected_entities: string|null; expected_relationships: string|null
 entities_sha256: string|null; relationships_sha256: string|null
 source_count: number; entity_count: number; relationship_count: number; review_revision: number
}
export interface Source {
 batch_key:string; source_id:string; title:string; url:string; revision:string; license:string; attribution:string
}
export interface RecordSummary {
 kind:'entity'|'relationship'; record_key:string; record_type:string; label:string
 source_id:string; source_record_key:string; source_locator:string
}
export interface ReferenceRecord extends RecordSummary {
 batch_key:string; source:Source; attributes: Record<string,unknown>|null; attributes_omitted:boolean
 from_key:string|null; to_key:string|null; purpose:string|null; protocol:string|null; payload:string|null
 frequency:string|null; owner_ref:string|null; valid_from:string|null; valid_until:string|null
}
export interface LiveRecord {
 entity_key:string; entity_type:string; label:string; site_id:string|null
 lifecycle:string|null; evidence_state:string|null; attributes:Record<string,unknown>|null; attributes_omitted:boolean
}
export interface ReviewReceipt {
 batch_key:string; revision:number; receipt_id:string; reviewer_id:string; action:string; reason:string; recorded_at:string
}
export interface Comparison {match:'exact_source_identity'|'unresolved'; left:ReferenceRecord; right:ReferenceRecord|null}
export type ExploreQuery = { batch?:string;kind?:string;after?:string;q?:string;key?:string;compare_batch?:string;limit?:number }

export function createExplorerClient(auth:AuthContext,http:Fetch=fetch) {
 if(!validateTenant(auth.tenant)||!auth.token.trim()) throw new Error('Invalid tenant or missing signed token')
 async function request<T>(resource:string,query:ExploreQuery={},signal?:AbortSignal,body?:unknown):Promise<T>{
  const params=new URLSearchParams()
  for(const [k,v] of Object.entries(query)) if(v!==undefined&&v!=='') params.set(k,String(v))
  const response=await http('/api/v2/canonical/explorer/'+resource+'?'+params,{
   method:body===undefined?'GET':'POST',
   headers:{Authorization:'Bearer '+auth.token.trim(),'X-Operary-Tenant':auth.tenant,...(body===undefined?{}:{'Content-Type':'application/json'})},
   ...(body===undefined?{}:{body:JSON.stringify(body)}),signal,cache:'no-store',credentials:'omit',
  })
  if(!response.ok){
   let code='request_failed';try{const error=await response.json();if(typeof error.error==='string')code=error.error}catch{/* No raw error body. */}
   throw new ApiError(response.status,code)
  }
  return await response.json() as T
 }
 return {
  batches:(query:ExploreQuery,signal?:AbortSignal)=>request<Page<Batch>>('batches',query,signal),
  live:(query:ExploreQuery,signal?:AbortSignal)=>request<Page<LiveRecord>>('live',query,signal),
  sources:(query:ExploreQuery,signal?:AbortSignal)=>request<Page<Source>>('sources',query,signal),
  records:(query:ExploreQuery,signal?:AbortSignal)=>request<Page<RecordSummary>>('records',query,signal),
  record:(query:ExploreQuery,signal?:AbortSignal)=>request<ReferenceRecord>('record',query,signal),
  compare:(query:ExploreQuery,signal?:AbortSignal)=>request<Comparison>('compare',query,signal),
  reviews:(query:ExploreQuery,signal?:AbortSignal)=>request<Page<ReviewReceipt>>('reviews',query,signal),
  review:(batch:string,action:'acknowledge_reference'|'flag_for_correction',reason:string,expected_revision:number)=>request<ReviewReceipt>('reviews',{batch},undefined,{action,reason,expected_revision})
 }
}
