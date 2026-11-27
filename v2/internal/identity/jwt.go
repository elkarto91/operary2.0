// Package identity verifies operator-configured RS256 OIDC-style access tokens.
// The key is injected by deployment, not learned from untrusted token headers.
// JWKS rotation and full OIDC discovery are later release requirements.
package identity

import (
 "crypto"
 "crypto/rsa"
 "crypto/sha256"
 "crypto/x509"
 "encoding/base64"
 "encoding/json"
 "encoding/pem"
 "errors"
 "fmt"
 "strings"
 "time"
)

var ErrUnauthorized = errors.New("invalid bearer token")

type Principal struct { Issuer string; Subject string }
type Verifier struct { key *rsa.PublicKey; issuer, audience string; now func()time.Time }
type claims struct {
 Issuer string `json:"iss"`
 Subject string `json:"sub"`
 Audience json.RawMessage `json:"aud"`
 Expires json.Number `json:"exp"`
 NotBefore json.Number `json:"nbf"`
 IssuedAt json.Number `json:"iat"`
}

func NewVerifier(pemValue, issuer, audience string) (*Verifier,error) {
 if strings.TrimSpace(issuer)=="" || strings.TrimSpace(audience)=="" || strings.TrimSpace(pemValue)=="" {return nil, errors.New("issuer, audience and RSA public key are required")}
 block,_:=pem.Decode([]byte(pemValue)); if block==nil {return nil,errors.New("invalid PEM public key")}
 var key *rsa.PublicKey
 switch block.Type {
 case "PUBLIC KEY":
  parsed,err:=x509.ParsePKIXPublicKey(block.Bytes);if err!=nil{return nil,err}
  var ok bool;key,ok=parsed.(*rsa.PublicKey);if !ok{return nil,errors.New("expected RSA public key")}
 case "RSA PUBLIC KEY":
  parsed,err:=x509.ParsePKCS1PublicKey(block.Bytes);if err!=nil{return nil,err};key=parsed
 default:return nil,errors.New("unsupported public key encoding")
 }
 if key.N.BitLen()<2048 {return nil,errors.New("RSA key must be at least 2048 bits")}
 return &Verifier{key:key,issuer:issuer,audience:audience,now:time.Now},nil
}
func decodePart(s string)([]byte,error){return base64.RawURLEncoding.DecodeString(s)}
func (v *Verifier) Verify(token string)(Principal,error){
 if len(token)>8192 || len(token)<20{return Principal{},ErrUnauthorized}
 parts:=strings.Split(token,".");if len(parts)!=3{return Principal{},ErrUnauthorized}
 h,p,sig:=parts[0],parts[1],parts[2]
 hd,err:=decodePart(h);if err!=nil{return Principal{},ErrUnauthorized}
 var header struct{Algorithm string `json:"alg"`;Type string `json:"typ"`;KeyID string `json:"kid"`}
 if json.Unmarshal(hd,&header)!=nil || header.Algorithm!="RS256" {return Principal{},ErrUnauthorized}
 payload,err:=decodePart(p);if err!=nil{return Principal{},ErrUnauthorized}
 signed,err:=decodePart(sig);if err!=nil{return Principal{},ErrUnauthorized}
 digest:=sha256.Sum256([]byte(h+"."+p))
 if rsa.VerifyPKCS1v15(v.key,crypto.SHA256,digest[:],signed)!=nil{return Principal{},ErrUnauthorized}
 var c claims
 dec:=json.NewDecoder(strings.NewReader(string(payload)));dec.UseNumber()
 if dec.Decode(&c)!=nil || c.Issuer!=v.issuer || c.Subject=="" || !matchesAudience(c.Audience,v.audience){return Principal{},ErrUnauthorized}
 exp,err:=parseRequired(c.Expires);if err!=nil{return Principal{},ErrUnauthorized}
 now:=v.now().Unix()
 if now>=exp || exp-now>24*60*60{return Principal{},ErrUnauthorized}
 if c.NotBefore!="" {nbf,e:=parseRequired(c.NotBefore);if e!=nil || now+60<nbf{return Principal{},ErrUnauthorized}}
 if c.IssuedAt!="" {iat,e:=parseRequired(c.IssuedAt);if e!=nil || iat>now+60{return Principal{},ErrUnauthorized}}
 return Principal{Issuer:c.Issuer,Subject:c.Subject},nil
}
func parseRequired(n json.Number)(int64,error){if n=="" {return 0,fmt.Errorf("missing number")};return n.Int64()}
func matchesAudience(raw json.RawMessage,want string)bool {
 var one string
 if json.Unmarshal(raw,&one)==nil{return one==want}
 var many []string
 if json.Unmarshal(raw,&many)==nil{for _,s:=range many{if s==want{return true}}}
 return false
}