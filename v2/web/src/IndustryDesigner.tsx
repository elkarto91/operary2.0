import {useCallback,useEffect,useMemo,useState} from 'react'
import {createClient,errorMessage} from './api'
import type {AuthContext,IndustryRecord} from './api'
export default function IndustryDesigner({auth}:{auth:AuthContext}){
 const api=useMemo(()=>createClient(auth),[auth])
 const [templates,setTemplates]=useState<IndustryRecord[]>([])
 const [code,setCode]=useState(''),[name,setName]=useState('')
 const [selected,setSelected]=useState(''),[typeCode,setTypeCode]=useState(''),[typeName,setTypeName]=useState('')
 const [areas,setAreas]=useState(''),[technologies,setTechnologies]=useState('')
 const [busy,setBusy]=useState(false),[error,setError]=useState(''),[notice,setNotice]=useState('')
 const reload=useCallback(()=>api.industryTemplates().then(setTemplates),[api])
 useEffect(()=>{let active=true;api.industryTemplates().then(data=>{if(active)setTemplates(data)}).catch(e=>{if(active)setError(errorMessage(e))});return()=>{active=false}},[api])
 const create=async(e:React.FormEvent)=>{e.preventDefault();setBusy(true);setError('');try{const r=await api.createIndustry({code,name});setSelected(r.id);setCode('');setName('');setNotice('Draft industry created, not published.');await reload()}catch(e){setError(errorMessage(e))}finally{setBusy(false)}}
 const add=async(e:React.FormEvent)=>{e.preventDefault();setBusy(true);setError('');try{await api.addCustomSiteType(selected,{code:typeCode,name:typeName,expected_areas:areas.split(',').map(x=>x.trim()).filter(Boolean),expected_technologies:technologies.split(',').map(x=>x.trim()).filter(Boolean)});setTypeCode('');setTypeName('');setAreas('');setTechnologies('');setNotice('Draft archetype recorded. No installed technology created.')}catch(e){setError(errorMessage(e))}finally{setBusy(false)}}
 const publish=async()=>{setBusy(true);setError('');try{await api.publishIndustry(selected);setNotice('Template published. Published definitions are immutable; future changes require versioned evolution.');await reload()}catch(e){setError(errorMessage(e))}finally{setBusy(false)}}
 return <section className="card intelligence-panel"><div className="micro">SITEATLAS · PHASE 13</div><h3>Industry template designer</h3><p className="muted">Configure industry-neutral archetypes in a draft before publishing. No installed technology is inferred from this reference catalogue.</p>
 {error?<div role="alert" className="notice error">{error}</div>:null}{notice?<div role="status" className="notice success">{notice}</div>:null}
 <div className="intelligence-grid"><form className="intelligence-form" onSubmit={e=>void create(e)}><h4>Create an industry draft</h4><label>Industry code<input required value={code} onChange={e=>setCode(e.target.value.toLowerCase())} placeholder="discrete-manufacturing"/></label><label>Industry name<input required minLength={2} value={name} onChange={e=>setName(e.target.value)} placeholder="Discrete Manufacturing"/></label><button className="primary" type="submit" disabled={busy}>Create draft industry</button><h4>Industry catalogue</h4>{templates.map(x=><div className="intelligence-row" key={x.id}><strong>{x.name}</strong><span>{x.status} · v{x.version}</span><button type="button" onClick={()=>setSelected(x.id)}>Select</button></div>)}</form>
 <div><form className="intelligence-form" onSubmit={e=>void add(e)}><h4>Define a site archetype</h4><label>Selected industry<select required value={selected} onChange={e=>setSelected(e.target.value)}><option value="">Choose draft industry</option>{templates.map(x=><option key={x.id} value={x.id}>{x.name} · {x.status}</option>)}</select></label>
 <label>Archetype code<input required value={typeCode} onChange={e=>setTypeCode(e.target.value.toLowerCase())} placeholder="assembly-site"/></label>
 <label>Archetype name<input required minLength={2} value={typeName} onChange={e=>setTypeName(e.target.value)} placeholder="Assembly Site"/></label>
 <label>Expected areas (comma separated)<input value={areas} onChange={e=>setAreas(e.target.value)} placeholder="Assembly line, Utilities"/></label>
 <label>Expected technologies (comma separated)<input value={technologies} onChange={e=>setTechnologies(e.target.value)} placeholder="MES, PLC, Historian"/></label>
 <button className="primary" type="submit" disabled={!selected||busy}>Add draft archetype</button></form>
 <button className="ghost" disabled={!selected||busy||templates.find(x=>x.id===selected)?.status!=='draft'} onClick={()=>void publish()}>Publish selected draft</button><p className="muted">Publishing requires at least one site archetype and tenant-admin authority.</p></div></div></section>
}
