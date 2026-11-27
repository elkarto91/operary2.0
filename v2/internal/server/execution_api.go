package server

import (
 "context"
 "encoding/json"
 "log/slog"
 "net/http"
 "time"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
 "github.com/elkarto91/operary2.0/v2/internal/store"
)
type ExecutionReadStore interface{
 AcceptMockEvent(context.Context,identity.Principal,string,store.MockSourceEventInput)(store.ExecutionIntakeReceipt,error)
 ExecutionCases(context.Context,identity.Principal,string,string)([]store.ResolutionCaseSummary,error)
 CaseDetail(context.Context,identity.Principal,string,string,string)(store.CaseDetail,error)
 CaseCommand(context.Context,identity.Principal,string,string,string,store.CaseCommand)(store.WorkResult,error)
 CreateShift(context.Context,identity.Principal,string,string,string,time.Time,time.Time)(store.ShiftRecord,error)
 CreateHandover(context.Context,identity.Principal,string,string,string,string,string,string)(store.HandoverRecord,error)
 AcceptHandover(context.Context,identity.Principal,string,string,string,string)(store.HandoverRecord,error)
 AddMockObligation(context.Context,identity.Principal,string,string,string,store.ObligationInput)(store.ExternalObligation,error)
 SyncMockObligation(context.Context,identity.Principal,string,string,string,string,store.ObligationSync)(store.ExternalObligation,error)
 Obligations(context.Context,identity.Principal,string,string,string)([]store.ExternalObligation,error)
 ObligationHistory(context.Context,identity.Principal,string,string,string)([]store.ObligationObservation,error)
 VerifyCase(context.Context,identity.Principal,string,string,string,store.VerificationCommand)(store.VerificationResult,error)
 AddInvestigation(context.Context,identity.Principal,string,string,string,store.InvestigationInput)(store.InvestigationRecord,error)
 ReplayReview(context.Context,identity.Principal,string,string,string,store.ReplayReviewInput)(store.ReplayReview,error)
 CaseInsights(context.Context,identity.Principal,string,string)([]store.CaseInsight,error)
 RecordCaseEvidence(context.Context,identity.Principal,string,string,string,store.CaseEvidenceInput)(store.CaseEvidenceRecord,error)
 CaseEvidence(context.Context,identity.Principal,string,string,string)([]store.CaseEvidenceRecord,error)
}
func installExecutionRoutes(mux *http.ServeMux,v *identity.Verifier,db ReadStore,log *slog.Logger){
 execution,ok:=db.(ExecutionReadStore);if !ok{return}
 mux.HandleFunc("POST /api/v2/execution/mock-events",func(w http.ResponseWriter,r *http.Request){
  // Reuse verified principal/tenant and small, bounded JSON body; no OT ingress enabled.
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,tenant,_ string,raw []byte)(any,error){
   var input store.MockSourceEventInput
   if json.Unmarshal(raw,&input)!=nil{return nil,store.ErrBadInput}
   return execution.AcceptMockEvent(ctx,p,tenant,input)
  })
 })
 mux.HandleFunc("GET /api/v2/execution/sites/{siteID}/cases",func(w http.ResponseWriter,r *http.Request){
  securedLandscape(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string)(any,error){
   return execution.ExecutionCases(ctx,p,t,site)
  })
 })

 mux.HandleFunc("GET /api/v2/execution/sites/{siteID}/cases/{caseID}",func(w http.ResponseWriter,r *http.Request){
  securedLandscape(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string)(any,error){
   return execution.CaseDetail(ctx,p,t,site,r.PathValue("caseID"))
  })
 })
 mux.HandleFunc("POST /api/v2/execution/sites/{siteID}/cases/{caseID}/commands",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string,raw []byte)(any,error){
   var in store.CaseCommand;if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return execution.CaseCommand(ctx,p,t,site,r.PathValue("caseID"),in)
  })
 })
 mux.HandleFunc("POST /api/v2/execution/sites/{siteID}/shifts",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string,raw []byte)(any,error){
   var in struct{Label string `json:"label"`;StartsAt time.Time `json:"starts_at"`;EndsAt time.Time `json:"ends_at"`}
   if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return execution.CreateShift(ctx,p,t,site,in.Label,in.StartsAt,in.EndsAt)
  })
 })
 mux.HandleFunc("POST /api/v2/execution/sites/{siteID}/cases/{caseID}/handovers",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string,raw []byte)(any,error){
   var in struct{FromShift string `json:"from_shift"`;ToShift string `json:"to_shift"`;Note string `json:"note"`}
   if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return execution.CreateHandover(ctx,p,t,site,r.PathValue("caseID"),in.FromShift,in.ToShift,in.Note)
  })
 })
 mux.HandleFunc("POST /api/v2/execution/sites/{siteID}/cases/{caseID}/handovers/{handoverID}/accept",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string,_ []byte)(any,error){
   return execution.AcceptHandover(ctx,p,t,site,r.PathValue("caseID"),r.PathValue("handoverID"))
  })
 })
 mux.HandleFunc("GET /api/v2/execution/sites/{siteID}/cases/{caseID}/obligations",func(w http.ResponseWriter,r *http.Request){
  securedLandscape(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string)(any,error){
   return execution.Obligations(ctx,p,t,site,r.PathValue("caseID"))
  })
 })
 mux.HandleFunc("GET /api/v2/execution/sites/{siteID}/cases/{caseID}/obligation-history",func(w http.ResponseWriter,r *http.Request){
  securedLandscape(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string)(any,error){
   return execution.ObligationHistory(ctx,p,t,site,r.PathValue("caseID"))
  })
 })
 mux.HandleFunc("POST /api/v2/execution/sites/{siteID}/cases/{caseID}/obligations",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string,raw []byte)(any,error){
   var in store.ObligationInput;if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return execution.AddMockObligation(ctx,p,t,site,r.PathValue("caseID"),in)
  })
 })
 mux.HandleFunc("POST /api/v2/execution/sites/{siteID}/cases/{caseID}/obligations/{obligationID}/sync",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string,raw []byte)(any,error){
   var in store.ObligationSync;if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return execution.SyncMockObligation(ctx,p,t,site,r.PathValue("caseID"),r.PathValue("obligationID"),in)
  })
 })
 mux.HandleFunc("POST /api/v2/execution/sites/{siteID}/cases/{caseID}/verify",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string,raw []byte)(any,error){
   var in store.VerificationCommand;if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return execution.VerifyCase(ctx,p,t,site,r.PathValue("caseID"),in)
  })
 })
 mux.HandleFunc("POST /api/v2/execution/sites/{siteID}/cases/{caseID}/investigations",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string,raw []byte)(any,error){
   var in store.InvestigationInput;if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return execution.AddInvestigation(ctx,p,t,site,r.PathValue("caseID"),in)
  })
 })
 mux.HandleFunc("POST /api/v2/execution/sites/{siteID}/cases/{caseID}/replay-reviews",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string,raw []byte)(any,error){
   var in store.ReplayReviewInput;if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return execution.ReplayReview(ctx,p,t,site,r.PathValue("caseID"),in)
  })
 })
 mux.HandleFunc("GET /api/v2/execution/sites/{siteID}/insights",func(w http.ResponseWriter,r *http.Request){
  securedLandscape(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string)(any,error){
   return execution.CaseInsights(ctx,p,t,site)
  })
 })
 mux.HandleFunc("GET /api/v2/execution/sites/{siteID}/cases/{caseID}/evidence",func(w http.ResponseWriter,r *http.Request){
  securedLandscape(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string)(any,error){
   return execution.CaseEvidence(ctx,p,t,site,r.PathValue("caseID"))
  })
 })
 mux.HandleFunc("POST /api/v2/execution/sites/{siteID}/cases/{caseID}/evidence",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,site string,raw []byte)(any,error){
   var in store.CaseEvidenceInput;if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return execution.RecordCaseEvidence(ctx,p,t,site,r.PathValue("caseID"),in)
  })
 })

}
