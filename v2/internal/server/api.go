package server

import (
 "context"
 "encoding/json"
 "errors"
 "log/slog"
 "net/http"
 "regexp"
 "strings"
 "time"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
 "github.com/elkarto91/operary2.0/v2/internal/store"
)

// ReadStore enables isolated request tests and safe dependency injection.
type ReadStore interface {
 Ping(context.Context) error
 Me(context.Context,identity.Principal,string)(store.Actor,error)
 Sites(context.Context,identity.Principal,string)([]store.Site,error)
}
var tenantUUID=regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[1-8][a-fA-F0-9]{3}-[89abAB][a-fA-F0-9]{3}-[a-fA-F0-9]{12}$`)

func installRoutes(mux *http.ServeMux,verifier *identity.Verifier,database ReadStore,logger *slog.Logger) {
 mux.HandleFunc("GET /api/v2/me",secureHandler(verifier,database,logger,func(ctx context.Context,p identity.Principal,tenant string)(any,error){
   return database.Me(ctx,p,tenant)
 }))
 mux.HandleFunc("GET /api/v2/sites",secureHandler(verifier,database,logger,func(ctx context.Context,p identity.Principal,tenant string)(any,error){
   return database.Sites(ctx,p,tenant)
 }))
 installSiteAtlasRoutes(mux,verifier,database,logger)
 installGraphNavigationRoutes(mux,verifier,database,logger)
 installEstateRoutes(mux,verifier,database,logger)
 installExecutionRoutes(mux,verifier,database,logger)
 installCanonicalExplorerRoutes(mux,verifier,database,logger)
 installRelationshipDesignerRoutes(mux,verifier,database,logger)
}

type fetcher func(context.Context,identity.Principal,string)(any,error)
func secureHandler(verifier *identity.Verifier,database ReadStore,logger *slog.Logger,fetch fetcher)http.HandlerFunc{
 return func(w http.ResponseWriter,r *http.Request){
  if verifier==nil || database==nil {writeError(w,503,"dependencies_not_configured",requestID(r));return}
  auth:=r.Header.Get("Authorization")
  if !strings.HasPrefix(auth,"Bearer ") {writeError(w,401,"unauthenticated",requestID(r));return}
  principal,err:=verifier.Verify(strings.TrimPrefix(auth,"Bearer "))
  if err!=nil {writeError(w,401,"unauthenticated",requestID(r));return}
  tenant:=r.Header.Get("X-Operary-Tenant")
  if !tenantUUID.MatchString(tenant){writeError(w,400,"invalid_tenant_selector",requestID(r));return}
  ctx,cancel:=context.WithTimeout(r.Context(),3*time.Second);defer cancel()
  result,err:=fetch(ctx,principal,tenant)
  if err!=nil {
   if errors.Is(err,store.ErrUnauthorised){writeError(w,403,"forbidden",requestID(r));return}
   if errors.Is(err,store.ErrNotFound){writeError(w,404,"fmcg_template_not_configured",requestID(r));return}
   logger.Error("api.read_failed","request_id",requestID(r),"error_code","READ_FAILED")
   writeError(w,503,"temporary_failure",requestID(r));return
  }
  w.Header().Set("Content-Type","application/json")
  w.Header().Set("Cache-Control","no-store")
  if err:=json.NewEncoder(w).Encode(result);err!=nil{
    logger.Error("api.encode_failed","request_id",requestID(r),"error_code","ENCODE_FAILED")
  }
 }
}
