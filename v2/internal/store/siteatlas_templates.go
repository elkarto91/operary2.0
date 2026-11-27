package store
import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "regexp"
 "strings"
 "github.com/elkarto91/operary2.0/v2/internal/identity"
)
var industryCode=regexp.MustCompile(`^[a-z][a-z0-9-]{1,39}$`)
type IndustryTemplateRecord struct{ID string `json:"id"`;Code string `json:"code"`;Name string `json:"name"`;Version int `json:"version"`;Status string `json:"status"`}
type CustomSiteTypeInput struct{Code string `json:"code"`;Name string `json:"name"`;ExpectedAreas []string `json:"expected_areas"`;ExpectedTechnologies []string `json:"expected_technologies"`}
type CustomSiteTypeRecord struct{ID string `json:"id"`;VersionID string `json:"version_id"`;Code string `json:"code"`;Status string `json:"status"`}
func(s *Store)CreateIndustryDraft(ctx context.Context,p identity.Principal,tenant,code,name string)(IndustryTemplateRecord,error){
 code=strings.ToLower(strings.TrimSpace(code));name=strings.TrimSpace(name)
 if !industryCode.MatchString(code)||!validName(name){return IndustryTemplateRecord{},ErrBadInput}
 out:=IndustryTemplateRecord{Code:code,Name:name,Version:1,Status:"draft"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  err:=tx.QueryRowContext(ctx,`INSERT INTO siteatlas.industry_templates(tenant_id,code,name,version,status)
   VALUES($1::uuid,$2,$3,1,'draft') RETURNING id::text`,tenant,code,name).Scan(&out.ID);if err!=nil{return err}
  _,err=tx.ExecContext(ctx,`INSERT INTO siteatlas.template_publications
   (tenant_id,template_id,actor_id,action,subject_id) VALUES($1::uuid,$2::uuid,$3::uuid,'create_draft',$2::uuid)`,tenant,out.ID,a.ID)
  return err
 })
 return out,err
}
func(s *Store)ListIndustryTemplates(ctx context.Context,p identity.Principal,tenant string)([]IndustryTemplateRecord,error){
 out:=make([]IndustryTemplateRecord,0)
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  rows,err:=tx.QueryContext(ctx,`SELECT id::text,code,name,version,status FROM siteatlas.industry_templates
   WHERE tenant_id=$1::uuid ORDER BY code,version LIMIT 100`,tenant)
  if err!=nil{return err};defer rows.Close()
  for rows.Next(){var item IndustryTemplateRecord;if err=rows.Scan(&item.ID,&item.Code,&item.Name,&item.Version,&item.Status);err!=nil{return err};out=append(out,item)}
  return rows.Err()
 })
 return out,err
}
func(s *Store)AddCustomSiteType(ctx context.Context,p identity.Principal,tenant,templateID string,in CustomSiteTypeInput)(CustomSiteTypeRecord,error){
 in.Code=strings.ToLower(strings.TrimSpace(in.Code));in.Name=strings.TrimSpace(in.Name)
 if !recordID.MatchString(templateID)||!industryCode.MatchString(in.Code)||!validName(in.Name)||len(in.ExpectedAreas)>30||len(in.ExpectedTechnologies)>30{return CustomSiteTypeRecord{},ErrBadInput}
 for _,v:=range append(append([]string{},in.ExpectedAreas...),in.ExpectedTechnologies...){if len(v)<2||len(v)>100{return CustomSiteTypeRecord{},ErrBadInput}}
 areas,_:=json.Marshal(in.ExpectedAreas);tech,_:=json.Marshal(in.ExpectedTechnologies)
 out:=CustomSiteTypeRecord{Code:in.Code,Status:"draft"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  var status string
  err:=tx.QueryRowContext(ctx,`SELECT status FROM siteatlas.industry_templates
   WHERE tenant_id=$1::uuid AND id=$2::uuid`,tenant,templateID).Scan(&status)
  if errors.Is(err,sql.ErrNoRows){return ErrNotFound};if err!=nil{return err};if status!="draft"{return ErrBadInput}
  err=tx.QueryRowContext(ctx,`INSERT INTO siteatlas.site_types(tenant_id,template_id,code,name)
   VALUES($1::uuid,$2::uuid,$3,$4) RETURNING id::text`,tenant,templateID,in.Code,in.Name).Scan(&out.ID)
  if err!=nil{return err}
  return tx.QueryRowContext(ctx,`INSERT INTO siteatlas.site_type_versions
   (tenant_id,site_type_id,version,status,expected_areas,expected_technologies)
   VALUES($1::uuid,$2::uuid,1,'draft',$3::jsonb,$4::jsonb) RETURNING id::text`,
   tenant,out.ID,string(areas),string(tech)).Scan(&out.VersionID)
 })
 return out,err
}
func(s *Store)PublishIndustryTemplate(ctx context.Context,p identity.Principal,tenant,templateID string)(IndustryTemplateRecord,error){
 if !recordID.MatchString(templateID){return IndustryTemplateRecord{},ErrBadInput}
 var out IndustryTemplateRecord
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  err:=tx.QueryRowContext(ctx,`SELECT id::text,code,name,version,status FROM siteatlas.industry_templates
   WHERE tenant_id=$1::uuid AND id=$2::uuid FOR UPDATE`,tenant,templateID).Scan(&out.ID,&out.Code,&out.Name,&out.Version,&out.Status)
  if errors.Is(err,sql.ErrNoRows){return ErrNotFound};if err!=nil{return err};if out.Status!="draft"{return ErrBadInput}
  var count int
  err=tx.QueryRowContext(ctx,`SELECT COUNT(*) FROM siteatlas.site_types
   WHERE tenant_id=$1::uuid AND template_id=$2::uuid`,tenant,templateID).Scan(&count)
  if err!=nil{return err};if count==0{return ErrBadInput}
  _,err=tx.ExecContext(ctx,`UPDATE siteatlas.site_type_versions v
   SET status='published',published_by=$3::uuid,published_at=now()
   FROM siteatlas.site_types t WHERE v.tenant_id=$1::uuid AND t.tenant_id=v.tenant_id
   AND v.site_type_id=t.id AND t.template_id=$2::uuid AND v.status='draft'`,tenant,templateID,a.ID)
  if err!=nil{return err}
  _,err=tx.ExecContext(ctx,`UPDATE siteatlas.industry_templates SET status='published'
   WHERE tenant_id=$1::uuid AND id=$2::uuid AND status='draft'`,tenant,templateID)
  if err!=nil{return err}
  _,err=tx.ExecContext(ctx,`INSERT INTO siteatlas.template_publications
   (tenant_id,template_id,actor_id,action,subject_id) VALUES($1::uuid,$2::uuid,$3::uuid,'publish_template',$2::uuid)`,tenant,templateID,a.ID)
  out.Status="published";return err
 })
 return out,err
}
