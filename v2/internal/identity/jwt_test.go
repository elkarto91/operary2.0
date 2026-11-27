package identity

import (
 "crypto"
 "crypto/rand"
 "crypto/rsa"
 "crypto/sha256"
 "crypto/x509"
 "encoding/base64"
 "encoding/json"
 "encoding/pem"
 "strings"
 "testing"
 "time"
)

func signedFixture(t *testing.T,claims map[string]any, alg string)(string,*Verifier){
 t.Helper()
 key,err:=rsa.GenerateKey(rand.Reader,2048);if err!=nil{t.Fatal(err)}
 bytes,err:=x509.MarshalPKIXPublicKey(&key.PublicKey);if err!=nil{t.Fatal(err)}
 verifier,err:=NewVerifier(string(pem.EncodeToMemory(&pem.Block{Type:"PUBLIC KEY",Bytes:bytes})),"https://identity.example.test/","operary-v2")
 if err!=nil{t.Fatal(err)}
 encode:=func(v any)string{raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};return base64.RawURLEncoding.EncodeToString(raw)}
 header:=encode(map[string]any{"alg":alg,"typ":"JWT"})
 payload:=encode(claims)
 message:=header+"."+payload
 digest:=sha256.Sum256([]byte(message))
 signature,e:=rsa.SignPKCS1v15(rand.Reader,key,crypto.SHA256,digest[:]);if e!=nil{t.Fatal(e)}
 return message+"."+base64.RawURLEncoding.EncodeToString(signature),verifier
}
func validClaims()map[string]any{return map[string]any{"iss":"https://identity.example.test/","aud":"operary-v2","sub":"test-operator","exp":time.Now().Add(time.Hour).Unix(),"iat":time.Now().Unix()}}
func TestValidSignedJWT(t *testing.T){
 token,v:=signedFixture(t,validClaims(),"RS256")
 got,err:=v.Verify(token);if err!=nil{t.Fatal(err)}
 if got.Subject!="test-operator"{t.Fatalf("wrong sub: %s",got.Subject)}
}
func TestRejectInvalidTokens(t *testing.T){
 cases:=[]struct{name string;claims map[string]any;alg string}{
  {"wrong issuer",map[string]any{"iss":"https://evil.test/","aud":"operary-v2","sub":"x","exp":time.Now().Add(time.Hour).Unix()},"RS256"},
  {"expired",map[string]any{"iss":"https://identity.example.test/","aud":"operary-v2","sub":"x","exp":time.Now().Add(-time.Hour).Unix()},"RS256"},
  {"wrong audience",map[string]any{"iss":"https://identity.example.test/","aud":"other","sub":"x","exp":time.Now().Add(time.Hour).Unix()},"RS256"},
  {"algorithm none",validClaims(),"none"},
  {"no subject",map[string]any{"iss":"https://identity.example.test/","aud":"operary-v2","exp":time.Now().Add(time.Hour).Unix()},"RS256"},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
   token,v:=signedFixture(t,tc.claims,tc.alg)
   if _,err:=v.Verify(token);err==nil{t.Fatal("expected verification rejection")}
 })}
}
func TestRejectTamperedSignature(t *testing.T){
 token,v:=signedFixture(t,validClaims(),"RS256")
 parts:=strings.Split(token,".")
 parts[1]=base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"attacker"}`))
 if _,err:=v.Verify(strings.Join(parts,"."));err==nil{t.Fatal("tampered token accepted")}
}
func TestRejectMalformedPublicKey(t *testing.T) {
 if _,err:=NewVerifier("not a PEM","iss","aud");err==nil{t.Fatal("invalid key accepted")}
}
