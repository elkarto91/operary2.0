import { useId, useRef, useState } from 'react'
import { domains, relationLabel, type architectureScope, type Domain } from './architecture-views'

type MapData = ReturnType<typeof architectureScope>
const nodeWidth = 188
const rowGap = 76
const columnGap = 242
const maxNodes = 36

export default function ArchitectureMap({ nodes, edges, selected, onSelect }: Pick<MapData, 'nodes' | 'edges'> & {
  selected: string
  onSelect: (id: string) => void
}) {
  const arrow = useId()
  const [zoom,setZoom]=useState(1)
  const canvas=useRef<HTMLDivElement>(null)
  if (!nodes.length) return <p className="map-empty">No matching architecture records. Try another perspective or clear the filters.</p>
  if (nodes.length > maxNodes || edges.length > 100) return <p className="map-empty">
    {nodes.length} records and {edges.length} links match. Search for a record or select a focus node to display a smaller map.
  </p>

  const grouped = new Map<Domain, MapData['nodes']>()
  for (const node of nodes) {
    const lane = grouped.get(node.domain) ?? []
    lane.push(node)
    grouped.set(node.domain, lane)
  }
  const lanes = (Object.keys(domains) as Domain[]).flatMap(domain => {
    const group = grouped.get(domain)
    return group ? [{ domain, nodes: group }] : []
  })
  const positions = new Map(lanes.flatMap((lane, column) => lane.nodes.map((node, row) => [
    node.id, { x: 25 + column * columnGap, y: 66 + row * rowGap, column },
  ] as const)))
  const width = lanes.length * columnGap
  const height = 100 + Math.max(...lanes.map(lane => lane.nodes.length)) * rowGap
  const activeNodes = new Set(edges.filter(edge => edge.from === selected || edge.to === selected).flatMap(edge => [edge.from, edge.to]))

  return <div className="wb-map-wrapper">
    <div className="wb-map-tools" aria-label="Map zoom controls">
      <button type="button" className="ghost" aria-label="Zoom out" disabled={zoom<=.45} onClick={()=>setZoom(z=>Math.max(.45,z-.15))}>−</button>
      <span>{Math.round(zoom*100)}%</span>
      <button type="button" className="ghost" aria-label="Zoom in" disabled={zoom>=2} onClick={()=>setZoom(z=>Math.min(2,z+.15))}>+</button>
      <button type="button" className="ghost" onClick={()=>{const available=canvas.current?.clientWidth??width;setZoom(Math.max(.45,Math.min(1,(available-12)/width)))}}>Fit width</button>
      <button type="button" className="ghost" onClick={()=>setZoom(1)}>Reset zoom</button>
    </div>
    <div ref={canvas} className="architecture-canvas" tabIndex={0} aria-label="Scrollable architecture map">
    <svg width={Math.round(width*zoom)} height={Math.round(height*zoom)} viewBox={`0 0 ${width} ${height}`} aria-label="Site architecture grouped by technology domain">
      <defs><marker id={arrow} markerWidth="9" markerHeight="9" refX="8" refY="4" orient="auto"><path d="M0 0 L8 4 L0 8" fill="none" stroke="context-stroke" strokeWidth="1.5" /></marker></defs>
      {lanes.map(({ domain }, column) => <g key={domain}>
        <rect className="architecture-lane" x={12 + column * columnGap} y={12} width={214} height={height - 24} rx={10} />
        <text className="architecture-lane-label" x={25 + column * columnGap} y={41}>{domains[domain]}</text>
      </g>)}
      {edges.map(edge => {
        const a = positions.get(edge.from)
        const b = positions.get(edge.to)
        if (!a || !b) return null
        const sameLane = a.column === b.column
        const leftToRight = a.column <= b.column
        const start = a.x + (leftToRight ? nodeWidth : 0)
        const end = b.x + (leftToRight && !sameLane ? 0 : nodeWidth)
        const mid = sameLane ? start + 18 : (start + end) / 2
        const relevant = !selected || edge.from === selected || edge.to === selected
        const sourceY = a.y + 28
        const targetY = b.y + 28
        return <path key={edge.id} d={`M ${start},${sourceY} C ${mid},${sourceY} ${mid},${targetY} ${end},${targetY}`}
          className={`architecture-edge ${relevant ? '' : 'dimmed'}`} strokeDasharray={edge.verification === 'verified' ? undefined : '6 4'} markerEnd={`url(#${arrow})`}>
          <title>{relationLabel(edge.relation)} · {edge.verification}</title>
        </path>
      })}
      {nodes.map(node => {
        const { x, y } = positions.get(node.id)!
        const label = node.label.length > 22 ? node.label.slice(0, 21) + '…' : node.label
        return <g key={node.id} role="button" tabIndex={0} aria-label={node.label} aria-pressed={selected === node.id}
          className={`architecture-node ${selected === node.id ? 'active' : selected && !activeNodes.has(node.id) ? 'dimmed' : ''}`}
          onClick={() => onSelect(node.id)} onKeyDown={event => {
            if (event.key === 'Enter' || event.key === ' ') {
              event.preventDefault()
              onSelect(node.id)
            }
          }}>
          <rect x={x} y={y} width={nodeWidth} height={56} rx={7} />
          <text x={x + 10} y={y + 23}>{label}</text>
          <text className="wb-node-state" x={x + 10} y={y + 41}>{node.state} · {node.id.slice(0,8)}</text>
          <title>{node.label} · {node.state} · {node.id}</title>
        </g>
      })}
    </svg>
  </div></div>
}
