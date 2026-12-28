import { useRef, useState } from 'react'
import { MAX_REFERENCE_BYTES, preflightReferenceBundle, type ReferencePreflight } from './reference-preflight'
import './reference-preflight.css'
const labels=['manifest.json','entities.jsonl','relationships.jsonl'] as const
export default function ReferenceImportPreview(){
  const [files,setFiles]=useState<(File|null)[]>([null,null,null])
  const [busy,setBusy]=useState(false)
  const [failure,setFailure]=useState('')
  const [result,setResult]=useState<ReferencePreflight|null>(null)
  const revision=useRef(0)
  const choose=(i:number,file:File|null)=>{
    revision.current++;setBusy(false);setFailure('');setResult(null)
    setFiles(old=>old.map((f,n)=>i===n?file:f))
  }
  async function inspect(){
    if(files.some(f=>!f))return
    const stamp=++revision.current
    setBusy(true);setFailure('');setResult(null)
    try{
      if(files.some(f=>f!.size>MAX_REFERENCE_BYTES))throw Error('Each bundle file must be 32 MiB or smaller.')
      if(files.some((f,i)=>f!.name!==labels[i]))throw Error('Choose the exact three files named in the contract.')
      const data=await Promise.all(files.map(async f=>new Uint8Array(await f!.arrayBuffer())))
      const report=await preflightReferenceBundle(data[0],data[1],data[2])
      if(stamp===revision.current)setResult(report)
    }catch(e){if(stamp===revision.current)setFailure(e instanceof Error?e.message:'Unable to inspect local files.')}
    finally{if(stamp===revision.current)setBusy(false)}
  }
  return <section className="card reference-preflight" aria-labelledby="reference-preflight-title">
    <div className="micro">REFERENCE IMPORT · LOCAL PRECHECK</div>
    <h2 id="reference-preflight-title">Preview a reference bundle</h2>
    <p>Choose the three files produced by the v1 importer contract. This browser-only precheck does not upload, store or stage the selected files.</p>
    <div className="reference-preflight-files">{labels.map((label,i)=><label key={label}>{label}<input type="file" accept={i===0?'.json':'.jsonl'} onChange={e=>choose(i,e.target.files?.[0]??null)}/></label>)}</div>
    <button className="primary" disabled={busy||files.some(f=>!f)} onClick={()=>void inspect()}>{busy?'Checking files…':'Check reference bundle'}</button>
    {failure&&<p role="alert" className="notice error">{failure}</p>}
    {result&&<div role="status" className="reference-preflight-result">
      <strong>{result.ok?'Precheck passed · not staged':`Precheck found ${result.issueCount} issue(s)`}</strong>
      <div className="reference-preflight-counts"><span><b>{result.sources}</b> sources</span><span><b>{result.entities}</b> entity rows</span><span><b>{result.relationships}</b> relationship rows</span></div>
      {result.errors.length>0&&<ul>{result.errors.map((message,i)=><li key={i}>{message}</li>)}</ul>}
      {result.issueCount>result.errors.length&&<p>Additional issues were omitted from this preview.</p>}
      {result.ok&&<p>Batch {result.batch} · types: {Object.entries(result.entityTypes).map(([k,v])=>`${k} (${v})`).join(', ')||'none'}</p>}
    </div>}
    <p className="form-footnote">Always run the authoritative CLI validation before staging: <code>python3 v2/scripts/import_reference.py /path/to/bundle</code>. The precheck cannot verify licence authenticity or all parser semantics (e.g. duplicate JSON members).</p>
  </section>
}
