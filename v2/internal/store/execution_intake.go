package store

import (
 "context"
 "database/sql"
 "errors"
 "strings"
 "time"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)
type MockSourceEventInput struct{
 SiteID string `json:"site_id"`
 SourceKey string `json:"source_key"`
 EventID string `json:"event_id"`
 CorrelationKey string `json:"correlation_key"`
 ConditionCode string `json:"condition_code"`
 Title string `json:"title"`
}
type ExecutionIntakeReceipt struct{
 EventID string `json:"event_id"`
 CaseID string `json:"case_id"`
 CaseState string `json:"case_state"`
 Qualification string `json:"qualification"`
 Duplicate bool `json:"duplicate"`
}
type ResolutionCaseSummary struct{
 ID string `json:"id"`
 SiteID string `json:"site_id"`
 Number int64 `json:"case_number"`
 Title string `json:"title"`
 CorrelationKey string `json:"correlation_key"`
 State string `json:"state"`
 Version int `json:"version"`
 Events int `json:"source_events"`
}
// AcceptMockEvent is explicitly synthetic and restricted to a tenant administrator.
// A real source gateway requires separate authenticated machine identity, adapters,
// safety segmentation, event policy and operator governance before OT connectivity.
func verifyExecutionSite(ctx context.Context,tx *sql.Tx,tenant,site string)error{
 if !recordID.MatchString(site){return ErrBadInput}
 var present bool
 err:=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM platform.sites
  WHERE tenant_id=$1::uuid AND id=$2::uuid AND classification='synthetic')`,tenant,site).Scan(&present)
 if err!=nil{return err}
 if !present{return ErrNotFound}
 return nil
}
func(s *Store)AcceptMockEvent(ctx context.Context,p identity.Principal,tenant string,in MockSourceEventInput)(ExecutionIntakeReceipt,error){
 in.SourceKey=strings.TrimSpace(in.SourceKey)
 in.EventID=strings.TrimSpace(in.EventID)
 in.CorrelationKey=strings.TrimSpace(in.CorrelationKey)
 in.ConditionCode=strings.TrimSpace(in.ConditionCode)
 in.Title=strings.TrimSpace(in.Title)
 if !recordID.MatchString(in.SiteID)||len(in.SourceKey)<2||len(in.SourceKey)>128||
 len(in.EventID)<2||len(in.EventID)>256||len(in.CorrelationKey)<2||len(in.CorrelationKey)>128||
 len(in.ConditionCode)<2||len(in.ConditionCode)>100||len(in.Title)<3||len(in.Title)>160{return ExecutionIntakeReceipt{},ErrBadInput}
 out:=ExecutionIntakeReceipt{CaseState:"QUALIFIED",Qualification:"accepted"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyExecutionSite(ctx,tx,tenant,in.SiteID);err!=nil{return err}
  var receipt string
  err:=tx.QueryRowContext(ctx,`INSERT INTO platform.inbox_messages(tenant_id,source_key,external_event_id,payload)
   VALUES($1::uuid,$2,$3,jsonb_build_object('synthetic',true,'site_id',$4::text,'condition',$5::text,'correlation',$6::text,'title',$7::text))
   ON CONFLICT(tenant_id,source_key,external_event_id) DO NOTHING RETURNING id::text`,
   tenant,in.SourceKey,in.EventID,in.SiteID,in.ConditionCode,in.CorrelationKey,in.Title).Scan(&receipt)
  if errors.Is(err,sql.ErrNoRows){
   var payloadSite,payloadCondition,payloadCorrelation,payloadTitle string
   err=tx.QueryRowContext(ctx,`SELECT id::text,payload->>'site_id',payload->>'condition',payload->>'correlation',payload->>'title'
    FROM platform.inbox_messages WHERE tenant_id=$1::uuid AND source_key=$2 AND external_event_id=$3`,
    tenant,in.SourceKey,in.EventID).Scan(&receipt,&payloadSite,&payloadCondition,&payloadCorrelation,&payloadTitle)
   if err!=nil{return err}
   if payloadSite!=in.SiteID||payloadCondition!=in.ConditionCode||payloadCorrelation!=in.CorrelationKey||payloadTitle!=in.Title{return ErrSourceConflict}
   out.Duplicate=true
  }else if err!=nil{return err}
  err=tx.QueryRowContext(ctx,`INSERT INTO execution.source_events(
   tenant_id,site_id,inbox_message_id,source_key,external_event_id,condition_code,occurred_at,qualification)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6,$7,'accepted')
   ON CONFLICT(tenant_id,source_key,external_event_id) DO NOTHING RETURNING id::text`,
   tenant,in.SiteID,receipt,in.SourceKey,in.EventID,in.ConditionCode,time.Now().UTC()).Scan(&out.EventID)
  if errors.Is(err,sql.ErrNoRows){
   err=tx.QueryRowContext(ctx,`SELECT id::text FROM execution.source_events
    WHERE tenant_id=$1::uuid AND source_key=$2 AND external_event_id=$3 AND site_id=$4::uuid`,
    tenant,in.SourceKey,in.EventID,in.SiteID).Scan(&out.EventID)
  }
  if err!=nil{return err}
  err=tx.QueryRowContext(ctx,`INSERT INTO execution.resolution_cases(
   tenant_id,site_id,correlation_key,title,state,verification_policy_version)
   VALUES($1::uuid,$2::uuid,$3,$4,'QUALIFIED','synthetic-poc-v1')
   ON CONFLICT(tenant_id,site_id,correlation_key) WHERE state NOT IN ('CLOSED','CANCELLED')
   DO NOTHING RETURNING id::text,state`,
   tenant,in.SiteID,in.CorrelationKey,in.Title).Scan(&out.CaseID,&out.CaseState)
  if errors.Is(err,sql.ErrNoRows) {
   err=tx.QueryRowContext(ctx,`SELECT id::text,state FROM execution.resolution_cases
    WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND correlation_key=$3
    AND state NOT IN ('CLOSED','CANCELLED')`,tenant,in.SiteID,in.CorrelationKey).Scan(&out.CaseID,&out.CaseState)
  }
  if err!=nil{return err}
  _,err=tx.ExecContext(ctx,`INSERT INTO execution.case_event_links(tenant_id,case_id,event_id,site_id)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid) ON CONFLICT DO NOTHING`,tenant,out.CaseID,out.EventID,in.SiteID)
  return err
 })
 return out,err
}
func(s *Store)ExecutionCases(ctx context.Context,p identity.Principal,tenant,site string)([]ResolutionCaseSummary,error){
 out:=make([]ResolutionCaseSummary,0)
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !canReadCase(a){return ErrUnauthorised}
  if err:=verifyExecutionSite(ctx,tx,tenant,site);err!=nil{return err}
  rows,err:=tx.QueryContext(ctx,`SELECT c.id::text,c.site_id::text,c.case_number,c.title,c.correlation_key,c.state,c.version,
   (SELECT count(*) FROM execution.case_event_links l WHERE l.tenant_id=c.tenant_id AND l.case_id=c.id)
   FROM execution.resolution_cases c WHERE c.tenant_id=$1::uuid AND c.site_id=$2::uuid
   ORDER BY c.opened_at,c.id LIMIT 200`,tenant,site)
  if err!=nil{return err};defer rows.Close()
  for rows.Next(){var item ResolutionCaseSummary;if err=rows.Scan(&item.ID,&item.SiteID,&item.Number,&item.Title,&item.CorrelationKey,&item.State,&item.Version,&item.Events);err!=nil{return err};out=append(out,item)}
  return rows.Err()
 })
 return out,err
}
