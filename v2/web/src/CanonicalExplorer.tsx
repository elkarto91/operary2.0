import { useEffect, useMemo, useState, type FormEvent, type ReactNode } from 'react'
import { errorMessage, type AuthContext } from './api'
import { createExplorerClient, type Batch, type Source, type RecordSummary, type ReferenceRecord, type LiveRecord, type Comparison, type ReviewReceipt, type Page } from './canonical-explorer-api'
import './canonical-explorer.css'

function Pager({next,after,onChange}:{next?:string;after:string;onChange:(cursor:string)=>void}) {
 return <div className="cx-pager"><button type="button" disabled={!after} onClick={()=>onChange('')}>First page</button><button type="button" disabled={!next} onClick={()=>next&&onChange(next)}>Next page →</button><span>{next?'More records available':'End of this result page'}</span></div>
}
function Pair({label,children}:{label:string;children:ReactNode}){
 return <><dt>{label}</dt><dd>{children??'Unknown'}</dd></>
}
function JsonAttributes({attributes,omitted}:{attributes:Record<string,unknown>|null;omitted:boolean}){
 return omitted?<p className="cx-caution">Attributes omitted from this bounded preview (over 32 KiB). Inspect the authorized local source.</p>:<pre className="cx-json">{JSON.stringify(attributes??{},null,2)}</pre>
}
function Detail({record}:{record:ReferenceRecord}){
 return <article className="cx-detail">
  <div className="cx-kicker">Reference only • {record.kind}</div><h3>{record.label}</h3>
  <dl><Pair label="Record identity">{record.record_key}</Pair><Pair label="Type">{record.record_type}</Pair><Pair label="Source record">{record.source_record_key}</Pair>
   <Pair label="Source locator">{record.source_locator}</Pair><Pair label="Source">{record.source.title}</Pair><Pair label="Source ID">{record.source_id}</Pair><Pair label="Revision">{record.source.revision}</Pair><Pair label="Licence">{record.source.license}</Pair><Pair label="Source URL">{record.source.url}</Pair><Pair label="Attribution">{record.source.attribution}</Pair>
   {record.kind==='relationship'&&<><Pair label="From">{record.from_key}</Pair><Pair label="To">{record.to_key}</Pair><Pair label="Purpose">{record.purpose}</Pair><Pair label="Protocol">{record.protocol}</Pair><Pair label="Payload">{record.payload}</Pair><Pair label="Frequency">{record.frequency}</Pair><Pair label="Owner reference">{record.owner_ref}</Pair><Pair label="Valid from">{record.valid_from}</Pair><Pair label="Valid until">{record.valid_until}</Pair></>}
  </dl>
  <h4>Source attributes</h4><JsonAttributes attributes={record.attributes} omitted={record.attributes_omitted}/>
 </article>
}
export default function CanonicalExplorer({auth}:{auth:AuthContext}){
 // Remount before rendering new credentials, rather than showing a previous
 // tenant or actor's state until an effect happens to clear it. The key is
 // confined to React memory; it is not rendered or persisted.
 return <CanonicalExplorerSession key={auth.tenant+":"+auth.token} auth={auth}/>
}
function CanonicalExplorerSession({auth}:{auth:AuthContext}){
 const api=useMemo(()=>createExplorerClient(auth),[auth.token,auth.tenant])
 const [tab,setTab]=useState<'reference'|'live'>('reference')
 const [batchPage,setBatchPage]=useState<Page<Batch>>()
 const [batchCursor,setBatchCursor]=useState(''),[batchSearch,setBatchSearch]=useState('')
 const [chosen,setChosen]=useState<Batch>()
 const [kind,setKind]=useState<'entity'|'relationship'>('entity')
 const [recordPage,setRecordPage]=useState<Page<RecordSummary>>()
 const [recordCursor,setRecordCursor]=useState(''),[search,setSearch]=useState('')
 const [sourcePage,setSourcePage]=useState<Page<Source>>(),[sourceCursor,setSourceCursor]=useState('')
 const [reviewPage,setReviewPage]=useState<Page<ReviewReceipt>>(),[reviewCursor,setReviewCursor]=useState('')
 const [recordKey,setRecordKey]=useState(''),[detail,setDetail]=useState<ReferenceRecord>()
 const [compareBatch,setCompareBatch]=useState(''),[comparison,setComparison]=useState<Comparison>()
 const [livePage,setLivePage]=useState<Page<LiveRecord>>(),[liveCursor,setLiveCursor]=useState(''),[liveSearch,setLiveSearch]=useState(''),[liveType,setLiveType]=useState('')
 const [liveDetail,setLiveDetail]=useState<LiveRecord>()
 const [reason,setReason]=useState(''),[action,setAction]=useState<'acknowledge_reference'|'flag_for_correction'>('acknowledge_reference')
 const [notice,setNotice]=useState(''),[error,setError]=useState(''),[busy,setBusy]=useState(false),[reload,setReload]=useState(0)
 const batch=chosen?.batch_key??''
 const [batchFilter,setBatchFilter]=useState(''),[recordFilter,setRecordFilter]=useState(''),[liveFilter,setLiveFilter]=useState('')

 // Clear previous tenant content when switching authentication; the parent also
 // unmounts this workspace on disconnect. Abort every scoped read.
 useEffect(()=>{setBatchPage(undefined);setChosen(undefined);setRecordPage(undefined);setSourcePage(undefined);setReviewPage(undefined);setDetail(undefined);setComparison(undefined);setLivePage(undefined);setLiveDetail(undefined);setError('');setNotice('');setBatchCursor('');setLiveCursor('')},[api])
 useEffect(()=>{
  if(tab!=='reference')return
  const c=new AbortController();setBatchPage(undefined)
  api.batches({after:batchCursor,q:batchFilter},c.signal).then(page=>{if(!c.signal.aborted){setBatchPage(page);setChosen(current=>current?page.records.find(b=>b.batch_key===current.batch_key)??current:page.records[0])}}).catch(e=>{if(!c.signal.aborted)setError(errorMessage(e))})
  return()=>c.abort()
 },[api,tab,batchCursor,batchFilter,reload])
 useEffect(()=>{
  if(!batch||tab!=='reference')return
  const c=new AbortController();setRecordPage(undefined);setDetail(undefined);setComparison(undefined);setRecordKey('')
  api.records({batch,kind,after:recordCursor,q:recordFilter},c.signal).then(page=>{if(!c.signal.aborted)setRecordPage(page)}).catch(e=>{if(!c.signal.aborted)setError(errorMessage(e))})
  return()=>c.abort()
 },[api,tab,batch,kind,recordCursor,recordFilter])
 useEffect(()=>{
  if(!batch||tab!=='reference')return
  const c=new AbortController();setSourcePage(undefined)
  api.sources({batch,after:sourceCursor},c.signal).then(page=>{if(!c.signal.aborted)setSourcePage(page)}).catch(e=>{if(!c.signal.aborted)setError(errorMessage(e))})
  return()=>c.abort()
 },[api,tab,batch,sourceCursor])
 useEffect(()=>{
  if(!batch||tab!=='reference')return
  const c=new AbortController();setReviewPage(undefined)
  api.reviews({batch,after:reviewCursor},c.signal).then(page=>{if(!c.signal.aborted)setReviewPage(page)}).catch(e=>{if(!c.signal.aborted)setError(errorMessage(e))})
  return()=>c.abort()
 },[api,tab,batch,reviewCursor,reload])
 useEffect(()=>{
  if(!batch||!recordKey||tab!=='reference')return
  const c=new AbortController();setDetail(undefined);setComparison(undefined)
  api.record({batch,kind,key:recordKey},c.signal).then(record=>{if(!c.signal.aborted)setDetail(record)}).catch(e=>{if(!c.signal.aborted)setError(errorMessage(e))})
  return()=>c.abort()
 },[api,tab,batch,kind,recordKey])
 useEffect(()=>{
  if(tab!=='live')return
  const c=new AbortController();setLivePage(undefined);setLiveDetail(undefined)
  api.live({after:liveCursor,q:liveFilter,kind:liveType},c.signal).then(page=>{if(!c.signal.aborted)setLivePage(page)}).catch(e=>{if(!c.signal.aborted)setError(errorMessage(e))})
  return()=>c.abort()
 },[api,tab,liveCursor,liveFilter,liveType])
 function select(b:Batch){setChosen(b);setRecordCursor('');setSourceCursor('');setReviewCursor('');setRecordKey('');setDetail(undefined);setComparison(undefined);setReason('');setNotice('');setError('')}
 async function review(event:FormEvent){
  event.preventDefault();if(!chosen)return
  setBusy(true);setError('');setNotice('')
  try{const receipt=await api.review(batch,action,reason,chosen.review_revision);setChosen(current=>current?.batch_key===batch?{...current,review_revision:receipt.revision}:current);setReason('');setReviewCursor('');setReload(i=>i+1);setNotice('Reference review receipt saved. It does not promote inventory or authorize release.')}
  catch(e){setError(errorMessage(e));setReload(i=>i+1);try{const latest=await api.batches({key:batch,limit:1});setChosen(current=>current?.batch_key===batch&&latest.records.length===1?latest.records[0]:current)}catch{/* Keep the error and do not guess a revision. */}}finally{setBusy(false)}
 }
 // Comparison response must stay scoped to the exact selected record.
 useEffect(()=>{setComparison(undefined)},[batch,kind,recordKey,compareBatch])
 async function compare(event:FormEvent){
  event.preventDefault();if(!detail||!compareBatch.trim()||compareBatch===batch)return
  // Disable scope changes while request in flight; key the response by both batch IDs and record.
  setBusy(true);setComparison(undefined);setError('')
  try{setComparison(await api.compare({batch,kind,key:recordKey,compare_batch:compareBatch.trim()}))}catch(e){setError(errorMessage(e))}finally{setBusy(false)}
 }
 return <section className="card canonical-explorer" aria-labelledby="cx-title">
  <div className="cx-header"><div><div className="cx-kicker">DATA STEWARDSHIP · TENANT ADMIN</div><h2 id="cx-title">Source & record register</h2><p>Inspect stable identities, source lineage and staged evidence without changing installed inventory.</p></div>
   <div className="cx-tabs" role="group" aria-label="Data scope"><button type="button" disabled={busy} aria-pressed={tab==='reference'} onClick={()=>{setTab('reference');setError('')}}>Reference staging</button><button type="button" disabled={busy} aria-pressed={tab==='live'} onClick={()=>{setTab('live');setError('')}}>Domain register</button></div>
  </div>
  {error&&<p className="notice error" role="alert">{error}</p>}{notice&&<p className="notice success" role="status">{notice}</p>}
  <fieldset disabled={busy} className="cx-body">
  {tab==='reference'?<>
   <div className="cx-caution"><strong>Reference only.</strong> Staged rows are not verified installations. Reviews are append-only source acknowledgements, never an operational release. No browser upload or promotion is available.</div>
   <details><summary>Prepare and validate a bundle locally</summary><p>Use the approved local v1 importer to check files, structure, keys, endpoint integrity and checksums. Errors remain local; no raw data is submitted here.</p><pre className="cx-json">python v2/scripts/import_reference.py PATH_TO_BUNDLE</pre><p>Only a trusted, provisioned import operator can stage the validated batch. This screen checks the manifest declarations against persisted counts; it does not rehash original files.</p></details>
   <div className="cx-two">
    <div><div className="wb-register-heading"><h3>Staged import batches</h3><span className="wb-register-count">{batchPage?.records.length??0} on page</span></div><form className="cx-search" onSubmit={e=>{e.preventDefault();setBatchCursor('');setBatchFilter(batchSearch)}}><label>Find batch<input type="search" value={batchSearch} onChange={e=>setBatchSearch(e.target.value)} maxLength={200}/></label><button type="submit">Search</button></form>
     {!batchPage?<p role="status">Loading batch register…</p>:<><ul className="cx-list">{batchPage.records.map(b=><li key={b.batch_key}><button type="button" aria-pressed={batch===b.batch_key} onClick={()=>select(b)}><strong>{b.batch_key}</strong><small>{b.entity_count} objects · {b.relationship_count} links · {b.source_count} sources · review {b.review_revision}</small></button></li>)}</ul>{!batchPage.records.length&&<p>No staged batches match.</p>}<Pager next={batchPage.next} after={batchCursor} onChange={setBatchCursor}/></>}
    </div>
    {chosen&&<article className="cx-detail"><div className="cx-kicker">Immutable import</div><h3>{chosen.batch_key}</h3>
     <dl><Pair label="Received">{chosen.received_at}</Pair><Pair label="Contract">{chosen.contract_version}</Pair><Pair label="Manifest classification">{chosen.manifest_classification}</Pair><Pair label="Digest">{chosen.digest}</Pair><Pair label="Entity count">{chosen.entity_count} / {chosen.expected_entities??'undeclared'}</Pair><Pair label="Relationship count">{chosen.relationship_count} / {chosen.expected_relationships??'undeclared'}</Pair><Pair label="Entity source checksum">{chosen.entities_sha256}</Pair><Pair label="Relationship source checksum">{chosen.relationships_sha256}</Pair></dl>
     <p className={String(chosen.entity_count)===chosen.expected_entities&&String(chosen.relationship_count)===chosen.expected_relationships&&chosen.manifest_classification==='REFERENCE_ONLY'?'notice success':'notice error'}>{String(chosen.entity_count)===chosen.expected_entities&&String(chosen.relationship_count)===chosen.expected_relationships&&chosen.manifest_classification==='REFERENCE_ONLY'?'Persisted counts match manifest declarations.':'Manifest classification or counts not confirmed. Review local validation.'}</p>
    </article>}
   </div>
   {chosen&&<>
    <details><summary>Source registry</summary>{sourcePage?<><div className="cx-source-grid">{sourcePage.records.map(source=><article className="cx-detail" key={source.source_id}><h4>{source.title}</h4><dl><Pair label="ID">{source.source_id}</Pair><Pair label="Revision">{source.revision}</Pair><Pair label="Licence">{source.license}</Pair><Pair label="Location">{source.url}</Pair><Pair label="Attribution">{source.attribution}</Pair></dl></article>)}</div><Pager next={sourcePage.next} after={sourceCursor} onChange={setSourceCursor}/></>:<p>Loading source registry…</p>}</details>
    <div className="cx-two">
     <div><div className="wb-register-heading"><h3>Reference records</h3><span className="wb-register-count">{recordPage?.records.length??0} on page</span></div><label>Record kind<select value={kind} onChange={e=>{setKind(e.target.value as typeof kind);setRecordCursor('');setRecordKey('');setDetail(undefined)}}><option value="entity">Entities</option><option value="relationship">Relationships</option></select></label>
      <form className="cx-search" onSubmit={e=>{e.preventDefault();setRecordCursor('');setRecordFilter(search)}}><label>Search stable key, label or source key<input type="search" value={search} onChange={e=>setSearch(e.target.value)} maxLength={200}/></label><button type="submit">Search</button></form>
      {recordPage?<><ul className="cx-list">{recordPage.records.map(record=><li key={record.record_key}><button type="button" aria-pressed={recordKey===record.record_key} onClick={()=>setRecordKey(record.record_key)}><strong>{record.label}</strong><small>{record.record_type} · {record.source_id} · {record.record_key}</small></button></li>)}</ul>{!recordPage.records.length&&<p>No reference records match.</p>}<Pager next={recordPage.next} after={recordCursor} onChange={setRecordCursor}/></>:<p>Loading records…</p>}
     </div>
     <div>{detail?<Detail record={detail}/>:<p>{recordKey?'Loading source lineage…':'Choose a record to inspect source lineage.'}</p>}
      {detail&&<form className="cx-search" onSubmit={compare}><label>Compare against another staged batch key<input value={compareBatch} onChange={e=>setCompareBatch(e.target.value)} maxLength={128} list="cx-comparison-batches" required/></label><datalist id="cx-comparison-batches">{batchPage?.records.filter(b=>b.batch_key!==batch).map(b=><option key={b.batch_key} value={b.batch_key}/>)}</datalist><button type="submit" disabled={compareBatch.trim()===batch}>Compare exact identity</button></form>}
     </div>
    </div>
    {comparison&&<div><h3>Reference comparison</h3>{comparison.right?<><p>Same source URL, source ID, source record key and stable key. Values may differ; no automatic authority or equivalence is inferred.</p><div className="cx-two"><Detail record={comparison.left}/><Detail record={comparison.right}/></div></>:<p className="cx-caution">No exact source identity found in the comparison batch. Matching by display name is deliberately prohibited.</p>}</div>}
    <details><summary>Steward review receipts</summary><form className="cx-review" onSubmit={review}><label>Action<select value={action} onChange={e=>setAction(e.target.value as typeof action)}><option value="acknowledge_reference">Acknowledge reference batch</option><option value="flag_for_correction">Flag for source correction</option></select></label><label>Reason<textarea required minLength={5} maxLength={1000} rows={3} value={reason} onChange={e=>setReason(e.target.value)}/></label><p>Expected revision {chosen.review_revision}. A receipt does not alter the source or establish the reality of a deployed asset.</p><button type="submit" className="primary" disabled={reason.trim().length<5}>Append review receipt</button></form>
     {reviewPage&&<><ul className="cx-list">{reviewPage.records.map(r=><li className="cx-detail" key={r.receipt_id}><strong>Revision {r.revision} · {r.action.replaceAll('_',' ')}</strong><p>{r.reason}</p><small>{r.recorded_at} · Reviewer {r.reviewer_id} · Receipt {r.receipt_id}</small></li>)}</ul>{!reviewPage.records.length&&<p>No review receipt yet.</p>}<Pager next={reviewPage.next} after={reviewCursor} onChange={setReviewCursor}/></>}
    </details>
   </>}
  </>:<>
   <div className="cx-caution">Read-only domain projection. Each record retains its reported lifecycle and evidence state; presence does not imply verified installation. Staged reference objects are excluded.</div>
   <div className="cx-two"><div><form className="cx-search" onSubmit={e=>{e.preventDefault();setLiveCursor('');setLiveFilter(liveSearch)}}><label>Find stable key or label<input type="search" value={liveSearch} onChange={e=>setLiveSearch(e.target.value)} maxLength={200}/></label><label>Kind<select value={liveType} onChange={e=>{setLiveType(e.target.value);setLiveCursor('')}}>{['','site','industry','organisation','level','unit','area','equipment','product','deployment','case','event','architecture_node'].map(k=><option key={k} value={k}>{k||'All kinds'}</option>)}</select></label><button type="submit">Search</button></form>
    {livePage?<><ul className="cx-list">{livePage.records.map(r=><li key={r.entity_key}><button type="button" aria-pressed={liveDetail?.entity_key===r.entity_key} onClick={()=>setLiveDetail(r)}><strong>{r.label}</strong><small>{r.entity_type} · {r.entity_key}</small></button></li>)}</ul>{!livePage.records.length&&<p>No domain records match.</p>}<Pager next={livePage.next} after={liveCursor} onChange={setLiveCursor}/></>:<p>Loading domain register…</p>}</div>
    {liveDetail&&<article className="cx-detail"><h3>{liveDetail.label}</h3><dl><Pair label="Stable identity">{liveDetail.entity_key}</Pair><Pair label="Type">{liveDetail.entity_type}</Pair><Pair label="Site">{liveDetail.site_id}</Pair><Pair label="Lifecycle">{liveDetail.lifecycle}</Pair><Pair label="Evidence state">{liveDetail.evidence_state}</Pair></dl><JsonAttributes attributes={liveDetail.attributes} omitted={liveDetail.attributes_omitted}/></article>}
   </div>
  </>}
  </fieldset>
 </section>
}
