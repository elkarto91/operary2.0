import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { createClient, errorMessage, type AuthContext, type ClassifiedSite, type Estate, type EstateEntry, type EstateKind, type EstateUnit } from './api'
import './estate-workspace.css'
import { type Perspective } from './architecture-views'

const labels: Record<EstateKind, string> = {
  industries: 'Industry',
  organisations: 'Organisation',
  levels: 'Hierarchy level',
  units: 'Group',
}

function Choice({ name, label, entries, empty, required = true }: {
  name: string
  label: string
  entries: EstateEntry[]
  empty: string
  required?: boolean
}) {
  return <label>{label}
    <select name={name} required={required} defaultValue="">
      <option value="">{empty}</option>
      {entries.map(entry => <option key={entry.id} value={entry.id}>{entry.name}</option>)}
    </select>
  </label>
}

function unitPath(unit: EstateUnit, units: Map<string, EstateUnit>): string {
  const parts: string[] = []
  let current: EstateUnit | undefined = unit
  while (current) {
    parts.unshift(current.name)
    current = current.parent_id ? units.get(current.parent_id) : undefined
  }
  return parts.join(' / ')
}

export default function EstateWorkspace({ auth, perspective, siteDetails, onOpenSite }: {
  auth: AuthContext
  perspective: Perspective
  siteDetails: ClassifiedSite[]
  onOpenSite: (id: string) => void
}) {
  const api = useMemo(() => createClient(auth), [auth])
  const [estate, setEstate] = useState<Estate>()
  const [query, setQuery] = useState('')
  const [groupFilter, setGroupFilter] = useState('')
  const [chosen, setChosen] = useState('')
  const [editor, setEditor] = useState<EstateKind | 'assignment'>('industries')
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    const controller = new AbortController()
    api.estate(controller.signal).then(setEstate).catch(value => {
      if (!controller.signal.aborted) setError(errorMessage(value))
    })
    return () => controller.abort()
  }, [api])

  if (!estate) return error ? <p role="alert" className="notice error">{error}</p> : <p role="status">Loading estate…</p>

  const current = estate.organisations.find(entry => entry.id === chosen) ?? estate.organisations[0]
  const industry = estate.industries.find(entry => entry.id === current?.industry_id)
  const levels = estate.levels.filter(entry => entry.organisation_id === current?.id)
  const units = estate.units.filter(entry => entry.organisation_id === current?.id)
  const byID = new Map(units.map(unit => [unit.id, unit]))
  const groups = units.map(unit => ({ ...unit, name: unitPath(unit, byID) }))
    .sort((left, right) => left.name.localeCompare(right.name))
  const sites = current ? estate.sites.filter(site => site.organisation_id === current.id) : []
  const unassigned = estate.sites.filter(site => !site.organisation_id)
  const detailsByID = new Map(siteDetails.map(site => [site.id, site]))
  const groupsByID = new Map(groups.map(group => [group.id, group]))
  const rootByID = new Map(units.map(unit => {
    let root = unit
    while (root.parent_id && byID.has(root.parent_id)) root = byID.get(root.parent_id)!
    return [unit.id, root.id]
  }))
  const topGroups = units.filter(unit => !unit.parent_id).map(unit => ({
    id: unit.id,
    name: unit.name,
    count: sites.filter(site => site.unit_id && rootByID.get(site.unit_id) === unit.id).length,
  }))
  const atOrganisation = sites.filter(site => !site.unit_id).length
  if (atOrganisation) topGroups.push({ id: 'organisation', name: 'Organisation level', count: atOrganisation })
  const maxGroupSize = Math.max(1, ...topGroups.map(group => group.count))
  const needle = query.trim().toLowerCase()
  const visible = sites.filter(site => {
    const group = site.unit_id ? rootByID.get(site.unit_id) : 'organisation'
    const details = detailsByID.get(site.id)
    return (!groupFilter || group === groupFilter) && [site.name, site.code, details?.primary_type.replaceAll('-', ' '), site.unit_id && groupsByID.get(site.unit_id)?.name]
      .some(value => value?.toLowerCase().includes(needle))
  })
  const canEdit = editor === 'industries' ||
    (editor === 'organisations' && estate.industries.length > 0) ||
    (editor === 'levels' && !!current) ||
    (editor === 'units' && levels.length > 0) ||
    (editor === 'assignment' && !!current && estate.sites.length > 0)

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const fields = new FormData(form)
    const value = (name: string) => String(fields.get(name) ?? '')
    setBusy(true)
    setMessage('')
    setError('')
    try {
      if (editor === 'assignment' && current) {
        await api.assignEstateSite(value('site'), current.id, value('unit') || null)
      } else if (editor !== 'assignment') {
        const result = await api.createEstateEntry(editor, {
          code: value('code'), name: value('name'),
          industry_id: value('industry') || undefined,
          organisation_id: current?.id,
          level_id: value('level') || undefined,
          parent_id: value('parent') || null,
        })
        if (editor === 'organisations') setChosen(result.id)
      }
      form.reset()
      setEstate(await api.estate())
      setMessage(editor === 'assignment' ? 'Site assignment saved.' : `${labels[editor]} created.`)
      if (editor === 'industries' && !estate?.organisations.length) setEditor('organisations')
    } catch (failure) {
      setError(errorMessage(failure))
    } finally {
      setBusy(false)
    }
  }

  return <div className="estate-grid">
    <section className="card estate-panel" aria-labelledby="estate-register">
      <div className="estate-header">
        <div>
          <div className="micro">{industry?.name ?? 'Estate register'}</div>
          <h2 id="estate-register">{current?.name ?? 'Define your organisation'}</h2>
          {current && <p>{current.site_count} registered sites · {units.length} groups</p>}
        </div>
        {estate.organisations.length > 0 && <label>Organisation
          <select value={current?.id} onChange={event => { setChosen(event.target.value); setQuery(''); setGroupFilter('') }}>
            {estate.organisations.map(org => <option key={org.id} value={org.id}>{org.name}</option>)}
          </select>
        </label>}
      </div>
      {sites.length === 0 && <p>{current ? 'Assign a site from the existing register to populate this estate.' : 'Create an industry, then add an organisation.'}</p>}
      {sites.length > 0 && <>
        {topGroups.length > 0 && <section className="estate-distribution" aria-labelledby="site-distribution">
          <div className="estate-filter-heading"><h3 id="site-distribution">Sites by group</h3><button className="text-button" aria-pressed={!groupFilter} onClick={() => setGroupFilter('')}>Show all</button></div>
          {topGroups.map(group => <button type="button" className="estate-bar" key={group.id} aria-pressed={groupFilter === group.id}
            aria-label={`${group.name}, ${group.count} sites`} onClick={() => setGroupFilter(groupFilter === group.id ? '' : group.id)}>
            <span>{group.name}</span><span className="estate-bar-track"><span style={{ width: `${group.count / maxGroupSize * 100}%` }} /></span>
            <strong>{group.count}</strong>
          </button>)}
        </section>}
        <div className="estate-filter-heading estate-search"><label>Find a site<input type="search" value={query} placeholder="Site, group or archetype" onChange={event => setQuery(event.target.value)} /></label>
          <span role="status">{visible.length} of {sites.length} sites</span></div>
        {visible.length === 0 && <p>No sites match these filters.</p>}
        <ul className="estate-register">
          {visible.map(site => {
            const info = detailsByID.get(site.id)
            const groupName = site.unit_id ? groupsByID.get(site.unit_id)?.name : 'Organisation level'
            return <li key={site.id}><button type="button" className="estate-site-card" disabled={!info} onClick={() => onOpenSite(site.id)}>
              <small>{site.code}</small><strong>{site.name}</strong>
              <span>{info?.primary_type.replaceAll('-', ' ')} {info && '·'} {groupName}</span>
              <span>{info ? `${info.recorded_deployments} deployments · ${perspective === 'site' ? 'Open inventory' : 'Open architecture'} →` : 'Site details unavailable'}</span>
            </button></li>
          })}
        </ul>
      </>}
      {groups.length > 0 && <details>
        <summary>Hierarchy groups</summary>
        <ul>{groups.map(group => <li key={group.id}>
          {group.name} <small>({levels.find(level => level.id === group.level_id)?.name})</small>
        </li>)}</ul>
      </details>}
      {unassigned.length > 0 && <p>{unassigned.length} {unassigned.length === 1 ? 'site' : 'sites'} awaiting assignment.</p>}
    </section>
    <details className="card estate-panel estate-configure" open={!current || undefined}>
      <summary>Configure estate</summary>
      <label>Action
        <select value={editor} disabled={busy} onChange={event => setEditor(event.target.value as typeof editor)}>
          {(Object.keys(labels) as EstateKind[]).map(kind => <option key={kind} value={kind}>Add {labels[kind].toLowerCase()}</option>)}
          <option value="assignment">Assign an existing site</option>
        </select>
      </label>
      {error && <p role="alert" className="notice error">{error}</p>}
      {message && <p role="status" className="notice success">{message}</p>}
      <form onSubmit={save} key={editor + (current?.id ?? '')}>
        <fieldset disabled={busy || !canEdit}>
          {editor !== 'assignment' && <>
            <label>Name<input name="name" required minLength={2} maxLength={160} placeholder={labels[editor]} /></label>
            <label>Code<input name="code" required minLength={2} maxLength={40} pattern="[A-Za-z0-9][A-Za-z0-9\\-]{1,39}" placeholder="e.g. NORTH" /></label>
          </>}
          {editor === 'organisations' && <Choice name="industry" label="Industry" entries={estate.industries} empty="Select an industry" />}
          {editor === 'units' && <>
            <Choice name="level" label="Hierarchy level" entries={levels} empty="Select a level" />
            <Choice name="parent" label="Parent group" entries={groups} empty="Organisation level" required={false} />
          </>}
          {editor === 'assignment' && <>
            <Choice name="site" label="Site" entries={estate.sites} empty="Select a site" />
            <Choice name="unit" label="Group" entries={groups} empty="Organisation level" required={false} />
          </>}
          <button className="primary" type="submit">{busy ? 'Saving…' : editor === 'assignment' ? 'Assign site' : `Add ${labels[editor].toLowerCase()}`}</button>
        </fieldset>
        {!canEdit && <p>Complete the prerequisite in the estate register before using this action.</p>}
      </form>
    </details>
  </div>
}
