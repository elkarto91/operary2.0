import { describe, expect, it, vi } from 'vitest'
import { ApiError, createClient, errorMessage, validateSite, validateTenant } from './api'

const auth = { token: 'signed-fixture-token', tenant: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa' }
describe('SiteAtlas API contract', () => {
  it('does not trust an invalid tenant identifier', () => {
    expect(validateTenant(auth.tenant)).toBe(true)
    expect(validateTenant('tenant-A')).toBe(false)
    expect(() => createClient({...auth, tenant: 'attacker'})).toThrow('Invalid tenant')
  })
  it('validates hybrid-site inputs', () => {
    const input = {code:'DEMO-001',name:'Synthetic Site',primary_type_code:'distillery',capabilities:['filling','maturation']}
    expect(validateSite(input)).toBeNull()
    expect(validateSite({...input,capabilities:[]})).not.toBeNull()
    expect(validateSite({...input,capabilities:['filling','filling']})).not.toBeNull()
    expect(validateSite({...input,code:'bad code'})).not.toBeNull()
  })
  it('sends a scoped request without credentials persistence', async () => {
    const http = vi.fn().mockResolvedValue({ok:true,json:async()=>[]})
    const client = createClient(auth, http)
    await client.sites()
    const [url,options] = http.mock.calls[0] as [string,RequestInit]
    expect(url).toBe('/api/v2/siteatlas/sites')
    expect(options.method).toBe('GET')
    expect(options.credentials).toBe('omit')
    expect(options.cache).toBe('no-store')
    expect((options.headers as Record<string,string>).Authorization).toBe('Bearer signed-fixture-token')
    expect((options.headers as Record<string,string>)['X-Operary-Tenant']).toBe(auth.tenant)
  })
  it('serializes bounded graph navigation and scope cursors as an authenticated read', async () => {
    const http = vi.fn().mockResolvedValue({ok:true,json:async()=>({})})
    const site = 'a1111111-1111-4111-8111-111111111111'
    await createClient(auth,http).graphExplore(site,{direction:'incoming',relation:'DEPENDS_ON',node_cursor:'opaque+/key',limit:20})
    const [url,options] = http.mock.calls[0] as [string,RequestInit]
    expect(url).toContain('/graph/explore?')
    expect(new URL(url,'https://example.test').searchParams.get('node_cursor')).toBe('opaque+/key')
    expect(new URL(url,'https://example.test').searchParams.get('direction')).toBe('incoming')
    expect(options.method).toBe('GET')
    expect(options.credentials).toBe('omit')
    expect((options.headers as Record<string,string>)['X-Operary-Tenant']).toBe(auth.tenant)
  })
  it('serialises site creation and handles an API conflict', async () => {
    const http = vi.fn().mockResolvedValue({ok:false,status:409,json:async()=>({error:'site_code_conflict'})})
    const site = {code:'DEMO-01',name:'Demo',primary_type_code:'packaging',capabilities:['packaging']}
    await expect(createClient(auth,http).createSite(site)).rejects.toBeInstanceOf(ApiError)
    const [,options] = http.mock.calls[0] as [string,RequestInit]
    expect(JSON.parse(options.body as string)).toEqual(site)
    expect(errorMessage(new ApiError(409,'site_code_conflict'))).toContain('already exists')
  })
  it('exposes missing template as clear guidance', () => {
    expect(errorMessage(new ApiError(404,'fmcg_template_not_configured'))).toContain('administrator')
  })
})
