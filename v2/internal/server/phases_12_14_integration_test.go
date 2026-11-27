//go:build integration

package server

import (
 "bytes"
 "encoding/json"
 "io"
 "log/slog"
 "net/http/httptest"
 "os"
 "testing"

 "github.com/elkarto91/operary2.0/v2/internal/store"
)
func TestPhases12Through14OnPostgreSQL(t *testing.T){
 dsn:=os.Getenv("OPERARY_TEST_DATABASE_URL");if dsn==""{t.Skip("needs disposable DB")}
 db,err:=store.Open(dsn);if err!=nil{t.Fatal(err)};defer db.Close()
 verifier,token:=verifierAndToken(t)
 router:=NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard,nil)),verifier,db)
 tenant:="aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
 call:=func(method,path string,in any)*httptest.ResponseRecorder{
  data,_:=json.Marshal(in);if in==nil{data=nil}
  req:=httptest.NewRequest(method,path,bytes.NewReader(data))
  req.Header.Set("Authorization","Bearer "+token);req.Header.Set("X-Operary-Tenant",tenant)
  if in!=nil{req.Header.Set("Content-Type","application/json")}
  w:=httptest.NewRecorder();router.ServeHTTP(w,req);return w
 }
 require:=func(r *httptest.ResponseRecorder,status int){t.Helper();if r.Code!=status{t.Fatalf("expected status %d, got %d: %s",status,r.Code,r.Body.String())}}
 list:=call("GET","/api/v2/siteatlas/sites",nil);require(list,200)
 var sites []store.ClassifiedSite
 if err=json.Unmarshal(list.Body.Bytes(),&sites);err!=nil{t.Fatal(err)}
 siteID:=""
 for _,s:=range sites{if s.Code=="DEMO-SITE-ALPHA-01"{siteID=s.ID}}
 if siteID==""{t.Fatal("missing prior synthetic fixture")}
 graphResp:=call("GET","/api/v2/siteatlas/sites/"+siteID+"/graph",nil);require(graphResp,200)
 var graph store.GraphView
 if err=json.Unmarshal(graphResp.Body.Bytes(),&graph);err!=nil{t.Fatal(err)}
 if len(graph.Nodes)==0{t.Fatal("graph nodes fixture missing")}
 // 12: proposal and immutable, explicitly incomplete assessment.
 proposalResp:=call("POST","/api/v2/siteatlas/sites/"+siteID+"/changes",map[string]any{
  "root_node_id":graph.Nodes[0].ID,"title":"Replace synthetic PLC","rationale":"Synthetic impact discovery only"})
 require(proposalResp,201)
 var proposal store.ChangeProposal
 if err=json.Unmarshal(proposalResp.Body.Bytes(),&proposal);err!=nil{t.Fatal(err)}
 if proposal.Status!="DRAFT"{t.Fatalf("proposal bypassed draft: %+v",proposal)}
 ass:=call("POST","/api/v2/siteatlas/sites/"+siteID+"/changes/"+proposal.ID+"/assess",map[string]any{
  "direction":"upstream","depth":2});require(ass,201)
 var assessment store.ChangeAssessment
 if err=json.Unmarshal(ass.Body.Bytes(),&assessment);err!=nil{t.Fatal(err)}
 if assessment.Revision!=1{t.Fatalf("invalid assessment version: %+v",assessment)}
 second:=call("POST","/api/v2/siteatlas/sites/"+siteID+"/changes/"+proposal.ID+"/assess",map[string]any{
  "direction":"upstream","depth":2});require(second,201)
 if err=json.Unmarshal(second.Body.Bytes(),&assessment);err!=nil{t.Fatal(err)}
 if assessment.Revision!=2{t.Fatal("assessment revision not incremented")}
 invalid:=call("POST","/api/v2/siteatlas/sites/"+siteID+"/changes/"+proposal.ID+"/assess",map[string]any{
  "direction":"upstream","depth":100});require(invalid,422)
 // 13: industry-neutral custom template with explicit draft/publish boundary.
 draftResp:=call("POST","/api/v2/siteatlas/templates",map[string]any{"code":"discrete-manufacturing","name":"Synthetic Discrete Manufacturing"});require(draftResp,201)
 var template store.IndustryTemplateRecord
 if err=json.Unmarshal(draftResp.Body.Bytes(),&template);err!=nil{t.Fatal(err)}
 if template.Status!="draft"{t.Fatal("template auto-published")}
 typeResp:=call("POST","/api/v2/siteatlas/templates/"+template.ID+"/types",map[string]any{
  "code":"assembly-site","name":"Assembly Site","expected_areas":[]string{"Assembly line"},
  "expected_technologies":[]string{"MES","PLC"}});require(typeResp,201)
 published:=call("POST","/api/v2/siteatlas/templates/"+template.ID+"/publish",map[string]any{});require(published,201)
 if err=json.Unmarshal(published.Body.Bytes(),&template);err!=nil{t.Fatal(err)}
 if template.Status!="published"{t.Fatal("publication state did not change")}
 duplicatePublish:=call("POST","/api/v2/siteatlas/templates/"+template.ID+"/publish",map[string]any{});require(duplicatePublish,422)
 forbiddenMutation:=call("POST","/api/v2/siteatlas/templates/"+template.ID+"/types",map[string]any{
  "code":"new-after-publish","name":"New Published Type","expected_areas":[]string{},
  "expected_technologies":[]string{}});require(forbiddenMutation,422)
 // 14: source event creates exactly one active qualified case, second correlated event links.
 event:=map[string]any{"site_id":siteID,"source_key":"synthetic-historian",
  "event_id":"ALARM-SIM-001","correlation_key":"LINE-A-TRIP","condition_code":"SIMULATED_STOP",
  "title":"Synthetic line-stop exception"}
 first:=call("POST","/api/v2/execution/mock-events",event);require(first,201)
 var receipt store.ExecutionIntakeReceipt
 if err=json.Unmarshal(first.Body.Bytes(),&receipt);err!=nil{t.Fatal(err)}
 if receipt.CaseID==""||receipt.CaseState!="QUALIFIED"||receipt.Duplicate{t.Fatalf("wrong initial receipt: %+v",receipt)}
 replay:=call("POST","/api/v2/execution/mock-events",event);require(replay,201)
 var again store.ExecutionIntakeReceipt
 if err=json.Unmarshal(replay.Body.Bytes(),&again);err!=nil{t.Fatal(err)}
 if !again.Duplicate||again.CaseID!=receipt.CaseID{t.Fatalf("replay created new case: %+v",again)}
 event["event_id"]="ALARM-SIM-002"
 correlated:=call("POST","/api/v2/execution/mock-events",event);require(correlated,201)
 var secondReceipt store.ExecutionIntakeReceipt
 if err=json.Unmarshal(correlated.Body.Bytes(),&secondReceipt);err!=nil{t.Fatal(err)}
 if secondReceipt.CaseID!=receipt.CaseID{t.Fatal("same correlation split into separate active cases")}
 cases:=call("GET","/api/v2/execution/sites/"+siteID+"/cases",nil);require(cases,200)
 var allCases []store.ResolutionCaseSummary
 if err=json.Unmarshal(cases.Body.Bytes(),&allCases);err!=nil{t.Fatal(err)}
 if len(allCases)!=1||allCases[0].Events!=2||allCases[0].State!="QUALIFIED"{t.Fatalf("case correlation incorrect: %s",cases.Body.String())}
 // Conflicting event replay is rejected even when original event ID matches.
 event["event_id"]="ALARM-SIM-001";event["condition_code"]="INCOMPATIBLE_CONDITION"
 conflict:=call("POST","/api/v2/execution/mock-events",event);require(conflict,409)
 // Independent Execution domain must operate on platform-only site identities.
 // The fixture deliberately has no SiteAtlas site_profile.
 standalone:="a7777777-7777-4777-8777-777777777777"
 independent:=map[string]any{"site_id":standalone,"source_key":"independent-simulator",
  "event_id":"INDEP-EVT-001","correlation_key":"INDEP-LINE-01",
  "condition_code":"SIMULATED_NOTICE","title":"Independent synthetic exception"}
 onlyExecution:=call("POST","/api/v2/execution/mock-events",independent);require(onlyExecution,201)
 independentCases:=call("GET","/api/v2/execution/sites/"+standalone+"/cases",nil);require(independentCases,200)
 var solo []store.ResolutionCaseSummary
 if err=json.Unmarshal(independentCases.Body.Bytes(),&solo);err!=nil{t.Fatal(err)}
 if len(solo)!=1||solo[0].State!="QUALIFIED"||solo[0].Events!=1{
  t.Fatalf("Execution depends on SiteAtlas or mis-correlated: %s",independentCases.Body.String())
 }
 // Reject caller-supplied cross-tenant site IDs even with a valid token.
 independent["site_id"]="b2222222-2222-4222-8222-222222222222"
 independent["event_id"]="INDEP-EVT-002"
 forbidden:=call("POST","/api/v2/execution/mock-events",independent);require(forbidden,404)
}
