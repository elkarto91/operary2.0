package store

import (
 "context"
 "database/sql"
 "errors"
 "strings"
 "time"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)
type CaseWork struct{
 ID string `json:"id"`
 Title string `json:"title"`
 Status string `json:"status"`
 AssignedTo *string `json:"assigned_to"`
}
type CaseNote struct{ID string `json:"id"`;Kind string `json:"kind"`;Body string `json:"body"`}
type ShiftRecord struct{ID string `json:"id"`;Label string `json:"label"`}
type HandoverRecord struct{ID string `json:"id"`;From string `json:"from"`;To string `json:"to"`;Status string `json:"status"`;Note string `json:"note"`}
type CaseDetail struct{
 ID string `json:"id"`
 SiteID string `json:"site_id"`
 State string `json:"state"`
 Version int `json:"version"`
 Work []CaseWork `json:"work"`
 Notes []CaseNote `json:"notes"`
 Handovers []HandoverRecord `json:"handovers"`
}
type CaseCommand struct{
 Action string `json:"action"`
 ExpectedVersion int `json:"expected_version"`
 WorkID string `json:"work_id"`
 Title string `json:"title"`
 Note string `json:"note"`
 Reason string `json:"reason"`
}
type WorkResult struct{CaseID string `json:"case_id"`;State string `json:"state"`;Version int `json:"version"`;ID string `json:"id"`}

