package server

import (
 "bytes"
 "context"
 "crypto"
 "crypto/rand"
 "crypto/rsa"
 "crypto/sha256"
 "crypto/x509"
 "encoding/base64"
 "encoding/json"
 "encoding/pem"
 "io"
 "log/slog"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
 "github.com/elkarto91/operary2.0/v2/internal/store"
)

type fakeReadStore struct {allow bool}
func(f fakeReadStore)Ping(context.Context)error{return nil}
func(f fakeReadStore)Me(_ context.Context,_ identity.Principal,_ string)(store.Actor,error){
 if !f.allow{return store.Actor{},store.ErrUnauthorised}
 return store.Actor{ID:"actor-test",DisplayName:"Fixture",Roles:[]string{"tenant_admin"}},nil
}
func(f fakeReadStore)Sites(_ context.Context,_ identity.Principal,_ string)([]store.Site,error){
 if !f.allow{return nil,store.ErrUnauthorised}
 return []store.Site{{ID:"site-A",Code:"DEMO-01",Name:"Synthetic site",Status:"synthetic"}},nil
}
func verifierAndToken(t *testing.T)(*identity.Verifier,string){
 t.Helper()
 key,err:=rsa.GenerateKey(rand.Reader,2048);if err!=nil{t.Fatal(err)}
 pub,err:=x509.MarshalPKIXPublicKey(&key.PublicKey);if err!=nil{t.Fatal(err)}
 verifier,err:=identity.NewVerifier(string(pem.EncodeToMemory(&pem.Block{Type:"PUBLIC KEY",Bytes:pub})),"https://identity.example.test/","operary-v2")
 if err!=nil{t.Fatal(err)}
 encode:=func(v any)string{raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};return base64.RawURLEncoding.EncodeToString(raw)}
 hdr:=encode(map[string]any{"alg":"RS256","typ":"JWT"})
 payload:=encode(map[string]any{"iss":"https://identity.example.test/","aud":"operary-v2","sub":"operator","exp":time.Now().Add(time.Hour).Unix()})
 text:=hdr+"."+payload
 digest:=sha256.Sum256([]byte(text))
 sig,err:=rsa.SignPKCS1v15(rand.Reader,key,crypto.SHA256,digest[:]);if err!=nil{t.Fatal(err)}
 return verifier,text+"."+base64.RawURLEncoding.EncodeToString(sig)
}
const demoTenant="aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
func TestScopedAPIRead(t *testing.T){
 verifier,token:=verifierAndToken(t)
 handler:=NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard,nil)),verifier,fakeReadStore{allow:true})
 req:=httptest.NewRequest(http.MethodGet,"/api/v2/sites",nil)
 req.Header.Set("Authorization","Bearer "+token)
 req.Header.Set("X-Operary-Tenant",demoTenant)
 w:=httptest.NewRecorder();handler.ServeHTTP(w,req)
 if w.Code!=200{t.Fatalf("status=%d body=%s",w.Code,w.Body.String())}
 if !bytes.Contains(w.Body.Bytes(),[]byte("DEMO-01")){t.Fatalf("missing scoped site")}
}
func TestAPIDeniesInvalidPrincipalAndTenant(t *testing.T){
 verifier,token:=verifierAndToken(t)
 handler:=NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard,nil)),verifier,fakeReadStore{allow:true})
 scenarios:=[]struct{token,tenant string;expect int}{
  {"",demoTenant,401},
  {"invalid",demoTenant,401},
  {token,"not-a-uuid",400},
 }
 for _,c:=range scenarios{
  req:=httptest.NewRequest("GET","/api/v2/me",nil)
  if c.token!=""{req.Header.Set("Authorization","Bearer "+c.token)}
  req.Header.Set("X-Operary-Tenant",c.tenant)
  w:=httptest.NewRecorder();handler.ServeHTTP(w,req)
  if w.Code!=c.expect{t.Errorf("expected %d, got %d",c.expect,w.Code)}
 }
}
func TestAPIRejectsNonMember(t *testing.T){
 verifier,token:=verifierAndToken(t)
 handler:=NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard,nil)),verifier,fakeReadStore{allow:false})
 req:=httptest.NewRequest("GET","/api/v2/me",nil)
 req.Header.Set("Authorization","Bearer "+token);req.Header.Set("X-Operary-Tenant",demoTenant)
 w:=httptest.NewRecorder();handler.ServeHTTP(w,req)
 if w.Code!=403{t.Fatalf("non-member got %d, want 403",w.Code)}
}
