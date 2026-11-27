//go:build integration

package server

import (
 "bytes"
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
 "net/http/httptest"
 "os"
 "testing"
 "time"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
 "github.com/elkarto91/operary2.0/v2/internal/store"
)
func workflowTokens(t *testing.T)(*identity.Verifier,map[string]string){
 t.Helper()
 key,e:=rsa.GenerateKey(rand.Reader,2048);if e!=nil{t.Fatal(e)}
 public,e:=x509.MarshalPKIXPublicKey(&key.PublicKey);if e!=nil{t.Fatal(e)}
 verifier,e:=identity.NewVerifier(string(pem.EncodeToMemory(&pem.Block{Type:"PUBLIC KEY",Bytes:public})),"https://identity.example.test/","operary-v2")
 if e!=nil{t.Fatal(e)}
 encode:=func(v any)string{b,err:=json.Marshal(v);if err!=nil{t.Fatal(err)};return base64.RawURLEncoding.EncodeToString(b)}
 header:=encode(map[string]any{"alg":"RS256","typ":"JWT"})
 tokens:=map[string]string{}
 for _,subject:=range []string{"operator","reviewer","handoff","audit-only"}{
  payload:=encode(map[string]any{"iss":"https://identity.example.test/","aud":"operary-v2","sub":subject,"exp":time.Now().Add(time.Hour).Unix()})
  signed:=header+"."+payload
  hash:=sha256.Sum256([]byte(signed))
  sig,err:=rsa.SignPKCS1v15(rand.Reader,key,crypto.SHA256,hash[:]);if err!=nil{t.Fatal(err)}
  tokens[subject]=signed+"."+base64.RawURLEncoding.EncodeToString(sig)
 }
 return verifier,tokens
}
func TestExecutionPhases15To17(t *testing.T){
 dsn:=os.Getenv("OPERARY_TEST_DATABASE_URL");if dsn==""{t.Skip("requires postgres")}
 db,e:=store.Open(dsn);if e!=nil{t.Fatal(e)};defer db.Close()
 verifier,tokens:=workflowTokens(t)
 app:=NewHandlerWithDependencies(slog.New(slog.NewJSONHandler(io.Discard,nil)),verifier,db)
 tenant:="aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
 site:="a7777777-7777-4777-8777-777777777777" // intentionally has no SiteAtlas profile
 call:=func(subject,method,path string,payload any)*httptest.ResponseRecorder{
  var data []byte
  if payload!=nil{var err error;data,err=json.Marshal(payload);if err!=nil{t.Fatal(err)}}
  req:=httptest.NewRequest(method,path,bytes.NewReader(data))
  req.Header.Set("Authorization","Bearer "+tokens[subject]);req.Header.Set("X-Operary-Tenant",tenant)
  if payload!=nil{req.Header.Set("Content-Type","application/json")}
  w:=httptest.NewRecorder();app.ServeHTTP(w,req);return w
 }
 check:=func(w *httptest.ResponseRecorder,status int){
  t.Helper();if w.Code!=status{t.Fatalf("expected %d, got %d: %s",status,w.Code,w.Body.String())}
 }
 parse:=func(w *httptest.ResponseRecorder,v any){t.Helper();if e:=json.Unmarshal(w.Body.Bytes(),v);e!=nil{t.Fatal(e)}}
 base:="/api/v2/execution/sites/"+site
 received:=call("operator","POST","/api/v2/execution/mock-events",map[string]any{
  "site_id":site,"source_key":"synthetic-poc-phase15","event_id":"POC-15-EVT-001",
  "correlation_key":"POC-15-CASE","condition_code":"SIMULATED_JAM","title":"Synthetic packaging line jam"})
 check(received,201)
 var receipt store.ExecutionIntakeReceipt;parse(received,&receipt)
 caseBase:=base+"/cases/"+receipt.CaseID
 auditorCanRead:=call("audit-only","GET",caseBase,nil);check(auditorCanRead,200)
 auditorCannotWrite:=call("audit-only","POST",caseBase+"/verify",map[string]any{
  "action":"approve","expected_version":1,"reason":"Auditors must not verify"});check(auditorCannotWrite,403)
 // Phase 15: work is assigned, started and completed; no bypass to verification.
 work:=call("operator","POST",caseBase+"/commands",map[string]any{
  "action":"create_work","expected_version":1,"title":"Inspect synthetic conveyor"})
 check(work,201);var state store.WorkResult;parse(work,&state)
 if state.State!="ASSIGNED"||state.Version!=2{t.Fatalf("expected ASSIGNED v2: %+v",state)}
 workID:=state.ID
 premature:=call("reviewer","POST",caseBase+"/verify",map[string]any{
  "action":"approve","expected_version":2,"reason":"Attempting premature closure"})
 check(premature,422)
 start:=call("operator","POST",caseBase+"/commands",map[string]any{
  "action":"start_work","expected_version":2,"work_id":workID})
 check(start,201);parse(start,&state)
 if state.State!="IN_PROGRESS"||state.Version!=3{t.Fatalf("expected IN_PROGRESS v3: %+v",state)}
 second:=call("operator","POST",caseBase+"/commands",map[string]any{
  "action":"create_work","expected_version":3,"title":"Record synthetic test evidence"})
 check(second,201);var secondWork store.WorkResult;parse(second,&secondWork)
 // Completing only one of two items must not reach verification.
 completeFirst:=call("operator","POST",caseBase+"/commands",map[string]any{
  "action":"complete_work","expected_version":3,"work_id":workID})
 check(completeFirst,201);parse(completeFirst,&state)
 if state.State!="IN_PROGRESS"{t.Fatal("prematurely completed case after one work item")}
 startSecond:=call("operator","POST",caseBase+"/commands",map[string]any{
  "action":"start_work","expected_version":3,"work_id":secondWork.ID});check(startSecond,201)
 completeSecond:=call("operator","POST",caseBase+"/commands",map[string]any{
  "action":"complete_work","expected_version":3,"work_id":secondWork.ID})
 check(completeSecond,201);parse(completeSecond,&state)
 if state.State!="AWAITING_VERIFICATION"||state.Version!=4{t.Fatalf("incorrect work completion transition: %+v",state)}
 noEvidence:=call("reviewer","POST",caseBase+"/verify",map[string]any{
  "action":"approve","expected_version":4,"reason":"Try verification without proof of work"});check(noEvidence,422)
 for _,workID:=range []string{workID,secondWork.ID}{
  evidence:=call("operator","POST",caseBase+"/evidence",map[string]any{
   "work_id":workID,"type":"simulation","summary":"Synthetic work completion evidence captured",
   "reference":"SYNTHETIC-TEST-RECORD"});check(evidence,201)
 }
 listedEvidence:=call("reviewer","GET",caseBase+"/evidence",nil);check(listedEvidence,200)
 var evidenceRecords []store.CaseEvidenceRecord;parse(listedEvidence,&evidenceRecords)
 if len(evidenceRecords)!=2{t.Fatalf("missing immutable work evidence: %s",listedEvidence.Body.String())}
 stale:=call("operator","POST",caseBase+"/commands",map[string]any{
  "action":"progress","expected_version":3,"note":"Stale mutation forbidden"});check(stale,409)
 note:=call("operator","POST",caseBase+"/commands",map[string]any{
  "action":"escalation","expected_version":4,"note":"Synthetic supervisor attention required"});check(note,201)
 // Shift handover may only be accepted by someone other than the outgoing actor.
 t0:=time.Now().UTC().Truncate(time.Minute)
 sh1:=call("operator","POST",base+"/shifts",map[string]any{"label":"Synthetic day shift","starts_at":t0,"ends_at":t0.Add(8*time.Hour)});check(sh1,201)
 sh2:=call("operator","POST",base+"/shifts",map[string]any{"label":"Synthetic evening shift","starts_at":t0.Add(8*time.Hour),"ends_at":t0.Add(16*time.Hour)});check(sh2,201)
 var shift1,shift2 store.ShiftRecord;parse(sh1,&shift1);parse(sh2,&shift2)
 handover:=call("operator","POST",caseBase+"/handovers",map[string]any{
  "from_shift":shift1.ID,"to_shift":shift2.ID,"note":"Unresolved synthetic handover"});check(handover,201)
 var hand store.HandoverRecord;parse(handover,&hand)
 selfAccept:=call("operator","POST",caseBase+"/handovers/"+hand.ID+"/accept",map[string]any{});check(selfAccept,403)
 // Phase 16: pending mock QMS approval blocks independent verification.
 obligation:=call("operator","POST",caseBase+"/obligations",map[string]any{
  "system_kind":"QMS","external_record_ref":"SIM-QMS-POC-001","obligation_kind":"quality release"});check(obligation,201)
 var obl store.ExternalObligation;parse(obligation,&obl)
 blocked:=call("reviewer","POST",caseBase+"/verify",map[string]any{
  "action":"approve","expected_version":4,"reason":"Handover and quality still unresolved"});check(blocked,422)
 accept:=call("handoff","POST",caseBase+"/handovers/"+hand.ID+"/accept",map[string]any{});check(accept,201)
 stillPending:=call("reviewer","POST",caseBase+"/verify",map[string]any{
  "action":"approve","expected_version":4,"reason":"Quality release still pending"});check(stillPending,422)
 sync:=call("operator","POST",caseBase+"/obligations/"+obl.ID+"/sync",map[string]any{
  "status":"SATISFIED","source_version":"synthetic-quality-v1"});check(sync,201)
 observations:=call("audit-only","GET",caseBase+"/obligation-history",nil);check(observations,200)
 var history []store.ObligationObservation;parse(observations,&history)
 if len(history)!=1||history[0].Status!="SATISFIED"||history[0].SourceVersion!="synthetic-quality-v1"{
  t.Fatalf("mock external observation was not auditable: %s",observations.Body.String())
 }
 // Subsequent updates append, they do not rewrite the earlier observation.
 sync2:=call("operator","POST",caseBase+"/obligations/"+obl.ID+"/sync",map[string]any{
  "status":"SATISFIED","source_version":"synthetic-quality-v2"});check(sync2,201)
 observations=call("audit-only","GET",caseBase+"/obligation-history",nil);check(observations,200)
 parse(observations,&history)
 if len(history)!=2||history[0].SourceVersion!="synthetic-quality-v1"||history[1].SourceVersion!="synthetic-quality-v2"{
  t.Fatalf("obligation source version history was overwritten: %s",observations.Body.String())
 }
 // Original worker is never its own independent reviewer.
 selfReview:=call("operator","POST",caseBase+"/verify",map[string]any{
  "action":"approve","expected_version":4,"reason":"Self review is not independent"});check(selfReview,403)
 approved:=call("reviewer","POST",caseBase+"/verify",map[string]any{
  "action":"approve","expected_version":4,"reason":"Independent synthetic quality review"});check(approved,201)
 var review store.VerificationResult;parse(approved,&review)
 if review.State!="VERIFIED"||review.Version!=5||review.DecisionID==""{t.Fatalf("review did not verify: %+v",review)}
 replayReview:=call("reviewer","POST",caseBase+"/verify",map[string]any{
  "action":"approve","expected_version":4,"reason":"Stale duplicate verification"});check(replayReview,409)
 // The quality approver cannot also close the case; closure needs another authority.
 selfClose:=call("reviewer","POST",caseBase+"/verify",map[string]any{
  "action":"close","expected_version":5,"reason":"A reviewer cannot close their own verified case"});check(selfClose,403)
 closed:=call("handoff","POST",caseBase+"/verify",map[string]any{
  "action":"close","expected_version":5,"reason":"All mock obligations satisfied and independent review recorded"});check(closed,201)
 parse(closed,&review);if review.State!="CLOSED"||review.Version!=6{t.Fatalf("closure unsafe: %+v",review)}
 // Phase 17: audit-only investigation and replay, without changing immutable source event.
 investigation:=call("operator","POST",caseBase+"/investigations",map[string]any{
  "hypothesis":"Synthetic conveyor alignment may have caused the stop","evidence_ref":"SIM-OBS-001"});check(investigation,201)
 var hypothesis store.InvestigationRecord;parse(investigation,&hypothesis)
 if hypothesis.Outcome!="UNCONFIRMED"{t.Fatalf("unproven hypothesis became fact: %+v",hypothesis)}
 inspect:=call("operator","POST",caseBase+"/replay-reviews",map[string]any{
  "event_id":receipt.EventID,"reason":"Review original synthetic event after closure"});check(inspect,201)
 var inspection store.ReplayReview;parse(inspect,&inspection)
 if inspection.Qualification!="accepted"{t.Fatalf("source event unexpectedly rewritten: %+v",inspection)}
 events:=call("operator","GET",base+"/insights",nil);check(events,200)
 var insights []store.CaseInsight;parse(events,&insights)
 if len(insights)==0{t.Fatal("missing descriptive event insight")}
 detail:=call("operator","GET",caseBase,nil);check(detail,200)
 var caseDetail store.CaseDetail;parse(detail,&caseDetail)
 if len(caseDetail.Work)!=2||len(caseDetail.Handovers)!=1||len(caseDetail.Notes)!=1||caseDetail.State!="CLOSED"{
  t.Fatalf("case evidence not retained: %+v",caseDetail)
 }
 // A rejection must leave a workable REOPENED case, not a dead-end state.
 reevent:=call("operator","POST","/api/v2/execution/mock-events",map[string]any{
  "site_id":site,"source_key":"synthetic-poc-phase15","event_id":"POC-15-REOPEN-EVT",
  "correlation_key":"POC-15-REOPEN","condition_code":"SIMULATED_REJECT",
  "title":"Synthetic rejected verification"})
 check(reevent,201)
 var reopenReceipt store.ExecutionIntakeReceipt;parse(reevent,&reopenReceipt)
 reopenBase:=base+"/cases/"+reopenReceipt.CaseID
 rw:=call("operator","POST",reopenBase+"/commands",map[string]any{
  "action":"create_work","expected_version":1,"title":"Check synthetic sensor"});check(rw,201)
 var reopenWork store.WorkResult;parse(rw,&reopenWork)
 check(call("operator","POST",reopenBase+"/commands",map[string]any{
  "action":"start_work","expected_version":2,"work_id":reopenWork.ID}),201)
 check(call("operator","POST",reopenBase+"/evidence",map[string]any{
  "work_id":reopenWork.ID,"type":"simulation","summary":"Synthetic evidence for reviewer rejection"}),201)
 check(call("operator","POST",reopenBase+"/commands",map[string]any{
  "action":"complete_work","expected_version":3,"work_id":reopenWork.ID}),201)
 denied:=call("reviewer","POST",reopenBase+"/verify",map[string]any{
  "action":"reject","expected_version":4,"reason":"Independent reviewer found evidence insufficient"});check(denied,201)
 var rejected store.VerificationResult;parse(denied,&rejected)
 if rejected.State!="REOPENED"||rejected.Version!=5{t.Fatalf("reject failed: %+v",rejected)}
 repeat:=call("operator","POST",reopenBase+"/commands",map[string]any{
  "action":"create_work","expected_version":5,"title":"Perform additional synthetic inspection"});check(repeat,201)
 var restart store.WorkResult;parse(repeat,&restart)
 if restart.State!="ASSIGNED"||restart.Version!=6{t.Fatalf("reopen did not restore work: %+v",restart)}
}
