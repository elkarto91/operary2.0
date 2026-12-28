import { perspectives, type Perspective } from './architecture-views'
import ChangePlanning from './ChangePlanning'
import SiteEvidence from './SiteEvidence'
import SiteGraph from './SiteGraph'
import {useCallback, useEffect, useMemo, useState} from 'react'
import { createClient, errorMessage } from './api'
import type { AuthContext, ClassifiedSite, NewArea, NewDeployment, NewEquipment, SiteStructure } from './api'

type RecordMode = 'area' | 'equipment' | 'deployment'
interface Props {
  auth: AuthContext
  site: ClassifiedSite
  onBack: () => void
  onUpdated: () => void
  perspective: Perspective
  backLabel: string
}
const emptyArea: NewArea = {code:'',name:'',kind:'Production area'}
const emptyEquipment: NewEquipment = {code:'',name:'',kind:'Process equipment',area_id:''}
const emptyDeployment: NewDeployment = {instance_code:'',category:'',vendor:'',family:'',model:'',version:'',area_id:null,equipment_id:null}

export default function SiteLandscape({auth,site,onBack,onUpdated,perspective,backLabel}:Props) {
  const client=useMemo(()=>createClient(auth),[auth])
  const [state,setState]=useState<SiteStructure|null>(null)
  const [viewOverride, setViewOverride] = useState<{ perspective: Perspective; view: 'map' | 'inventory' | 'evidence' | 'change' }>()
  const lens = perspectives[perspective]
  const view = viewOverride?.perspective === perspective ? viewOverride.view : lens.view
  const [mode,setMode]=useState<RecordMode>('area')
  const [area,setArea]=useState<NewArea>(emptyArea)
  const [equipment,setEquipment]=useState<NewEquipment>(emptyEquipment)
  const [deployment,setDeployment]=useState<NewDeployment>(emptyDeployment)
  const [busy,setBusy]=useState(false)
  const [error,setError]=useState('')
  const [notice,setNotice]=useState('')
  const load=useCallback(async(signal?:AbortSignal)=>{
    setBusy(true);setError('')
    try {const result=await client.structure(site.id,signal);if(!signal?.aborted)setState(result)}
    catch(e){if(!signal?.aborted)setError(errorMessage(e))}
    finally{if(!signal?.aborted)setBusy(false)}
  },[client,site.id])
  useEffect(()=>{
    const ctrl=new AbortController()
    void load(ctrl.signal)
    return ()=>ctrl.abort()
  },[load])
  const submit=async(e:React.FormEvent)=>{
    e.preventDefault();setError('');setNotice('');setBusy(true)
    try {
      if(mode==='area'){
        await client.addArea(site.id,{...area,code:area.code.toUpperCase(),parent_id:area.parent_id||null})
        setArea(emptyArea);setNotice('Area recorded. Its existence is not independently verified.')
      } else if(mode==='equipment'){
        await client.addEquipment(site.id,{...equipment,code:equipment.code.toUpperCase()})
        setEquipment(emptyEquipment);setNotice('Synthetic equipment recorded against its selected area.')
      } else {
        await client.addDeployment(site.id,{...deployment,instance_code:deployment.instance_code.toUpperCase(),
          area_id:deployment.area_id||null,equipment_id:deployment.equipment_id||null})
        setDeployment(emptyDeployment);setNotice('Synthetic technology instance recorded; reference expectations are unchanged.')
      }
      await load()
      onUpdated()
    } catch(e){setError(errorMessage(e))}
    finally{setBusy(false)}
  }
  const areaName=(id:string|null)=>state?.areas.find(a=>a.id===id)?.name||'Site-level'
  return <section className="landscape">
    <button className="ghost" onClick={onBack}>← Back to {backLabel}</button>
    <div className="landscape-title"><div><h1>{site.name}</h1><p className="subtitle"><span className="mono">{site.code}</span> · {site.primary_type.replaceAll('-',' ')} · {site.capabilities.join(', ')}</p></div><span className="synthetic">● {site.classification}</span></div>
    {error?<div role="alert" className="notice error">{error}</div>:null}
    {notice?<div role="status" className="notice success">{notice}</div>:null}
    <p className="perspective-question">{lens.question}</p>
    <nav className="architecture-tabs" aria-label="Site views">
      {([['map', 'Architecture map'], ['inventory', 'Areas & inventory'], ['evidence', 'Evidence'], ['change', 'Change planning']] as const).map(([name, label]) =>
        <button type="button" key={name} aria-current={view === name ? 'page' : undefined}
          onClick={() => setViewOverride({ perspective, view: name })}>{label}</button>)}
    </nav>
    {busy && !state ? <p role="status">Loading site records…</p> : null}
    {state && view === 'inventory' && <><div className="landscape-stats">
      <div className="card metric"><span>AREAS</span><strong>{state?.areas.length??'—'}</strong><small>Physical or functional zones</small></div>
      <div className="card metric"><span>EQUIPMENT</span><strong>{state?.equipment.length??'—'}</strong><small>Candidate/synthetic records</small></div>
      <div className="card metric"><span>TECH DEPLOYMENTS</span><strong>{state?.deployments.length??'—'}</strong><small>Recorded instances only</small></div>
    </div>
    <div className="landscape-columns">
      <section className="card landscape-panel"><div className="micro">PHYSICAL HIERARCHY</div><h3>Areas and equipment</h3>
        {!state||state.areas.length===0?<p className="muted">No areas recorded. Add a site area to start the structure.</p>:
          <div className="area-tree">{state.areas.map(a=><div className="area-node" key={a.id}>
            <div className="area-node-title"><span>▦</span><div><strong>{a.name}</strong><small className="mono">{a.code} · {a.kind}</small></div></div>
            {(state.equipment.filter(e=>e.area_id===a.id)).map(e=><div className="equipment-node" key={e.id}><span>◇</span><div><strong>{e.name}</strong><small className="mono">{e.code} · {e.kind} · {e.evidence_state}</small></div></div>)}
          </div>)}</div>}
        <div className="landscape-subheading"><strong>Recorded technology</strong><small>These are individual deployment records, not catalogue suggestions.</small></div>
        {!state||state.deployments.length===0?<p className="muted">No technology deployed instances have been recorded.</p>:
          <div className="deployment-list">{state.deployments.map(d=><div className="deployment-row" key={d.id}><span>◈</span><div><strong>{d.instance_code}</strong><small>{d.vendor} · {d.family} · {d.model}{d.version?' · '+d.version:''}</small><small>{areaName(d.area_id)} · {d.category} · {d.evidence_state}</small></div></div>)}</div>}
      </section>
      <section className="card landscape-panel landscape-editor"><div className="micro">NEW SITE RECORD</div><h3>Add an inventory record</h3>
        <p className="muted">Add only synthetic POC records in this development experience. Real deployment verification and source reconciliation are separate workflows.</p>
        <div className="editor-tabs" role="group" aria-label="Record type">
          <button className={mode==='area'?'selected':''} onClick={()=>setMode('area')}>Area</button>
          <button className={mode==='equipment'?'selected':''} onClick={()=>setMode('equipment')} disabled={!state?.areas.length}>Equipment</button>
          <button className={mode==='deployment'?'selected':''} onClick={()=>setMode('deployment')}>Technology</button>
        </div>
        <form className="landscape-form" onSubmit={e=>void submit(e)}>
          {mode==='area'?<>
            <label htmlFor="area-code">Area code</label><input id="area-code" required maxLength={40} placeholder="AREA-MALTING-01" value={area.code} onChange={e=>setArea(o=>({...o,code:e.target.value.toUpperCase()}))}/>
            <label htmlFor="area-name">Area name</label><input id="area-name" required minLength={2} placeholder="Malting production" value={area.name} onChange={e=>setArea(o=>({...o,name:e.target.value}))}/>
            <label htmlFor="area-kind">Area type</label><input id="area-kind" required minLength={2} value={area.kind} onChange={e=>setArea(o=>({...o,kind:e.target.value}))}/>
            <label htmlFor="area-parent">Parent area (optional)</label><select id="area-parent" value={area.parent_id||''} onChange={e=>setArea(o=>({...o,parent_id:e.target.value||null}))}><option value="">Top-level area</option>{state?.areas.map(a=><option key={a.id} value={a.id}>{a.name}</option>)}</select>
          </>:mode==='equipment'?<>
            <label htmlFor="equipment-area">Area</label><select id="equipment-area" required value={equipment.area_id} onChange={e=>setEquipment(o=>({...o,area_id:e.target.value}))}><option value="">Select an area</option>{state?.areas.map(a=><option key={a.id} value={a.id}>{a.name}</option>)}</select>
            <label htmlFor="equipment-code">Equipment code</label><input id="equipment-code" required placeholder="MALT-CONVEYOR-01" value={equipment.code} onChange={e=>setEquipment(o=>({...o,code:e.target.value.toUpperCase()}))}/>
            <label htmlFor="equipment-name">Equipment name</label><input id="equipment-name" required minLength={2} value={equipment.name} onChange={e=>setEquipment(o=>({...o,name:e.target.value}))}/>
            <label htmlFor="equipment-kind">Equipment type</label><input id="equipment-kind" required minLength={2} value={equipment.kind} onChange={e=>setEquipment(o=>({...o,kind:e.target.value}))}/>
          </>:<>
            <label htmlFor="deployment-code">Instance code</label><input id="deployment-code" required value={deployment.instance_code} placeholder="DEMO-PLC-01" onChange={e=>setDeployment(o=>({...o,instance_code:e.target.value.toUpperCase()}))}/>
            <label htmlFor="deployment-category">Technology category</label><input id="deployment-category" required minLength={2} placeholder="PLC" value={deployment.category} onChange={e=>setDeployment(o=>({...o,category:e.target.value}))}/>
            <label htmlFor="deployment-vendor">Vendor</label><input id="deployment-vendor" required minLength={2} placeholder="Synthetic Vendor" value={deployment.vendor} onChange={e=>setDeployment(o=>({...o,vendor:e.target.value}))}/>
            <label htmlFor="deployment-family">Product family</label><input id="deployment-family" required minLength={2} value={deployment.family} onChange={e=>setDeployment(o=>({...o,family:e.target.value}))}/>
            <label htmlFor="deployment-model">Product model</label><input id="deployment-model" required minLength={2} value={deployment.model} onChange={e=>setDeployment(o=>({...o,model:e.target.value}))}/>
            <label htmlFor="deployment-version">Version (optional)</label><input id="deployment-version" value={deployment.version} onChange={e=>setDeployment(o=>({...o,version:e.target.value}))}/>
            <label htmlFor="deployment-area">Area (optional)</label><select id="deployment-area" value={deployment.area_id||''} onChange={e=>setDeployment(o=>({...o,area_id:e.target.value||null,equipment_id:null}))}><option value="">Site-level shared service</option>{state?.areas.map(a=><option key={a.id} value={a.id}>{a.name}</option>)}</select>
            <label htmlFor="deployment-equipment">Equipment (optional)</label><select id="deployment-equipment" value={deployment.equipment_id||''} onChange={e=>setDeployment(o=>({...o,equipment_id:e.target.value||null}))}><option value="">No equipment association</option>{state?.equipment.filter(e=>!deployment.area_id||e.area_id===deployment.area_id).map(e=><option key={e.id} value={e.id}>{e.name}</option>)}</select>
          </>}
          <button type="submit" className="primary" disabled={busy}>{busy?'Saving…':mode==='area'?'Add area':mode==='equipment'?'Add equipment':'Record synthetic deployment'} →</button>
        </form>
      </section>
    </div>
    </>}
    {state && view === 'map' && <SiteGraph key={site.id+":"+perspective} auth={auth} siteID={site.id} structure={state} perspective={perspective} />}
    {state && view === 'evidence' ? <SiteEvidence auth={auth} siteID={site.id}/>:null}
    {state && view === 'change' ? <ChangePlanning auth={auth} siteID={site.id}/>:null}
  </section>
}
