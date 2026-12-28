import {describe,it,expect} from 'vitest'
import {renderToStaticMarkup} from 'react-dom/server'
import WorkspaceOverview from './WorkspaceOverview'
import WorkbenchCommand,{workspaceLinks} from './WorkbenchChrome'
import type {ClassifiedSite,IndustryCatalog} from './api'
const catalog:IndustryCatalog={template_id:'fixture',industry:'FMCG',version:1,site_types:[],capabilities:[]}
const sites:ClassifiedSite[]=[
 {id:'fixture-a',code:'DEMO-A',name:'Synthetic A',classification:'synthetic',primary_type:'packaging',capabilities:[],recorded_deployments:3},
 {id:'fixture-b',code:'DEMO-B',name:'Synthetic B',classification:'synthetic',primary_type:'packaging',capabilities:[],recorded_deployments:4},
]
describe('enterprise workbench overview',()=>{
 it('derives displayed inventory metrics from returned site records, not invented KPIs',()=>{
  const html=renderToStaticMarkup(<WorkspaceOverview sites={sites} catalog={catalog} onNavigate={()=>{}} onOpenSite={()=>{}}/>)
  expect(html).toContain('Recorded deployments')
  expect(html).toContain('<strong>7</strong>')
  expect(html).toContain('<strong>2</strong>')
  expect(html).toContain('Synthetic A')
  expect(html).toContain('No inferred assurance score is shown')
 })
 it('navigates only actual workspaces and advertises a keyboard command',()=>{
  const html=renderToStaticMarkup(<WorkbenchCommand current="explorer" onNavigate={()=>{}}/>)
  expect(workspaceLinks.length).toBe(7)
  expect(html).toContain('Go to workspace (Control K)')
  expect(html).toContain('Search workspaces')
  expect(html).toContain('Current')
  expect(html).toContain('Relationship designer')
 })
})
