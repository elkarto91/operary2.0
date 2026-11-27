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

func TestFMCGOnboardingWithPostgreSQL(t *testing.T){
 dsn:=os.Getenv("OPERARY_TEST_DATABASE_URL")
 if dsn==""{t.Skip("requires disposable PostgreSQL CI database")}
 db,err:=store.Open(dsn);if err!=nil{t.Fatal(err)}
 defer db.Close()
 if err=db.Ping(context.Background());err!=nil{t.Fatal(err)}
 verifier,token:=verifierAndToken(t)
 router:=NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard,nil)),verifier,db)
 request:=func(method,path,tenant string,data any)*httptest.ResponseRecorder{
  var body []byte
  if data!=nil{body,err=json.Marshal(data);if err!=nil{t.Fatal(err)}}
  r:=httptest.NewRequest(method,path,bytes.NewReader(body))
  r.Header.Set("Authorization","Bearer "+token)
  r.Header.Set("X-Operary-Tenant",tenant)
  if data!=nil{r.Header.Set("Content-Type","application/json")}
  w:=httptest.NewRecorder();router.ServeHTTP(w,r);return w
 }
 a:="aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
 b:="bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
 catalogURL:="/api/v2/siteatlas/industry-templates/fmcg"
 bootstrapURL:=catalogURL+"/bootstrap"
 if res:=request("GET",catalogURL,a,nil);res.Code!=404{t.Fatalf("unconfigured catalogue must be 404: %d %s",res.Code,res.Body.String())}
 if res:=request("POST",bootstrapURL,b,nil);res.Code!=403{t.Fatalf("site admin published template: %d",res.Code)}
 first:=request("POST",bootstrapURL,a,nil)
 if first.Code!=200{t.Fatalf("bootstrap failed: %d %s",first.Code,first.Body.String())}
 var catalog struct{
  Industry string `json:"industry"`
  SiteTypes []struct{Code string `json:"code"`;ExpectedTechnologies []string `json:"expected_technologies"`} `json:"site_types"`
  Capabilities []struct{Code string `json:"code"`} `json:"capabilities"`
 }
 if err=json.Unmarshal(first.Body.Bytes(),&catalog);err!=nil{t.Fatal(err)}
 if catalog.Industry!="fmcg"||len(catalog.SiteTypes)!=12||len(catalog.Capabilities)!=12{
  t.Fatalf("incorrect FMCG catalogue: %s",first.Body.String())
 }
 if len(catalog.SiteTypes[0].ExpectedTechnologies)==0{t.Fatal("reference expectations missing")}
 second:=request("POST",bootstrapURL,a,nil)
 if second.Code!=200{t.Fatalf("repeat bootstrap: %d %s",second.Code,second.Body.String())}
 if res:=request("GET",catalogURL,b,nil);res.Code!=403{t.Fatalf("non-admin catalogue access: %d",res.Code)}
 input:=map[string]any{"code":"DEMO-SITE-ALPHA-01","name":"Demo Site Alpha (synthetic)","primary_type_code":"distillery","capabilities":[]string{"distilling","maturation","filling"}}
 if res:=request("POST","/api/v2/siteatlas/sites",b,input);res.Code!=403{t.Fatalf("site admin created site: %d %s",res.Code,res.Body.String())}
 site:=request("POST","/api/v2/siteatlas/sites",a,input)
 if site.Code!=201{t.Fatalf("site creation failed: %d %s",site.Code,site.Body.String())}
 var created struct{ID string `json:"id"`;Classification string `json:"classification"`;Capabilities []string `json:"capabilities"`}
 if err=json.Unmarshal(site.Body.Bytes(),&created);err!=nil{t.Fatal(err)}
 if created.ID==""||created.Classification!="synthetic"||len(created.Capabilities)!=3{t.Fatalf("bad site projection: %s",site.Body.String())}
 if duplicate:=request("POST","/api/v2/siteatlas/sites",a,input);duplicate.Code!=409{t.Fatalf("duplicate site not rejected: %d %s",duplicate.Code,duplicate.Body.String())}
 invalid:=map[string]any{"code":"DEMO-INVALID-01","name":"Unknown capability","primary_type_code":"packaging","capabilities":[]string{"not-real"}}
 if bad:=request("POST","/api/v2/siteatlas/sites",a,invalid);bad.Code!=422{t.Fatalf("unknown capability not rejected: %d %s",bad.Code,bad.Body.String())}
 sites:=request("GET","/api/v2/sites",a,nil)
 if sites.Code!=200||!bytes.Contains(sites.Body.Bytes(),[]byte("DEMO-SITE-ALPHA-01")){t.Fatalf("created site not visible: %d %s",sites.Code,sites.Body.String())}
 list:=request("GET","/api/v2/siteatlas/sites",a,nil)
 if list.Code!=200 || !bytes.Contains(list.Body.Bytes(),[]byte(`"primary_type":"distillery"`)) ||
    !bytes.Contains(list.Body.Bytes(),[]byte(`"recorded_deployments":0`)) ||
    !bytes.Contains(list.Body.Bytes(),[]byte(`"classification":"synthetic"`)){
  t.Fatalf("classification/installed boundary lost: %d %s",list.Code,list.Body.String())
 }
 if denied:=request("GET","/api/v2/siteatlas/sites",b,nil);denied.Code!=403{t.Fatalf("tenant B SiteAtlas access granted: %d",denied.Code)}
 if cross:=request("GET",catalogURL,b,nil);cross.Code!=403{t.Fatalf("tenant B unexpectedly authorised: %d",cross.Code)}
}
