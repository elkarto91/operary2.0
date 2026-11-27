import {useCallback,useEffect,useMemo,useState} from 'react'
import {createClient,errorMessage} from './api'
import type {AuthContext,CaseDetail,ExternalObligation,ObligationObservation,CaseInsight,CaseEvidenceRecord} from './api'

export default function ExecutionCasePanel({auth,siteID,caseID,onRefresh}:{auth:AuthContext;siteID:string;caseID:string;onRefresh:()=>void}){
 const api=useMemo(()=>createClient(auth),[auth])
 const [detail,setDetail]=useState<CaseDetail|null>(null)
 const [obligations,setObligations]=useState<ExternalObligation[]>([])
 const [observationHistory,setObservationHistory]=useState<ObligationObservation[]>([])
 const [evidence,setEvidence]=useState<CaseEvidenceRecord[]>([])
 const [evidenceWork,setEvidenceWork]=useState(''),[evidenceSummary,setEvidenceSummary]=useState(''),[evidenceReference,setEvidenceReference]=useState('')
 const [insights,setInsights]=useState<CaseInsight[]>([])
 const [busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState('')
 const [workTitle,setWorkTitle]=useState(''),[note,setNote]=useState(''),[reason,setReason]=useState('Independent synthetic evidence review')
 const [system,setSystem]=useState<'QMS'|'CMMS'>('QMS'),[external,setExternal]=useState(''),[obligationKind,setObligationKind]=useState('quality release')
 const [hypothesis,setHypothesis]=useState(''),[evidenceRef,setEvidenceRef]=useState('')
 const [eventID,setEventID]=useState(''),[replayReason,setReplayReason]=useState('Review source event without re-ingestion')
 const [fromShift,setFromShift]=useState(''),[toShift,setToShift]=useState(''),[handoverNote,setHandoverNote]=useState('')
 const [shiftLabel,setShiftLabel]=useState(''),[shiftStart,setShiftStart]=useState(''),[shiftEnd,setShiftEnd]=useState('')
 const [createdShifts,setCreatedShifts]=useState<{id:string;label:string}[]>([])
 const load=useCallback(async()=>{
  const [d,o,i,e,h]=await Promise.all([api.caseDetail(siteID,caseID),api.obligations(siteID,caseID),api.caseInsights(siteID),api.caseEvidence(siteID,caseID),api.obligationHistory(siteID,caseID)])
  setDetail(d);setObligations(o);setInsights(i);setEvidence(e);setObservationHistory(h)
 },[api,siteID,caseID])
 useEffect(()=>{let live=true;Promise.all([api.caseDetail(siteID,caseID),api.obligations(siteID,caseID),api.caseInsights(siteID),api.caseEvidence(siteID,caseID),api.obligationHistory(siteID,caseID)]).then(([d,o,i,e,h])=>{if(live){setDetail(d);setObligations(o);setInsights(i);setEvidence(e);setObservationHistory(h)}}).catch(e=>{if(live)setError(errorMessage(e))});return()=>{live=false}},[api,siteID,caseID])
 const perform=async(job:()=>Promise<unknown>,success:string)=>{
  setBusy(true);setError('');setNotice('')
  try{await job();await load();onRefresh();setNotice(success)}catch(e){setError(errorMessage(e))}
  finally{setBusy(false)}
 }
 const command=(action:string,extras:Record<string,string>={})=>{
  if(!detail)return
  void perform(()=>api.caseCommand(siteID,caseID,{action,expected_version:detail.version,...extras}),`Case action ${action} recorded with version check.`)
 }
 return <section className="case-workspace card"><div className="micro">EXECUTION · PHASES 15–17 · SYNTHETIC WORKFLOWS</div><h3>Case work and verification</h3>
 <p className="muted">All workflows use fabricated data. Acknowledgement ≠ work completed ≠ independently verified ≠ closed. No live control system or QMS/CMMS is connected.</p>
 {error?<div role="alert" className="notice error">{error}</div>:null}{notice?<div role="status" className="notice success">{notice}</div>:null}
 {!detail?<p className="muted">Loading case details…</p>:<>
  <div className="case-summary"><strong>{detail.state}</strong><span>Version {detail.version}</span><span>{detail.work.length} work items</span><span>{obligations.length} mock external obligations</span></div>
  <div className="case-sections">
   <section className="case-section"><h4>15 · Accountable work</h4><form onSubmit={e=>{e.preventDefault();command('create_work',{title:workTitle});setWorkTitle('')}}>
    <label>New assigned work<input required minLength={3} value={workTitle} onChange={e=>setWorkTitle(e.target.value)} placeholder="Inspect synthetic conveyor"/></label>
    <button type="submit" disabled={busy||!['QUALIFIED','ASSIGNED','IN_PROGRESS','REOPENED'].includes(detail.state)}>Create assigned work</button>
   </form>{detail.work.map(w=><div className="case-record" key={w.id}><strong>{w.title}</strong><span>{w.status}</span><div className="case-actions"><button disabled={busy||w.status!=='ASSIGNED'} onClick={()=>command('start_work',{work_id:w.id})}>Start</button><button disabled={busy||w.status!=='IN_PROGRESS'} onClick={()=>command('complete_work',{work_id:w.id})}>Complete</button></div></div>)}
    <form onSubmit={event=>{event.preventDefault();void perform(()=>api.recordCaseEvidence(siteID,caseID,{work_id:evidenceWork,type:'simulation',summary:evidenceSummary,reference:evidenceReference}),'Append-only synthetic work evidence recorded.')}}>
     <label>Evidence for work item<select required value={evidenceWork} onChange={event=>setEvidenceWork(event.target.value)}><option value="">Choose assigned work</option>{detail.work.map(w=><option key={w.id} value={w.id}>{w.title}</option>)}</select></label>
     <label>Evidence summary<textarea required minLength={5} value={evidenceSummary} onChange={event=>setEvidenceSummary(event.target.value)}/></label>
     <label>Reference (optional)<input value={evidenceReference} onChange={event=>setEvidenceReference(event.target.value)}/></label>
     <button type="submit" disabled={busy||!evidenceWork}>Record work evidence</button>
    </form>
    {evidence.map(item=><p className="case-note" key={item.id}>Evidence for {item.work_id.slice(0,8)}…: {item.summary}</p>)}
    <label>Progress or escalation note<textarea value={note} onChange={e=>setNote(e.target.value)} rows={2}/></label><div className="case-actions"><button disabled={busy||note.trim().length<3} onClick={()=>command('progress',{note})}>Add progress</button><button disabled={busy||note.trim().length<3} onClick={()=>command('escalation',{note})}>Escalate</button></div>
    {detail.notes.map(n=><p className="case-note" key={n.id}>{n.kind}: {n.body}</p>)}
   </section>
   <section className="case-section"><h4>15 · Explicit shift handover</h4>
    <form onSubmit={e=>{e.preventDefault();void perform(async()=>{const s=await api.createShift(siteID,{label:shiftLabel,starts_at:new Date(shiftStart).toISOString(),ends_at:new Date(shiftEnd).toISOString()});setCreatedShifts(old=>[...old,s]);setShiftLabel('')},'Synthetic shift recorded.')}}>
     <label>Shift label<input required minLength={2} value={shiftLabel} onChange={e=>setShiftLabel(e.target.value)}/></label>
     <label>Start<input type="datetime-local" required value={shiftStart} onChange={e=>setShiftStart(e.target.value)}/></label>
     <label>End<input type="datetime-local" required value={shiftEnd} onChange={e=>setShiftEnd(e.target.value)}/></label>
     <button disabled={busy} type="submit">Create shift</button>
    </form>
    <form onSubmit={e=>{e.preventDefault();void perform(()=>api.createHandover(siteID,caseID,{from_shift:fromShift,to_shift:toShift,note:handoverNote}),'Handover pending incoming acceptance.')}}>
      <label>From shift<select required value={fromShift} onChange={e=>setFromShift(e.target.value)}><option value="">Select outgoing</option>{createdShifts.map(s=><option key={s.id} value={s.id}>{s.label}</option>)}</select></label>
      <label>To shift<select required value={toShift} onChange={e=>setToShift(e.target.value)}><option value="">Select incoming</option>{createdShifts.map(s=><option key={s.id} value={s.id}>{s.label}</option>)}</select></label>
      <label>Handover note<textarea required minLength={3} value={handoverNote} onChange={e=>setHandoverNote(e.target.value)}/></label>
      <button disabled={busy||fromShift===toShift} type="submit">Create pending handover</button>
    </form>
    {detail.handovers.map(h=><div className="case-record" key={h.id}><strong>{h.status}</strong><p>{h.note}</p><button disabled={busy||h.status!=='PENDING'} onClick={()=>void perform(()=>api.acceptHandover(siteID,caseID,h.id),'Incoming actor accepted handover.')}>Accept as incoming actor</button></div>)}
   </section>
   <section className="case-section"><h4>16 · External obligations and verification</h4>
    <form onSubmit={e=>{e.preventDefault();void perform(()=>api.addObligation(siteID,caseID,{system_kind:system,external_record_ref:external,obligation_kind:obligationKind}),'Mock external obligation registered.')}}>
      <label>External system<select value={system} onChange={e=>setSystem(e.target.value as 'QMS'|'CMMS')}><option>QMS</option><option>CMMS</option></select></label>
      <label>Mock record reference<input required minLength={3} value={external} onChange={e=>setExternal(e.target.value)}/></label>
      <label>Obligation type<input required minLength={3} value={obligationKind} onChange={e=>setObligationKind(e.target.value)}/></label>
      <button disabled={busy} type="submit">Add mock obligation</button>
    </form>
    {obligations.map(o=><div className="case-record" key={o.id}><strong>{o.kind} · {o.reference}</strong><span>{o.status}</span><div className="case-actions"><button disabled={busy||detail.state==='CLOSED'} onClick={()=>void perform(()=>api.syncObligation(siteID,caseID,o.id,{status:'SATISFIED',source_version:'synthetic-ui-v1'}),'Mock external satisfaction observed.')}>Simulate satisfied</button><button disabled={busy||detail.state==='CLOSED'} onClick={()=>void perform(()=>api.syncObligation(siteID,caseID,o.id,{status:'REJECTED',source_version:'synthetic-ui-v1'}),'Mock external rejection observed.')}>Simulate rejected</button></div></div>)}
    <h5>Immutable mock external observation history</h5>
    {observationHistory.length===0?<p className="muted">No simulated source observations recorded.</p>:
      observationHistory.map(h=><p className="case-note" key={h.id}>{h.status} · {h.source_version} · {new Date(h.recorded_at).toLocaleString()}</p>)}
    <label>Review reason<textarea required minLength={5} value={reason} onChange={e=>setReason(e.target.value)}/></label>
    <div className="case-actions">{(['approve','reject','close'] as const).map(action=><button key={action} disabled={busy||(action==='close'?detail.state!=='VERIFIED':detail.state!=='AWAITING_VERIFICATION')} onClick={()=>void perform(()=>api.verifyCase(siteID,caseID,{action,expected_version:detail.version,reason}),`Reviewer action ${action} recorded.`)}>{action==='approve'?'Independently verify':action==='reject'?'Reject verification':'Close verified case'}</button>)}</div>
    <p className="muted">The work completer cannot independently verify; the verifier cannot perform final closure. Closure requires a different tenant administrator, VERIFIED state and current satisfied obligations.</p>
   </section>
   <section className="case-section"><h4>17 · Investigation and replay</h4>
    <form onSubmit={e=>{e.preventDefault();void perform(()=>api.investigate(siteID,caseID,{hypothesis,evidence_ref:evidenceRef}),'Unconfirmed investigation hypothesis recorded.')}}>
      <label>Root-cause hypothesis<textarea required minLength={5} value={hypothesis} onChange={e=>setHypothesis(e.target.value)}/></label>
      <label>Evidence reference<input value={evidenceRef} onChange={e=>setEvidenceRef(e.target.value)}/></label><button disabled={busy} type="submit">Record unconfirmed hypothesis</button>
    </form>
    <form onSubmit={e=>{e.preventDefault();void perform(()=>api.replayReview(siteID,caseID,{event_id:eventID,reason:replayReason}),'Original event inspected without reingestion or equipment action.')}}>
      <label>Linked source event UUID<input required value={eventID} onChange={e=>setEventID(e.target.value)}/></label>
      <label>Replay-inspection reason<input required minLength={5} value={replayReason} onChange={e=>setReplayReason(e.target.value)}/></label><button disabled={busy} type="submit">Record read-only replay review</button>
    </form>
    <h5>Event patterns (descriptive only)</h5>{insights.map(i=><p className="case-note" key={i.condition}>{i.condition}: {i.events} events across {i.cases} cases</p>)}
   </section>
  </div></>}
 </section>
}
