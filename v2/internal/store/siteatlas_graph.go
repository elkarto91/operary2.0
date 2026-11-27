package store

import (
 "context"
 "database/sql"
 "errors"
 "strings"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)

type GraphNode struct { ID string `json:"id"`; EntityKind string `json:"entity_kind"`; EntityID string `json:"entity_id"`; Label string `json:"label"`; State string `json:"state"` }
type GraphEdge struct { ID string `json:"id"`; From string `json:"from"`; To string `json:"to"`; Relation string `json:"relation"`; State string `json:"state"`; Confidence string `json:"confidence"`; EvidenceRef string `json:"evidence_ref"`; Verification string `json:"verification"` }
type GraphView struct { SiteID string `json:"site_id"`; Nodes []GraphNode `json:"nodes"`; Edges []GraphEdge `json:"edges"` }
type NewRelation struct { FromKind string `json:"from_kind"`; FromID string `json:"from_id"`; ToKind string `json:"to_kind"`; ToID string `json:"to_id"`; Relation string `json:"relation"`; EvidenceRef string `json:"evidence_ref"` }
var graphRelations=map[string]bool{"DEPENDS_ON":true,"CONNECTS_TO":true,"HOSTS":true,"SENDS_DATA_TO":true,"SUPPORTS_OPERATION":true,"LOCATED_AT":true}
func validGraphKind(s string)bool{return s=="equipment"||s=="deployment"}
func graphNode(ctx context.Context,tx *sql.Tx,tenant,site,kind,id string)(string,error){
 var label string
 var err error
 switch kind{
 case "equipment":
  err=tx.QueryRowContext(ctx,`SELECT equipment_code FROM siteatlas.equipment WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid`,tenant,site,id).Scan(&label)
 case "deployment":
  err=tx.QueryRowContext(ctx,`SELECT instance_code FROM siteatlas.deployments WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND id=$3::uuid`,tenant,site,id).Scan(&label)
 default:return "",ErrBadInput
 }
 if errors.Is(err,sql.ErrNoRows){return "",ErrBadInput};if err!=nil{return "",err}
 var nodeID string
 if kind=="equipment"{
  err=tx.QueryRowContext(ctx,`INSERT INTO siteatlas.architecture_nodes(tenant_id,site_id,equipment_id,entity_kind,kind,display_name,state)
  VALUES($1::uuid,$2::uuid,$3::uuid,'equipment','physical', $4,'current')
  ON CONFLICT(tenant_id,equipment_id,state) WHERE equipment_id IS NOT NULL DO NOTHING RETURNING id::text`,tenant,site,id,label).Scan(&nodeID)
 }else{
  err=tx.QueryRowContext(ctx,`INSERT INTO siteatlas.architecture_nodes(tenant_id,site_id,deployment_id,entity_kind,kind,display_name,state)
  VALUES($1::uuid,$2::uuid,$3::uuid,'deployment','technology',$4,'current')
  ON CONFLICT(tenant_id,deployment_id,state) WHERE deployment_id IS NOT NULL DO NOTHING RETURNING id::text`,tenant,site,id,label).Scan(&nodeID)
 }
 if errors.Is(err,sql.ErrNoRows){
  column:="equipment_id";if kind=="deployment"{column="deployment_id"}
  // column is selected from a closed internal enum; no untrusted SQL identifier.
  err=tx.QueryRowContext(ctx,`SELECT id::text FROM siteatlas.architecture_nodes WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND `+column+`=$3::uuid AND state='current'`,tenant,site,id).Scan(&nodeID)
 }
 return nodeID,err
}
func(s *Store)AddRelation(ctx context.Context,p identity.Principal,tenant,site string,in NewRelation)(GraphEdge,error){
 in.Relation=strings.ToUpper(strings.TrimSpace(in.Relation))
 if !graphRelations[in.Relation]||!validGraphKind(in.FromKind)||!validGraphKind(in.ToKind)||!recordID.MatchString(in.FromID)||!recordID.MatchString(in.ToID)||in.FromID==in.ToID||len(in.EvidenceRef)>500{return GraphEdge{},ErrBadInput}
 out:=GraphEdge{Relation:in.Relation,State:"current",Confidence:"unknown",EvidenceRef:in.EvidenceRef,Verification:"synthetic"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,site);err!=nil{return err}
  from,err:=graphNode(ctx,tx,tenant,site,in.FromKind,in.FromID);if err!=nil{return err}
  to,err:=graphNode(ctx,tx,tenant,site,in.ToKind,in.ToID);if err!=nil{return err}
  out.From=from;out.To=to
  return tx.QueryRowContext(ctx,`INSERT INTO siteatlas.architecture_edges
   (tenant_id,site_id,from_node_id,to_node_id,relation_type,state,assertion_status,evidence_ref,confidence,created_by)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,'current','synthetic',$6,'unknown',$7::uuid)
   RETURNING id::text`,tenant,site,from,to,in.Relation,in.EvidenceRef,a.ID).Scan(&out.ID)
 })
 return out,err
}
func(s *Store)Graph(ctx context.Context,p identity.Principal,tenant,site string)(GraphView,error){
 result:=GraphView{SiteID:site,Nodes:[]GraphNode{},Edges:[]GraphEdge{}}
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,site);err!=nil{return err}
  rows,err:=tx.QueryContext(ctx,`SELECT id::text,entity_kind,COALESCE(equipment_id,deployment_id)::text,display_name,state
   FROM siteatlas.architecture_nodes WHERE tenant_id=$1::uuid AND site_id=$2::uuid AND entity_kind IN ('equipment','deployment')
   ORDER BY display_name LIMIT 500`,tenant,site)
  if err!=nil{return err}
  for rows.Next(){var n GraphNode;if err=rows.Scan(&n.ID,&n.EntityKind,&n.EntityID,&n.Label,&n.State);err!=nil{rows.Close();return err};result.Nodes=append(result.Nodes,n)}
  err=rows.Err();rows.Close();if err!=nil{return err}
  rows,err=tx.QueryContext(ctx,`SELECT id::text,from_node_id::text,to_node_id::text,relation_type,state,confidence,COALESCE(evidence_ref,''),assertion_status
   FROM siteatlas.architecture_edges WHERE tenant_id=$1::uuid AND site_id=$2::uuid
   ORDER BY created_at,id LIMIT 1000`,tenant,site)
  if err!=nil{return err}
  for rows.Next(){var e GraphEdge;if err=rows.Scan(&e.ID,&e.From,&e.To,&e.Relation,&e.State,&e.Confidence,&e.EvidenceRef,&e.Verification);err!=nil{rows.Close();return err};result.Edges=append(result.Edges,e)}
  err=rows.Err();rows.Close();return err
 })
 return result,err
}
