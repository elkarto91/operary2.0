import { describe, expect, it } from 'vitest'
import { renderToStaticMarkup } from 'react-dom/server'
import App from './App'

describe('SiteAtlas onboarding shell', () => {
  it('renders a clear platform and product navigation', () => {
    const html = renderToStaticMarkup(<App />)
    expect(html).toContain('OPERARY')
    expect(html).toContain('SiteAtlas')
    expect(html).toContain('Execution')
    expect(html).toContain('Industry templates')
    expect(html).toContain('Data explorer')
    expect(html).toContain('Relationship designer')
  })
  it('does not show business content before authentication', () => {
    const html = renderToStaticMarkup(<App />)
    expect(html).toContain('Connect your development session')
    expect(html).toContain('Try the demo')
    expect(html).toContain('Signed access token')
    expect(html).not.toContain('API SESSION ACTIVE')
  })
  it('explains why the developer credential experience is temporary', () => {
    const html = renderToStaticMarkup(<App />)
    expect(html).toContain('replace manual token entry with approved OIDC login')
  })
})
