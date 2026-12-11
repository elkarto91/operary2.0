import type { GraphView, SiteStructure } from './api'

export const domains = {
  equipment: 'Physical equipment',
  ot: 'OT & instrumentation',
  network: 'Network',
  security: 'Security',
  apps: 'Applications',
  data: 'Data',
  ai: 'AI & analytics',
  integration: 'Integration',
  infrastructure: 'Infrastructure',
  other: 'Other technology',
} as const

export type Domain = keyof typeof domains
type SiteView = 'map' | 'inventory' | 'evidence' | 'change'

export const perspectives = {
  enterprise: { title: 'Enterprise architect', question: 'How does this site fit into the wider estate?', view: 'map', domains: [] },
  solution: { title: 'Solution architect', question: 'Which applications, platforms and interfaces make up the solution?', view: 'map', domains: ['apps', 'integration', 'infrastructure'] },
  ot: { title: 'OT architect', question: 'Which equipment, controllers and instruments support production?', view: 'map', domains: ['equipment', 'ot'] },
  network: { title: 'Network architect', question: 'How are network devices connected and what touches them?', view: 'map', domains: ['network', 'security'] },
  security: { title: 'Security architect', question: 'Which systems sit next to recorded security controls?', view: 'map', domains: ['security'] },
  data: { title: 'Data architect', question: 'Where does data originate and which systems receive it?', view: 'map', domains: ['data', 'integration'] },
  ai: { title: 'AI architect', question: 'Which AI and analytics deployments and data dependencies are recorded?', view: 'map', domains: ['ai'] },
  site: { title: 'Site lead', question: 'Which areas and equipment support my operations?', view: 'inventory', domains: ['equipment', 'ot'] },
  integration: { title: 'Integration architect', question: 'Which endpoints exchange data or depend on an interface?', view: 'map', domains: ['integration'], relations: ['SENDS_DATA_TO'] },
} satisfies Record<string, { title: string; question: string; view: SiteView; domains: Domain[]; relations?: string[] }>

export type Perspective = keyof typeof perspectives

// The category belongs to the deployment. The original value stays visible in inventory.
export function domainFor(category: string): Domain {
  const value = category.toLowerCase().replaceAll(/[^a-z0-9]+/g, ' ').trim()
  if (/\b(ai|ml|machine learning|artificial intelligence|analytics|mlops)\b/.test(value)) return 'ai'
  if (/\b(security|firewall|identity|iam|edr|siem)\b/.test(value)) return 'security'
  if (/\b(network|switch|router|routing|wireless)\b/.test(value)) return 'network'
  if (/\b(integration|api|gateway|middleware|broker|esb)\b/.test(value)) return 'integration'
  if (/\b(data|historian|database|lakehouse|warehouse)\b/.test(value)) return 'data'
  if (/\b(ot|plc|scada|hmi|dcs|control|instrumentation|robotics)\b/.test(value)) return 'ot'
  if (/\b(application|applications|app|mes|erp|lims|wms)\b/.test(value)) return 'apps'
  if (/\b(infrastructure|server|backup|storage|compute|virtualization|virtualisation)\b/.test(value)) return 'infrastructure'
  return 'other'
}

export function architectureScope(graph: GraphView, structure: SiteStructure, perspective: Perspective, query: string, focus: string, relation: string) {
  const lens = perspectives[perspective]
  const deployments = new Map(structure.deployments.map(item => [item.id, item]))
  const byNode = new Map(graph.nodes.map(node => [
    node.id, node.entity_kind === 'equipment' ? 'equipment' : domainFor(deployments.get(node.entity_id)?.category ?? ''),
  ] as const))
  const domainFilter: readonly Domain[] = lens.domains
  const relationFilter = 'relations' in lens ? lens.relations : []
  const rawEdges = graph.edges.filter(edge => byNode.has(edge.from) && byNode.has(edge.to) && (!relation || edge.relation === relation))
  const core = new Set(graph.nodes.filter(node => !domainFilter.length || domainFilter.includes(byNode.get(node.id)!)).map(node => node.id))
  const scope = new Set(core)
  for (const edge of rawEdges) {
    if (core.has(edge.from) || core.has(edge.to) || relationFilter.includes(edge.relation)) {
      scope.add(edge.from)
      scope.add(edge.to)
    }
  }
  const phrase = query.trim().toLowerCase()
  const filterID = scope.has(focus) ? focus : ''
  const endpoints = new Set(rawEdges.flatMap(edge => [edge.from, edge.to]))
  const matches = new Set(graph.nodes.filter(node => scope.has(node.id) && (!relation || endpoints.has(node.id)) && (filterID
    ? node.id === filterID
    : !phrase || [node.label, domains[byNode.get(node.id)!], deployments.get(node.entity_id)?.family].some(value => value?.toLowerCase().includes(phrase))
  )).map(node => node.id))
  const edges = rawEdges.filter(edge => matches.has(edge.from) || matches.has(edge.to))
    .filter(edge => scope.has(edge.from) && scope.has(edge.to))
    .filter(edge => !domainFilter.length || core.has(edge.from) || core.has(edge.to) || relationFilter.includes(edge.relation))
  const visible = new Set(matches)
  for (const edge of edges) {
    visible.add(edge.from)
    visible.add(edge.to)
  }
  return {
    nodes: graph.nodes.filter(node => visible.has(node.id)).map(node => ({ ...node, domain: byNode.get(node.id)! })),
    edges,
    choices: graph.nodes.filter(node => scope.has(node.id)),
  }
}

export const relationLabel = (value: string) => value.toLowerCase().replaceAll('_', ' ')
