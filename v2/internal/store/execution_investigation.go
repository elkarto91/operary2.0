package store
import (
 "context"
 "database/sql"
 "errors"
 "strings"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)
type InvestigationInput struct{Hypothesis string `json:"hypothesis"`;EvidenceRef string `json:"evidence_ref"`}
type InvestigationRecord struct{ID string `json:"id"`;Hypothesis string `json:"hypothesis"`;Outcome string `json:"outcome"`}
type ReplayReviewInput struct{EventID string `json:"event_id"`;Reason string `json:"reason"`}
type ReplayReview struct{ID string `json:"id"`;EventID string `json:"event_id"`;Qualification string `json:"qualification"`}
type CaseInsight struct{Condition string `json:"condition"`;Events int `json:"events"`;Cases int `json:"cases"`}
func(s *Store)AddInvestigation(ctx context.Context,p identity.Principal,tenant,site,caseID string,in InvestigationInput)(InvestigationRecord,error){
 in.Hypothesis=strings.TrimSpace(in.Hypothesis);in.EvidenceRef=strings.TrimSpace(in.EvidenceRef)
 if !recordID.MatchString(site)||!recordID.MatchString(caseID)||len(in.Hypothesis)<5||len(in.Hypothesis)>1500||len(in.EvidenceRef)>500{return InvestigationRecord{},ErrBadInput}
 out:=InvestigationRecord{Hypothesis:in.Hypothesis,Outcome:"UNCONFIRMED"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  _,_,err:=lockCase(ctx,tx,tenant,site,caseID);if err!=nil{return err}
  return tx.QueryRowContext(ctx,`INSERT INTO execution.investigation_entries
   (tenant_id,site_id,case_id,actor_id,hypothesis,evidence_ref)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6) RETURNING id::text`,
   tenant,site,caseID,a.ID,in.Hypothesis,in.EvidenceRef).Scan(&out.ID)
 })
 return out,err
}
func(s *Store)ReplayReview(ctx context.Context,p identity.Principal,tenant,site,caseID string,in ReplayReviewInput)(ReplayReview,error){
 in.Reason=strings.TrimSpace(in.Reason)
 if !recordID.MatchString(site)||!recordID.MatchString(caseID)||!recordID.MatchString(in.EventID)||
 len(in.Reason)<5||len(in.Reason)>500{return ReplayReview{},ErrBadInput}
 out:=ReplayReview{EventID:in.EventID}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  _,_,err:=lockCase(ctx,tx,tenant,site,caseID);if err!=nil{return err}
  err=tx.QueryRowContext(ctx,`SELECT e.qualification FROM execution.source_events e
   JOIN execution.case_event_links l ON l.tenant_id=e.tenant_id AND l.event_id=e.id
   WHERE e.tenant_id=$1::uuid AND e.site_id=$2::uuid AND l.case_id=$3::uuid AND e.id=$4::uuid`,
   tenant,site,caseID,in.EventID).Scan(&out.Qualification)
  if errors.Is(err,sql.ErrNoRows){return ErrNotFound};if err!=nil{return err}
  return tx.QueryRowContext(ctx,`INSERT INTO execution.replay_reviews
   (tenant_id,site_id,case_id,event_id,actor_id,review_reason,event_qualification)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,$7) RETURNING id::text`,
   tenant,site,caseID,in.EventID,a.ID,in.Reason,out.Qualification).Scan(&out.ID)
 })
 return out,err
}
// CaseInsights are descriptive counts only, not causal predictions or control instructions.
func(s *Store)CaseInsights(ctx context.Context,p identity.Principal,tenant,site string)([]CaseInsight,error){
 out:=make([]CaseInsight,0)
 if !recordID.MatchString(site){return nil,ErrBadInput}
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyExecutionSite(ctx,tx,tenant,site);err!=nil{return err}
  rows,err:=tx.QueryContext(ctx,`SELECT e.condition_code,count(DISTINCT e.id),count(DISTINCT l.case_id)
   FROM execution.source_events e JOIN execution.case_event_links l
   ON l.tenant_id=e.tenant_id AND l.event_id=e.id AND l.site_id=e.site_id
   WHERE e.tenant_id=$1::uuid AND e.site_id=$2::uuid
   GROUP BY e.condition_code ORDER BY count(DISTINCT e.id) DESC,e.condition_code LIMIT 100`,tenant,site)
  if err!=nil{return err};defer rows.Close()
  for rows.Next(){var x CaseInsight;if err=rows.Scan(&x.Condition,&x.Events,&x.Cases);err!=nil{return err};out=append(out,x)}
  return rows.Err()
 })
 return out,err
}
