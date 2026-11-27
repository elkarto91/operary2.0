import {describe,expect,it} from 'vitest'
import {renderToStaticMarkup} from 'react-dom/server'
import ChangePlanning from './ChangePlanning'
import IndustryDesigner from './IndustryDesigner'
import ExecutionWorkspace from './ExecutionWorkspace'
import type {AuthContext} from './api'
const auth:AuthContext={tenant:'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',token:'synthetic-test-token'}
const site='a1111111-1111-4111-8111-111111111111'
describe('Phases 12-14 branded product UI',()=>{
 it('keeps change assessment draft-only and impact explicitly unapproved',()=>{
  const html=renderToStaticMarkup(<ChangePlanning auth={auth} siteID={site}/>)
  expect(html).toContain('Change proposals and impact assessment')
  expect(html).toContain('not a field change instruction')
  expect(html).toContain('Create draft proposal')
  expect(html).toContain('Downstream')
 })
 it('discloses reference-only industry draft semantics',()=>{
  const html=renderToStaticMarkup(<IndustryDesigner auth={auth}/>)
  expect(html).toContain('Industry template designer')
  expect(html).toContain('draft before publishing')
  expect(html).toContain('No installed technology')
  expect(html).toContain('Publish selected draft')
 })
 it('provides an independent, synthetic Execution intake surface',()=>{
  const html=renderToStaticMarkup(<ExecutionWorkspace auth={auth}/>)
  expect(html).toContain('Event to Resolution Case')
  expect(html).toContain('No OT equipment')
  expect(html).toContain('Qualified is not verified or closed')
  expect(html).toContain('Record synthetic event')
 })
})
