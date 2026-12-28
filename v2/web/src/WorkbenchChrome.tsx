import {useEffect,useRef,useState} from 'react'

export type WorkspaceView = 'estate'|'overview'|'sites'|'types'|'execution'|'explorer'|'designer'
export const workspaceLinks: readonly { id:WorkspaceView; label:string; group:string; detail:string; icon:string }[]=[
 {id:'overview',label:'Overview',group:'SiteAtlas',detail:'Estate indicators and workspaces',icon:'▦'},
 {id:'estate',label:'Organisation estate',group:'SiteAtlas',detail:'Industries, organisations, sites and hierarchy',icon:'◇'},
 {id:'sites',label:'Sites & capabilities',group:'SiteAtlas',detail:'Inventory, architecture map and impact analysis',icon:'⌂'},
 {id:'types',label:'Industry templates',group:'SiteAtlas',detail:'Archetypes and reusable industrial definitions',icon:'▤'},
 {id:'explorer',label:'Data explorer',group:'Canonical workspace',detail:'Reference sources, import validation and steward reviews',icon:'▥'},
 {id:'designer',label:'Relationship designer',group:'Canonical workspace',detail:'Type definitions and candidate interface records',icon:'⇢'},
 {id:'execution',label:'Execution',group:'Execution',detail:'Operational exceptions and verified resolution',icon:'⇄'}
]

/** Workspace navigation only: no hidden full-text enterprise search or external call. */
export default function WorkbenchCommand({current,onNavigate,canDesign=true}:{current:WorkspaceView;onNavigate:(view:WorkspaceView)=>void;canDesign?:boolean}){
 const dialog=useRef<HTMLDialogElement>(null), input=useRef<HTMLInputElement>(null), trigger=useRef<HTMLButtonElement>(null)
 const [query,setQuery]=useState(''),[index,setIndex]=useState(0)
 const filtered=workspaceLinks.filter(item=>(canDesign||!['explorer','designer'].includes(item.id))&&[item.label,item.group,item.detail].some(x=>x.toLowerCase().includes(query.trim().toLowerCase())))
 const open=()=>{setQuery('');setIndex(0);if(dialog.current&&!dialog.current.open){dialog.current.showModal();input.current?.focus()}}
 const close=()=>{dialog.current?.close();trigger.current?.focus()}
 const choose=(id:WorkspaceView)=>{close();onNavigate(id)}
 useEffect(()=>{
  const handle=(e:KeyboardEvent)=>{if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='k'){e.preventDefault();if(dialog.current?.open)close();else open()}}
  window.addEventListener('keydown',handle)
  return()=>window.removeEventListener('keydown',handle)
 },[])
 function Keyboard(e:React.KeyboardEvent){
  if(e.key==='ArrowDown'){e.preventDefault();setIndex(i=>Math.min(i+1,Math.max(0,filtered.length-1)))}
  if(e.key==='ArrowUp'){e.preventDefault();setIndex(i=>Math.max(0,i-1))}
  if(e.key==='Enter'&&filtered[index]){e.preventDefault();choose(filtered[index].id)}
 }
 return <>
  <button ref={trigger} type="button" className="workbench-command-trigger" onClick={open} aria-label="Go to workspace (Control K)"><span aria-hidden="true">⌕</span><span>Go to workspace</span><kbd>Ctrl K</kbd></button>
  <dialog ref={dialog} className="workbench-command-dialog" aria-labelledby="command-title" onCancel={e=>{e.preventDefault();close()}} onClick={e=>{if(e.target===e.currentTarget)close()}}>
   <div className="workbench-command-content">
    <div className="workbench-command-header"><h2 id="command-title">Go to workspace</h2><button type="button" className="ghost" onClick={close} aria-label="Close workspace navigation">Esc</button></div>
    <label htmlFor="workspace-command-search">Search workspaces</label><input ref={input} id="workspace-command-search" type="search" placeholder="e.g. sources, architecture, relationships" value={query} onChange={e=>{setQuery(e.target.value);setIndex(0)}} onKeyDown={Keyboard}/>
    <div className="workbench-command-results" role="group" aria-label="Available workspaces">
     {filtered.map((item,i)=><button type="button" key={item.id} className={i===index?'active-command':''} onMouseEnter={()=>setIndex(i)} onFocus={()=>setIndex(i)} onClick={()=>choose(item.id)}><span aria-hidden="true" className="workbench-command-icon">{item.icon}</span><span><strong>{item.label}</strong><small>{item.group} · {item.detail}</small></span>{item.id===current&&<span className="workbench-current">Current</span>}</button>)}
     {!filtered.length&&<p role="status">No workspace matches your search.</p>}
    </div>
    <div className="workbench-command-footer"><span>↑ ↓ Navigate</span><span>Enter Open</span><span>Esc Close</span></div>
   </div>
  </dialog>
 </>
}
