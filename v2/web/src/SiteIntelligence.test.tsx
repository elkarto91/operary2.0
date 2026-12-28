import { describe, expect, it } from 'vitest'
import { renderToStaticMarkup } from 'react-dom/server'
import SiteGraph from './SiteGraph'
import SiteEvidence from './SiteEvidence'
import type { AuthContext, SiteStructure } from './api'

const auth: AuthContext = { tenant:'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa', token:'synthetic-signed-token' }
const site='a1111111-1111-4111-8111-111111111111'
const structure:SiteStructure = {site_id:site,areas:[],equipment:[],deployments:[]}

describe('SiteAtlas architecture intelligence UI', () => {
 it('explains graph confidence and relationship direction', () => {
  const markup = renderToStaticMarkup(<SiteGraph auth={auth} siteID={site} structure={structure}/>)
  expect(markup).toContain('Technology relationships')
  expect(markup).toContain('Connectivity alone is not evidence')
  expect(markup).toContain('Next node page')
  expect(markup).toContain('Next relationship page')
  expect(markup).toContain('Expand selected record')
  expect(markup).toContain('Search site graph')
  expect(markup).toContain('Downstream affected')
  expect(markup).toContain('Upstream dependencies')
  expect(markup).toContain('sends data to')
  expect(markup).toContain('unverified')
 })
 it('keeps source evidence candidate acceptance separate from verification', () => {
  const markup = renderToStaticMarkup(<SiteEvidence auth={auth} siteID={site}/>)
  expect(markup).toContain('Evidence and reconciliation')
  expect(markup).toContain('Stage a source batch')
  expect(markup).toContain('Relationship assertions')
  expect(markup).toContain('never upgrades a deployment')
  expect(markup).toContain('No imported relationship assertions yet')
 })
})
