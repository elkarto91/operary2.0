package store

import (
 "context"
 "database/sql"
 "errors"
 "strings"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)
type CaseEvidenceInput struct{
 WorkID string `json:"work_id"`
 Type string `json:"type"`
 Summary string `json:"summary"`
 Reference string `json:"reference"`
}
type CaseEvidenceRecord struct{
 ID string `json:"id"`
 WorkID string `json:"work_id"`
 Type string `json:"type"`
 Summary string `json:"summary"`
 Reference string `json:"reference"`
}
func(s *Store)RecordCaseEvidence(ctx context.Context,p identity.Principal,tenant,site,caseID string,in CaseEvidenceInput)(CaseEvidenceRecord,error){
 in.Type=strings.TrimSpace(in.Type);in.Summary=strings.TrimSpace(in.Summary);in.Reference=strings.TrimSpace(in.Reference)
 if !recordID.MatchString(site)||!recordID.MatchString(caseID)||!recordID.MatchString(in.WorkID)||
 len(in.Type)<3||len(in.Type)>64||len(in.Summary)<5||len(in.Summary)>1500||len(in.Reference)>500{return CaseEvidenceRecord{},ErrBadInput}
 out:=CaseEvidenceRecord{WorkID:in.WorkID,Type:in.Type,Summary:in.Summary,Reference:in.Reference}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  state,_,err:=lockCase(ctx,tx,tenant,site,caseID);if err!=nil{return err}
  if state=="CLOSED"||state=="CANCELLED"{return ErrBadInput}
  var assigned sql.NullString
  err=tx.QueryRowContext(ctx,`SELECT assigned_actor_id::text FROM execution.work_items
   WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND case_id=$3::uuid AND id=$4::uuid`,
   tenant,site,caseID,in.WorkID).Scan(&assigned)
  if errors.Is(err,sql.ErrNoRows){return ErrNotFound};if err!=nil{return err}
  if !assigned.Valid||assigned.String!=a.ID{return ErrUnauthorised}
  return tx.QueryRowContext(ctx,`INSERT INTO execution.evidence_revisions
   (tenant_id,site_id,case_id,work_item_id,actor_id,evidence_type,evidence_ref,summary)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,$7,$8) RETURNING id::text`,
   tenant,site,caseID,in.WorkID,a.ID,in.Type,in.Reference,in.Summary).Scan(&out.ID)
 })
 return out,err
}
func(s *Store)CaseEvidence(ctx context.Context,p identity.Principal,tenant,site,caseID string)([]CaseEvidenceRecord,error){
 if !recordID.MatchString(site)||!recordID.MatchString(caseID){return nil,ErrBadInput}
 out:=make([]CaseEvidenceRecord,0)
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !canReadCase(a){return ErrUnauthorised}
  var exists bool
  if err:=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM execution.resolution_cases
     WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid)`,tenant,site,caseID).Scan(&exists);err!=nil{return err}
  if !exists{return ErrNotFound}
  rows,err:=tx.QueryContext(ctx,`SELECT id::text,work_item_id::text,evidence_type,summary,COALESCE(evidence_ref,'')
   FROM execution.evidence_revisions WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND case_id=$3::uuid
   ORDER BY recorded_at,id LIMIT 200`,tenant,site,caseID)
  if err!=nil{return err};defer rows.Close()
  for rows.Next(){var item CaseEvidenceRecord;var work sql.NullString
   if err=rows.Scan(&item.ID,&work,&item.Type,&item.Summary,&item.Reference);err!=nil{return err}
   if work.Valid{item.WorkID=work.String};out=append(out,item)
  }
  return rows.Err()
 })
 return out,err
}
