import { useEffect, useMemo, useRef, useState, type FormEvent } from 'react'
import ArchitectureMap from './ArchitectureMap'
import { architectureScope, domains, relationLabel, type Perspective } from './architecture-views'
import { createClient, errorMessage, type AuthContext, type GraphNavigationResult, type ImpactPreview, type NewRelation, type SiteStructure } from './api'

const relationships = ['DEPENDS_ON', 'CONNECTS_TO', 'HOSTS', 'SENDS_DATA_TO', 'SUPPORTS_OPERATION', 'LOCATED_AT']

export default function SiteGraph({ auth, siteID, structure, perspective = 'enterprise' }: {
  auth: AuthContext
  siteID: string
  structure: SiteStructure
  perspective?: Perspective
}) {
  const client = useMemo(() => createClient(auth), [auth])
  const [graph, setGraph] = useState<GraphNavigationResult | null>(null)
  const [nodeCursor, setNodeCursor] = useState('')
  const [edgeCursor, setEdgeCursor] = useState('')
  const [nodeHistory, setNodeHistory] = useState<string[]>([])
  const [edgeHistory, setEdgeHistory] = useState<string[]>([])
  const [scopeRoot, setScopeRoot] = useState('')
  const [rawDirection, setRawDirection] = useState<'both'|'incoming'|'outgoing'>('both')
  const [entityKind, setEntityKind] = useState('')
  const [domain, setDomain] = useState('')
  const [searchDraft, setSearchDraft] = useState('')
  const [revision, setRevision] = useState(0)
  const [loading, setLoading] = useState(true)
  const scopeIdentity = useRef(0)
  const [root, setRoot] = useState('')
  const [focus, setFocus] = useState('')
  const [query, setQuery] = useState('')
  const [kind, setKind] = useState('')
  const [display, setDisplay] = useState<'map' | 'table'>('map')
  const [direction, setDirection] = useState<'upstream' | 'downstream'>('downstream')
  const [depth, setDepth] = useState(2)
  const [impact, setImpact] = useState<ImpactPreview | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const options = [
    ...structure.equipment.map(item => ({ id: item.id, kind: 'equipment', label: item.name })),
    ...structure.deployments.map(item => ({ id: item.id, kind: 'deployment', label: item.instance_code })),
  ]
  const scoped = graph ? architectureScope(graph, structure, perspective, '', focus, kind) : null
  const selected = scoped?.nodes.find(node => node.id === root)
  const labels = new Map(graph?.nodes.map(node => [node.id, node.label]))
  const reportedRelations = relationships
  const scope = graph?.scope

  function clearEdgeCursor() {
    setEdgeCursor('')
    setEdgeHistory([])
  }
  function resetNavigation() {
    setNodeCursor('')
    setNodeHistory([])
    clearEdgeCursor()
    setFocus('')
    select('')
  }

  function changeFilters() { resetNavigation() }
  function browse() {
    setScopeRoot('')
    resetNavigation()
  }
  function openFocus(id: string) {
    if (!id) return
    setScopeRoot(id)
    resetNavigation()
    select(id)
  }
  function nextNodes() {
    if (!scope?.next_node_cursor) return
    setNodeHistory(history => [...history,nodeCursor])
    setNodeCursor(scope.next_node_cursor)
    clearEdgeCursor()
    setFocus('')
    select('')
  }
  function previousNodes() {
    if (!nodeHistory.length) return
    setNodeCursor(nodeHistory[nodeHistory.length-1])
    setNodeHistory(history=>history.slice(0,-1))
    clearEdgeCursor()
    setFocus('')
    select('')
  }
  function nextEdges() {
    if (!scope?.next_edge_cursor) return
    setEdgeHistory(history=>[...history,edgeCursor])
    setEdgeCursor(scope.next_edge_cursor)
  }
  function previousEdges() {
    if (!edgeHistory.length) return
    setEdgeCursor(edgeHistory[edgeHistory.length-1])
    setEdgeHistory(history=>history.slice(0,-1))
  }

  useEffect(() => {
    const controller = new AbortController()
    scopeIdentity.current++
    setLoading(true)
    setGraph(null)
    setError('')
    setImpact(null)
    const navigation = {
      ...(scopeRoot ? { root: scopeRoot } : { search: query, entity_kind: entityKind, domain, node_cursor: nodeCursor }),
      direction: rawDirection, relation: kind, edge_cursor: edgeCursor, limit: 20, edge_limit: 25,
    }
    client.graphExplore(siteID, navigation, controller.signal).then(result => {
      if (!controller.signal.aborted) setGraph(result)
    }).catch(failure => {
      if (!controller.signal.aborted) setError(errorMessage(failure))
    }).finally(()=>{
      if (!controller.signal.aborted) setLoading(false)
    })
    return () => { controller.abort(); scopeIdentity.current++ }
  }, [client, siteID, scopeRoot, query, entityKind, domain, nodeCursor, edgeCursor, rawDirection, kind, revision])

  function select(id: string) {
    scopeIdentity.current++
    setRoot(id)
    setImpact(null)
  }

  async function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const fields = new FormData(form)
    setBusy(true)
    setError('')
    try {
      const source = options.find(item => item.id === fields.get('from'))
      const target = options.find(item => item.id === fields.get('to'))
      if (!source || !target || source.id === target.id) throw new Error('Choose two different site records.')
      const payload: NewRelation = {
        from_kind: source.kind, from_id: source.id, to_kind: target.kind, to_id: target.id,
        relation: String(fields.get('relation')), evidence_ref: String(fields.get('evidence') ?? ''),
      }
      const created = await client.addRelation(siteID, payload)
      openFocus(created.from)
      setRevision(value=>value+1)
      form.reset()
    } catch (failure) {
      setError(errorMessage(failure))
    } finally {
      setBusy(false)
    }
  }

  async function assess() {
    if (!selected) return
    setBusy(true)
    setError('')
    try {
      const epoch=scopeIdentity.current
      const result=await client.impact(siteID, selected.id, direction, depth)
      if(epoch===scopeIdentity.current) setImpact(result)
    } catch (failure) {
      setError(errorMessage(failure))
    } finally {
      setBusy(false)
    }
  }

  return <section className="graph-panel card" aria-labelledby="map-heading">
    <div className="architecture-heading">
      <div><h3 id="map-heading">Technology relationships</h3><p>Filter by link type, or select a record to inspect its connections.</p></div>
      {scoped && <span>{scoped.nodes.length} records · {scoped.edges.length} links</span>}
    </div>
    {error && <p role="alert" className="notice error">{error}</p>}
    {scope && <div className="wb-graph-scope" role="status">
      <strong>{scope.mode==='focus' ? 'Focused neighborhood' : 'Site anchor page'}</strong>
      <span className={scope.site_complete?'wb-scope-status':'wb-scope-partial'}>{scope.site_complete?'Site scope complete':'PARTIAL OR FILTERED SCOPE'}</span>
      <p>{scope.anchor_ids.length} anchors · {graph?.nodes.length??0} loaded records · {graph?.edges.length??0} links</p>
      {scope.unresolved_endpoints>0 && <p className="notice error">{scope.unresolved_endpoints} endpoints could not be resolved; original relationship records remain in the register.</p>}
      <p>Live scope, not an inventory completeness claim. Missing links are not evidence of absence.</p>
    </div>}
    <details className="wb-graph-filters"><summary>Filter & search site records{query?' · '+query:''}{domain?' · '+domains[domain as keyof typeof domains]:''}</summary>
    <form className="architecture-filters" onSubmit={event=>{
      event.preventDefault()
      if(scopeRoot) browse()
      setQuery(searchDraft.trim())
      changeFilters()
    }}>
      <label>Search site graph<input type="search" value={searchDraft} placeholder="Recorded name or exact ID" maxLength={160} onChange={event=>setSearchDraft(event.target.value)}/></label>
      <button type="submit" className="primary" disabled={loading}>Search site</button>
      <label>Entity kind<select value={entityKind} disabled={!!scopeRoot||loading} onChange={event=>{setEntityKind(event.target.value);changeFilters()}}>
        <option value="">All anchor kinds</option><option value="equipment">Equipment</option><option value="deployment">Deployment</option><option value="architecture_node">Other graph node</option>
      </select></label>
      <label>Technology domain<select value={domain} disabled={!!scopeRoot||loading} onChange={event=>{setDomain(event.target.value);changeFilters()}}>
        <option value="">All anchor domains</option>
        {Object.entries(domains).map(([id,name])=><option key={id} value={id}>{name}</option>)}
      </select></label>
      <label>Relationship type<select value={kind} disabled={loading} onChange={event=>{setKind(event.target.value);changeFilters()}}>
        <option value="">All relationships</option>
        {reportedRelations.map(item => <option value={item} key={item}>{relationLabel(item)}</option>)}
      </select></label>
      <label>Relationship direction<select value={rawDirection} disabled={loading} onChange={event=>{setRawDirection(event.target.value as typeof rawDirection);changeFilters()}}>
        <option value="both">Both incoming and outgoing</option><option value="incoming">Incoming to anchors</option><option value="outgoing">Outgoing from anchors</option>
      </select></label>
    </form></details>
    <div className="graph-controls" aria-label="Graph page controls">
      {scopeRoot ? <button className="ghost" onClick={browse} disabled={loading}>Back to site browse</button> : <>
        <button className="ghost" disabled={loading||!nodeHistory.length} onClick={previousNodes}>Previous node page</button>
        <button className="ghost" disabled={loading||!scope?.nodes_remaining} onClick={nextNodes}>Next node page</button>
      </>}
      <button className="ghost" disabled={loading||!edgeHistory.length} onClick={previousEdges}>Previous relationship page</button>
      <button className="ghost" disabled={loading||!scope?.edges_remaining} onClick={nextEdges}>Next relationship page</button>
      <button className="ghost" disabled={loading} onClick={()=>setRevision(value=>value+1)}>Refresh scope</button>
    </div>
    <div className="wb-graph-focus">
      <label>Focus on a loaded record<select value={root} disabled={loading} onChange={event=>{select(event.target.value);setFocus(event.target.value)}}>
        <option value="">Select a record</option>
        {graph?.nodes.map(item => <option value={item.id} key={item.id}>{item.label} · {item.id.slice(0,8)}</option>)}
      </select></label>
      <button className="primary" disabled={!root||loading} onClick={()=>openFocus(root)}>Expand selected record</button>
      {focus && <button className="ghost" onClick={()=>setFocus('')}>Show loaded scope</button>}
    </div>
    <div className="wb-graph-grid"><div className="wb-graph-main">
    {scoped ? <>
      <div className="architecture-display" role="group" aria-label="Relationship display">
        <button className="ghost" type="button" aria-pressed={display === 'map'} onClick={() => setDisplay('map')}>Map</button>
        <button className="ghost" type="button" aria-pressed={display === 'table'} onClick={() => setDisplay('table')}>Link register</button>
      </div>
      {display === 'map' ? <>
        <ArchitectureMap nodes={scoped.nodes} edges={scoped.edges} selected={selected?.id ?? ''} onSelect={id => select(root === id ? '' : id)} />
        <p className="architecture-legend"><span className="solid-key" /> Verified <span className="dashed-key" /> Unverified · Arrows show source → target</p>
      </> : scoped.edges.length ? <div className="architecture-table table-panel" tabIndex={0} aria-label="Scrollable link register">
        <table aria-label="Relationships matching the selected filters">
          <thead><tr><th scope="col">Source</th><th scope="col">Relationship</th><th scope="col">Target</th><th scope="col">Verification</th></tr></thead>
          <tbody>{scoped.edges.map(edge => <tr key={edge.id}>
            <td><button className="text-button" onClick={() => select(edge.from)}>{labels.get(edge.from)}</button></td>
            <td>{relationLabel(edge.relation)}</td>
            <td><button className="text-button" onClick={() => select(edge.to)}>{labels.get(edge.to)}</button></td>
            <td>{edge.verification}</td>
          </tr>)}</tbody>
        </table>
      </div> : <p>No relationships are displayed in this page and perspective. Check scope coverage before drawing conclusions.</p>}
      {graph && scope && scope.unresolved_endpoints>0 && <ul className="architecture-links">
        {graph.edges.filter(edge=>!labels.has(edge.from)||!labels.has(edge.to)).map(edge=><li key={edge.id}>
          <strong>{labels.get(edge.from)??edge.from} → {labels.get(edge.to)??edge.to}</strong><span>{relationLabel(edge.relation)} · unresolved endpoint · {edge.id}</span>
        </li>)}
      </ul>}
    </> : !error && <p role="status">Loading relationship map…</p>}
    </div><aside className="wb-graph-inspector" aria-label="Architecture record inspector"><div className="micro">RECORD INSPECTOR</div>
    {!selected && <><h4>Select a graph record</h4><p>Choose a node or a loaded record to inspect its explicit links, evidence state and dependencies.</p></>}
    {selected && <section className="architecture-inspector" aria-labelledby="record-heading">
      <h4 id="record-heading">{selected.label}</h4>
      <p>{domains[selected.domain]} · {selected.state}</p>
      <p className="mono">{selected.id}</p>
      {scoped?.edges.some(edge => edge.from === root || edge.to === root) ? <ul className="architecture-links">
        {scoped.edges.filter(edge => edge.from === root || edge.to === root).map(edge => <li key={edge.id}>
          <strong>{labels.get(edge.from)} → {labels.get(edge.to)}</strong>
          <span>{relationLabel(edge.relation)} · {edge.verification} · {edge.confidence} confidence</span>
          {edge.evidence_ref && <small>Evidence reference {edge.evidence_ref}</small>}
        </li>)}
      </ul> : <p>No links are displayed for this record in the loaded scope. Expand it to query its neighborhood.</p>}
    </section>}
    <details className="architecture-action" open={!!selected}>
      <summary>Explore dependency impact</summary>
      <p className="muted">Select a record above to run the impact preview across the site graph. The preview flags unverified links. Connectivity alone is not evidence of operational dependency.</p>
      <div className="graph-controls">
        <label>Traversal<select value={direction} onChange={event => { scopeIdentity.current++; setDirection(event.target.value as typeof direction); setImpact(null) }}>
          <option value="downstream">Downstream affected</option><option value="upstream">Upstream dependencies</option>
        </select></label>
        <label>Depth<select value={depth} onChange={event => { scopeIdentity.current++; setDepth(Number(event.target.value)); setImpact(null) }}>
          {[1, 2, 3, 4].map(value => <option key={value}>{value}</option>)}
        </select></label>
        <button className="primary" disabled={busy || !selected} onClick={() => void assess()}>Explore impact</button>
      </div>
      {impact && <div className="graph-results">
        <h4>{impact.affected.length} affected records</h4>
        {impact.incomplete && <p className="notice error">Assessment incomplete because of unverified relationships or graph limits.</p>}
        {impact.affected.length ? <ul>{impact.affected.map(item => <li key={item.node_id}>{item.label} · depth {item.depth} · {item.confidence} confidence</li>)}</ul>
          : <p>{impact.incomplete ? "No directed dependencies returned within this incomplete traversal." : "No directed dependencies found within the requested depth."}</p>}
      </div>}
    </details>
    </aside></div>
    <details className="architecture-action">
      <summary>Add a relationship</summary>
      <form className="graph-editor" onSubmit={event => void add(event)}>
        <label>Source record<select name="from" required defaultValue=""><option value="">Select source</option>{options.map(item => <option key={item.id} value={item.id}>{item.label}</option>)}</select></label>
        <label>Relationship<select name="relation">{relationships.map(item => <option key={item} value={item}>{relationLabel(item)}</option>)}</select></label>
        <label>Target record<select name="to" required defaultValue=""><option value="">Select target</option>{options.map(item => <option key={item.id} value={item.id}>{item.label}</option>)}</select></label>
        <label>Evidence reference<input name="evidence" maxLength={500} defaultValue="SYNTHETIC-POC" /></label>
        <button className="primary" disabled={busy || options.length < 2} type="submit">Add synthetic link</button>
      </form>
    </details>
  </section>
}
