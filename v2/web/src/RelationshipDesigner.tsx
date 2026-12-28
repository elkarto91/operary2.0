import { useEffect, useMemo, useState } from 'react'
import { errorMessage, type AuthContext } from './api'
import { createRelationshipDesignerClient, propertyValues, type DesignerTypeInput, type DesignerType, type DesignerProperty, type DesignerWorkspaceRecord, type DesignerEndpoint, type RelationshipInput } from './relationship-designer-api'
import './relationship-designer.css'

const baseKinds=['site','industry','organisation','level','unit','area','equipment','product','deployment','case','event','architecture_node']
const emptyType=():DesignerTypeInput=>({kind:'relationship',code:'',label:'',description:'',base_entity_type:'',from_entity_type:'any',to_entity_type:'any',property_schema:[],expected_revision:0})
const emptyRelationship=()=>({from_key:'',to_key:'',direction:'directed' as RelationshipInput['direction'],design_state:'target' as RelationshipInput['design_state'],purpose:'',protocol:'',payload:'',frequency:'',security_boundary:'',owner_ref:'',evidence_ref:'',valid_from:'',valid_until:''})
const blankWorkspace:DesignerWorkspaceRecord={types:[],types_partial:false,relationships:[],relationships_partial:false,classifications:[],classifications_partial:false}
const labelKind=(x:string)=>x.replaceAll('_',' ')
export default function RelationshipDesigner({auth}:{auth:AuthContext}){
 const api=useMemo(()=>createRelationshipDesignerClient(auth),[auth])
 const [workspace,setWorkspace]=useState(blankWorkspace),[busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState('')
 const [definition,setDefinition]=useState<DesignerTypeInput>(emptyType),[rel,setRel]=useState(emptyRelationship)
 const [activeType,setActiveType]=useState(''),[classificationType,setClassificationType]=useState(''),[entityKey,setEntityKey]=useState(''),[classEvidence,setClassEvidence]=useState('')
 const [values,setValues]=useState<Record<string,string>>({}),[classificationValues,setClassificationValues]=useState<Record<string,string>>({})
 const [query,setQuery]=useState(''),[kind,setKind]=useState(''),[endpoints,setEndpoints]=useState<DesignerEndpoint[]>([]),[cursor,setCursor]=useState(''),[searchBusy,setSearchBusy]=useState(false)
 const [view,setView]=useState<'types'|'relationships'|'classifications'|'register'>('types')
 const [registerQuery,setRegisterQuery]=useState('')
 const matchingRelationships=workspace.relationships.filter(r=>[r.type_code,r.from_label,r.to_label,r.purpose,r.protocol,r.owner_ref].some(x=>x?.toLowerCase().includes(registerQuery.trim().toLowerCase())))
 const matchingClassifications=workspace.classifications.filter(c=>[c.type_code,c.entity_label,c.entity_key,c.evidence_ref].some(x=>x?.toLowerCase().includes(registerQuery.trim().toLowerCase())))
 const relationType=workspace.types.find(t=>t.kind==='relationship'&&t.code===activeType)
 const entityType=workspace.types.find(t=>t.kind==='entity'&&t.code===classificationType)
 useEffect(()=>{
  const controller=new AbortController()
  setWorkspace(blankWorkspace);setEndpoints([]);setCursor('');setError('');setNotice('');setDefinition(emptyType());setRel(emptyRelationship());setEntityKey('');setActiveType('');setClassificationType('');setValues({});setClassificationValues({})
  api.workspace(controller.signal).then(setWorkspace).catch(e=>{if(!controller.signal.aborted)setError(errorMessage(e))})
  api.endpoints('','','',controller.signal).then(p=>{setEndpoints(p.items);setCursor(p.next_cursor)}).catch(e=>{if(!controller.signal.aborted)setError(errorMessage(e))})
  return()=>controller.abort()
 },[api])
 const refresh=async()=>setWorkspace(await api.workspace())
 async function search(after=''){
  setSearchBusy(true);setError('')
  try{const page=await api.endpoints(query,kind,after);setEndpoints(old=>after?[...old,...page.items.filter(x=>!old.some(y=>y.entity_key===x.entity_key))]:page.items);setCursor(page.next_cursor)}catch(e){setError(errorMessage(e))}finally{setSearchBusy(false)}
 }
 async function run(operation:()=>Promise<void>){
  setBusy(true);setNotice('');setError('')
  try{await operation();await refresh()}catch(e){setError(errorMessage(e))}finally{setBusy(false)}
 }
 const revise=(t:DesignerType)=>{
  setDefinition({kind:t.kind,code:t.code,label:t.label,description:t.description,base_entity_type:t.base_entity_type||'',from_entity_type:t.from_entity_type||'',to_entity_type:t.to_entity_type||'',property_schema:t.property_schema.map(p=>({...p})),expected_revision:t.revision});setView('types')
 }
 const typeField=<K extends keyof DesignerTypeInput>(key:K,value:DesignerTypeInput[K])=>setDefinition(old=>({...old,[key]:value}))
 const patchProp=(i:number,p:Partial<DesignerProperty>)=>typeField('property_schema',definition.property_schema.map((x,n)=>i===n?{...x,...p}:x))
 const createDefinition=(e:React.FormEvent)=>{e.preventDefault();void run(async()=>{const d=await api.createType(definition);setNotice(d.label+' v'+d.revision+' saved; older revisions are preserved.');setDefinition(emptyType());if(d.kind==='relationship')setActiveType(d.code);else setClassificationType(d.code)})}
 const propose=(e:React.FormEvent)=>{e.preventDefault();if(!relationType)return;void run(async()=>{
  await api.createRelationship({...rel,type_code:relationType.code,type_revision:relationType.revision,
   valid_from:rel.valid_from?rel.valid_from+'T00:00:00Z':null,valid_until:rel.valid_until?rel.valid_until+'T00:00:00Z':null,
   properties:propertyValues(relationType.property_schema,values)})
  setNotice('Relationship candidate recorded. No installed link or dependency was created.');setRel(emptyRelationship());setValues({});setView('register')
 })}
 const classify=(e:React.FormEvent)=>{e.preventDefault();if(!entityType)return;void run(async()=>{
  await api.createClassification({type_code:entityType.code,type_revision:entityType.revision,entity_key:entityKey,evidence_ref:classEvidence,properties:propertyValues(entityType.property_schema,classificationValues)})
  setNotice('Entity classification candidate recorded; underlying entity has not been reclassified.');setEntityKey('');setClassEvidence('');setClassificationValues({});setView('register')
 })}
 const relationField=<K extends keyof typeof rel>(key:K,value:(typeof rel)[K])=>setRel(old=>({...old,[key]:value}))
 const selectKey=(from:boolean,key:string)=>relationField(from?'from_key':'to_key',key)
 return <div className="relationship-designer">
  <section className="card rd-banner"><div><div className="micro">CANONICAL DESIGN · GOVERNED AUTHORING</div><h2>Interface contracts & semantic types</h2><p>Configure versioned types and capture proposed links between existing canonical entities. Candidate records are never included in installed topology or dependency traversal, and remain separate from reference imports and Execution.</p></div><span className="rd-badge">CANDIDATE · UNVERIFIED</span></section>
  {error&&<div role="alert" className="notice error">{error}</div>}{notice&&<div role="status" className="notice success">{notice}</div>}
  <div className="rd-tabs wb-designer-tabs" role="group" aria-label="Designer views">
   <button type="button" aria-pressed={view==='types'} className={view==='types'?'primary':'ghost'} onClick={()=>setView('types')}>1. Type catalogue</button>
   <button type="button" aria-pressed={view==='relationships'} className={view==='relationships'?'primary':'ghost'} onClick={()=>setView('relationships')}>2. Relationship proposal</button>
   <button type="button" aria-pressed={view==='classifications'} className={view==='classifications'?'primary':'ghost'} onClick={()=>setView('classifications')}>3. Classification proposal</button>
   <button type="button" aria-pressed={view==='register'} className={view==='register'?'primary':'ghost'} onClick={()=>setView('register')}>4. Candidate register <span className="wb-tab-count">{workspace.relationships.length+workspace.classifications.length}{workspace.relationships_partial||workspace.classifications_partial?'+':''}</span></button>
   <button type="button" className="ghost" disabled={busy} onClick={()=>void run(async()=>{})}>Refresh</button>
  </div>
  {view==='types'&&<div className="rd-grid">
   <section className="card rd-panel"><h3>{definition.expected_revision?'Revise definition':'Define a new type'}</h3><form className="rd-form" onSubmit={createDefinition}>
    <label>Definition kind<select disabled={!!definition.expected_revision} value={definition.kind} onChange={e=>{const k=e.target.value as DesignerTypeInput['kind'];setDefinition({...definition,kind:k,base_entity_type:k==='entity'?'equipment':'',from_entity_type:k==='relationship'?'any':'',to_entity_type:k==='relationship'?'any':''})}}><option value="relationship">Relationship / interface</option><option value="entity">Entity classification</option></select></label>
    <div className="rd-cols"><label>Type code<input required pattern="[A-Z][A-Z0-9_]{1,63}" maxLength={64} readOnly={!!definition.expected_revision} value={definition.code} onChange={e=>typeField('code',e.target.value.toUpperCase())} placeholder="SENDS_RESULT_TO"/></label><label>Display label<input required maxLength={160} value={definition.label} onChange={e=>typeField('label',e.target.value)}/></label></div>
    <label>Definition description<textarea rows={2} maxLength={1000} value={definition.description} onChange={e=>typeField('description',e.target.value)}/></label>
    {definition.kind==='relationship'?<div className="rd-cols"><label>Source entity kind<KindSelect any value={definition.from_entity_type} onChange={v=>typeField('from_entity_type',v)}/></label><label>Target entity kind<KindSelect any value={definition.to_entity_type} onChange={v=>typeField('to_entity_type',v)}/></label></div>:<label>Underlying canonical kind<KindSelect value={definition.base_entity_type} onChange={v=>typeField('base_entity_type',v)}/></label>}
    <h4>Property definitions <small>(optional, up to 24)</small></h4>
    {definition.property_schema.map((p,i)=><div className="rd-prop-row" key={i}>
     <label>Key<input required pattern="[a-z][a-z0-9_]{0,47}" maxLength={48} value={p.key} onChange={e=>patchProp(i,{key:e.target.value})}/></label>
     <label>Label<input required maxLength={100} value={p.label} onChange={e=>patchProp(i,{label:e.target.value})}/></label>
     <label>Value type<select value={p.kind} onChange={e=>patchProp(i,{kind:e.target.value as DesignerProperty['kind']})}><option value="text">Text</option><option value="number">Number</option><option value="boolean">Boolean</option></select></label>
     <label className="rd-check"><input type="checkbox" checked={p.required} onChange={e=>patchProp(i,{required:e.target.checked})}/> Required</label><button type="button" aria-label={'Remove property '+(i+1)} className="ghost" onClick={()=>typeField('property_schema',definition.property_schema.filter((_,n)=>n!==i))}>×</button>
    </div>)}
    <div className="rd-actions"><button type="button" className="ghost" disabled={definition.property_schema.length>=24} onClick={()=>typeField('property_schema',[...definition.property_schema,{key:'',label:'',kind:'text',required:false}])}>＋ Property</button><button className="primary" disabled={busy} type="submit">{definition.expected_revision?'Save next revision':'Create type definition'}</button><button type="button" className="ghost" onClick={()=>setDefinition(emptyType())}>Clear</button></div>
   </form></section>
   <section className="card rd-panel"><h3>Type catalogue</h3><p>Latest version of each type. Candidate records keep their original version.</p>{workspace.types_partial&&<p className="rd-warning">Showing first 200 types; catalogue result is partial.</p>}{workspace.types.length===0?<p>No custom types. Create an interface or classification definition first.</p>:workspace.types.map(t=><article className="rd-type" key={t.kind+':'+t.code}><div><strong>{t.label}</strong> <span>v{t.revision}</span><div className="micro">{t.kind} · {t.code}</div><p>{t.kind==='entity'?labelKind(t.base_entity_type||''):labelKind(t.from_entity_type||'')+' → '+labelKind(t.to_entity_type||'')} · {t.property_schema.length} properties</p></div><button type="button" className="ghost" onClick={()=>revise(t)}>Revise</button></article>)}</section>
  </div>}
  {(view==='relationships'||view==='classifications')&&<div className="rd-grid">
   <section className="card rd-panel"><h3>{view==='relationships'?'Create relationship candidate':'Propose entity classification'}</h3>
   {view==='relationships'?<form className="rd-form" onSubmit={propose}>
    <label>Relationship type<select required value={activeType} onChange={e=>{setActiveType(e.target.value);setValues({})}}><option value="">Choose a configured type</option>{workspace.types.filter(t=>t.kind==='relationship').map(t=><option key={t.code} value={t.code}>{t.label} · v{t.revision}</option>)}</select></label>
    {relationType&&<p className="rd-hint">Source kind: {labelKind(relationType.from_entity_type||'')} · target kind: {labelKind(relationType.to_entity_type||'')}</p>}
    <label>Source canonical key<input required list="rd-endpoint-keys" value={rel.from_key} maxLength={512} onChange={e=>selectKey(true,e.target.value)} placeholder="Choose from endpoint finder or paste canonical key"/></label>
    <label>Target canonical key<input required list="rd-endpoint-keys" value={rel.to_key} maxLength={512} onChange={e=>selectKey(false,e.target.value)}/></label>
    <div className="rd-cols"><label>Direction<select value={rel.direction} onChange={e=>relationField('direction',e.target.value as RelationshipInput['direction'])}><option value="directed">Source → target</option><option value="bidirectional">Source ↔ target</option></select></label><label>Proposed architecture state<select value={rel.design_state} onChange={e=>relationField('design_state',e.target.value as RelationshipInput['design_state'])}><option value="target">Target</option><option value="transition">Transition</option><option value="as_is_claim">Reported as-is (unverified)</option></select></label></div>
    <label>Purpose<textarea rows={2} required maxLength={500} value={rel.purpose} onChange={e=>relationField('purpose',e.target.value)}/></label>
    <div className="rd-cols"><label>Protocol<input maxLength={160} value={rel.protocol} onChange={e=>relationField('protocol',e.target.value)} placeholder="Unknown if blank"/></label><label>Frequency<input maxLength={200} value={rel.frequency} onChange={e=>relationField('frequency',e.target.value)} placeholder="Unknown if blank"/></label></div>
    <label>Payload / data contract<textarea rows={2} maxLength={1000} value={rel.payload} onChange={e=>relationField('payload',e.target.value)}/></label>
    <label>Security boundary<input maxLength={500} value={rel.security_boundary} onChange={e=>relationField('security_boundary',e.target.value)} placeholder="Zone, conduit or boundary reference"/></label>
    <label>Owner reference<input maxLength={200} value={rel.owner_ref} onChange={e=>relationField('owner_ref',e.target.value)}/></label>
    <label>Evidence reference<input maxLength={500} value={rel.evidence_ref} onChange={e=>relationField('evidence_ref',e.target.value)} placeholder="Source ID or document reference, if known"/></label>
    <div className="rd-cols"><label>Valid from (UTC date)<input type="date" value={rel.valid_from} onChange={e=>relationField('valid_from',e.target.value)}/></label><label>Valid until (exclusive UTC date)<input type="date" value={rel.valid_until} onChange={e=>relationField('valid_until',e.target.value)}/></label></div>
    {relationType&&<PropertyFields schema={relationType.property_schema} values={values} setValues={setValues}/>}
    <button type="submit" className="primary" disabled={busy||!relationType||rel.from_key===rel.to_key}>Record candidate relationship</button>
   </form>:<form className="rd-form" onSubmit={classify}>
    <label>Entity classification type<select value={classificationType} required onChange={e=>{setClassificationType(e.target.value);setClassificationValues({})}}><option value="">Choose a configured type</option>{workspace.types.filter(t=>t.kind==='entity').map(t=><option value={t.code} key={t.code}>{t.label} · v{t.revision}</option>)}</select></label>
    {entityType&&<p className="rd-hint">Underlying canonical kind: {entityType.base_entity_type}</p>}
    <label>Entity canonical key<input list="rd-endpoint-keys" required maxLength={512} value={entityKey} onChange={e=>setEntityKey(e.target.value)}/></label>
    <label>Evidence reference<input maxLength={500} value={classEvidence} onChange={e=>setClassEvidence(e.target.value)}/></label>
    {entityType&&<PropertyFields schema={entityType.property_schema} values={classificationValues} setValues={setClassificationValues}/>}
    <button type="submit" className="primary" disabled={!entityType||busy}>Record classification candidate</button>
   </form>}
   <datalist id="rd-endpoint-keys">{endpoints.map(x=><option value={x.entity_key} key={x.entity_key}>{x.label} · {x.entity_type}</option>)}</datalist></section>
   <section className="card rd-panel"><h3>Canonical endpoint finder</h3><p>Search current tenant records by label or stable entity key. Reference imports are not endpoints.</p><form className="rd-form" onSubmit={e=>{e.preventDefault();void search()}}>
    <label>Find entity<input value={query} maxLength={120} onChange={e=>{setQuery(e.target.value);setCursor('')}} placeholder="e.g. pump or equipment:..."/></label>
    <label>Entity kind<select value={kind} onChange={e=>{setKind(e.target.value);setCursor('')}}><option value="">All kinds</option>{baseKinds.map(k=><option value={k} key={k}>{labelKind(k)}</option>)}</select></label><button type="submit" className="ghost" disabled={searchBusy}>Search live keys</button></form>
    <p className="rd-hint">{endpoints.length} loaded entities{cursor?' · more results available':''}</p>
    <div className="rd-endpoints">{endpoints.map(x=><article className="rd-type" key={x.entity_key}><div><strong>{x.label}</strong><p>{x.entity_type} · {x.lifecycle||'lifecycle unknown'} · {x.evidence_state||'evidence unknown'}</p><code>{x.entity_key}</code></div>{view==='relationships'?<div className="rd-actions"><button type="button" className="ghost" onClick={()=>selectKey(true,x.entity_key)}>Source</button><button type="button" className="ghost" onClick={()=>selectKey(false,x.entity_key)}>Target</button></div>:<button type="button" className="ghost" onClick={()=>setEntityKey(x.entity_key)}>Select</button>}</article>)}</div>
    {cursor&&<button type="button" className="ghost" disabled={searchBusy} onClick={()=>void search(cursor)}>Load more endpoints</button>}</section>
  </div>}
  {view==='register'&&<><section className="card rd-panel"><div className="wb-register-heading"><div><div className="micro">UNVERIFIED CANDIDATES</div><h3>Candidate register</h3></div><button className="primary" type="button" onClick={()=>setView('relationships')}>＋ New relationship proposal</button></div><label className="wb-search">Filter loaded candidates<input type="search" value={registerQuery} onChange={e=>setRegisterQuery(e.target.value)} placeholder="Type, source, target, purpose, owner"/></label></section>
  <section className="card rd-panel"><h3>Relationship candidate register</h3><p>Append-only proposals · never included in installed topology or dependency traversal.</p>{workspace.relationships_partial&&<p className="rd-warning">Showing newest 100 relationship candidates; register is partial.</p>}
   {matchingRelationships.length===0?<p>{registerQuery?'No loaded relationship candidates match.':'No relationship candidates yet.'}</p>:<div className="rd-table"><table><thead><tr><th>Interface / relation</th><th>Endpoints</th><th>Purpose & evidence</th><th>Proposed state</th></tr></thead><tbody>{matchingRelationships.map(r=><tr key={r.id}><td><strong>{r.type_code} · v{r.type_revision}</strong><small>{r.protocol||'Protocol unknown'} · {r.frequency||'Frequency unknown'}</small><details><summary>Contract details</summary><dl><dt>Payload</dt><dd>{r.payload||'Unknown'}</dd><dt>Security boundary</dt><dd>{r.security_boundary||'Unknown'}</dd><dt>Owner</dt><dd>{r.owner_ref||'Unknown'}</dd><dt>Validity</dt><dd>{r.valid_from||'Unknown'} → {r.valid_until||'Unknown'}</dd><dt>Properties</dt><dd><code>{JSON.stringify(r.properties)}</code></dd></dl></details></td><td><strong>{r.from_label} {r.direction==='bidirectional'?'↔':'→'} {r.to_label}</strong><small>{r.from_key}<br/>{r.to_key}</small>{(r.from_visible===false||r.to_visible===false)&&<span className="rd-warning">Endpoint no longer in live projection</span>}</td><td>{r.purpose}<small>{r.evidence_ref||'No evidence reference specified'}</small></td><td><span className="rd-badge">CANDIDATE · UNVERIFIED</span><small>{labelKind(r.design_state)}</small></td></tr>)}</tbody></table></div>}
  </section>
  <section className="card rd-panel"><h3>Classification candidate register</h3>{workspace.classifications_partial&&<p className="rd-warning">Showing newest 100 classification candidates; register is partial.</p>}{matchingClassifications.length===0?<p>{registerQuery?'No loaded classification candidates match.':'No classification candidates yet.'}</p>:matchingClassifications.map(c=><article className="rd-type" key={c.id}><div><strong>{c.entity_label} · {c.type_code} v{c.type_revision}</strong><p>{c.entity_key}{c.entity_visible===false?' · no longer in live projection':''}</p><p>{c.evidence_ref||'No evidence reference specified'}</p><code>{JSON.stringify(c.properties)}</code></div><span className="rd-badge">CANDIDATE · UNVERIFIED</span></article>)}</section></>}
 </div>
}
function KindSelect({value,onChange,any=false}:{value:string;onChange:(v:string)=>void;any?:boolean}){return <select required value={value} onChange={e=>onChange(e.target.value)}>{any&&<option value="any">Any canonical entity kind</option>}{baseKinds.map(k=><option key={k} value={k}>{labelKind(k)}</option>)}</select>}
function PropertyFields({schema,values,setValues}:{schema:DesignerProperty[];values:Record<string,string>;setValues:(v:Record<string,string>)=>void}){
 if(!schema.length)return null
 return <fieldset className="rd-properties"><legend>Type-specific properties</legend>{schema.map(p=><label key={p.key}>{p.label}{p.required?' *':''}{p.kind==='boolean'?<select required={p.required} value={Object.hasOwn(values,p.key)?values[p.key]:''} onChange={e=>setValues({...values,[p.key]:e.target.value})}><option value="">Unknown / not supplied</option><option value="true">True</option><option value="false">False</option></select>:<input required={p.required} type={p.kind==='number'?'number':'text'} step={p.kind==='number'?'any':undefined} maxLength={1000} value={Object.hasOwn(values,p.key)?values[p.key]:''} onChange={e=>setValues({...values,[p.key]:e.target.value})}/>}</label>)}</fieldset>
}
