import { useState } from 'react'
import './demo-workspace.css'

const stages = [
  {
    label: 'Signal',
    title: 'Label inspection rejects a batch',
    summary: 'The inspection camera flags repeated label defects during a changeover. Two events correlate to one resolution case.',
    records: [
      { label: 'Source events', value: '2 correlated events', detail: 'Camera inspection · Packaging line 04' },
      { label: 'Resolution case', value: 'Case #104', detail: 'Label misalignment · Opened at 08:42' },
      { label: 'Replay review', value: 'Existing case retained', detail: 'A repeated event does not open another case' },
    ],
  },
  {
    label: 'Site context',
    title: 'Trace the affected equipment',
    summary: 'The camera sits downstream of the labeller. The dependency path helps the team decide where to inspect and what output to hold.',
    records: [
      { label: 'Upstream', value: 'Labeller L04', detail: 'Applies the label to the container' },
      { label: 'Inspection', value: 'Vision station V04', detail: 'Detects label position and alignment' },
      { label: 'Downstream', value: 'Reject gate R04', detail: 'Diverts suspect output for review' },
    ],
  },
  {
    label: 'Response',
    title: 'Assign work and hand over',
    summary: 'Operations holds the suspect output while maintenance checks the guide setting. The incoming shift accepts the open work.',
    records: [
      { label: 'Operations', value: 'Suspect output held', detail: 'Shift lead · Hold reference QA-104' },
      { label: 'Maintenance', value: 'Guide setting corrected', detail: 'Technician · Work reference MT-104' },
      { label: 'Shift handover', value: 'Accepted at 14:06', detail: 'Incoming lead · Sample review still pending' },
    ],
  },
  {
    label: 'Verification',
    title: 'Review the evidence and close',
    summary: 'Quality reviews the inspection samples and both simulated obligations. A separate authorized actor closes the case.',
    records: [
      { label: 'Inspection evidence', value: '20 samples passed', detail: 'Post-adjustment label position check' },
      { label: 'External obligations', value: 'Quality and maintenance satisfied', detail: 'Simulated QMS and CMMS records' },
      { label: 'Case decision', value: 'Closed at 15:18', detail: 'Independent quality review · Separate closure approval' },
    ],
  },
]

export default function DemoWorkspace({ onExit }: { onExit: () => void }) {
  const [step, setStep] = useState(0)
  const stage = stages[step]

  return (
    <div className="demo-workspace">
      <header className="demo-header">
        <img src="/brand/operary-lockup-dark.svg" width="165" height="48" alt="Operary" />
        <button className="ghost demo-exit" onClick={onExit}>Exit demo</button>
      </header>
      <main className="demo-main">
        <div className="demo-intro">
          <span className="demo-label">Synthetic demo · Riverside Packaging</span>
          <h1>Follow a packaging-line exception</h1>
          <p>Explore how a source event becomes a case, how site dependencies inform the response, and what it takes to verify closure.</p>
        </div>
        <nav className="demo-steps" aria-label="Case stages">
          {stages.map(({ label }, index) => (
            <button key={label} aria-pressed={step === index} onClick={() => setStep(index)}>
              <span aria-hidden="true">0{index + 1}</span> {label}
            </button>
          ))}
        </nav>
        <section className="demo-stage card" aria-labelledby="demo-stage-title">
          <div aria-live="polite">
            <span className="demo-label">Case #104 · {stage.label}</span>
            <h2 id="demo-stage-title">{stage.title}</h2>
            <p>{stage.summary}</p>
          </div>
          <dl className="demo-records">
            {stage.records.map(({ label, value, detail }) => (
              <div key={label}>
                <dt>{label}</dt>
                <dd><strong>{value}</strong><span>{detail}</span></dd>
              </div>
            ))}
          </dl>
          <div className="demo-actions">
            <button className="ghost" disabled={step === 0} onClick={() => setStep(step - 1)}>Previous stage</button>
            {step < stages.length - 1
              ? <button className="primary" onClick={() => setStep(step + 1)}>Next stage <span aria-hidden="true">→</span></button>
              : <button className="primary" onClick={() => setStep(0)}>Replay demo</button>}
          </div>
        </section>
        <p className="demo-disclosure">Fictional data. This read-only walkthrough runs in your browser without an API connection.</p>
      </main>
    </div>
  )
}
