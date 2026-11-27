//go:build integration

package server

import (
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
 "os"
 "strings"
 "testing"
 "time"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
 "github.com/elkarto91/operary2.0/v2/internal/store"
)

// Runs only against disposable CI PostgreSQL with migrations and synthetic fixtures.
func TestRealDatabaseAuthenticatedTenantIsolation(t *testing.T) {
 dsn:=os.Getenv("OPERARY_TEST_DATABASE_URL")
 if dsn=="" {t.Skip("OPERARY_TEST_DATABASE_URL not configured")}
 db,err:=store.Open(dsn);if err!=nil{t.Fatal(err)}
 if ownerDSN:=os.Getenv("OPERARY_TEST_OWNER_DATABASE_URL");ownerDSN!="" {
   privileged,ownerErr:=store.Open(ownerDSN);if ownerErr!=nil{t.Fatal(ownerErr)}
   defer privileged.Close()
   if ownerErr=privileged.Ping(context.Background());ownerErr==nil {t.Fatal("superuser connection incorrectly accepted as runtime role")}
 }
 defer db.Close()
 if err:=db.Ping(context.Background());err!=nil{t.Fatalf("runtime role not ready: %v",err)}
 key,err:=rsa.GenerateKey(rand.Reader,2048);if err!=nil{t.Fatal(err)}
 pub,err:=x509.MarshalPKIXPublicKey(&key.PublicKey);if err!=nil{t.Fatal(err)}
 verifier,err:=identity.NewVerifier(string(pem.EncodeToMemory(&pem.Block{Type:"PUBLIC KEY",Bytes:pub})),"https://identity.example.test/","operary-v2")
 if err!=nil{t.Fatal(err)}
 encode:=func(v any)string{raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};return base64.RawURLEncoding.EncodeToString(raw)}
 makeToken:=func(subject string)string{
  head:=encode(map[string]any{"alg":"RS256","typ":"JWT"})
  body:=encode(map[string]any{"iss":"https://identity.example.test/","aud":"operary-v2","sub":subject,"exp":time.Now().Add(time.Hour).Unix()})
  msg:=head+"."+body;h:=sha256.Sum256([]byte(msg))
  signature,e:=rsa.SignPKCS1v15(rand.Reader,key,crypto.SHA256,h[:]);if e!=nil{t.Fatal(e)}
  return msg+"."+base64.RawURLEncoding.EncodeToString(signature)
 }
 api:=NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard,nil)),verifier,db)
 request:=func(tenant,subject string)(int,string){
  r:=httptest.NewRequest(http.MethodGet,"/api/v2/sites",nil)
  r.Header.Set("Authorization","Bearer "+makeToken(subject));r.Header.Set("X-Operary-Tenant",tenant)
  w:=httptest.NewRecorder();api.ServeHTTP(w,r)
  return w.Code,w.Body.String()
 }
 a:="aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
 b:="bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
 code,body:=request(a,"operator-A")
 if code!=200 || !strings.Contains(body,"A-01") || strings.Contains(body,"B-01"){t.Fatalf("tenant A leak/failure: status=%d body=%s",code,body)}
 code,body=request(b,"operator-A")
 if code!=403 || strings.Contains(body,"B-01"){t.Fatalf("cross tenant access permitted: status=%d body=%s",code,body)}
 code,body=request(b,"operator-B")
 if code!=200 || !strings.Contains(body,"B-01") || strings.Contains(body,"A-01"){t.Fatalf("tenant B access failure: status=%d body=%s",code,body)}
}
