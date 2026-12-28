import { useEffect, useMemo, useState, type FormEvent } from 'react'
import ArchitectureMap from './ArchitectureMap'
import { architectureScope, domains, relationLabel, type Perspective } from './architecture-views'
import { createClient, errorMessage, type AuthContext, type GraphView, type ImpactPreview, type NewRelation, type SiteStructure } from './api'

const relationships = ['DEPENDS_ON', 'CONNECTS_TO', 'HOSTS', 'SENDS_DATA_TO', 'SUPPORTS_OPERATION', 'LOCATED_AT']

export default function SiteGraph({ auth, siteID, structure, perspective = 'enterprise' }: {
  auth: AuthContext
  siteID: string
  structure: SiteStructure
  perspective?: Perspective
}) {
  const client = useMemo(() => createClient(auth), [auth])
  const [graph, setGraph] = useState<GraphView | null>(null)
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
  const scoped = graph ? architectureScope(graph, structure, perspective, query, focus, kind) : null
  const selected = scoped?.nodes.find(node => node.id === root)
  const labels = new Map(graph?.nodes.map(node => [node.id, node.label]))
  const reportedRelations = [...new Set(graph?.edges.map(edge => edge.relation) ?? [])].sort()

  useEffect(() => {
    let active = true
    client.graph(siteID).then(result => {
      if (active) setGraph(result)
    }).catch(failure => {
      if (active) setError(errorMessage(failure))
    })
    return () => { active = false }
  }, [client, siteID])

  function select(id: string) {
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
      await client.addRelation(siteID, payload)
      const fresh = await client.graph(siteID)
      setGraph(fresh)
      select(fresh.nodes.find(node => node.entity_id === source.id)?.id ?? '')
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
      setImpact(await client.impact(siteID, selected.id, direction, depth))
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
    {graph?.partial && <p role="status" className="notice error">This graph is partial. Missing links or records do not establish that a dependency is absent.</p>}
    <div className="architecture-filters">
      <label>Search records<input type="search" value={query} placeholder="Name, product family or domain" onChange={event => {
        setQuery(event.target.value)
        setFocus('')
        select('')
      }} /></label>
      <label>Relationship type<select value={kind} onChange={event => { setKind(event.target.value); setImpact(null) }}>
        <option value="">All relationships</option>
        {reportedRelations.map(item => <option value={item} key={item}>{relationLabel(item)}</option>)}
      </select></label>
      <label>Focus on one record<select value={focus} onChange={event => {
        setFocus(event.target.value)
        setQuery('')
        select(event.target.value)
      }}>
        <option value="">All matching records</option>
        {scoped?.choices.map(item => <option value={item.id} key={item.id}>{item.label}</option>)}
      </select></label>
    </div>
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
      </div> : <p>No relationships in the loaded records match the current filters.</p>}
    </> : !error && <p role="status">Loading relationship map…</p>}
    {selected && <section className="architecture-inspector" aria-labelledby="record-heading">
      <h4 id="record-heading">{selected.label}</h4>
      <p>{domains[selected.domain]} · {selected.state}</p>
      {scoped?.edges.some(edge => edge.from === root || edge.to === root) ? <ul className="architecture-links">
        {scoped.edges.filter(edge => edge.from === root || edge.to === root).map(edge => <li key={edge.id}>
          <strong>{labels.get(edge.from)} → {labels.get(edge.to)}</strong>
          <span>{relationLabel(edge.relation)} · {edge.verification} · {edge.confidence} confidence</span>
          {edge.evidence_ref && <small>Evidence reference {edge.evidence_ref}</small>}
        </li>)}
      </ul> : <p>No links in the loaded records match the current filters.</p>}
    </section>}
    <details className="architecture-action">
      <summary>Explore dependency impact</summary>
      <p className="muted">Select a record above to run the impact preview across the site graph. The preview flags unverified links. Connectivity alone is not evidence of operational dependency.</p>
      <div className="graph-controls">
        <label>Traversal<select value={direction} onChange={event => { setDirection(event.target.value as typeof direction); setImpact(null) }}>
          <option value="downstream">Downstream affected</option><option value="upstream">Upstream dependencies</option>
        </select></label>
        <label>Depth<select value={depth} onChange={event => { setDepth(Number(event.target.value)); setImpact(null) }}>
          {[1, 2, 3, 4].map(value => <option key={value}>{value}</option>)}
        </select></label>
        <button className="primary" disabled={busy || !selected} onClick={() => void assess()}>Explore impact</button>
      </div>
      {impact && <div className="graph-results">
        <h4>{impact.affected.length} affected records</h4>
        {impact.incomplete && <p className="notice error">Assessment incomplete because of unverified relationships or graph limits.</p>}
        {impact.affected.length ? <ul>{impact.affected.map(item => <li key={item.node_id}>{item.label} · depth {item.depth} · {item.confidence} confidence</li>)}</ul>
          : <p>No directed dependencies found in this traversal.</p>}
      </div>}
    </details>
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
