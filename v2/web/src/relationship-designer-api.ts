import { ApiError, validateTenant, type AuthContext, type Fetch } from './api'

export type PropertyKind = 'text' | 'number' | 'boolean'
export interface DesignerProperty { key:string; label:string; kind:PropertyKind; required:boolean }
export interface DesignerTypeInput {
 kind:'entity'|'relationship'; code:string; label:string; description:string
 base_entity_type:string; from_entity_type:string; to_entity_type:string
 property_schema:DesignerProperty[]; expected_revision:number
}
export interface DesignerType extends Omit<DesignerTypeInput,'expected_revision'|'base_entity_type'|'from_entity_type'|'to_entity_type'> {
 revision:number; base_entity_type:string|null; from_entity_type:string|null; to_entity_type:string|null
}
export interface DesignerEndpoint {entity_key:string;entity_type:string;label:string;site_id:string|null;lifecycle:string|null;evidence_state:string|null}
export interface EndpointPage {items:DesignerEndpoint[];partial:boolean;next_cursor:string}
export interface RelationshipInput {
 type_code:string;type_revision:number;from_key:string;to_key:string;direction:'directed'|'bidirectional';
 design_state:'as_is_claim'|'target'|'transition';purpose:string;protocol:string;payload:string;frequency:string;
 security_boundary:string;owner_ref:string;evidence_ref:string;valid_from:string|null;valid_until:string|null;
 properties:Record<string,string|number|boolean>
}
export interface ClassificationInput {type_code:string;type_revision:number;entity_key:string;evidence_ref:string;properties:Record<string,string|number|boolean>}
export interface RelationshipCandidate extends RelationshipInput {
 id:string;status:'candidate';evidence_state:'unverified';from_label:string;to_label:string;from_visible?:boolean;to_visible?:boolean;created_at:string;created_by:string
}
export interface ClassificationCandidate extends ClassificationInput {id:string;status:'candidate';evidence_state:'unverified';entity_label:string;entity_visible?:boolean;created_at:string;created_by:string}
export interface DesignerWorkspaceRecord {
 types:DesignerType[];types_partial:boolean;relationships:RelationshipCandidate[];relationships_partial:boolean;
 classifications:ClassificationCandidate[];classifications_partial:boolean
}
export function createRelationshipDesignerClient(auth:AuthContext,http:Fetch=fetch){
 if(!validateTenant(auth.tenant)||!auth.token.trim())throw new Error('Valid tenant and session required')
 const base='/api/v2/canonical/designer'
 async function request<T>(path:string,data?:unknown,signal?:AbortSignal):Promise<T>{
  const r=await http(base+path,{method:data===undefined?'GET':'POST',
   headers:{Authorization:'Bearer '+auth.token.trim(),'X-Operary-Tenant':auth.tenant,...(data===undefined?{}:{'Content-Type':'application/json'})},
   ...(data===undefined?{}:{body:JSON.stringify(data)}),signal,cache:'no-store',credentials:'omit'})
  if(!r.ok){const body=await r.json().catch(()=>({error:'request_failed'}));throw new ApiError(r.status,body.error||'request_failed')}
  return await r.json() as T
 }
 return{
  workspace:(signal?:AbortSignal)=>request<DesignerWorkspaceRecord>('',undefined,signal),
  endpoints:(query:string,kind:string,after:string,signal?:AbortSignal)=>request<EndpointPage>('/endpoints?'+new URLSearchParams({q:query,kind,after}),undefined,signal),
  createType:(data:DesignerTypeInput)=>request<DesignerType>('/types',data),
  createRelationship:(data:RelationshipInput)=>request<RelationshipCandidate>('/relationships',data),
  createClassification:(data:ClassificationInput)=>request<ClassificationCandidate>('/classifications',data),
 }
}
export function propertyValues(schema:DesignerProperty[],draft:Record<string,string>):Record<string,string|number|boolean>{
 const values:Record<string,string|number|boolean>=Object.create(null)
 for(const p of schema){
  const v=Object.hasOwn(draft,p.key)?draft[p.key]:undefined
  if(v===undefined||!v.trim()){if(p.required)throw new Error(p.label+' is required');continue}
  if(p.kind==='number'){const n=Number(v);if(!Number.isFinite(n))throw new Error(p.label+' must be a finite number');values[p.key]=n}
  else if(p.kind==='boolean'){if(v!=='true'&&v!=='false')throw new Error(p.label+' must be true or false');values[p.key]=v==='true'}
  else values[p.key]=v
 }
 return values
}
