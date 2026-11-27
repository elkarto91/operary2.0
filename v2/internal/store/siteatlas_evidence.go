package store

import (
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "strings"
 "time"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)
var ErrVersionConflict=errors.New("evidence review revision mismatch")
var ErrSourceConflict=errors.New("source batch key has different content")
type ImportAssertion struct {
 EdgeID string `json:"edge_id"`
 RecordKey string `json:"record_key"`
 Field string `json:"field"`
 Value string `json:"value"`
}
type ImportEvidenceRequest struct {
 SourceKey string `json:"source_key"`
 BatchKey string `json:"batch_key"`
 Assertions []ImportAssertion `json:"assertions"`
}
type EvidenceBatchResult struct { ID string `json:"id"`; Accepted int `json:"accepted"`; Duplicate bool `json:"duplicate"` }
type EvidenceQueueItem struct {
 ID string `json:"id"`
 EdgeID string `json:"edge_id"`
 Field string `json:"field"`
 Value string `json:"value"`
 SourceKey string `json:"source_key"`
 RecordKey string `json:"record_key"`
 Status string `json:"status"`
 ReviewRevision int `json:"review_revision"`
}
type EvidenceDecisionRequest struct {
 Action string `json:"action"`
 Reason string `json:"reason"`
 ExpectedRevision int `json:"expected_revision"`
}
type EvidenceDecision struct { ID string `json:"id"`; Action string `json:"action"`; Revision int `json:"revision"` }
var evidenceFields=map[string]bool{"criticality":true,"owner":true,"interface_protocol":true}
func validateEvidenceImport(in ImportEvidenceRequest)bool{
 if len(in.SourceKey)<2||len(in.SourceKey)>128||len(in.BatchKey)<2||len(in.BatchKey)>128||
 len(in.Assertions)==0||len(in.Assertions)>50{return false}
 seen:=map[string]bool{}
 for _,a:=range in.Assertions{
  if !recordID.MatchString(a.EdgeID)||len(a.RecordKey)<2||len(a.RecordKey)>128||
  !evidenceFields[a.Field]||len(a.Value)<1||len(a.Value)>160{return false}
  if a.Field=="criticality"&&a.Value!="low"&&a.Value!="medium"&&a.Value!="high"&&a.Value!="unknown"{return false}
  k:=a.RecordKey+"\x00"+a.Field
  if seen[k]{return false};seen[k]=true
 }
 return true
}
// ImportEvidence accepts ONLY candidate assertions. Neither the edge nor its
// verification state is modified; a source record is never automatically truth.
func(s *Store)ImportEvidence(ctx context.Context,p identity.Principal,tenant,site string,in ImportEvidenceRequest)(EvidenceBatchResult,error){
 if !validateEvidenceImport(in){return EvidenceBatchResult{},ErrBadInput}
 encoded,_:=json.Marshal(in.Assertions)
 digest:=sha256.Sum256(encoded);hash:=hex.EncodeToString(digest[:])
 var out EvidenceBatchResult
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,actor Actor)error{
  if !isAdmin(actor){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,site);err!=nil{return err}
  err:=tx.QueryRowContext(ctx,`INSERT INTO siteatlas.evidence_batches
   (tenant_id,site_id,source_key,batch_key,payload_sha256,created_by,source_class)
   VALUES($1::uuid,$2::uuid,$3,$4,$5,$6::uuid,'synthetic')
   ON CONFLICT(tenant_id,source_key,batch_key) DO NOTHING RETURNING id::text`,
   tenant,site,in.SourceKey,in.BatchKey,hash,actor.ID).Scan(&out.ID)
  if errors.Is(err,sql.ErrNoRows){
   var oldHash,oldSite string
   err=tx.QueryRowContext(ctx,`SELECT id::text,payload_sha256,site_id::text
    FROM siteatlas.evidence_batches WHERE tenant_id=$1::uuid AND source_key=$2 AND batch_key=$3`,
    tenant,in.SourceKey,in.BatchKey).Scan(&out.ID,&oldHash,&oldSite)
   if err!=nil{return err}
   if oldHash!=hash||oldSite!=site{return ErrSourceConflict}
   out.Duplicate=true;out.Accepted=len(in.Assertions);return nil
  }
  if err!=nil{return err}
  for _,assertion:=range in.Assertions{
   // FK proves edge belongs to THIS tenant and THIS site.
   _,err=tx.ExecContext(ctx,`INSERT INTO siteatlas.relationship_assertions
    (tenant_id,site_id,edge_id,batch_id,source_record_key,field_name,field_value,source_recorded_at)
    VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6,$7,$8)`,
    tenant,site,assertion.EdgeID,out.ID,assertion.RecordKey,assertion.Field,assertion.Value,time.Now().UTC())
   if err!=nil{return err}
   out.Accepted++
  }
  return nil
 })
 return out,err
}
func(s *Store)EvidenceQueue(ctx context.Context,p identity.Principal,tenant,site string)([]EvidenceQueueItem,error){
 result:=make([]EvidenceQueueItem,0)
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,actor Actor)error{
  if !isAdmin(actor){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,site);err!=nil{return err}
  rows,err:=tx.QueryContext(ctx,`SELECT a.id::text,a.edge_id::text,a.field_name,a.field_value,
   b.source_key,a.source_record_key,COALESCE(r.revision,0),
   CASE WHEN r.accepted_assertion_id=a.id THEN 'accepted'
     WHEN EXISTS(SELECT 1 FROM siteatlas.relationship_review_decisions d
       WHERE d.tenant_id=a.tenant_id AND d.assertion_id=a.id AND d.action='reject') THEN 'rejected'
     WHEN r.accepted_assertion_id IS NOT NULL AND accepted.field_value IS DISTINCT FROM a.field_value THEN 'conflicted'
     ELSE 'candidate' END
   FROM siteatlas.relationship_assertions a
   JOIN siteatlas.evidence_batches b ON b.tenant_id=a.tenant_id AND b.id=a.batch_id
   LEFT JOIN siteatlas.relationship_review_state r
     ON r.tenant_id=a.tenant_id AND r.edge_id=a.edge_id AND r.field_name=a.field_name
   LEFT JOIN siteatlas.relationship_assertions accepted
     ON accepted.tenant_id=r.tenant_id AND accepted.id=r.accepted_assertion_id
   WHERE a.tenant_id=$1::uuid AND a.site_id=$2::uuid
   ORDER BY a.created_at,a.id LIMIT 500`,tenant,site)
  if err!=nil{return err};defer rows.Close()
  for rows.Next(){var e EvidenceQueueItem
   if err=rows.Scan(&e.ID,&e.EdgeID,&e.Field,&e.Value,&e.SourceKey,&e.RecordKey,&e.ReviewRevision,&e.Status);err!=nil{return err}
   result=append(result,e)
  }
  return rows.Err()
 })
 return result,err
}
func(s *Store)DecideEvidence(ctx context.Context,p identity.Principal,tenant,site,assertionID string,in EvidenceDecisionRequest)(EvidenceDecision,error){
 in.Reason=strings.TrimSpace(in.Reason)
 if !recordID.MatchString(assertionID)||(in.Action!="accept"&&in.Action!="reject")||
 len(in.Reason)<3||len(in.Reason)>500||in.ExpectedRevision<0{return EvidenceDecision{},ErrBadInput}
 out:=EvidenceDecision{Action:in.Action}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,actor Actor)error{
  if !isAdmin(actor){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,site);err!=nil{return err}
  var edgeID,field string
  err:=tx.QueryRowContext(ctx,`SELECT edge_id::text,field_name FROM siteatlas.relationship_assertions
   WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid`,tenant,site,assertionID).Scan(&edgeID,&field)
  if errors.Is(err,sql.ErrNoRows){return ErrNotFound};if err!=nil{return err}
  _,err=tx.ExecContext(ctx,`INSERT INTO siteatlas.relationship_review_state(tenant_id,site_id,edge_id,field_name)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4) ON CONFLICT(tenant_id,edge_id,field_name) DO NOTHING`,tenant,site,edgeID,field)
  if err!=nil{return err}
  var revision int
  err=tx.QueryRowContext(ctx,`SELECT revision FROM siteatlas.relationship_review_state
   WHERE tenant_id=$1::uuid AND edge_id=$2::uuid AND field_name=$3 FOR UPDATE`,
   tenant,edgeID,field).Scan(&revision)
  if err!=nil{return err}
  if revision!=in.ExpectedRevision{return ErrVersionConflict}
  accepted:=any(nil)
  if in.Action=="accept"{accepted=assertionID}
  _,err=tx.ExecContext(ctx,`UPDATE siteatlas.relationship_review_state SET revision=revision+1,
    accepted_assertion_id=CASE WHEN $5::uuid IS NULL THEN accepted_assertion_id ELSE $5::uuid END
    WHERE tenant_id=$1::uuid AND edge_id=$2::uuid AND field_name=$3 AND revision=$4`,
    tenant,edgeID,field,revision,accepted)
  if err!=nil{return err}
  out.Revision=revision+1
  return tx.QueryRowContext(ctx,`INSERT INTO siteatlas.relationship_review_decisions
   (tenant_id,site_id,edge_id,assertion_id,field_name,revision,action,actor_id,reason)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6,$7,$8::uuid,$9) RETURNING id::text`,
   tenant,site,edgeID,assertionID,field,out.Revision,in.Action,actor.ID,in.Reason).Scan(&out.ID)
 })
 return out,err
}
