import {useEffect,useMemo,useState} from 'react'
import {createClient,errorMessage} from './api'
import type {AuthContext,GraphView,ImpactPreview,NewRelation,SiteStructure} from './api'

const relationships=['DEPENDS_ON','CONNECTS_TO','HOSTS','SENDS_DATA_TO','SUPPORTS_OPERATION','LOCATED_AT']
export default function SiteGraph({auth,siteID,structure}:{auth:AuthContext;siteID:string;structure:SiteStructure}){
 const client=useMemo(()=>createClient(auth),[auth])
 const [graph,setGraph]=useState<GraphView|null>(null)
 const [root,setRoot]=useState('')
 const [direction,setDirection]=useState<'upstream'|'downstream'>('downstream')
 const [depth,setDepth]=useState(2)
 const [impact,setImpact]=useState<ImpactPreview|null>(null)
 const [from,setFrom]=useState('');const [to,setTo]=useState('')
 const [relation,setRelation]=useState('DEPENDS_ON')
 const [error,setError]=useState('');const [busy,setBusy]=useState(false)
 const [evidence,setEvidence]=useState('SYNTHETIC-POC')
 const options=[...structure.equipment.map(x=>({id:x.id,kind:'equipment',label:x.code})),...structure.deployments.map(x=>({id:x.id,kind:'deployment',label:x.instance_code}))]
 const refresh=async()=>{const g=await client.graph(siteID);setGraph(g);setImpact(null);if(!g.nodes.some(n=>n.id===root))setRoot(g.nodes[0]?.id||'')}
 useEffect(()=>{let active=true;client.graph(siteID).then(g=>{if(active){setGraph(g);setRoot(g.nodes[0]?.id||'')}}).catch(e=>{if(active)setError(errorMessage(e))});return()=>{active=false}},[client,siteID])
 const add=async(e:React.FormEvent)=>{
  e.preventDefault();setBusy(true);setError('')
  try{
   const left=options.find(x=>x.id===from),right=options.find(x=>x.id===to)
   if(!left||!right||from===to)throw new Error('Choose two different site records.')
   const payload:NewRelation={from_kind:left.kind,from_id:from,to_kind:right.kind,to_id:to,relation,evidence_ref:evidence}
   await client.addRelation(siteID,payload);await refresh()
  }catch(e){setError(errorMessage(e))}finally{setBusy(false)}
 }
 const assess=async()=>{if(!root)return;setBusy(true);setError('');try{setImpact(await client.impact(siteID,root,direction,depth))}catch(e){setError(errorMessage(e))}finally{setBusy(false)}}
 const count=graph?.nodes.length||0
 const position=(i:number)=>{const angle=(Math.PI*2*i/Math.max(count,1))-Math.PI/2;return {x:320+240*Math.cos(angle),y:200+147*Math.sin(angle)}}
 const coords=new Map(graph?.nodes.map((n,i)=>[n.id,position(i)])||[])
 return <section className="graph-panel card">
  <div className="micro">SITEATLAS · ARCHITECTURE INTELLIGENCE</div><h3>Technology relationships</h3>
  <p className="muted">Directional, typed relationships. Connectivity alone is not evidence of operational dependency. All new records remain synthetic and unverified.</p>
  {error?<div role="alert" className="notice error">{error}</div>:null}
  <div className="graph-columns">
   <div>
    <div className="graph-canvas" role="img" aria-label={`Technology graph with ${graph?.nodes.length||0} nodes and ${graph?.edges.length||0} links`}>
     {count===0?<p className="muted">Create a relationship to populate this view.</p>:<svg viewBox="0 0 640 400" aria-hidden="true">
       <defs><marker id="graph-arrow" markerWidth="9" markerHeight="9" refX="8" refY="4" orient="auto"><path d="M0 0 L8 4 L0 8" fill="none" stroke="#00665F" strokeWidth="1.5"/></marker></defs>
       {(graph?.edges||[]).map(e=>{const a=coords.get(e.from),b=coords.get(e.to);return a&&b?<g key={e.id}><line x1={a.x} y1={a.y} x2={b.x} y2={b.y} stroke="#00665F" strokeWidth="2" strokeDasharray={e.verification==='verified'?'0':'6 5'} markerEnd="url(#graph-arrow)"/><title>{e.relation} — {e.verification}</title></g>:null})}
       {graph?.nodes.map((n,i)=>{const p=position(i),selected=n.id===root;return <g key={n.id}><circle cx={p.x} cy={p.y} r={selected?27:23} fill={n.entity_kind==='equipment'?'#D9E9E6':'#FFF0D2'} stroke={selected?'#00665F':'#8DA9A3'} strokeWidth={selected?3:1.5}/><text x={p.x} y={p.y+4} textAnchor="middle" fontSize="11" fill="#14232B">{n.entity_kind==='equipment'?'EQ':'IT'}</text><text x={p.x} y={p.y+42} textAnchor="middle" fontSize="11" fill="#14232B">{n.label.slice(0,23)}</text></g>})}
     </svg>}
    </div>
    <p className="muted">Dashed link: unverified/synthetic · Solid link: verified. Visual layout is schematic, not plant network topology.</p>
    <div className="graph-controls"><label>Root node<select aria-label="Root graph node" value={root} onChange={e=>setRoot(e.target.value)}>{graph?.nodes.map(n=><option value={n.id} key={n.id}>{n.label}</option>)}</select></label><label>Traversal<select aria-label="Traversal direction" value={direction} onChange={e=>setDirection(e.target.value as 'upstream'|'downstream')}><option value="downstream">Downstream affected</option><option value="upstream">Upstream dependencies</option></select></label><label>Depth<select aria-label="Impact depth" value={depth} onChange={e=>setDepth(Number(e.target.value))}>{[1,2,3,4].map(x=><option key={x}>{x}</option>)}</select></label><button className="primary" disabled={busy||!root} onClick={()=>void assess()}>Explore impact</button></div>
    {impact?<div className="graph-results"><h4>Dependency preview — {impact.affected.length} related records</h4>{impact.incomplete?<p className="notice error">Assessment incomplete: unverified relationships or graph limits. This is not change approval.</p>:null}{impact.affected.length?impact.affected.map(a=><p key={a.node_id}><strong>{a.label}</strong> · depth {a.depth} · confidence {a.confidence}</p>):<p className="muted">No directed dependencies found in the selected traversal.</p>}</div>:null}
   </div>
   <form className="graph-editor" onSubmit={e=>void add(e)}><h4>Add a typed relationship</h4><label>Source record<select required value={from} onChange={e=>setFrom(e.target.value)}><option value="">Select source</option>{options.map(o=><option key={o.id} value={o.id}>{o.kind}: {o.label}</option>)}</select></label><label>Relationship<select value={relation} onChange={e=>setRelation(e.target.value)}>{relationships.map(x=><option key={x}>{x}</option>)}</select></label><label>Target record<select required value={to} onChange={e=>setTo(e.target.value)}><option value="">Select target</option>{options.map(o=><option key={o.id} value={o.id}>{o.kind}: {o.label}</option>)}</select></label><label>Source / evidence reference<input maxLength={500} value={evidence} onChange={e=>setEvidence(e.target.value)}/></label><button className="primary" disabled={busy||options.length<2} type="submit">Add synthetic link</button><p className="muted">Only registered equipment and deployments can be linked in this first slice. Steward verification follows in phase 11.</p></form>
  </div>
 </section>
}
