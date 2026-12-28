/** API contract for Operary v2: authenticated, tenant-selected, no token persistence. */
export interface EstateEntry { id: string; code: string; name: string }
export interface EstateOrganisation extends EstateEntry { industry_id: string; site_count: number }
export interface EstateLevel extends EstateEntry { organisation_id: string }
export interface EstateUnit extends EstateLevel { level_id: string; parent_id: string | null }
export interface EstateSite extends EstateEntry { organisation_id: string | null; unit_id: string | null }
export interface Estate {
  industries: EstateEntry[]
  organisations: EstateOrganisation[]
  levels: EstateLevel[]
  units: EstateUnit[]
  sites: EstateSite[]
}
export type EstateKind = 'industries' | 'organisations' | 'levels' | 'units'
export interface NewEstateEntry {
  code: string
  name: string
  industry_id?: string
  organisation_id?: string
  level_id?: string
  parent_id?: string | null
}

export interface SiteType {
  id: string
  code: string
  name: string
  version: number
  expected_technologies: string[]
}
export interface Capability { id: string; code: string; name: string }
export interface IndustryCatalog {
  template_id: string
  industry: string
  version: number
  site_types: SiteType[]
  capabilities: Capability[]
}
export interface ClassifiedSite {
  id: string
  code: string
  name: string
  classification: string
  primary_type: string
  capabilities: string[]
  recorded_deployments: number
}
export interface CreateSite {
  code: string
  name: string
  primary_type_code: string
  capabilities: string[]
}
export interface AreaRecord { id: string; code: string; name: string; kind: string; parent_id: string | null }
export interface EquipmentRecord { id: string; area_id: string; code: string; name: string; kind: string; evidence_state: string }
export interface DeploymentRecord {
  id: string; area_id: string | null; equipment_id: string | null
  instance_code: string; category: string; vendor: string; family: string; model: string
  version: string; evidence_state: string
}
export interface SiteStructure { site_id: string; areas: AreaRecord[]; equipment: EquipmentRecord[]; deployments: DeploymentRecord[] }
export interface NewArea { code: string; name: string; kind: string; parent_id?: string | null }
export interface NewEquipment { code: string; name: string; kind: string; area_id: string }
export interface NewDeployment {
 instance_code: string; category: string; vendor: string; family: string; model: string
 version: string; area_id?: string | null; equipment_id?: string | null
}
export interface GraphNode { id:string; entity_kind:string; entity_id:string; label:string; state:string }
export interface GraphEdge { id:string; from:string; to:string; relation:string; state:string; confidence:string; evidence_ref:string; verification:string }
export interface GraphView { site_id:string; nodes:GraphNode[]; edges:GraphEdge[]; partial?:boolean }
export interface GraphNavigationQuery {
  root?:string; direction?:'both'|'incoming'|'outgoing'; relation?:string; search?:string;
  entity_kind?:string; domain?:string; limit?:number; edge_limit?:number; node_cursor?:string; edge_cursor?:string
}
export interface GraphNavigationScope {
  mode:'site_page'|'focus'; direction:string; relation:string; search:string; entity_kind:string; domain:string; root:string;
  anchor_ids:string[]; node_limit:number; edge_limit:number; nodes_remaining:boolean; edges_remaining:boolean;
  next_node_cursor?:string; next_edge_cursor?:string; anchor_edges_complete:boolean; site_complete:boolean; unresolved_endpoints:number
}
export interface GraphNavigationResult extends GraphView { scope:GraphNavigationScope }
export interface NewRelation { from_kind:string; from_id:string; to_kind:string; to_id:string; relation:string; evidence_ref:string }
export interface ImpactPreview { root_id:string; direction:string; max_depth:number; affected:{node_id:string;label:string;depth:number;evidence:string;confidence:string}[]; unverified_edges:number; incomplete:boolean }
export interface EvidenceAssertionInput { edge_id:string;record_key:string;field:string;value:string }
export interface EvidenceImport {source_key:string;batch_key:string;assertions:EvidenceAssertionInput[]}
export interface EvidenceBatchResult {id:string;accepted:number;duplicate:boolean}
export interface EvidenceItem {id:string;edge_id:string;field:string;value:string;source_key:string;record_key:string;status:string;review_revision:number}
export interface EvidenceDecision {action:'accept'|'reject';reason:string;expected_revision:number}
export interface ChangeProposal {id:string;root_node_id:string;title:string;rationale:string;status:string}
export interface ChangeAssessment {id:string;revision:number;preview:ImpactPreview}
export interface IndustryRecord {id:string;code:string;name:string;version:number;status:string}
export interface CustomTypeInput {code:string;name:string;expected_areas:string[];expected_technologies:string[]}
export interface MockEventInput {site_id:string;source_key:string;event_id:string;correlation_key:string;condition_code:string;title:string}
export interface MockEventReceipt {event_id:string;case_id:string;case_state:string;qualification:string;duplicate:boolean}
export interface PlatformSite {id:string;code:string;name:string;status:string}
export interface ExecutionCase {id:string;site_id:string;case_number:number;title:string;correlation_key:string;state:string;version:number;source_events:number}
export interface CaseEvidenceRecord {id:string;work_id:string;type:string;summary:string;reference:string}
export interface CaseWork {id:string;title:string;status:string;assigned_to:string|null}
export interface CaseNote {id:string;kind:string;body:string}
export interface HandoverRecord {id:string;from:string;to:string;status:string;note:string}
export interface CaseDetail {id:string;site_id:string;state:string;version:number;work:CaseWork[];notes:CaseNote[];handovers:HandoverRecord[]}
export interface CaseWorkResult {case_id:string;state:string;version:number;id:string}
export interface ObligationObservation {id:string;obligation_id:string;status:string;source_version:string;recorded_at:string}
export interface ExternalObligation {id:string;kind:string;reference:string;status:string;observed_at:string|null}
export interface VerificationResult {state:string;version:number;decision_id:string}
export interface CaseInsight {condition:string;events:number;cases:number}
export interface InvestigationResult {id:string;hypothesis:string;outcome:string}
export interface ReplayReview {id:string;event_id:string;qualification:string}
export type AuthContext = { token: string; tenant: string }

