import { useMemo,useState } from 'react'
import type { ClassifiedSite, IndustryCatalog } from './api'
import type { WorkspaceView } from './WorkbenchChrome'

const actions: {view:WorkspaceView;number:string;title:string;description:string;tag:string;icon:string}[]=[
 {view:'explorer',number:'01',title:'Establish evidence',description:'Inspect reference source lineage, validate bundles and record stewardship receipts.',tag:'REFERENCE & EVIDENCE',icon:'▥'},
 {view:'designer',number:'02',title:'Compose architecture',description:'Configure semantic types and capture candidate interface contracts, not installed claims.',tag:'DESIGN · CANDIDATE',icon:'⇢'},
 {view:'sites',number:'03',title:'Inspect recorded systems',description:'Navigate site topology and assess directed dependencies within explicit scope.',tag:'ESTATE & GRAPH',icon:'⌂'},
 {view:'execution',number:'04',title:'Respond and verify',description:'Review exceptions, work items and evidence before authorized resolution.',tag:'EXECUTION · POC',icon:'⇄'}
]
export default function WorkspaceOverview({sites,catalog,onNavigate,onOpenSite,canDesign=true}:{sites:ClassifiedSite[];catalog:IndustryCatalog;onNavigate:(view:WorkspaceView)=>void;onOpenSite:(id:string)=>void;canDesign?:boolean}){
 const [query,setQuery]=useState('')
 const deployments=sites.reduce((n,s)=>n+s.recorded_deployments,0)
 const counts=useMemo(()=>{
  const m=new Map<string,number>()
  sites.forEach(s=>m.set(s.primary_type,(m.get(s.primary_type)||0)+1))
  return [...m.entries()].sort((a,b)=>b[1]-a[1]||a[0].localeCompare(b[0]))
 },[sites])
 const filtered=sites.filter(s=>[s.name,s.code,s.primary_type].some(x=>x.toLowerCase().includes(query.toLowerCase().trim())))
 return <div className="workbench-overview">
  <section className="wb-hero card"><div><div className="micro">SITEATLAS · OPERATING PICTURE</div><h2>Make the estate understandable.</h2><p>From source evidence to proposed design, recorded architecture and operational decisions. Work with the evidence you actually have.</p></div><div className="wb-hero-state"><span className="wb-chip">DEVELOPMENT WORKSPACE</span><small>Reference and synthetic records remain distinct from verified installations.</small><button className="primary" onClick={()=>onNavigate('estate')}>Open organisation estate →</button></div></section>
  <div className="wb-metrics" aria-label="Available classified record counts">
   {[
     {name:'Classified sites',value:sites.length,detail:'Current site records returned'},
     {name:'Recorded deployments',value:deployments,detail:'Instance records, not verified population'},
     {name:'Site archetypes',value:catalog.site_types.length,detail:'Published reference definitions'},
     {name:'Capabilities',value:catalog.capabilities.length,detail:'Published catalogue'}
   ].map(x=><article className="card wb-metric" key={x.name}><span>{x.name}</span><strong>{x.value.toLocaleString()}</strong><small>{x.detail}</small></article>)}
  </div>
  <section className="wb-workspace-section"><header><div><div className="micro">WORKSPACES</div><h2>Choose your next action</h2></div><span className="wb-neutral">Different authority at every step</span></header>
   <div className="wb-workspace-grid">{actions.filter(a=>canDesign||!['explorer','designer'].includes(a.view)).map(a=><button type="button" className="card wb-action" key={a.view} onClick={()=>onNavigate(a.view)}><span className="wb-action-top"><span className="wb-action-icon">{a.icon}</span><span>{a.number}</span></span><small>{a.tag}</small><strong>{a.title}</strong><p>{a.description}</p><span className="wb-action-go">Open workspace →</span></button>)}</div>
  </section>
  <div className="wb-estate-overview-grid">
   <section className="card wb-site-register"><header><div><h2>Site register</h2><p>Choose a site to open its architecture and inventory.</p></div><button className="ghost" onClick={()=>onNavigate('sites')}>All sites →</button></header><label className="wb-search">Find a site<input type="search" placeholder="Name, code, archetype" value={query} onChange={e=>setQuery(e.target.value)}/></label><div className="table-panel"><table aria-label="Classified sites"><thead><tr><th>Site</th><th>Archetype</th><th>Deployments</th><th>Classification</th></tr></thead><tbody>{filtered.map(s=><tr key={s.id}><td><button className="site-link" type="button" onClick={()=>onOpenSite(s.id)}><strong>{s.name}</strong><small>{s.code}</small></button></td><td>{s.primary_type.replaceAll('-',' ')}</td><td className="wb-numeric">{s.recorded_deployments}</td><td><span className="synthetic">{s.classification}</span></td></tr>)}</tbody></table>{!filtered.length&&<p className="wb-empty">No site records match this search.</p>}</div></section>
   <section className="card wb-distribution"><h2>Archetype distribution</h2><p>Based on the returned site register.</p>{counts.length?counts.map(([type,count])=><div className="wb-bar-row" key={type}><div><span>{type.replaceAll('-',' ')}</span><strong>{count}</strong></div><div className="wb-bar-track"><span style={{width:`${100*count/Math.max(1,sites.length)}%`}}/></div></div>):<p>No classified sites yet.</p>}<div className="wb-boundary"><strong>Evidence boundary</strong><p>Catalogue definitions, imported references, candidates and stored deployment records are different categories. No inferred assurance score is shown.</p></div></section>
  </div>
 </div>
}
