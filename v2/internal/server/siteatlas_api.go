package server

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "log/slog"
 "net/http"
 "strings"
 "time"
 "strconv"

 "github.com/lib/pq"
 "github.com/elkarto91/operary2.0/v2/internal/identity"
 "github.com/elkarto91/operary2.0/v2/internal/store"
)

type SiteAtlasService interface {
 GetFMCGCatalog(context.Context,identity.Principal,string)(store.SiteAtlasCatalog,error)
 BootstrapFMCG(context.Context,identity.Principal,string)(store.SiteAtlasCatalog,error)
 CreateFMCGSite(context.Context,identity.Principal,string,store.CreateSiteRequest)(store.CreatedSite,error)
 ListFMCGSites(context.Context,identity.Principal,string)([]store.ClassifiedSite,error)
 SiteStructure(context.Context,identity.Principal,string,string)(store.SiteStructure,error)
 AddArea(context.Context,identity.Principal,string,string,store.NewArea)(store.AreaRecord,error)
 AddEquipment(context.Context,identity.Principal,string,string,store.NewEquipment)(store.EquipmentRecord,error)
 AddDeployment(context.Context,identity.Principal,string,string,store.NewDeployment)(store.DeploymentRecord,error)
 AddRelation(context.Context,identity.Principal,string,string,store.NewRelation)(store.GraphEdge,error)
 Graph(context.Context,identity.Principal,string,string)(store.GraphView,error)
 ImpactPreview(context.Context,identity.Principal,string,string,string,string,int)(store.ImpactPreview,error)
 ImportEvidence(context.Context,identity.Principal,string,string,store.ImportEvidenceRequest)(store.EvidenceBatchResult,error)
 EvidenceQueue(context.Context,identity.Principal,string,string)([]store.EvidenceQueueItem,error)
 DecideEvidence(context.Context,identity.Principal,string,string,string,store.EvidenceDecisionRequest)(store.EvidenceDecision,error)
 CreateChangeProposal(context.Context,identity.Principal,string,string,store.ChangeProposalInput)(store.ChangeProposal,error)
 ListChangeProposals(context.Context,identity.Principal,string,string)([]store.ChangeProposal,error)
 RecordAssessment(context.Context,identity.Principal,string,string,string,string,int)(store.ChangeAssessment,error)
 CreateIndustryDraft(context.Context,identity.Principal,string,string,string)(store.IndustryTemplateRecord,error)
 ListIndustryTemplates(context.Context,identity.Principal,string)([]store.IndustryTemplateRecord,error)
 AddCustomSiteType(context.Context,identity.Principal,string,string,store.CustomSiteTypeInput)(store.CustomSiteTypeRecord,error)
 PublishIndustryTemplate(context.Context,identity.Principal,string,string)(store.IndustryTemplateRecord,error)
}
func installSiteAtlasRoutes(mux *http.ServeMux,v *identity.Verifier,db ReadStore,log *slog.Logger){
 atlas,ok:=db.(SiteAtlasService);if !ok{return}
 mux.HandleFunc("GET /api/v2/siteatlas/industry-templates/fmcg",secureHandler(v,db,log,func(ctx context.Context,p identity.Principal,t string)(any,error){
  return atlas.GetFMCGCatalog(ctx,p,t)
 }))
 mux.HandleFunc("POST /api/v2/siteatlas/industry-templates/fmcg/bootstrap",secureHandler(v,db,log,func(ctx context.Context,p identity.Principal,t string)(any,error){
  return atlas.BootstrapFMCG(ctx,p,t)
 }))
 mux.HandleFunc("GET /api/v2/siteatlas/sites",secureHandler(v,db,log,func(ctx context.Context,p identity.Principal,t string)(any,error){
  return atlas.ListFMCGSites(ctx,p,t)
 }))
 mux.HandleFunc("GET /api/v2/siteatlas/sites/{siteID}/structure",func(w http.ResponseWriter,r *http.Request){
  securedLandscape(w,r,v,log,func(ctx context.Context,p identity.Principal,t,siteID string)(any,error){
   return atlas.SiteStructure(ctx,p,t,siteID)
  })
 })
 mux.HandleFunc("POST /api/v2/siteatlas/sites/{siteID}/areas",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,siteID string,raw []byte)(any,error){
   var data store.NewArea;if err:=json.Unmarshal(raw,&data);err!=nil{return nil,store.ErrBadInput}
   return atlas.AddArea(ctx,p,t,siteID,data)
  })
 })
 mux.HandleFunc("POST /api/v2/siteatlas/sites/{siteID}/equipment",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,siteID string,raw []byte)(any,error){
   var data store.NewEquipment;if err:=json.Unmarshal(raw,&data);err!=nil{return nil,store.ErrBadInput}
   return atlas.AddEquipment(ctx,p,t,siteID,data)
  })
 })
 mux.HandleFunc("POST /api/v2/siteatlas/sites/{siteID}/deployments",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,siteID string,raw []byte)(any,error){
   var data store.NewDeployment;if err:=json.Unmarshal(raw,&data);err!=nil{return nil,store.ErrBadInput}
   return atlas.AddDeployment(ctx,p,t,siteID,data)
  })
 })
 mux.HandleFunc("GET /api/v2/siteatlas/sites/{siteID}/graph",func(w http.ResponseWriter,r *http.Request){
  securedLandscape(w,r,v,log,func(ctx context.Context,p identity.Principal,t,id string)(any,error){return atlas.Graph(ctx,p,t,id)})
 })
 mux.HandleFunc("GET /api/v2/siteatlas/sites/{siteID}/impact",func(w http.ResponseWriter,r *http.Request){
  principal,tenant,ok:=scopedLandscapeIdentity(w,r,v);if !ok{return}
  depth,err:=strconv.Atoi(r.URL.Query().Get("depth"));if err!=nil{writeError(w,422,"invalid_graph_depth",requestID(r));return}
  ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
  result,err:=atlas.ImpactPreview(ctx,principal,tenant,r.PathValue("siteID"),r.URL.Query().Get("root"),r.URL.Query().Get("direction"),depth)
  if err!=nil{siteAtlasError(w,r,log,err);return}
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store")
  _=json.NewEncoder(w).Encode(result)
 })
 mux.HandleFunc("POST /api/v2/siteatlas/sites/{siteID}/relationships",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,id string,raw []byte)(any,error){
   var in store.NewRelation;if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return atlas.AddRelation(ctx,p,t,id,in)
  })
 })
 mux.HandleFunc("GET /api/v2/siteatlas/sites/{siteID}/evidence",func(w http.ResponseWriter,r *http.Request){
  securedLandscape(w,r,v,log,func(ctx context.Context,p identity.Principal,t,id string)(any,error){
   return atlas.EvidenceQueue(ctx,p,t,id)
  })
 })
 mux.HandleFunc("POST /api/v2/siteatlas/sites/{siteID}/evidence/import",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,id string,raw []byte)(any,error){
   var in store.ImportEvidenceRequest
   if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return atlas.ImportEvidence(ctx,p,t,id,in)
  })
 })
 mux.HandleFunc("POST /api/v2/siteatlas/sites/{siteID}/evidence/{assertionID}/decide",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,id string,raw []byte)(any,error){
   var in store.EvidenceDecisionRequest
   if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return atlas.DecideEvidence(ctx,p,t,id,r.PathValue("assertionID"),in)
  })
 })
 mux.HandleFunc("GET /api/v2/siteatlas/sites/{siteID}/changes",func(w http.ResponseWriter,r *http.Request){
  securedLandscape(w,r,v,log,func(ctx context.Context,p identity.Principal,t,id string)(any,error){return atlas.ListChangeProposals(ctx,p,t,id)})
 })
 mux.HandleFunc("POST /api/v2/siteatlas/sites/{siteID}/changes",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,id string,raw []byte)(any,error){
   var in store.ChangeProposalInput;if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return atlas.CreateChangeProposal(ctx,p,t,id,in)
  })
 })
 mux.HandleFunc("POST /api/v2/siteatlas/sites/{siteID}/changes/{proposalID}/assess",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,id string,raw []byte)(any,error){
   var in struct{Direction string `json:"direction"`; Depth int `json:"depth"`}
   if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return atlas.RecordAssessment(ctx,p,t,id,r.PathValue("proposalID"),in.Direction,in.Depth)
  })
 })
 mux.HandleFunc("GET /api/v2/siteatlas/templates",secureHandler(v,db,log,func(ctx context.Context,p identity.Principal,t string)(any,error){
  return atlas.ListIndustryTemplates(ctx,p,t)
 }))
 mux.HandleFunc("POST /api/v2/siteatlas/templates",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,_ string,raw []byte)(any,error){
   var in struct{Code string `json:"code"`;Name string `json:"name"`}
   if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return atlas.CreateIndustryDraft(ctx,p,t,in.Code,in.Name)
  })
 })
 mux.HandleFunc("POST /api/v2/siteatlas/templates/{siteID}/types",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,templateID string,raw []byte)(any,error){
   var in store.CustomSiteTypeInput;if json.Unmarshal(raw,&in)!=nil{return nil,store.ErrBadInput}
   return atlas.AddCustomSiteType(ctx,p,t,templateID,in)
  })
 })
 mux.HandleFunc("POST /api/v2/siteatlas/templates/{siteID}/publish",func(w http.ResponseWriter,r *http.Request){
  securedLandscapeWrite(w,r,v,log,func(ctx context.Context,p identity.Principal,t,templateID string,_ []byte)(any,error){
   return atlas.PublishIndustryTemplate(ctx,p,t,templateID)
  })
 })
 mux.HandleFunc("POST /api/v2/siteatlas/sites",func(w http.ResponseWriter,r *http.Request){
  if v==nil||db==nil{writeError(w,503,"dependencies_not_configured",requestID(r));return}
  auth:=r.Header.Get("Authorization")
  if !strings.HasPrefix(auth,"Bearer "){writeError(w,401,"unauthenticated",requestID(r));return}
  principal,err:=v.Verify(strings.TrimPrefix(auth,"Bearer "))
  if err!=nil{writeError(w,401,"unauthenticated",requestID(r));return}
  tenant:=r.Header.Get("X-Operary-Tenant")
  if !tenantUUID.MatchString(tenant){writeError(w,400,"invalid_tenant_selector",requestID(r));return}
  if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")),"application/json"){
   writeError(w,415,"json_required",requestID(r));return
  }
  var req store.CreateSiteRequest
  dec:=json.NewDecoder(io.LimitReader(r.Body,32<<10))
  dec.DisallowUnknownFields()
  if err=dec.Decode(&req);err!=nil{writeError(w,400,"invalid_json",requestID(r));return}
  var extra any
  if err=dec.Decode(&extra);err!=io.EOF{writeError(w,400,"invalid_json",requestID(r));return}
  ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
  result,err:=atlas.CreateFMCGSite(ctx,principal,tenant,req)
  if err!=nil {siteAtlasError(w,r,log,err);return}
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store")
  w.WriteHeader(http.StatusCreated)
  if err=json.NewEncoder(w).Encode(result);err!=nil{
   log.Error("siteatlas.write_encode_failed","request_id",requestID(r),"error_code","ENCODE_FAILED")
  }
 })
}
func siteAtlasError(w http.ResponseWriter,r *http.Request,log *slog.Logger,err error){
 switch{
 case errors.Is(err,store.ErrUnauthorised):writeError(w,403,"forbidden",requestID(r))
 case errors.Is(err,store.ErrBadInput):writeError(w,422,"invalid_site_configuration",requestID(r))
 case errors.Is(err,store.ErrNotFound):writeError(w,404,"resource_not_found",requestID(r))
 case errors.Is(err,store.ErrVersionConflict):writeError(w,409,"version_conflict",requestID(r))
 case errors.Is(err,store.ErrSourceConflict):writeError(w,409,"source_batch_conflict",requestID(r))
 default:
  var pqErr *pq.Error
  if errors.As(err,&pqErr)&&string(pqErr.Code)=="23503"{
   writeError(w,422,"invalid_site_reference",requestID(r));return
  }
  if errors.As(err,&pqErr)&&string(pqErr.Code)=="23505"{
   writeError(w,409,"unique_constraint_conflict",requestID(r));return
  }
  log.Error("siteatlas.write_failed","request_id",requestID(r),"error_code","SITEATLAS_WRITE_FAILED")
  writeError(w,503,"temporary_failure",requestID(r))
 }
}

