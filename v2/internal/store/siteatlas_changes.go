package store

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "strings"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)
type ChangeProposalInput struct {
 RootNodeID string `json:"root_node_id"`
 Title string `json:"title"`
 Rationale string `json:"rationale"`
}
type ChangeProposal struct {
 ID string `json:"id"`
 RootNodeID string `json:"root_node_id"`
 Title string `json:"title"`
 Rationale string `json:"rationale"`
 Status string `json:"status"`
}
type ChangeAssessment struct{
 ID string `json:"id"`
 Revision int `json:"revision"`
 Preview ImpactPreview `json:"preview"`
}
func(s *Store)CreateChangeProposal(ctx context.Context,p identity.Principal,tenant,site string,in ChangeProposalInput)(ChangeProposal,error){
 in.Title=strings.TrimSpace(in.Title);in.Rationale=strings.TrimSpace(in.Rationale)
 if !recordID.MatchString(in.RootNodeID)||len(in.Title)<3||len(in.Title)>160||len(in.Rationale)<5||len(in.Rationale)>1000{return ChangeProposal{},ErrBadInput}
 result:=ChangeProposal{RootNodeID:in.RootNodeID,Title:in.Title,Rationale:in.Rationale,Status:"DRAFT"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,site);err!=nil{return err}
  return tx.QueryRowContext(ctx,`INSERT INTO siteatlas.change_proposals
    (tenant_id,site_id,root_node_id,title,rationale,requested_by)
    VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6::uuid) RETURNING id::text`,
    tenant,site,in.RootNodeID,in.Title,in.Rationale,a.ID).Scan(&result.ID)
 })
 return result,err
}
func(s *Store)ListChangeProposals(ctx context.Context,p identity.Principal,tenant,site string)([]ChangeProposal,error){
 out:=make([]ChangeProposal,0)
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,site);err!=nil{return err}
  rows,err:=tx.QueryContext(ctx,`SELECT id::text,root_node_id::text,title,rationale,status
    FROM siteatlas.change_proposals WHERE tenant_id=$1::uuid AND site_id=$2::uuid ORDER BY created_at DESC,id LIMIT 200`,tenant,site)
  if err!=nil{return err};defer rows.Close()
  for rows.Next(){var item ChangeProposal;if err=rows.Scan(&item.ID,&item.RootNodeID,&item.Title,&item.Rationale,&item.Status);err!=nil{return err};out=append(out,item)}
  return rows.Err()
 })
 return out,err
}
// RecordAssessment produces a point-in-time immutable, explicitly unapproved
// assessment. The graph is recomputed, not trusted from a client payload.
func(s *Store)RecordAssessment(ctx context.Context,p identity.Principal,tenant,site,proposalID,direction string,depth int)(ChangeAssessment,error){
 if !recordID.MatchString(proposalID){return ChangeAssessment{},ErrBadInput}
 var root string
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  return tx.QueryRowContext(ctx,`SELECT root_node_id::text FROM siteatlas.change_proposals
   WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid AND status!='WITHDRAWN'`,
   tenant,site,proposalID).Scan(&root)
 })
 if errors.Is(err,sql.ErrNoRows){return ChangeAssessment{},ErrNotFound}
 if err!=nil{return ChangeAssessment{},err}
 preview,err:=s.ImpactPreview(ctx,p,tenant,site,root,direction,depth);if err!=nil{return ChangeAssessment{},err}
 snapshot,err:=json.Marshal(preview);if err!=nil{return ChangeAssessment{},err}
 result:=ChangeAssessment{Preview:preview}
 err=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  var state string
  err:=tx.QueryRowContext(ctx,`SELECT status FROM siteatlas.change_proposals
   WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid FOR UPDATE`,tenant,site,proposalID).Scan(&state)
  if err!=nil{return err}
  if state=="WITHDRAWN"{return ErrBadInput}
  err=tx.QueryRowContext(ctx,`SELECT COALESCE(MAX(assessment_revision),0)+1 FROM siteatlas.impact_assessments
   WHERE tenant_id=$1::uuid AND proposal_id=$2::uuid`,tenant,proposalID).Scan(&result.Revision)
  if err!=nil{return err}
  err=tx.QueryRowContext(ctx,`INSERT INTO siteatlas.impact_assessments
   (tenant_id,site_id,proposal_id,assessment_revision,direction,depth,graph_snapshot,incomplete,assessed_by)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6,$7::jsonb,$8,$9::uuid) RETURNING id::text`,
   tenant,site,proposalID,result.Revision,direction,depth,string(snapshot),preview.Incomplete,a.ID).Scan(&result.ID)
  if err!=nil{return err}
  _,err=tx.ExecContext(ctx,`UPDATE siteatlas.change_proposals SET status='ASSESSMENT_RECORDED'
   WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid`,tenant,site,proposalID)
  return err
 })
 return result,err
}
