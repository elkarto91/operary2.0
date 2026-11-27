import {useEffect,useMemo,useState} from 'react'
import {createClient,errorMessage} from './api'
import type {AuthContext,ChangeProposal,ChangeAssessment,GraphView} from './api'
export default function ChangePlanning({auth,siteID}:{auth:AuthContext;siteID:string}){
 const api=useMemo(()=>createClient(auth),[auth])
 const [graph,setGraph]=useState<GraphView|null>(null)
 const [proposals,setProposals]=useState<ChangeProposal[]>([])
 const [root,setRoot]=useState(''),[title,setTitle]=useState(''),[rationale,setRationale]=useState('')
 const [direction,setDirection]=useState<'upstream'|'downstream'>('downstream')
 const [depth,setDepth]=useState(2)
 const [assessment,setAssessment]=useState<ChangeAssessment|null>(null)
 const [error,setError]=useState(''),[busy,setBusy]=useState(false)
 const reload=async()=>{const [g,c]=await Promise.all([api.graph(siteID),api.changeProposals(siteID)]);setGraph(g);setProposals(c);setRoot(old=>g.nodes.some(n=>n.id===old)?old:(g.nodes[0]?.id||''))}
 useEffect(()=>{let live=true;Promise.all([api.graph(siteID),api.changeProposals(siteID)]).then(([g,c])=>{if(live){setGraph(g);setProposals(c);setRoot(g.nodes[0]?.id||'')}}).catch(e=>{if(live)setError(errorMessage(e))});return()=>{live=false}},[api,siteID])
 const submit=async(e:React.FormEvent)=>{e.preventDefault();setBusy(true);setError('');try{await api.createChange(siteID,{root_node_id:root,title,rationale});setTitle('');setRationale('');await reload()}catch(e){setError(errorMessage(e))}finally{setBusy(false)}}
 const assess=async(id:string)=>{setBusy(true);setError('');try{setAssessment(await api.assessChange(siteID,id,{direction,depth}));await reload()}catch(e){setError(errorMessage(e))}finally{setBusy(false)}}
 return <section className="card intelligence-panel"><div className="micro">SITEATLAS · PHASE 12</div><h3>Change proposals and impact assessment</h3><p className="muted">An impact snapshot is a bounded, unapproved architectural analysis—not a field change instruction or safety determination.</p>
 {error?<div role="alert" className="notice error">{error}</div>:null}
 <div className="intelligence-grid"><form onSubmit={e=>void submit(e)} className="intelligence-form"><h4>Draft a proposed change</h4>
 <label>Impacted technology<select required value={root} onChange={e=>setRoot(e.target.value)}><option value="">Select graph record</option>{graph?.nodes.map(n=><option key={n.id} value={n.id}>{n.label}</option>)}</select></label>
 <label>Change title<input required minLength={3} maxLength={160} value={title} onChange={e=>setTitle(e.target.value)} placeholder="Replace synthetic industrial switch"/></label>
 <label>Rationale<textarea required minLength={5} maxLength={1000} rows={3} value={rationale} onChange={e=>setRationale(e.target.value)}/></label>
 <button className="primary" type="submit" disabled={!root||busy}>Create draft proposal</button></form>
 <div><h4>Proposal register · {proposals.length}</h4><div className="intelligence-controls"><label>Direction<select value={direction} onChange={e=>setDirection(e.target.value as 'upstream'|'downstream')}><option value="downstream">Downstream</option><option value="upstream">Upstream</option></select></label><label>Max depth<select value={depth} onChange={e=>setDepth(Number(e.target.value))}>{[1,2,3,4].map(x=><option key={x}>{x}</option>)}</select></label></div>
 {proposals.length===0?<p className="muted">No change proposals recorded.</p>:proposals.map(p=><article className="intelligence-row" key={p.id}><strong>{p.title}</strong><span>{p.status}</span><p>{p.rationale}</p><button disabled={busy} onClick={()=>void assess(p.id)}>Record impact snapshot</button></article>)}
 {assessment?<div className="intelligence-result"><strong>Assessment revision {assessment.revision}</strong><p>{assessment.preview.affected.length} related records; {assessment.preview.unverified_edges} unverified relationship(s).</p><p>{assessment.preview.incomplete?'Incomplete evidence — review required.':'Bounded traversal complete; still unapproved.'}</p></div>:null}
 </div></div></section>
}