type landscapeRead func(context.Context,identity.Principal,string,string)(any,error)
type landscapeWrite func(context.Context,identity.Principal,string,string,[]byte)(any,error)

func scopedLandscapeIdentity(w http.ResponseWriter,r *http.Request,v *identity.Verifier)(identity.Principal,string,bool){
 if v==nil{writeError(w,503,"dependencies_not_configured",requestID(r));return identity.Principal{},"",false}
 auth:=r.Header.Get("Authorization")
 if !strings.HasPrefix(auth,"Bearer "){writeError(w,401,"unauthenticated",requestID(r));return identity.Principal{},"",false}
 principal,err:=v.Verify(strings.TrimPrefix(auth,"Bearer "))
 if err!=nil{writeError(w,401,"unauthenticated",requestID(r));return identity.Principal{},"",false}
 tenant:=r.Header.Get("X-Operary-Tenant")
 if !tenantUUID.MatchString(tenant){writeError(w,400,"invalid_tenant_selector",requestID(r));return identity.Principal{},"",false}
 return principal,tenant,true
}
func securedLandscape(w http.ResponseWriter,r *http.Request,v *identity.Verifier,log *slog.Logger,read landscapeRead){
 principal,tenant,ok:=scopedLandscapeIdentity(w,r,v);if !ok{return}
 ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
 result,err:=read(ctx,principal,tenant,r.PathValue("siteID"))
 if err!=nil{siteAtlasError(w,r,log,err);return}
 w.Header().Set("Content-Type","application/json")
 w.Header().Set("Cache-Control","no-store")
 if err=json.NewEncoder(w).Encode(result);err!=nil{
  log.Error("siteatlas.read_encode_failed","request_id",requestID(r),"error_code","ENCODE_FAILED")
 }
}
func securedLandscapeWrite(w http.ResponseWriter,r *http.Request,v *identity.Verifier,log *slog.Logger,write landscapeWrite){
 principal,tenant,ok:=scopedLandscapeIdentity(w,r,v);if !ok{return}
 if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")),"application/json"){
  writeError(w,415,"json_required",requestID(r));return
 }
 // A small, bounded payload: a landscape record is not a source-document import.
 raw,err:=io.ReadAll(io.LimitReader(r.Body,(32<<10)+1))
 if err!=nil || len(raw)>32<<10 || !json.Valid(raw){
  writeError(w,400,"invalid_json",requestID(r));return
 }
 ctx,cancel:=context.WithTimeout(r.Context(),4*time.Second);defer cancel()
 result,err:=write(ctx,principal,tenant,r.PathValue("siteID"),raw)
 if err!=nil{siteAtlasError(w,r,log,err);return}
 w.Header().Set("Content-Type","application/json")
 w.Header().Set("Cache-Control","no-store")
 w.WriteHeader(http.StatusCreated)
 if err=json.NewEncoder(w).Encode(result);err!=nil{
  log.Error("siteatlas.write_encode_failed","request_id",requestID(r),"error_code","ENCODE_FAILED")
 }
}
