package store

import (
 "context"
 "database/sql"
 "strings"
 "time"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)
type ExternalObligation struct{
 ID string `json:"id"`
 Kind string `json:"kind"`
 Reference string `json:"reference"`
 Status string `json:"status"`
 ObservedAt *time.Time `json:"observed_at"`
}
type ObligationObservation struct{
 ID string `json:"id"`
 ObligationID string `json:"obligation_id"`
 Status string `json:"status"`
 SourceVersion string `json:"source_version"`
 RecordedAt time.Time `json:"recorded_at"`
}
type ObligationInput struct{
 SystemKind string `json:"system_kind"`
 ExternalRecordRef string `json:"external_record_ref"`
 ObligationKind string `json:"obligation_kind"`
}
type ObligationSync struct{
 Status string `json:"status"`
 SourceVersion string `json:"source_version"`
}
type VerificationCommand struct{
 Action string `json:"action"`
 Reason string `json:"reason"`
 ExpectedVersion int `json:"expected_version"`
}
type VerificationResult struct{State string `json:"state"`;Version int `json:"version"`;DecisionID string `json:"decision_id"`}
func canReadCase(a Actor)bool{
 for _,r:=range a.Roles{if r=="quality"||r=="auditor"||r=="tenant_admin"{return true}}
 return false
}
func canReview(a Actor)bool{
 for _,r:=range a.Roles{if r=="quality"||r=="tenant_admin"{return true}}
 return false
}
func canClose(a Actor)bool{
 for _,r:=range a.Roles{if r=="tenant_admin"{return true}}
 return false
}
func(s *Store)AddMockObligation(ctx context.Context,p identity.Principal,tenant,site,caseID string,in ObligationInput)(ExternalObligation,error){
 if !recordID.MatchString(site)||!recordID.MatchString(caseID)|| (in.SystemKind!="CMMS"&&in.SystemKind!="QMS")||
 len(in.ExternalRecordRef)<3||len(in.ExternalRecordRef)>128||len(in.ObligationKind)<3||len(in.ObligationKind)>100{return ExternalObligation{},ErrBadInput}
 out:=ExternalObligation{Kind:in.SystemKind,Reference:in.ExternalRecordRef,Status:"PENDING"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  state,_,err:=lockCase(ctx,tx,tenant,site,caseID);if err!=nil{return err}
  if state=="CLOSED"||state=="CANCELLED"{return ErrBadInput}
  return tx.QueryRowContext(ctx,`INSERT INTO execution.external_obligations
   (tenant_id,case_id,system_kind,external_record_ref,obligation_kind,status)
   VALUES($1::uuid,$2::uuid,$3,$4,$5,'PENDING') RETURNING id::text`,
   tenant,caseID,in.SystemKind,in.ExternalRecordRef,in.ObligationKind).Scan(&out.ID)
 })
 return out,err
}
func(s *Store)SyncMockObligation(ctx context.Context,p identity.Principal,tenant,site,caseID,obligationID string,in ObligationSync)(ExternalObligation,error){
 if !recordID.MatchString(site)||!recordID.MatchString(caseID)||!recordID.MatchString(obligationID)||
 (in.Status!="SATISFIED"&&in.Status!="REJECTED"&&in.Status!="UNKNOWN")||
 len(in.SourceVersion)<3||len(in.SourceVersion)>128{return ExternalObligation{},ErrBadInput}
 var out ExternalObligation
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  state,_,err:=lockCase(ctx,tx,tenant,site,caseID);if err!=nil{return err}
  if state=="CLOSED"{return ErrBadInput}
  err=tx.QueryRowContext(ctx,`UPDATE execution.external_obligations
   SET status=$5,source_version=$6,observed_at=now()
   WHERE tenant_id=$1::uuid AND case_id=$2::uuid AND id=$3::uuid
   AND EXISTS(SELECT 1 FROM execution.resolution_cases c WHERE c.tenant_id=$1::uuid AND c.id=$2::uuid AND c.site_id=$4::uuid)
   RETURNING id::text,system_kind,external_record_ref,status,observed_at`,
   tenant,caseID,obligationID,site,in.Status,in.SourceVersion).Scan(&out.ID,&out.Kind,&out.Reference,&out.Status,&out.ObservedAt)
  if err!=nil{return err}
  _,err=tx.ExecContext(ctx,`INSERT INTO execution.obligation_observations
   (tenant_id,case_id,obligation_id,actor_id,status,source_version)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6)`,
   tenant,caseID,obligationID,a.ID,in.Status,in.SourceVersion)
  return err
 })
 return out,err
}
func(s *Store)Obligations(ctx context.Context,p identity.Principal,tenant,site,caseID string)([]ExternalObligation,error){
 out:=make([]ExternalObligation,0)
 if !recordID.MatchString(site)||!recordID.MatchString(caseID){return nil,ErrBadInput}
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !canReadCase(a){return ErrUnauthorised}
  var exists bool
  if err:=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM execution.resolution_cases WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid)`,tenant,site,caseID).Scan(&exists);err!=nil{return err}
  if !exists{return ErrNotFound}
  rows,err:=tx.QueryContext(ctx,`SELECT id::text,system_kind,external_record_ref,status,observed_at
   FROM execution.external_obligations WHERE tenant_id=$1::uuid AND case_id=$2::uuid ORDER BY id LIMIT 100`,tenant,caseID)
  if err!=nil{return err};defer rows.Close()
  for rows.Next(){var item ExternalObligation;var when sql.NullTime
   if err=rows.Scan(&item.ID,&item.Kind,&item.Reference,&item.Status,&when);err!=nil{return err}
   if when.Valid{item.ObservedAt=&when.Time};out=append(out,item)
  }
  return rows.Err()
 })
 return out,err
}
func(s *Store)VerifyCase(ctx context.Context,p identity.Principal,tenant,site,caseID string,in VerificationCommand)(VerificationResult,error){
 in.Reason=strings.TrimSpace(in.Reason)
 if !recordID.MatchString(site)||!recordID.MatchString(caseID)||in.ExpectedVersion<1||
 len(in.Reason)<5||len(in.Reason)>1000||
 (in.Action!="approve"&&in.Action!="reject"&&in.Action!="close"){return VerificationResult{},ErrBadInput}
 result:=VerificationResult{}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !canReview(a){return ErrUnauthorised}
  state,version,err:=lockCase(ctx,tx,tenant,site,caseID);if err!=nil{return err}
  if version!=in.ExpectedVersion{return ErrVersionConflict}
  if in.Action=="close"{
   // Reviewer and closure authority must be different people even in a mock pilot.
   if !canClose(a){return ErrUnauthorised}
   if state!="VERIFIED"{return ErrBadInput}
   var reviewerID string
   err=tx.QueryRowContext(ctx,`SELECT reviewer_id::text FROM execution.verification_decisions
     WHERE tenant_id=$1::uuid AND case_id=$2::uuid AND action='approve'
     ORDER BY decided_at DESC,id DESC LIMIT 1`,tenant,caseID).Scan(&reviewerID)
   if err!=nil{return err}
   if reviewerID==a.ID{return ErrUnauthorised}
   var missing int
   err=tx.QueryRowContext(ctx,`SELECT count(*) FROM execution.external_obligations
    WHERE tenant_id=$1::uuid AND case_id=$2::uuid
      AND (status!='SATISFIED' OR observed_at IS NULL OR observed_at < now()-interval '24 hours')`,
    tenant,caseID).Scan(&missing)
   if err!=nil{return err}
   if missing>0{return ErrBadInput}
   err=transitionCase(ctx,tx,a,tenant,site,caseID,state,"CLOSED",version,in.Reason)
   if err!=nil{return err}
   _,err=tx.ExecContext(ctx,`UPDATE execution.resolution_cases SET closed_at=now()
    WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid`,tenant,site,caseID)
  }else{
   if state!="AWAITING_VERIFICATION"{return ErrBadInput}
   var incomplete,pending,untrusted,ownWork,missingEvidence int
   err=tx.QueryRowContext(ctx,`SELECT
     (SELECT count(*) FROM execution.work_items WHERE tenant_id=$1::uuid AND case_id=$2::uuid AND status NOT IN ('DONE','CANCELLED')),
     (SELECT count(*) FROM execution.handover_records WHERE tenant_id=$1::uuid AND case_id=$2::uuid AND status='PENDING'),
     (SELECT count(*) FROM execution.external_obligations WHERE tenant_id=$1::uuid AND case_id=$2::uuid
       AND (status!='SATISFIED' OR observed_at IS NULL OR observed_at < now()-interval '24 hours')),
     (SELECT count(*) FROM execution.work_items WHERE tenant_id=$1::uuid AND case_id=$2::uuid AND completed_by=$3::uuid),
     (SELECT count(*) FROM execution.work_items w WHERE w.tenant_id=$1::uuid AND w.case_id=$2::uuid AND w.status='DONE'
       AND NOT EXISTS(SELECT 1 FROM execution.evidence_revisions e
         WHERE e.tenant_id=w.tenant_id AND e.case_id=w.case_id AND e.work_item_id=w.id))
    `,tenant,caseID,a.ID).Scan(&incomplete,&pending,&untrusted,&ownWork,&missingEvidence)
   if err!=nil{return err}
   if ownWork>0{return ErrUnauthorised}
   if incomplete>0||pending>0||missingEvidence>0{return ErrBadInput}
   // Reject can proceed when an external record remains unresolved; approval cannot.
   if in.Action=="approve"&&untrusted>0{return ErrBadInput}
   target:="VERIFIED";if in.Action=="reject"{target="REOPENED"}
   err=transitionCase(ctx,tx,a,tenant,site,caseID,state,target,version,in.Reason);if err!=nil{return err}
   err=tx.QueryRowContext(ctx,`INSERT INTO execution.verification_decisions
    (tenant_id,case_id,site_id,reviewer_id,action,policy_version,reason,case_version)
    VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,'synthetic-poc-v1',$6,$7) RETURNING id::text`,
    tenant,caseID,site,a.ID,in.Action,in.Reason,version).Scan(&result.DecisionID)
  }
  if err!=nil{return err}
  return tx.QueryRowContext(ctx,`SELECT state,version FROM execution.resolution_cases
    WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid`,tenant,site,caseID).Scan(&result.State,&result.Version)
 })
 return result,err
}

func(s *Store)ObligationHistory(ctx context.Context,p identity.Principal,tenant,site,caseID string)([]ObligationObservation,error){
 out:=make([]ObligationObservation,0)
 if !recordID.MatchString(site)||!recordID.MatchString(caseID){return nil,ErrBadInput}
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !canReadCase(a){return ErrUnauthorised}
  var exists bool
  if err:=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM execution.resolution_cases
     WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid)`,tenant,site,caseID).Scan(&exists);err!=nil{return err}
  if !exists{return ErrNotFound}
  rows,err:=tx.QueryContext(ctx,`SELECT o.id::text,o.obligation_id::text,o.status,o.source_version,o.recorded_at
    FROM execution.obligation_observations o
    JOIN execution.external_obligations b
    ON b.tenant_id=o.tenant_id AND b.id=o.obligation_id AND b.case_id=o.case_id
    WHERE o.tenant_id=$1::uuid AND o.case_id=$2::uuid
    ORDER BY o.recorded_at,o.id LIMIT 250`,tenant,caseID)
  if err!=nil{return err};defer rows.Close()
  for rows.Next(){
   var item ObligationObservation
   if err=rows.Scan(&item.ID,&item.ObligationID,&item.Status,&item.SourceVersion,&item.RecordedAt);err!=nil{return err}
   out=append(out,item)
  }
  return rows.Err()
 })
 return out,err
}
