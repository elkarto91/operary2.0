import {describe,expect,it} from 'vitest'
import {renderToStaticMarkup} from 'react-dom/server'
import ExecutionCasePanel from './ExecutionCasePanel'
import type {AuthContext} from './api'

const auth:AuthContext={tenant:'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',token:'signed-synthetic-token'}
describe('Execution cases: phases 15–17 UI safety',()=>{
 it('gates unverified resolution claims and distinguishes simulation from plant integration',()=>{
  const html=renderToStaticMarkup(<ExecutionCasePanel auth={auth} siteID="a7777777-7777-4777-8777-777777777777" caseID="a1111111-1111-4111-8111-111111111111" onRefresh={()=>{}}/>)
  expect(html).toContain('Case work and verification')
  expect(html).toContain('No live control system')
  expect(html).toContain('independently verified')
  expect(html).toContain('Loading case details')
 })
})
