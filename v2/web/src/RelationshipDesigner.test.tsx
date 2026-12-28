import { describe, it, expect, vi } from 'vitest'
import { renderToStaticMarkup } from 'react-dom/server'
import RelationshipDesigner from './RelationshipDesigner'
import { createRelationshipDesignerClient, propertyValues } from './relationship-designer-api'
const auth={tenant:'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',token:'TEST_TOKEN'}
describe('canonical relationship designer',()=>{
 it('renders governed authoring, scope and candidate semantics',()=>{
  const html=renderToStaticMarkup(<RelationshipDesigner auth={auth}/>)
  expect(html).toContain('Interface contracts &amp; semantic types')
  expect(html).toContain('CANDIDATE · UNVERIFIED')
  expect(html).toContain('No custom types')
  expect(html).toContain('never included in installed topology')
  expect(html).not.toContain('TEST_TOKEN')
 })
 it('uses an authenticated no-cache endpoint search and typed creation contract',async()=>{
  const mock=vi.fn(async()=>new Response(JSON.stringify({items:[],next_cursor:'',partial:false}),{status:200})) as unknown as typeof fetch
  const api=createRelationshipDesignerClient(auth,mock)
  await api.endpoints('Pump A','equipment','equipment:abc')
  const called=vi.mocked(mock).mock.calls[0]
  expect(String(called[0])).toContain('/api/v2/canonical/designer/endpoints?q=Pump+A&kind=equipment&after=equipment%3Aabc')
  expect(called[1]?.headers).toMatchObject({'Authorization':'Bearer TEST_TOKEN','X-Operary-Tenant':auth.tenant})
  expect(called[1]?.cache).toBe('no-store')
  await api.createRelationship({type_code:'DEMO_LINK',type_revision:2,from_key:'equipment:1',to_key:'deployment:2',direction:'directed',design_state:'target',purpose:'synthetic',protocol:'HTTPS',payload:'result',frequency:'event',security_boundary:'synthetic',owner_ref:'demo',evidence_ref:'',valid_from:null,valid_until:null,properties:{encrypted:false}})
  const [,settings]=vi.mocked(mock).mock.calls[1]
  expect(settings?.method).toBe('POST')
  const data=JSON.parse(String(settings?.body))
  expect(data).toMatchObject({type_revision:2,properties:{encrypted:false}})
  expect(data).not.toHaveProperty('status')
  expect(data).not.toHaveProperty('evidence_state')
 })
 it('preserves false and zero as known values, omits absent optional values',()=>{
  const schema=[{key:'encrypted',label:'Encrypted',kind:'boolean' as const,required:true},{key:'period',label:'Period',kind:'number' as const,required:true},{key:'comment',label:'Comment',kind:'text' as const,required:false}]
  expect(propertyValues(schema,{encrypted:'false',period:'0'})).toEqual({encrypted:false,period:0})
  expect(()=>propertyValues(schema,{encrypted:'false'})).toThrow('Period is required')
  expect(()=>propertyValues(schema,{encrypted:'unknown',period:'0'})).toThrow()
  expect(()=>propertyValues(schema,{encrypted:'true',period:'Infinity'})).toThrow()
  expect(propertyValues([{key:'constructor',label:'Constructor',kind:'text',required:false}],{})).toEqual({})
 })
})
