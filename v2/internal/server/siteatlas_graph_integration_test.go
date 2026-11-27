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
func TestTypedGraphRelationshipsOnPostgreSQL(t *testing.T){
 dsn:=os.Getenv("OPERARY_TEST_DATABASE_URL");if dsn==""{t.Skip("requires CI database")}
 db,err:=store.Open(dsn);if err!=nil{t.Fatal(err)};defer db.Close()
 v,token:=verifierAndToken(t)
 h:=NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard,nil)),v,db)
 tenant:="aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
 call:=func(method,path string,body any)*httptest.ResponseRecorder{
  b,_:=json.Marshal(body);if body==nil{b=nil}
  req:=httptest.NewRequest(method,path,bytes.NewReader(b))
  req.Header.Set("Authorization","Bearer "+token);req.Header.Set("X-Operary-Tenant",tenant)
  if body!=nil{req.Header.Set("Content-Type","application/json")}
  res:=httptest.NewRecorder();h.ServeHTTP(res,req);return res
 }
 sites:=call("GET","/api/v2/siteatlas/sites",nil)
 var all []store.ClassifiedSite
 if err:=json.Unmarshal(sites.Body.Bytes(),&all);err!=nil{t.Fatal(err)}
 var siteID,secondID string
 for _,s:=range all{if s.Code=="DEMO-SITE-ALPHA-01"{siteID=s.ID};if s.Code=="DEMO-SECOND-SITE"{secondID=s.ID}}
 if siteID==""||secondID==""{t.Fatal("landscape fixtures not present")}
 prefix:="/api/v2/siteatlas/sites/"+siteID
 structure:=call("GET",prefix+"/structure",nil)
 var landscape store.SiteStructure
 if err:=json.Unmarshal(structure.Body.Bytes(),&landscape);err!=nil{t.Fatal(err)}
 if len(landscape.Equipment)==0||len(landscape.Deployments)==0{t.Fatal("equipment and deployment missing")}
 equipment:=landscape.Equipment[0].ID;deployment:=landscape.Deployments[0].ID
 relation:=map[string]any{"from_kind":"deployment","from_id":deployment,"to_kind":"equipment","to_id":equipment,"relation":"CONNECTS_TO","evidence_ref":"SYNTHETIC-TEST"}
 created:=call("POST",prefix+"/relationships",relation)
 if created.Code!=201{t.Fatalf("relation create failed: %d %s",created.Code,created.Body.String())}
 graph:=call("GET",prefix+"/graph",nil)
 if graph.Code!=200{t.Fatalf("graph read failed: %d %s",graph.Code,graph.Body.String())}
 var g store.GraphView
 if err:=json.Unmarshal(graph.Body.Bytes(),&g);err!=nil{t.Fatal(err)}
 if len(g.Nodes)!=2||len(g.Edges)!=1||g.Edges[0].Relation!="CONNECTS_TO"||g.Edges[0].Confidence!="unknown"{
  t.Fatalf("unexpected graph: %s",graph.Body.String())
 }
 if g.Edges[0].Verification!="synthetic"{t.Fatal("unverified link promoted to verified")}
 // CONNECTS_TO must never be interpreted as an operational dependency.
 connectivity:=call("GET",prefix+"/impact?root="+g.Edges[0].To+"&direction=downstream&depth=2",nil)
 if connectivity.Code!=200{t.Fatalf("impact endpoint failure: %d %s",connectivity.Code,connectivity.Body.String())}
 var preview store.ImpactPreview
 if err:=json.Unmarshal(connectivity.Body.Bytes(),&preview);err!=nil{t.Fatal(err)}
 if len(preview.Affected)!=0{t.Fatal("connectivity incorrectly inferred as operational dependency")}
 relation["relation"]="DEPENDS_ON"
 dep:=call("POST",prefix+"/relationships",relation)
 if dep.Code!=201{t.Fatalf("dependency relation create failed: %d %s",dep.Code,dep.Body.String())}
 downstream:=call("GET",prefix+"/impact?root="+g.Edges[0].To+"&direction=downstream&depth=2",nil)
 if downstream.Code!=200{t.Fatalf("dependency traversal failed: %d %s",downstream.Code,downstream.Body.String())}
 if err:=json.Unmarshal(downstream.Body.Bytes(),&preview);err!=nil{t.Fatal(err)}
 if len(preview.Affected)!=1||!preview.Incomplete||preview.UnverifiedEdges!=1||preview.Affected[0].Confidence!="unknown"{t.Fatalf("unsafe impact projection: %s",downstream.Body.String())}
 invalidDepth:=call("GET",prefix+"/impact?root="+g.Edges[0].To+"&direction=upstream&depth=99",nil)
 if invalidDepth.Code!=422{t.Fatalf("unbounded traversal permitted: %d",invalidDepth.Code)}

 relation["relation"]="FREE_TEXT"
 if bad:=call("POST",prefix+"/relationships",relation);bad.Code!=422{t.Fatalf("invalid relationship allowed: %d",bad.Code)}
 relation["relation"]="CONNECTS_TO"
 if cross:=call("POST","/api/v2/siteatlas/sites/"+secondID+"/relationships",relation);cross.Code!=422{
  t.Fatalf("cross-site source/target accepted: %d %s",cross.Code,cross.Body.String())
 }
}
