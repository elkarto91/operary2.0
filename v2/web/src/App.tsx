import { perspectives, type Perspective } from './architecture-views'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { ApiError, createClient, errorMessage, validateSite, validateTenant } from './api'
import SiteLandscape from './SiteLandscape'
import EstateWorkspace from './EstateWorkspace'
import IndustryDesigner from './IndustryDesigner'
import ExecutionWorkspace from './ExecutionWorkspace'
import DemoWorkspace from './DemoWorkspace'
import CanonicalExplorer from './CanonicalExplorer'
import RelationshipDesigner from './RelationshipDesigner'
import ReferenceImportPreview from './ReferenceImportPreview'
import type { AuthContext, ClassifiedSite, CreateSite, IndustryCatalog } from './api'

type Tab = 'estate' | 'overview' | 'sites' | 'types' | 'execution' | 'explorer' | 'designer'
const tabCopy: Record<Tab, {crumb: string; title: string; subtitle: string}> = {
  estate: {crumb: 'Estate', title: 'Organisation estate', subtitle: 'Define your industries and organise sites in a hierarchy that fits your organisation.'},
  overview: {crumb: 'Overview', title: 'Your industrial estate', subtitle: 'A single perspective on sites, capabilities and the technologies that support them.'},
  sites: {crumb: 'Sites', title: 'Sites & operations', subtitle: 'Browse site capabilities, inventory, relationships and evidence.'},
  types: {crumb: 'Industry templates', title: 'Industry template', subtitle: 'Configure industrial context before collecting site-level technology evidence.'},
  execution: {crumb: 'Event intake', title: 'Operational exceptions', subtitle: 'Synthetic exceptions and case correlation without live plant connectivity.'},
  explorer: {crumb: 'Data explorer', title: 'Canonical data explorer', subtitle: 'Inspect source records, reference imports and steward decisions. Tenant administrator access only.'},
  designer: {crumb: 'Relationship designer', title: 'Relationship designer', subtitle: 'Define semantic types and document candidate interfaces without asserting installed relationships. Tenant administrator access only.'}
}
function App({ initialAuth = null }: { initialAuth?: AuthContext | null } = {}) {
  const [demoOpen, setDemoOpen] = useState(false)
  const [tenant, setTenant] = useState('')
  const [token, setToken] = useState('')
  const [auth, setAuth] = useState<AuthContext | null>(initialAuth)
  const [catalog, setCatalog] = useState<IndustryCatalog | null>(null)
  const [sites, setSites] = useState<ClassifiedSite[]>([])
  const [perspective, setPerspective] = useState<Perspective>('enterprise')
  const [returnToEstate, setReturnToEstate] = useState(false)
  const [tab, setTab] = useState<Tab>('estate')
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [showCreate, setShowCreate] = useState(false)
  const [search, setSearch] = useState('')
  const [selectedSite, setSelectedSite] = useState<ClassifiedSite|null>(null)
  const [siteCode, setSiteCode] = useState('')
  const [siteName, setSiteName] = useState('')
  const [siteType, setSiteType] = useState('')
  const [capabilities, setCapabilities] = useState<string[]>([])

  const client = useMemo(() => auth ? createClient(auth) : null, [auth])
  const load = useCallback(async (signal?: AbortSignal) => {
    if (!client) return
    setBusy(true)
    setError('')
    try {
      const [c,s] = await Promise.allSettled([client.catalog(signal), client.sites(signal)])
      if (signal?.aborted) return
      if (c.status === 'fulfilled') setCatalog(c.value)
      else if (c.reason instanceof ApiError && c.reason.status === 404) setCatalog(null)
      else throw c.reason
      if (s.status === 'fulfilled') setSites(s.value)
      else throw s.reason
    } catch(e) {
      if (!signal?.aborted) setError(errorMessage(e))
    } finally {
      if (!signal?.aborted) setBusy(false)
    }
  }, [client])

  useEffect(() => {
    if (!client) return
    const controller = new AbortController()
    void load(controller.signal)
    return () => controller.abort()
  }, [client,load])

  const connect = (event: React.FormEvent) => {
    event.preventDefault()
    setError(''); setMessage('')
    if (!validateTenant(tenant.trim())) {setError('Enter a valid tenant UUID.'); return}
    if (!token.trim()) {setError('Enter a signed access token.'); return}
    // Development-only credential entry: memory only, never storage or URL.
    setAuth({tenant:tenant.trim(),token:token.trim()})
    setToken('')
  }
  const disconnect = () => {
    setAuth(null);setCatalog(null);setSites([]);setError('');setMessage('')
    setSiteName('');setSiteCode('');setSiteType('');setCapabilities([]);setShowCreate(false);setSelectedSite(null);setTab('estate')
  }
  const bootstrap = async () => {
    if (!client) return
    setBusy(true);setError('');setMessage('')
    try {
      const c = await client.bootstrap()
      setCatalog(c)
      setMessage('FMCG industry template enabled. Site types are reference expectations, not verified installations.')
      setTab('types')
    } catch(e) {setError(errorMessage(e))}
    finally {setBusy(false)}
  }
  const createSite = async (event: React.FormEvent) => {
    event.preventDefault()
    if (!client) return
    const input:CreateSite = {code:siteCode.trim(),name:siteName.trim(),primary_type_code:siteType,capabilities}
    const validation = validateSite(input)
    if (validation) {setError(validation);return}
    setBusy(true);setError('');setMessage('')
    try {
      await client.createSite(input)
      const fresh = await client.sites()
      setSites(fresh)
      setShowCreate(false);setSiteCode('');setSiteName('');setSiteType('');setCapabilities([])
      setTab('sites')
      setMessage('Synthetic site created with candidate capabilities. No technology deployments have been inferred.')
    } catch(e) {setError(errorMessage(e))}
    finally {setBusy(false)}
  }
  const filtered = sites.filter(s => [s.name,s.code,s.primary_type,...s.capabilities].some(v=>v.toLowerCase().includes(search.trim().toLowerCase())))
  const techCategories = new Set(catalog?.site_types.flatMap(s=>s.expected_technologies) ?? [])

  if (demoOpen) return <DemoWorkspace onExit={() => setDemoOpen(false)} />

  return <div className="shell">
    <aside className="sidebar">
      <a className="brand" href="/" aria-label="Operary home"><img src="/brand/operary-lockup-dark.svg" width="178" height="52" alt="Operary" /></a>
      <div className="section-caption">PRODUCTS</div>
      <nav aria-label="Main navigation">
        <button className="nav-item selected" onClick={()=>setTab('estate')}><span>◈</span> SiteAtlas <small>ACTIVE</small></button>
        <button className={`nav-item ${tab==='execution'?'selected':''}`} onClick={()=>setTab('execution')}><span>⇄</span> Execution <small>POC</small></button>
      </nav>
      <div className="section-caption lower">SITEATLAS</div>
      <nav aria-label="SiteAtlas views">
        <button className={`nav-item ${tab==='estate'?'sub-selected':''}`} onClick={()=>setTab('estate')}><span>◇</span> Estate</button>
        <button className={`nav-item ${tab==='overview'?'sub-selected':''}`} onClick={()=>setTab('overview')}><span>▦</span> Overview</button>
        <button className={`nav-item ${tab==='sites'?'sub-selected':''}`} onClick={()=>{setSelectedSite(null);setTab('sites')}}><span>⌂</span> Sites & capabilities</button>
        <button className={`nav-item ${tab==='types'?'sub-selected':''}`} onClick={()=>setTab('types')}><span>▤</span> Industry templates</button>
      </nav>
      <div className="section-caption lower">CANONICAL WORKSPACE</div>
      <nav aria-label="Canonical data views">
        <button className={`nav-item ${tab==='explorer'?'sub-selected':''}`} aria-current={tab==='explorer'?'page':undefined} onClick={()=>{setShowCreate(false);setTab('explorer')}}><span>▥</span> Data explorer</button>
        <button className={`nav-item ${tab==='designer'?'sub-selected':''}`} aria-current={tab==='designer'?'page':undefined} onClick={()=>{setShowCreate(false);setTab('designer')}}><span>⇢</span> Relationship designer</button>
      </nav>
      <div className="sidebar-bottom"><span className="status-dot" /> V2 DEVELOPMENT BUILD <p>Read-only OT boundary · Synthetic data</p></div>
    </aside>
    <div className="workspace">
      <header className="topbar"><div className="breadcrumb">WORKSPACE <span>/</span> {tab==='execution'?'EXECUTION':'SITEATLAS'} <span>/</span> <b>{tabCopy[tab].crumb}</b></div><div className="session-status">{auth?'TENANT CONNECTED':'NOT CONNECTED'} <span className={auth?'live-dot':'idle-dot'} /></div></header>
      <main className="main">

        {!(tab === 'sites' && selectedSite) && <div className="heading-row"><div><h1>{tabCopy[tab].title}</h1><p className="subtitle">{tabCopy[tab].subtitle}</p></div>{catalog&&auth&&['estate','overview','sites'].includes(tab)&&!selectedSite?<button className="primary" onClick={()=>{setSelectedSite(null);setShowCreate(true);setTab('sites')}}>＋ Add a site</button>:null}</div>}

        {!auth?<><section className="demo-entry card" aria-labelledby="demo-entry-title">
          <div>
            <h2 id="demo-entry-title">Explore Operary with synthetic data</h2>
            <p>Walk through a fictional packaging-line exception. No tenant or token needed.</p>
          </div>
          <button className="primary" onClick={() => setDemoOpen(true)}>Try the demo <span aria-hidden="true">→</span></button>
        </section><section className="connection card"><div className="connection-icon">⌘</div><div><div className="micro">SECURE CONNECTION REQUIRED</div><h2>Connect your development session</h2><p>The API requires a verified bearer token and tenant membership. This temporary developer interface keeps credentials in memory only, never in URLs or local storage. Use a synthetic development identity only.</p></div><form onSubmit={connect} className="connect-form"><label htmlFor="tenant">Tenant UUID</label><input id="tenant" required value={tenant} onChange={e=>setTenant(e.target.value)} placeholder="00000000-0000-4000-8000-000000000001" autoComplete="off"/><label htmlFor="token">Signed access token</label><input id="token" type="password" required value={token} onChange={e=>setToken(e.target.value)} placeholder="Bearer token (without prefix)" autoComplete="off"/><button className="primary" type="submit">Connect to API <span>→</span></button><details className="credential-help">
          <summary>Get test credentials</summary>
          <p>Run the local Docker launcher to open a signed demo session. Run it again whenever the 24-hour session expires.</p>
          <a href="https://github.com/elkarto91/operary2.0/tree/main/v2/demo">Open local credential setup ↗</a>
        </details><p className="form-footnote">For production, replace manual token entry with approved OIDC login.</p></form></section></>:<>
          <div className="toolbar architecture-toolbar">
            {['estate','overview','sites','types'].includes(tab) ? <label>Architecture perspective<select value={perspective}
              onChange={event => setPerspective(event.target.value as Perspective)}>
              {(Object.keys(perspectives) as Perspective[]).map(key =>
                <option key={key} value={key}>{perspectives[key].title}</option>)}
            </select></label> : <span /> }
            <div><span className="status-pill"><span className="status-dot"/> API SESSION ACTIVE</span><button className="ghost" onClick={disconnect}>Disconnect</button></div>
          </div>
          {error?<div role="alert" className="notice error"><strong>Action required</strong> {error}<button aria-label="Dismiss error" onClick={()=>setError('')}>×</button></div>:null}
          {message?<div role="status" className="notice success">{message}<button aria-label="Dismiss message" onClick={()=>setMessage('')}>×</button></div>:null}
          {tab==='estate'?<EstateWorkspace auth={auth} perspective={perspective} siteDetails={sites} onOpenSite={id=>{
            const site = sites.find(candidate=>candidate.id===id)
            if (!site) return
            setSelectedSite(site)
            setReturnToEstate(true)
            setTab('sites')
          }}/>:tab==='execution'?<ExecutionWorkspace auth={auth}/>:tab==='explorer'?<><ReferenceImportPreview key={'preflight-'+auth.tenant}/><CanonicalExplorer key={auth.tenant} auth={auth}/></>:tab==='designer'?<RelationshipDesigner key={auth.tenant} auth={auth}/>:!catalog?<section className="empty-setup card"><div className="micro">SETUP · STEP 01</div><h2>Start with an industry template.</h2><p>The platform is industry-independent. FMCG is the first predefined template, offering a reference catalogue of site archetypes and operational capabilities. Enabling it does not create equipment or assert actual deployments.</p><button className="primary" disabled={busy} onClick={()=>void bootstrap()}>{busy?'Enabling…':'Enable FMCG template'} <span>→</span></button><p className="form-footnote">Requires tenant administrator privileges.</p></section>:<>
            {selectedSite&&tab==='sites'&&auth?<SiteLandscape key={selectedSite.id} auth={auth} site={selectedSite} perspective={perspective} backLabel={returnToEstate ? "Estate" : "sites"} onBack={()=>{setSelectedSite(null); if (returnToEstate) setTab("estate")}} onUpdated={()=>{if(client)void client.sites().then(setSites).catch(()=>{})}}/>:tab==='overview'?<>
              <div className="metrics">
                <div className="metric card"><span>REGISTERED SITES</span><strong>{sites.length.toString().padStart(2,'0')}</strong><small>Physical site profiles</small></div>
                <div className="metric card"><span>SITE ARCHETYPES</span><strong>{catalog.site_types.length.toString().padStart(2,'0')}</strong><small>Reusable FMCG definitions</small></div>
                <div className="metric card"><span>OPERATIONS</span><strong>{catalog.capabilities.length.toString().padStart(2,'0')}</strong><small>Supported capabilities</small></div>
                <div className="metric card"><span>TECH CATEGORIES</span><strong>{techCategories.size.toString().padStart(2,'0')}</strong><small>Reference expectations only</small></div>
              </div>
              <div className="content-grid"><section className="card panel"><div className="panel-header"><div><div className="micro">ESTATE OVERVIEW</div><h2>Sites in your estate</h2></div><button className="text-button" onClick={()=>setTab('sites')}>View all →</button></div>{sites.length===0?<Empty message="No sites registered yet." detail="Create a synthetic site to explore its operational classification."/>:<div className="site-list">{sites.slice(0,5).map(s=><SiteRow key={s.id} site={s} onSelect={()=>{setSelectedSite(s);setReturnToEstate(false);setTab("sites")}}/>)}</div>}</section>
              <section className="card panel accent-panel"><div className="micro">REFERENCE INTELLIGENCE</div><h2>Built for many industrial worlds.</h2><p>Start with FMCG. Classify a site as malting, distilling, packaging, warehousing—or combine capabilities in one physical facility.</p><div className="info-divider"/><p className="important"><span>◎</span> A site-type recommendation is not proof that an asset is installed.</p><button className="text-button" onClick={()=>setTab('types')}>Explore site archetypes →</button></section></div>
            </>:tab==='types'?<><div className="catalog-intro card"><div><div className="micro">INDUSTRY PACK / 01</div><h2>Fast Moving Consumer Goods</h2><p>Published template · Version {catalog.version} · {catalog.site_types.length} archetypes · {catalog.capabilities.length} capabilities</p></div><span className="published">● PUBLISHED</span></div><div className="section-title"><h2>Site archetypes</h2><span>Expected technologies are suggestions, not confirmed deployments.</span></div><div className="type-grid">{catalog.site_types.map((t,index)=><article className="type-card card" key={t.id}><div className="type-icon">{['◫','◈','⌂','▥','◉','⊙'][index%6]}</div><div className="type-head"><h3>{t.name}</h3><span>v{t.version}</span></div><div className="type-code">{t.code}</div><div className="type-tags">{t.expected_technologies.map(x=><span key={x}>{x.replaceAll('-',' ')}</span>)}</div><div className="type-footer">REFERENCE ONLY <span>↗</span></div></article>)}</div>{auth?<IndustryDesigner auth={auth}/>:null}</>:<>
              <div className="site-tools"><label className="search-field"><span>⌕</span><input aria-label="Search sites" placeholder="Search sites, types or capabilities…" value={search} onChange={e=>setSearch(e.target.value)}/></label><span>{filtered.length} SITES</span></div>
              <section className="card table-panel"><table><thead><tr><th>SITE</th><th>PRIMARY TYPE</th><th>CAPABILITIES</th><th>RECORDED ASSETS</th><th>CLASSIFICATION</th></tr></thead><tbody>{filtered.map(s=><tr key={s.id}><td><button className="site-link" onClick={()=>{setSelectedSite(s);setReturnToEstate(false)}}><strong>{s.name}</strong><small>{s.code}</small></button></td><td>{s.primary_type.replaceAll('-',' ')}</td><td><div className="compact-tags">{s.capabilities.map(c=><span key={c}>{c.replaceAll('-',' ')}</span>)}</div></td><td>{s.recorded_deployments}</td><td><span className="synthetic">● {s.classification}</span></td></tr>)}</tbody></table>{filtered.length===0?<Empty message="No matching sites" detail={sites.length?'Adjust your search terms.':'Add a synthetic site to begin.'}/>:null}</section>
            </>}
          </>}
        </>}
        {auth&&catalog&&showCreate?<div className="overlay" role="presentation" onMouseDown={e=>{if(e.target===e.currentTarget)setShowCreate(false)}}><section className="dialog" role="dialog" aria-modal="true" aria-labelledby="create-title"><div className="dialog-header"><div><div className="micro">SITEATLAS · NEW SITE</div><h2 id="create-title">Configure a physical site</h2></div><button className="close" aria-label="Close site form" onClick={()=>setShowCreate(false)}>×</button></div><form onSubmit={e=>void createSite(e)}><label htmlFor="site-name">Site name</label><input id="site-name" required minLength={2} maxLength={160} placeholder="e.g. Riverside Packaging DEMO" value={siteName} onChange={e=>setSiteName(e.target.value)}/><label htmlFor="site-code">Site code</label><input id="site-code" required placeholder="DEMO-RIVERSIDE-01" value={siteCode} onChange={e=>setSiteCode(e.target.value.toUpperCase())}/><label htmlFor="site-type">Primary archetype</label><select id="site-type" required value={siteType} onChange={e=>setSiteType(e.target.value)}><option value="">Choose a site type</option>{catalog.site_types.map(t=><option key={t.id} value={t.code}>{t.name}</option>)}</select><fieldset><legend>Operational capabilities <span>(select multiple)</span></legend><div className="checks">{catalog.capabilities.map(c=><label key={c.id} className="check"><input type="checkbox" checked={capabilities.includes(c.code)} onChange={e=>setCapabilities(old=>e.target.checked?[...old,c.code]:old.filter(x=>x!==c.code))}/>{c.name}</label>)}</div></fieldset><p className="form-footnote">New sites are classified SYNTHETIC with unverified capabilities. This form never creates installed assets.</p><div className="dialog-actions"><button className="ghost" type="button" onClick={()=>setShowCreate(false)}>Cancel</button><button className="primary" disabled={busy} type="submit">{busy?'Creating…':'Create synthetic site'} →</button></div></form></section></div>:null}
      </main>
      <footer className="footer">OPERARY 2.0 · SITEATLAS DEV PREVIEW <span>FROM SIGNAL TO VERIFIED RESOLUTION · FMCG REFERENCE PACK</span></footer>
    </div>
  </div>
}

function Empty({message,detail}:{message:string;detail:string}){
  return <div className="empty"><div>▧</div><strong>{message}</strong><p>{detail}</p></div>
}
function SiteRow({site,onSelect}:{site:ClassifiedSite;onSelect:()=>void}){
  return <button type="button" className="site-row site-row-button" onClick={onSelect}><div className="site-tile">⌂</div><div><strong>{site.name}</strong><small>{site.code} · {site.primary_type.replaceAll('-',' ')}</small></div><div className="site-row-right"><span>{site.capabilities.length} capabilities</span><small>{site.recorded_deployments} deployments recorded</small></div></button>
}
export default App
