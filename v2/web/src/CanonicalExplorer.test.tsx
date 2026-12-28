import { describe, expect, it, vi } from 'vitest'
import { renderToStaticMarkup } from 'react-dom/server'
import CanonicalExplorer from './CanonicalExplorer'
import { createExplorerClient } from './canonical-explorer-api'
import { ApiError } from './api'

const auth={tenant:'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',token:'synthetic-fixture-token'}
describe('Canonical explorer contract',()=>{
 it('displays reference boundary and local validation, no promotion action',()=>{
  const markup=renderToStaticMarkup(<CanonicalExplorer auth={auth}/>)
  expect(markup).toContain('Source &amp; record register')
  expect(markup).toContain('Reference staging')
  expect(markup).toContain('Domain register')
  expect(markup).toContain('No browser upload or promotion is available')
  expect(markup).toContain('import_reference.py')
  expect(markup).not.toContain('type="file"')
 })
 it('scopes and encodes requests, with no persistent credentials',async()=>{
  const http=vi.fn().mockResolvedValue({ok:true,json:async()=>({records:[]})})
  const client=createExplorerClient(auth,http)
  await client.records({batch:'fixture-1',kind:'entity',q:'a&b?c',after:'source:key'})
  const [url,opts]=http.mock.calls[0] as [string,RequestInit]
  expect(new URL(url,'https://example.invalid').searchParams.get('q')).toBe('a&b?c')
  expect(new URL(url,'https://example.invalid').searchParams.get('after')).toBe('source:key')
  expect(opts.method).toBe('GET')
  expect(opts.credentials).toBe('omit')
  expect(opts.cache).toBe('no-store')
  expect((opts.headers as Record<string,string>)['X-Operary-Tenant']).toBe(auth.tenant)
 })
 it('writes a reference-only review with an optimistic revision and surfaces conflict',async()=>{
  const http=vi.fn().mockResolvedValue({ok:false,status:409,json:async()=>({error:'version_conflict'})})
  await expect(createExplorerClient(auth,http).review('demo','flag_for_correction','Synthetic fixture',2)).rejects.toBeInstanceOf(ApiError)
  const [url,opts]=http.mock.calls[0] as [string,RequestInit]
  expect(url).toBe('/api/v2/canonical/explorer/reviews?batch=demo')
  expect(opts.method).toBe('POST')
  expect(JSON.parse(String(opts.body))).toEqual({action:'flag_for_correction',reason:'Synthetic fixture',expected_revision:2})
 })
})
