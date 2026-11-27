import {useEffect,useMemo,useState} from 'react'
import {createClient,errorMessage} from './api'
import type {AuthContext,EvidenceItem,GraphView,EvidenceImport} from './api'

export default function SiteEvidence({auth,siteID}:{auth:AuthContext;siteID:string}){
 const client=useMemo(()=>createClient(auth),[auth])
 const [graph,setGraph]=useState<GraphView|null>(null)
 const [queue,setQueue]=useState<EvidenceItem[]>([])
 const [source,setSource]=useState('synthetic-cmdb')
 const [batch,setBatch]=useState('')
 const [records,setRecords]=useState('[{"edge_id":"","record_key":"CMDB-REC-001","field":"criticality","value":"medium"}]')
 const [reason,setReason]=useState('Reviewed synthetic source evidence')
 const [busy,setBusy]=useState(false)
 const [error,setError]=useState('')
 const [success,setSuccess]=useState('')
 const reload=async()=>{const [g,q]=await Promise.all([client.graph(siteID),client.evidence(siteID)]);setGraph(g);setQueue(q)}
 useEffect(()=>{let active=true;Promise.all([client.graph(siteID),client.evidence(siteID)]).then(([g,q])=>{if(active){setGraph(g);setQueue(q)}}).catch(e=>{if(active)setError(errorMessage(e))});return()=>{active=false}},[client,siteID])
 const importBatch=async(e:React.FormEvent)=>{
  e.preventDefault();setError('');setSuccess('');setBusy(true)
  try{
   const assertions=JSON.parse(records) as EvidenceImport['assertions']
   if(!Array.isArray(assertions)||assertions.length===0||assertions.length>50)throw Error('Provide 1 to 50 relationship assertions.')
   if(!batch.trim())throw Error('Give this source batch a stable unique key.')
   const result=await client.importEvidence(siteID,{source_key:source,batch_key:batch,assertions})
   await reload()
   setSuccess(result.duplicate?'Identical source batch already recorded. No new assertions created.':`${result.accepted} synthetic source assertions staged for review.`)
  }catch(e){setError(errorMessage(e))}finally{setBusy(false)}
 }
 const decide=async(item:EvidenceItem,action:'accept'|'reject')=>{
  setBusy(true);setError('');setSuccess('')
  try{
   const result=await client.decideEvidence(siteID,item.id,{action,reason,expected_revision:item.review_revision})
   await reload()
   setSuccess(`Review ${result.action} recorded as revision ${result.revision}. Source evidence has not been independently verified.`)
  }catch(e){setError(errorMessage(e))}finally{setBusy(false)}
 }
 return <section className="evidence-panel card">
  <div className="micro">SITEATLAS · SOURCE TRUST</div><h3>Evidence and reconciliation</h3>
  <p className="muted">Imports are staged as synthetic candidate assertions. Acceptance records a steward decision; it never upgrades a deployment or relationship to independently verified.</p>
  {error?<div role="alert" className="notice error">{error}</div>:null}
  {success?<div role="status" className="notice success">{success}</div>:null}
  <div className="evidence-columns">
   <form onSubmit={e=>void importBatch(e)} className="evidence-form">
    <h4>Stage a source batch</h4>
    <label>Source key<input value={source} onChange={e=>setSource(e.target.value)} required maxLength={128}/></label>
    <label>Batch key<input value={batch} onChange={e=>setBatch(e.target.value)} placeholder="CMDB-SNAPSHOT-2026-001" required maxLength={128}/></label>
    <label>Relationship assertions (JSON array)<textarea rows={7} spellCheck={false} value={records} onChange={e=>setRecords(e.target.value)} aria-label="Relationship assertions JSON"/></label>
    <p className="muted">Supported fields: criticality, owner, interface_protocol. Each record references an existing relationship ID. Import limit: 50 assertions.</p>
    <button className="primary" disabled={busy} type="submit">Stage synthetic evidence</button>
    <div className="evidence-reference"><strong>Available relationship IDs</strong>{graph?.edges.length?graph.edges.map(e=><div key={e.id}><code>{e.id}</code> · {e.relation}</div>):<p className="muted">Create a graph relationship first.</p>}</div>
   </form>
   <div className="evidence-review">
    <h4>Source review queue <span>{queue.length} assertions</span></h4>
    <label className="evidence-review-reason">Review justification<input value={reason} onChange={e=>setReason(e.target.value)} maxLength={500}/></label>
    {queue.length===0?<p className="muted">No imported relationship assertions yet.</p>:
     <div className="evidence-rows">{queue.map(item=><div className="evidence-row" key={item.id}>
       <div className="evidence-row-title"><strong>{item.field}: {item.value}</strong><span className={`evidence-${item.status}`}>{item.status}</span></div>
       <p><span className="mono">{item.source_key}</span> · {item.record_key}</p>
       <p>Review revision {item.review_revision} · relationship <span className="mono">{item.edge_id.slice(0,12)}…</span></p>
       <div className="evidence-actions"><button type="button" disabled={busy||reason.trim().length<3||item.status==='accepted'} onClick={()=>void decide(item,'accept')}>Accept candidate</button><button type="button" disabled={busy||reason.trim().length<3||item.status==='rejected'} onClick={()=>void decide(item,'reject')}>Reject</button></div>
      </div>)}</div>}
   </div>
  </div>
 </section>
}
