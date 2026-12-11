import { describe, expect, it } from 'vitest'
import { architectureScope } from './architecture-views'
import type { GraphEdge, GraphView, SiteStructure } from './api'

const categories = [
  ['controller', 'OT control'], ['switch', 'Network'], ['firewall', 'Security'],
  ['historian', 'Data'], ['gateway', 'Integration'], ['vision', 'Machine learning'],
  ['backup', 'Infrastructure'],
]
const structure: SiteStructure = {
  site_id: 'site', areas: [], equipment: [],
  deployments: categories.map(([id, category]) => ({
    id, category, instance_code: id, area_id: null, equipment_id: null, vendor: '',
    family: id, model: '', version: '', evidence_state: 'unverified',
  })),
}
const edge = (from: string, to: string, relation: string): GraphEdge => ({
  id: from + to, from, to, relation, state: 'synthetic', confidence: 'low', evidence_ref: '', verification: 'unverified',
})
const graph: GraphView = {
  site_id: 'site',
  nodes: categories.map(([id]) => ({ id, entity_id: id, label: id, entity_kind: 'deployment', state: 'synthetic' })),
  edges: [
    edge('controller', 'historian', 'SENDS_DATA_TO'),
    edge('historian', 'vision', 'SENDS_DATA_TO'),
    edge('switch', 'firewall', 'CONNECTS_TO'),
    edge('gateway', 'firewall', 'DEPENDS_ON'),
  ],
}
describe('architecture perspectives', () => {
  it('preserves cross-domain endpoints and direction for data and AI', () => {
    const scope = architectureScope(graph, structure, 'ai', '', '', '')
    expect(scope.nodes.map(node => node.id)).toEqual(['historian', 'vision'])
    expect(scope.edges).toEqual([graph.edges[1]])
    expect(scope.nodes.at(-1)?.domain).toBe('ai')
  })

  it('finds data exchanges for integration even with no dedicated gateway in the flow', () => {
    const scope = architectureScope(graph, structure, 'integration', '', '', 'SENDS_DATA_TO')
    expect(scope.edges).toEqual(graph.edges.slice(0, 2))
  })

  it('uses focus and search without inventing adjacent links', () => {
    const scope = architectureScope(graph, structure, 'security', '', 'firewall', '')
    expect(scope.nodes.map(node => node.id)).toEqual(['switch', 'firewall', 'gateway'])
    expect(scope.edges).toEqual(graph.edges.slice(2))
    expect(architectureScope(graph, structure, 'security', 'missing', '', '').nodes).toEqual([])
  })
})
