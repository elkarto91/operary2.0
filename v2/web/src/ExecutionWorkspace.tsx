import {useEffect,useMemo,useState} from 'react'
import {createClient,errorMessage} from './api'
import ExecutionCasePanel from './ExecutionCasePanel'
import type {AuthContext,PlatformSite,ExecutionCase} from './api'
export default function ExecutionWorkspace({auth}:{auth:AuthContext}){
 const api=useMemo(()=>createClient(auth),[auth])
 const [site,setSite]=useState(''),[cases,setCases]=useState<ExecutionCase[]>([])
 const [sites,setSites]=useState<PlatformSite[]>([])
 const [selectedCase,setSelectedCase]=useState('')
 const [source,setSource]=useState('synthetic-historian')
 const [event,setEvent]=useState(''),[correlation,setCorrelation]=useState(''),[condition,setCondition]=useState('SIMULATED_STOP'),[title,setTitle]=useState('')
 const [busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState('')
 useEffect(()=>{let active=true;api.platformSites().then(data=>{if(active){setSites(data);setSite(old=>old||data[0]?.id||'')}}).catch(e=>{if(active)setError(errorMessage(e))});return()=>{active=false}},[api])
 useEffect(()=>{if(!site)return;let active=true;api.executionCases(site).then(r=>{if(active)setCases(r)}).catch(e=>{if(active)setError(errorMessage(e))});return()=>{active=false}},[api,site])
 const submit=async(e:React.FormEvent)=>{e.preventDefault();setBusy(true);setError('');setNotice('')
  try{
   const result=await api.mockEvent({site_id:site,source_key:source,event_id:event,correlation_key:correlation,condition_code:condition,title})
   setCases(await api.executionCases(site))
   setNotice(result.duplicate?'Event replay recognised; no duplicate case created.':`Source event recorded under case ${result.case_id}. State: ${result.case_state}.`)
  }catch(e){setError(errorMessage(e))}finally{setBusy(false)}
 }
 return <section className="card intelligence-panel"><div className="micro">OPERARY EXECUTION · PHASE 14 · SYNTHETIC POC</div><h3>Event to Resolution Case</h3><p className="muted">This is an isolated simulation intake. No OT equipment, alarm feed, CMMS or safety system is connected. Qualified is not verified or closed.</p>
 {error?<div role="alert" className="notice error">{error}</div>:null}{notice?<div role="status" className="notice success">{notice}</div>:null}
 <div className="intelligence-grid"><form className="intelligence-form" onSubmit={e=>void submit(e)}><h4>Inject synthetic source event</h4>
 <label>Site<select required value={site} onChange={e=>{setSelectedCase('');setSite(e.target.value)}}><option value="">Select synthetic site</option>{sites.map(x=><option value={x.id} key={x.id}>{x.name}</option>)}</select></label>
 <label>Source identifier<input required value={source} onChange={e=>setSource(e.target.value)} /></label>
 <label>External event ID<input required minLength={2} value={event} onChange={e=>setEvent(e.target.value)} placeholder="ALARM-SIM-001"/></label>
 <label>Correlation key<input required minLength={2} value={correlation} onChange={e=>setCorrelation(e.target.value)} placeholder="LINE-A-TRIP"/></label>
 <label>Condition code<input required minLength={2} value={condition} onChange={e=>setCondition(e.target.value)}/></label>
 <label>Case title<input required minLength={3} value={title} onChange={e=>setTitle(e.target.value)}/></label>
 <button className="primary" disabled={!site||busy} type="submit">Record synthetic event</button>
 </form><div><h4>Resolution Case register</h4>{cases.length===0?<p className="muted">No synthetic source exceptions recorded for this site.</p>:cases.map(c=><article className="intelligence-row" key={c.id}><strong>{c.title}</strong><span>{c.state}</span><p>Case #{c.case_number} · {c.source_events} correlated source event(s) · version {c.version}</p><p>{c.correlation_key}</p><button type="button" onClick={()=>setSelectedCase(c.id)}>Open case workflow</button></article>)}<p className="muted">Open a synthetic case to inspect work, shift acceptance, simulated external obligations, independent verification and non-actuating investigation.</p></div></div>
 {selectedCase&&site?<ExecutionCasePanel auth={auth} siteID={site} caseID={selectedCase} onRefresh={()=>{void api.executionCases(site).then(setCases).catch(()=>{})}}/>:null}
 </section>
}
