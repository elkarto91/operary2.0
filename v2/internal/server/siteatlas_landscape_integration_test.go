//go:build integration

package server

import (
 "bytes"
 "context"
 "encoding/json"
 "io"
 "log/slog"
 "net/http/httptest"
 "os"
 "testing"

 "github.com/elkarto91/operary2.0/v2/internal/store"
)

// Requires the FMCG site fixture created by TestFMCGOnboardingWithPostgreSQL.
func TestPhysicalLandscapeOnPostgreSQL(t *testing.T){
 dsn:=os.Getenv("OPERARY_TEST_DATABASE_URL")
 if dsn==""{t.Skip("requires PostgreSQL integration database")}
 db,err:=store.Open(dsn);if err!=nil{t.Fatal(err)}
 defer db.Close()
 if err=db.Ping(context.Background());err!=nil{t.Fatal(err)}
 verifier,token:=verifierAndToken(t)
 router:=NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard,nil)),verifier,db)
 tenant:="aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
 call:=func(method,path string,data any)*httptest.ResponseRecorder{
  var b []byte
  if data!=nil{b,err=json.Marshal(data);if err!=nil{t.Fatal(err)}}
  req:=httptest.NewRequest(method,path,bytes.NewReader(b))
  req.Header.Set("Authorization","Bearer "+token)
  req.Header.Set("X-Operary-Tenant",tenant)
  if data!=nil{req.Header.Set("Content-Type","application/json")}
  res:=httptest.NewRecorder();router.ServeHTTP(res,req);return res
 }
 list:=call("GET","/api/v2/siteatlas/sites",nil)
 if list.Code!=200{t.Fatalf("site list: %d %s",list.Code,list.Body.String())}
 var sites []store.ClassifiedSite
 if err=json.Unmarshal(list.Body.Bytes(),&sites);err!=nil{t.Fatal(err)}
 var siteID string
 for _,s:=range sites{if s.Code=="DEMO-SITE-ALPHA-01"{siteID=s.ID;break}}
 if siteID==""{t.Fatal("prior fixture synthetic site missing")}
 prefix:="/api/v2/siteatlas/sites/"+siteID
 initial:=call("GET",prefix+"/structure",nil)
 if initial.Code!=200{t.Fatalf("empty landscape: %d %s",initial.Code,initial.Body.String())}
 area:=call("POST",prefix+"/areas",map[string]any{"code":"MALTING-AREA","name":"Synthetic malting area","kind":"Production area"})
 if area.Code!=201{t.Fatalf("create area: %d %s",area.Code,area.Body.String())}
 var a store.AreaRecord
 if err=json.Unmarshal(area.Body.Bytes(),&a);err!=nil{t.Fatal(err)}
 if a.ID==""{t.Fatal("missing area ID")}
 equipment:=call("POST",prefix+"/equipment",map[string]any{"area_id":a.ID,"code":"MALT-CONVEYOR-01","name":"Synthetic conveyor","kind":"Mechanical equipment"})
 if equipment.Code!=201{t.Fatalf("create equipment: %d %s",equipment.Code,equipment.Body.String())}
 var e store.EquipmentRecord
 if err=json.Unmarshal(equipment.Body.Bytes(),&e);err!=nil{t.Fatal(err)}
 if e.EvidenceState!="synthetic"{t.Fatalf("unsafe evidence state: %+v",e)}
 deployment:=call("POST",prefix+"/deployments",map[string]any{"area_id":a.ID,"equipment_id":e.ID,
  "instance_code":"DEMO-PLC-01","category":"Industrial PLC","vendor":"Synthetic Vendor","family":"Demo PLC","model":"Model A","version":"0.1"})
 if deployment.Code!=201{t.Fatalf("create deployment: %d %s",deployment.Code,deployment.Body.String())}
 structure:=call("GET",prefix+"/structure",nil)
 if structure.Code!=200{t.Fatalf("read structure: %d %s",structure.Code,structure.Body.String())}
 var outcome store.SiteStructure
 if err=json.Unmarshal(structure.Body.Bytes(),&outcome);err!=nil{t.Fatal(err)}
 if len(outcome.Areas)!=1||len(outcome.Equipment)!=1||len(outcome.Deployments)!=1{
  t.Fatalf("landscape hierarchy wrong: %s",structure.Body.String())
 }
 if outcome.Deployments[0].EvidenceState!="synthetic"||outcome.Deployments[0].InstanceCode!="DEMO-PLC-01"{
  t.Fatalf("deployment provenance wrong: %+v",outcome.Deployments[0])
 }
 classified:=call("GET","/api/v2/siteatlas/sites",nil)
 var updated []store.ClassifiedSite
 if err=json.Unmarshal(classified.Body.Bytes(),&updated);err!=nil{t.Fatal(err)}
 found:=false;for _,s:=range updated{if s.ID==siteID{found=true;if s.RecordedDeployments!=1{t.Fatalf("actual deployment count wrong: %d",s.RecordedDeployments)}}}
 if !found{t.Fatal("classified site missing")}
 if duplicate:=call("POST",prefix+"/areas",map[string]any{"code":"MALTING-AREA","name":"Duplicate area","kind":"Production area"});duplicate.Code!=409{
  t.Fatalf("duplicate area accepted: %d %s",duplicate.Code,duplicate.Body.String())
 }
 other:=call("POST","/api/v2/siteatlas/sites",map[string]any{
  "code":"DEMO-SECOND-SITE","name":"Second synthetic site","primary_type_code":"packaging","capabilities":[]string{"packaging"}})
 if other.Code!=201{t.Fatalf("second synthetic site: %d %s",other.Code,other.Body.String())}
 var site2 struct {ID string `json:"id"`}
 if err=json.Unmarshal(other.Body.Bytes(),&site2);err!=nil{t.Fatal(err)}
 attempt:=call("POST","/api/v2/siteatlas/sites/"+site2.ID+"/equipment",map[string]any{
  "area_id":a.ID,"code":"FORGED-EQUIPMENT","name":"Invalid cross site","kind":"Synthetic equipment"})
 if attempt.Code!=422{t.Fatalf("cross-site area reference accepted: %d %s",attempt.Code,attempt.Body.String())}
 // No tenant claims about real plants; all tests run under isolated synthetic identities.
}