func lockCase(ctx context.Context,tx *sql.Tx,tenant,site,caseID string)(string,int,error){
 var state string;var version int
 err:=tx.QueryRowContext(ctx,`SELECT state,version FROM execution.resolution_cases
 WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid FOR UPDATE`,tenant,site,caseID).Scan(&state,&version)
 if errors.Is(err,sql.ErrNoRows){return "",0,ErrNotFound}
 return state,version,err
}
func transitionCase(ctx context.Context,tx *sql.Tx,a Actor,tenant,site,caseID,from,to string,expected int,reason string)error{
 res,err:=tx.ExecContext(ctx,`UPDATE execution.resolution_cases SET state=$5,version=version+1
 WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid AND state=$4 AND version=$6`,
 tenant,site,caseID,from,to,expected)
 if err!=nil{return err}
 n,err:=res.RowsAffected();if err!=nil{return err};if n!=1{return ErrVersionConflict}
 _,err=tx.ExecContext(ctx,`INSERT INTO execution.case_transitions
 (tenant_id,case_id,actor_id,from_state,to_state,expected_version,policy_version,reason)
 VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6,'synthetic-workflow-v1',$7)`,
 tenant,caseID,a.ID,from,to,expected,reason)
 return err
}
func(s *Store)CaseCommand(ctx context.Context,p identity.Principal,tenant,site,caseID string,in CaseCommand)(WorkResult,error){
 if !recordID.MatchString(site)||!recordID.MatchString(caseID)||in.ExpectedVersion<1{return WorkResult{},ErrBadInput}
 in.Title=strings.TrimSpace(in.Title);in.Note=strings.TrimSpace(in.Note)
 if len(in.Title)>160||len(in.Note)>1500{return WorkResult{},ErrBadInput}
 result:=WorkResult{CaseID:caseID}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised} // POC guard; delegated roles require distinct review.
  state,version,err:=lockCase(ctx,tx,tenant,site,caseID);if err!=nil{return err}
  if version!=in.ExpectedVersion{return ErrVersionConflict}
  switch in.Action{
  case "create_work":
   if len(in.Title)<3||len(in.Title)>160||state!="QUALIFIED"&&state!="ASSIGNED"&&state!="IN_PROGRESS"&&state!="REOPENED"{return ErrBadInput}
   err=tx.QueryRowContext(ctx,`INSERT INTO execution.work_items
    (tenant_id,site_id,case_id,title,status,assigned_actor_id,created_by)
    VALUES($1::uuid,$2::uuid,$3::uuid,$4,'ASSIGNED',$5::uuid,$5::uuid) RETURNING id::text`,
    tenant,site,caseID,in.Title,a.ID).Scan(&result.ID)
   if err!=nil{return err}
   if state=="QUALIFIED"||state=="REOPENED"{err=transitionCase(ctx,tx,a,tenant,site,caseID,state,"ASSIGNED",version,"New accountable work assigned")}
  case "start_work","complete_work":
   if !recordID.MatchString(in.WorkID){return ErrBadInput}
   var old string;var assigned string
   err=tx.QueryRowContext(ctx,`SELECT status,assigned_actor_id::text FROM execution.work_items
    WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND case_id=$3::uuid AND id=$4::uuid FOR UPDATE`,
    tenant,site,caseID,in.WorkID).Scan(&old,&assigned)
   if errors.Is(err,sql.ErrNoRows){return ErrNotFound};if err!=nil{return err}
   if assigned!=a.ID{return ErrUnauthorised}
   var target string
   if in.Action=="start_work"&&old=="ASSIGNED"{target="IN_PROGRESS"
   }else if in.Action=="complete_work"&&old=="IN_PROGRESS"{target="DONE"
   }else{return ErrBadInput}
   _,err=tx.ExecContext(ctx,`UPDATE execution.work_items SET status=$5,completed_at=CASE WHEN $5='DONE' THEN now() ELSE completed_at END,
    completed_by=CASE WHEN $5='DONE' THEN $6::uuid ELSE completed_by END
    WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND case_id=$3::uuid AND id=$4::uuid`,
    tenant,site,caseID,in.WorkID,target,a.ID)
   if err!=nil{return err};result.ID=in.WorkID
   if state=="ASSIGNED"&&target=="IN_PROGRESS"{
    err=transitionCase(ctx,tx,a,tenant,site,caseID,state,"IN_PROGRESS",version,"Assigned work started")
   }else if target=="DONE"&&state=="IN_PROGRESS"{
    var pending int
    err=tx.QueryRowContext(ctx,`SELECT count(*) FROM execution.work_items
      WHERE tenant_id=$1::uuid AND case_id=$2::uuid AND status NOT IN ('DONE','CANCELLED')`,tenant,caseID).Scan(&pending)
    if err!=nil{return err}
    if pending==0{err=transitionCase(ctx,tx,a,tenant,site,caseID,state,"AWAITING_VERIFICATION",version,"All accountable work completed")}
   }
  case "progress","escalation":
   if len(in.Note)<3||state=="CLOSED"||state=="CANCELLED"{return ErrBadInput}
   err=tx.QueryRowContext(ctx,`INSERT INTO execution.case_notes(tenant_id,case_id,site_id,actor_id,note_kind,body)
    VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6) RETURNING id::text`,
    tenant,caseID,site,a.ID,in.Action,in.Note).Scan(&result.ID)
  default:return ErrBadInput
  }
  if err!=nil{return err}
  return tx.QueryRowContext(ctx,`SELECT state,version FROM execution.resolution_cases
   WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid`,tenant,site,caseID).Scan(&result.State,&result.Version)
 })
 return result,err
}
func(s *Store)CaseDetail(ctx context.Context,p identity.Principal,tenant,site,caseID string)(CaseDetail,error){
 result:=CaseDetail{ID:caseID,SiteID:site,Work:[]CaseWork{},Notes:[]CaseNote{},Handovers:[]HandoverRecord{}}
 if !recordID.MatchString(site)||!recordID.MatchString(caseID){return result,ErrBadInput}
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !canReadCase(a){return ErrUnauthorised}
  err:=tx.QueryRowContext(ctx,`SELECT state,version FROM execution.resolution_cases WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid`,
   tenant,site,caseID).Scan(&result.State,&result.Version)
  if errors.Is(err,sql.ErrNoRows){return ErrNotFound};if err!=nil{return err}
  rows,err:=tx.QueryContext(ctx,`SELECT id::text,title,status,assigned_actor_id::text FROM execution.work_items
    WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND case_id=$3::uuid ORDER BY created_at,id LIMIT 200`,tenant,site,caseID)
  if err!=nil{return err}
  for rows.Next(){var item CaseWork;var actor sql.NullString;if err=rows.Scan(&item.ID,&item.Title,&item.Status,&actor);err!=nil{rows.Close();return err};if actor.Valid{item.AssignedTo=&actor.String};result.Work=append(result.Work,item)}
  err=rows.Err();rows.Close();if err!=nil{return err}
  rows,err=tx.QueryContext(ctx,`SELECT id::text,note_kind,body FROM execution.case_notes
    WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND case_id=$3::uuid ORDER BY created_at,id LIMIT 200`,tenant,site,caseID)
  if err!=nil{return err}
  for rows.Next(){var item CaseNote;if err=rows.Scan(&item.ID,&item.Kind,&item.Body);err!=nil{rows.Close();return err};result.Notes=append(result.Notes,item)}
  err=rows.Err();rows.Close();if err!=nil{return err}
  rows,err=tx.QueryContext(ctx,`SELECT id::text,from_shift_id::text,to_shift_id::text,status,COALESCE(case_note,'') FROM execution.handover_records
   WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND case_id=$3::uuid ORDER BY created_at,id LIMIT 200`,tenant,site,caseID)
  if err!=nil{return err}
  for rows.Next(){var item HandoverRecord;if err=rows.Scan(&item.ID,&item.From,&item.To,&item.Status,&item.Note);err!=nil{rows.Close();return err};result.Handovers=append(result.Handovers,item)}
  err=rows.Err();rows.Close();return err
 })
 return result,err
}
func(s *Store)CreateShift(ctx context.Context,p identity.Principal,tenant,site,label string,from,to time.Time)(ShiftRecord,error){
 label=strings.TrimSpace(label)
 if !recordID.MatchString(site)||len(label)<2||len(label)>80||!to.After(from)||to.Sub(from)>24*time.Hour{return ShiftRecord{},ErrBadInput}
 out:=ShiftRecord{Label:label}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyExecutionSite(ctx,tx,tenant,site);err!=nil{return err}
  return tx.QueryRowContext(ctx,`INSERT INTO execution.shifts(tenant_id,site_id,shift_label,starts_at,ends_at,supervisor_id)
   VALUES($1::uuid,$2::uuid,$3,$4,$5,$6::uuid) RETURNING id::text`,tenant,site,label,from,to,a.ID).Scan(&out.ID)
 })
 return out,err
}
func(s *Store)CreateHandover(ctx context.Context,p identity.Principal,tenant,site,caseID,fromShift,toShift,note string)(HandoverRecord,error){
 if !recordID.MatchString(site)||!recordID.MatchString(caseID)||!recordID.MatchString(fromShift)||!recordID.MatchString(toShift)||fromShift==toShift||len(note)<3||len(note)>1500{return HandoverRecord{},ErrBadInput}
 out:=HandoverRecord{From:fromShift,To:toShift,Note:note,Status:"PENDING"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  state,_,err:=lockCase(ctx,tx,tenant,site,caseID);if err!=nil{return err}
  if state=="CLOSED"||state=="CANCELLED"{return ErrBadInput}
  var count int
  err=tx.QueryRowContext(ctx,`SELECT count(*) FROM execution.shifts
    WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id IN ($3::uuid,$4::uuid)`,
    tenant,site,fromShift,toShift).Scan(&count)
  if err!=nil{return err};if count!=2{return ErrBadInput}
  return tx.QueryRowContext(ctx,`INSERT INTO execution.handover_records
   (tenant_id,site_id,case_id,from_shift_id,to_shift_id,outgoing_actor_id,case_note)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::uuid,$7) RETURNING id::text`,
   tenant,site,caseID,fromShift,toShift,a.ID,note).Scan(&out.ID)
 })
 return out,err
}
func(s *Store)AcceptHandover(ctx context.Context,p identity.Principal,tenant,site,caseID,handoverID string)(HandoverRecord,error){
 if !recordID.MatchString(site)||!recordID.MatchString(caseID)||!recordID.MatchString(handoverID){return HandoverRecord{},ErrBadInput}
 out:=HandoverRecord{ID:handoverID}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  var outgoing sql.NullString
  err:=tx.QueryRowContext(ctx,`SELECT outgoing_actor_id::text FROM execution.handover_records
   WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND case_id=$3::uuid AND id=$4::uuid AND status='PENDING' FOR UPDATE`,
   tenant,site,caseID,handoverID).Scan(&outgoing)
  if errors.Is(err,sql.ErrNoRows){return ErrNotFound};if err!=nil{return err}
  if outgoing.Valid&&outgoing.String==a.ID{return ErrUnauthorised}
  _,err=tx.ExecContext(ctx,`UPDATE execution.handover_records SET status='ACCEPTED',incoming_actor_id=$5::uuid,accepted_at=now()
   WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND case_id=$3::uuid AND id=$4::uuid AND status='PENDING'`,tenant,site,caseID,handoverID,a.ID)
  out.Status="ACCEPTED";return err
 })
 return out,err
}
