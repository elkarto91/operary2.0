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
func TestEvidenceReconciliationOnPostgreSQL(t *testing.T){
 dsn:=os.Getenv("OPERARY_TEST_DATABASE_URL");if dsn==""{t.Skip("requires CI Postgres")}
 db,err:=store.Open(dsn);if err!=nil{t.Fatal(err)};defer db.Close()
 v,token:=verifierAndToken(t)
 h:=NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard,nil)),v,db)
 tenant:="aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
 call:=func(method,path string,body any)*httptest.ResponseRecorder{
  b,_:=json.Marshal(body);if body==nil{b=nil}
  req:=httptest.NewRequest(method,path,bytes.NewReader(b))
  req.Header.Set("Authorization","Bearer "+token)
  req.Header.Set("X-Operary-Tenant",tenant)
  if body!=nil{req.Header.Set("Content-Type","application/json")}
  w:=httptest.NewRecorder();h.ServeHTTP(w,req);return w
 }
 sites:=call("GET","/api/v2/siteatlas/sites",nil)
 var all []store.ClassifiedSite
 if err:=json.Unmarshal(sites.Body.Bytes(),&all);err!=nil{t.Fatal(err)}
 var siteID,site2 string
 for _,x:=range all{if x.Code=="DEMO-SITE-ALPHA-01"{siteID=x.ID};if x.Code=="DEMO-SECOND-SITE"{site2=x.ID}}
 if siteID==""||site2==""{t.Fatal("graph fixture sites required")}
 prefix:="/api/v2/siteatlas/sites/"+siteID
 g:=call("GET",prefix+"/graph",nil)
 var graph store.GraphView
 if err:=json.Unmarshal(g.Body.Bytes(),&graph);err!=nil{t.Fatal(err)}
 if len(graph.Edges)<2{t.Fatalf("graph fixture links missing: %s",g.Body.String())}
 edge:=graph.Edges[0].ID
 import1:=map[string]any{"source_key":"synthetic-cmdb","batch_key":"BATCH-001","assertions":[]map[string]any{{"edge_id":edge,"record_key":"record-001","field":"criticality","value":"high"}}}
 first:=call("POST",prefix+"/evidence/import",import1)
 if first.Code!=201{t.Fatalf("first import rejected: %d %s",first.Code,first.Body.String())}
 again:=call("POST",prefix+"/evidence/import",import1)
 if again.Code!=201||!bytes.Contains(again.Body.Bytes(),[]byte(`"duplicate":true`)){t.Fatalf("import not idempotent: %d %s",again.Code,again.Body.String())}
 payloadChanged:=map[string]any{"source_key":"synthetic-cmdb","batch_key":"BATCH-001","assertions":[]map[string]any{{"edge_id":edge,"record_key":"record-001","field":"criticality","value":"low"}}}
 if changed:=call("POST",prefix+"/evidence/import",payloadChanged);changed.Code!=409{t.Fatalf("batch conflict not rejected: %d %s",changed.Code,changed.Body.String())}
 queue:=call("GET",prefix+"/evidence",nil)
 var items []store.EvidenceQueueItem
 if err:=json.Unmarshal(queue.Body.Bytes(),&items);err!=nil{t.Fatal(err)}
 if len(items)!=1||items[0].Status!="candidate"||items[0].ReviewRevision!=0{t.Fatalf("staging invalid: %s",queue.Body.String())}
 badRevision:=call("POST",prefix+"/evidence/"+items[0].ID+"/decide",map[string]any{"action":"accept","reason":"Synthetic source review","expected_revision":10})
 if badRevision.Code!=409{t.Fatalf("optimistic revision guard broken: %d %s",badRevision.Code,badRevision.Body.String())}
 approved:=call("POST",prefix+"/evidence/"+items[0].ID+"/decide",map[string]any{"action":"accept","reason":"Synthetic source review","expected_revision":0})
 if approved.Code!=201{t.Fatalf("decision failed: %d %s",approved.Code,approved.Body.String())}
 if secondApproval:=call("POST",prefix+"/evidence/"+items[0].ID+"/decide",map[string]any{"action":"accept","reason":"Duplicate review","expected_revision":0});secondApproval.Code!=409{t.Fatalf("stale approval duplicated: %d",secondApproval.Code)}
 secondBatch:=map[string]any{"source_key":"synthetic-cmdb","batch_key":"BATCH-002","assertions":[]map[string]any{{"edge_id":edge,"record_key":"record-002","field":"criticality","value":"low"}}}
 if second:=call("POST",prefix+"/evidence/import",secondBatch);second.Code!=201{t.Fatalf("competing assertion import: %d %s",second.Code,second.Body.String())}
 queue=call("GET",prefix+"/evidence",nil)
 if err:=json.Unmarshal(queue.Body.Bytes(),&items);err!=nil{t.Fatal(err)}
 if len(items)!=2||items[0].Status!="accepted"||items[1].Status!="conflicted"||items[1].ReviewRevision!=1{
  t.Fatalf("conflict classification wrong: %s",queue.Body.String())
 }
 rejected:=call("POST",prefix+"/evidence/"+items[1].ID+"/decide",map[string]any{"action":"reject","reason":"Conflicts with accepted synthetic source","expected_revision":1})
 if rejected.Code!=201{t.Fatalf("rejected decision failed: %d %s",rejected.Code,rejected.Body.String())}
 after:=call("GET",prefix+"/evidence",nil)
 if !bytes.Contains(after.Body.Bytes(),[]byte(`"status":"rejected"`)){t.Fatalf("rejected assertion not represented: %s",after.Body.String())}
 // No fabricated verified-state promotion after steward accepts a synthetic source.
 graphAfter:=call("GET",prefix+"/graph",nil)
 if bytes.Contains(graphAfter.Body.Bytes(),[]byte(`"verification":"verified"`)){t.Fatal("synthetic evidence promoted graph verification")}
 cross:=call("POST","/api/v2/siteatlas/sites/"+site2+"/evidence/import",map[string]any{
  "source_key":"synthetic-cmdb","batch_key":"CROSS-BATCH","assertions":[]map[string]any{{"edge_id":edge,"record_key":"cross-001","field":"criticality","value":"high"}}})
 if cross.Code!=422{t.Fatalf("cross-site evidence link accepted: %d %s",cross.Code,cross.Body.String())}
}
