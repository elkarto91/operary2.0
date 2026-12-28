import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import App from './App'
import { takeLocalDemoSession } from './local-demo-session'
import './brand-tokens.css'
import './styles.css'
import './brand-overrides.css'
import './site-landscape.css'
import './site-graph.css'
import './site-evidence.css'
import './site-intelligence.css'
import './execution-workflows.css'
import './architecture-workspace.css'
import './enterprise-workbench.css'

const element = document.getElementById('root')
if (!element) throw new Error('Missing application mount point')
createRoot(element).render(<StrictMode><App initialAuth={takeLocalDemoSession()} /></StrictMode>)