export class ApiError extends Error {
  constructor(public readonly status: number, public readonly code: string) {
    super(code)
    this.name = 'ApiError'
  }
}
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i
export function validateTenant(tenant: string): boolean { return UUID.test(tenant) }
export function validateSite(input: CreateSite): string | null {
  if (!/^[A-Z0-9][A-Z0-9-]{1,39}$/.test(input.code)) return 'Use a 2–40 character uppercase site code (A–Z, 0–9, hyphen).'
  if (input.name.trim().length < 2 || input.name.trim().length > 160) return 'Site name must be 2–160 characters.'
  if (!input.primary_type_code) return 'Choose a primary site type.'
  if (input.capabilities.length < 1 || input.capabilities.length > 20) return 'Select at least one operational capability.'
  if (new Set(input.capabilities).size !== input.capabilities.length) return 'Duplicate capability.'
  return null
}
export interface ActorProfile { id:string; display_name:string; roles:string[] }
export type Fetch = typeof fetch
function sitePath(siteID: string): string {
  if (!validateTenant(siteID)) throw new Error("Invalid site ID")
  return `/api/v2/siteatlas/sites/${siteID}`
}
export function createClient(auth: AuthContext, http: Fetch = fetch, baseUrl = '') {
  if (!validateTenant(auth.tenant)) throw new Error('Invalid tenant ID')
  if (!auth.token.trim()) throw new Error('Authentication token required')
  const request = async <T>(path: string, method: 'GET'|'POST'|'PUT'='GET', data?: unknown, signal?: AbortSignal): Promise<T> => {
    const response = await http(baseUrl + path, {
      method,
      headers: {
        Authorization: `Bearer ${auth.token.trim()}`,
        'X-Operary-Tenant': auth.tenant,
        ...(data === undefined ? {} : {'Content-Type': 'application/json'}),
      },
      ...(data === undefined ? {} : {body: JSON.stringify(data)}),
      signal,
      cache: 'no-store',
      credentials: 'omit',
    })
    if (!response.ok) {
      const body = await response.json().catch(() => ({error: 'request_failed'})) as {error?: string}
      throw new ApiError(response.status, body.error || 'request_failed')
    }
    return await response.json() as T
  }
  return {
    me: (signal?:AbortSignal) => request<ActorProfile>('/api/v2/me','GET',undefined,signal),
    estate: (signal?: AbortSignal) => request<Estate>('/api/v2/siteatlas/estate', 'GET', undefined, signal),
    createEstateEntry: (kind: EstateKind, input: NewEstateEntry) => request<{id: string}>('/api/v2/siteatlas/estate/' + kind, 'POST', input),
    assignEstateSite: (site: string, organisation: string, unit: string | null) => request<{id: string}>(
      '/api/v2/siteatlas/estate/sites/' + encodeURIComponent(site), 'PUT', { organisation_id: organisation, unit_id: unit },
    ),
    catalog: (signal?: AbortSignal) => request<IndustryCatalog>('/api/v2/siteatlas/industry-templates/fmcg', 'GET', undefined, signal),
    bootstrap: () => request<IndustryCatalog>('/api/v2/siteatlas/industry-templates/fmcg/bootstrap', 'POST'),
    sites: (signal?: AbortSignal) => request<ClassifiedSite[]>('/api/v2/siteatlas/sites', 'GET', undefined, signal),
    createSite: (site: CreateSite) => request<{id:string}>('/api/v2/siteatlas/sites', 'POST', site),
    structure: (siteID: string, signal?: AbortSignal) => request<SiteStructure>(sitePath(siteID) + '/structure', 'GET', undefined, signal),
    addArea: (siteID: string, area: NewArea) => request<AreaRecord>(sitePath(siteID) + '/areas','POST',area),
    addEquipment: (siteID: string, equipment: NewEquipment) => request<EquipmentRecord>(sitePath(siteID) + '/equipment','POST',equipment),
    addDeployment: (siteID: string, deployment: NewDeployment) => request<DeploymentRecord>(sitePath(siteID) + '/deployments','POST',deployment),
    graph: (siteID:string) => request<GraphView>(sitePath(siteID) + '/graph'),
    graphExplore: (siteID:string,query:GraphNavigationQuery={},signal?:AbortSignal) => {
      const params = new URLSearchParams()
      for(const [key,value] of Object.entries(query)) if(value!==undefined&&value!=='') params.set(key,String(value))
      return request<GraphNavigationResult>(sitePath(siteID)+'/graph/explore?'+params.toString(),'GET',undefined,signal)
    },
    addRelation: (siteID:string,relation:NewRelation) => request<GraphEdge>(sitePath(siteID) + '/relationships','POST',relation),
    impact: (siteID:string,root:string,direction:"upstream"|"downstream",depth:number) => request<ImpactPreview>(sitePath(siteID) + '/impact?root='+encodeURIComponent(root)+'&direction='+direction+'&depth='+depth),
    evidence: (siteID:string) => request<EvidenceItem[]>(sitePath(siteID)+'/evidence'),
    importEvidence: (siteID:string,payload:EvidenceImport) => request<EvidenceBatchResult>(sitePath(siteID)+'/evidence/import','POST',payload),
    decideEvidence: (siteID:string,assertionID:string,payload:EvidenceDecision) => request<{id:string;action:string;revision:number}>(sitePath(siteID)+'/evidence/'+encodeURIComponent(assertionID)+'/decide','POST',payload),
    changeProposals: (siteID:string) => request<ChangeProposal[]>(sitePath(siteID)+'/changes'),
    createChange: (siteID:string,data:{root_node_id:string;title:string;rationale:string}) => request<ChangeProposal>(sitePath(siteID)+'/changes','POST',data),
    assessChange: (siteID:string,proposalID:string,data:{direction:'upstream'|'downstream';depth:number}) => request<ChangeAssessment>(sitePath(siteID)+'/changes/'+encodeURIComponent(proposalID)+'/assess','POST',data),
    industryTemplates: () => request<IndustryRecord[]>('/api/v2/siteatlas/templates'),
    createIndustry: (data:{code:string;name:string}) => request<IndustryRecord>('/api/v2/siteatlas/templates','POST',data),
    addCustomSiteType: (templateID:string,data:CustomTypeInput) => request<{id:string;version_id:string;code:string;status:string}>('/api/v2/siteatlas/templates/'+encodeURIComponent(templateID)+'/types','POST',data),
    publishIndustry: (templateID:string) => request<IndustryRecord>('/api/v2/siteatlas/templates/'+encodeURIComponent(templateID)+'/publish','POST',{}),
    platformSites: () => request<PlatformSite[]>('/api/v2/sites'),
    mockEvent: (data:MockEventInput) => request<MockEventReceipt>('/api/v2/execution/mock-events','POST',data),
    executionCases: (siteID:string) => request<ExecutionCase[]>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases'),
    caseDetail: (siteID:string,caseID:string) => request<CaseDetail>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)),
    caseEvidence: (siteID:string,caseID:string) => request<CaseEvidenceRecord[]>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/evidence'),
    recordCaseEvidence: (siteID:string,caseID:string,data:{work_id:string;type:string;summary:string;reference:string}) => request<CaseEvidenceRecord>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/evidence','POST',data),
    caseCommand: (siteID:string,caseID:string,data:{action:string;expected_version:number;title?:string;work_id?:string;note?:string}) => request<CaseWorkResult>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/commands','POST',data),
    createShift: (siteID:string,data:{label:string;starts_at:string;ends_at:string}) => request<{id:string;label:string}>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/shifts','POST',data),
    createHandover: (siteID:string,caseID:string,data:{from_shift:string;to_shift:string;note:string}) => request<HandoverRecord>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/handovers','POST',data),
    acceptHandover: (siteID:string,caseID:string,handoverID:string) => request<HandoverRecord>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/handovers/'+encodeURIComponent(handoverID)+'/accept','POST',{}),
    obligations: (siteID:string,caseID:string) => request<ExternalObligation[]>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/obligations'),
    obligationHistory: (siteID:string,caseID:string) => request<ObligationObservation[]>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/obligation-history'),
    addObligation: (siteID:string,caseID:string,data:{system_kind:'QMS'|'CMMS';external_record_ref:string;obligation_kind:string}) => request<ExternalObligation>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/obligations','POST',data),
    syncObligation: (siteID:string,caseID:string,obligationID:string,data:{status:'SATISFIED'|'REJECTED'|'UNKNOWN';source_version:string}) => request<ExternalObligation>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/obligations/'+encodeURIComponent(obligationID)+'/sync','POST',data),
    verifyCase: (siteID:string,caseID:string,data:{action:'approve'|'reject'|'close';expected_version:number;reason:string}) => request<VerificationResult>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/verify','POST',data),
    investigate: (siteID:string,caseID:string,data:{hypothesis:string;evidence_ref:string}) => request<InvestigationResult>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/investigations','POST',data),
    replayReview: (siteID:string,caseID:string,data:{event_id:string;reason:string}) => request<ReplayReview>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/cases/'+encodeURIComponent(caseID)+'/replay-reviews','POST',data),
    caseInsights: (siteID:string) => request<CaseInsight[]>('/api/v2/execution/sites/'+encodeURIComponent(siteID)+'/insights'),
  }
}
export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.status) {
      case 401: return 'Your token is missing, expired or invalid. Reconnect with a valid signed token.'
      case 403: return 'Your account is not authorised for this tenant or action.'
      case 404: return error.code === 'fmcg_template_not_configured' ? 'FMCG has not been configured yet. An authorised tenant administrator can enable it.' : 'This case, site or record was not found in the selected tenant.'
      case 409: return error.code === 'site_code_conflict' ? 'This site code already exists. Choose a different code.' : 'A duplicate identifier or stale version caused a conflict. Refresh and retry after reviewing current state.'
      case 422: return 'Invalid input or an outstanding workflow requirement. Review the record, work evidence, handovers and external obligations.'
      case 503: return 'The service is unavailable. Try again after the API is ready.'
    }
    return `The service rejected the request (${error.status}).`
  }
  return error instanceof Error ? error.message : 'Unexpected request failure.'
}
