package store

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "regexp"
 "sort"
 "strings"

 "github.com/lib/pq"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)

var ErrBadInput=errors.New("invalid SiteAtlas input")
var ErrNotFound=errors.New("catalogue item unavailable")
var siteCode=regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{1,39}$`)

type SiteType struct {
 ID string `json:"id"`
 Code string `json:"code"`
 Name string `json:"name"`
 Version int `json:"version"`
 ExpectedTechnologies []string `json:"expected_technologies"`
}
type Capability struct {
 ID string `json:"id"`
 Code string `json:"code"`
 Name string `json:"name"`
}
type SiteAtlasCatalog struct {
 TemplateID string `json:"template_id"`
 Industry string `json:"industry"`
 Version int `json:"version"`
 SiteTypes []SiteType `json:"site_types"`
 Capabilities []Capability `json:"capabilities"`
}
type CreateSiteRequest struct {
 Code string `json:"code"`
 Name string `json:"name"`
 PrimaryTypeCode string `json:"primary_type_code"`
 Capabilities []string `json:"capabilities"`
}
type CreatedSite struct{
 ID string `json:"id"`
 Code string `json:"code"`
 Name string `json:"name"`
 PrimaryTypeCode string `json:"primary_type_code"`
 Capabilities []string `json:"capabilities"`
 Classification string `json:"classification"`
}
type archetype struct{code,name string; tech []string}
var fmcgTypes=[]archetype{
 {"malting","Malting",[]string{"process-control","instrumentation","historian","weighing"}},
 {"grain-distillery","Grain Distillery",[]string{"dcs-plc","batch-control","scada","lims"}},
 {"distillery","Distillery",[]string{"process-control","historian","quality","integration-gateway"}},
 {"maturation","Maturation Warehouse",[]string{"wms","scanner","wlan","environmental-monitoring"}},
 {"filling","Filling",[]string{"filling-line","measurement","scanner","plc"}},
 {"disgorging","Disgorging",[]string{"scanner","scales","process-control","inventory"}},
 {"packaging","Packaging",[]string{"plc","hmi","vision","industrial-network","mes"}},
 {"warehouse","Warehouse and Distribution",[]string{"wms","scanner","wlan","printer"}},
 {"blending","Blending",[]string{"recipe-management","batch-control","lims"}},
 {"cooperage","Cooperage",[]string{"equipment-control","inventory","inspection"}},
 {"laboratory","Laboratory",[]string{"lims","laboratory-instruments","quality"}},
 {"utilities","Utilities",[]string{"energy-metering","bms","plc"}},
}
var fmcgCaps=[]Capability{
 {Code:"malting",Name:"Malting"},
 {Code:"grain-production",Name:"Grain Processing"},
 {Code:"distilling",Name:"Distilling"},
 {Code:"maturation",Name:"Maturation"},
 {Code:"filling",Name:"Filling"},
 {Code:"disgorging",Name:"Disgorging"},
 {Code:"packaging",Name:"Packaging"},
 {Code:"warehousing",Name:"Warehousing"},
 {Code:"blending",Name:"Blending"},
 {Code:"cooperage",Name:"Cooperage"},
 {Code:"laboratory",Name:"Laboratory / Quality"},
 {Code:"utilities",Name:"Utilities"},
}
func isAdmin(a Actor)bool{
 for _,r:=range a.Roles{if r=="tenant_admin"{return true}}
 return false
}
// BootstrapFMCG seeds reference configuration only. Nothing here creates equipment,
// site installations or claims about real Scotch whisky plants.
func (s *Store) BootstrapFMCG(ctx context.Context,p identity.Principal,tenant string)(SiteAtlasCatalog,error){
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  var templateID string
  err:=tx.QueryRowContext(ctx,`INSERT INTO siteatlas.industry_templates
   (tenant_id,code,name,version,status)
   VALUES($1::uuid,'fmcg','Fast Moving Consumer Goods',1,'published')
   ON CONFLICT(tenant_id,code,version) DO NOTHING RETURNING id::text`,tenant).Scan(&templateID)
  if err!=nil && !errors.Is(err,sql.ErrNoRows){return err}
  if templateID==""{
   err=tx.QueryRowContext(ctx,`SELECT id::text FROM siteatlas.industry_templates
    WHERE tenant_id=$1::uuid AND code='fmcg' AND version=1 AND status='published'`,tenant).Scan(&templateID)
   if err!=nil{return err}
  }
  for _,kind:=range fmcgTypes{
   var typeID string
   err=tx.QueryRowContext(ctx,`INSERT INTO siteatlas.site_types(tenant_id,template_id,code,name)
    VALUES($1::uuid,$2::uuid,$3,$4)
    ON CONFLICT (tenant_id,template_id,code) DO NOTHING RETURNING id::text`,
    tenant,templateID,kind.code,kind.name).Scan(&typeID)
   if err!=nil && !errors.Is(err,sql.ErrNoRows){return err}
   if typeID==""{
    err=tx.QueryRowContext(ctx,`SELECT id::text FROM siteatlas.site_types
     WHERE tenant_id=$1::uuid AND template_id=$2::uuid AND code=$3`,
     tenant,templateID,kind.code).Scan(&typeID)
    if err!=nil{return err}
   }
   expected,_:=json.Marshal(kind.tech)
   _,err=tx.ExecContext(ctx,`INSERT INTO siteatlas.site_type_versions
    (tenant_id,site_type_id,version,status,expected_technologies,published_by,published_at)
    VALUES($1::uuid,$2::uuid,1,'published',$3::jsonb,$4::uuid,now())
    ON CONFLICT(tenant_id,site_type_id,version) DO NOTHING`,tenant,typeID,string(expected),a.ID)
   if err!=nil{return err}
  }
  for _,cap:=range fmcgCaps{
   _,err=tx.ExecContext(ctx,`INSERT INTO siteatlas.capabilities(tenant_id,template_id,code,name)
    VALUES($1::uuid,$2::uuid,$3,$4)
    ON CONFLICT(tenant_id,template_id,code) DO NOTHING`,tenant,templateID,cap.Code,cap.Name)
   if err!=nil{return err}
  }
  return nil
 })
 if err!=nil{return SiteAtlasCatalog{},err}
 return s.GetFMCGCatalog(ctx,p,tenant)
}
func(s *Store)GetFMCGCatalog(ctx context.Context,p identity.Principal,tenant string)(SiteAtlasCatalog,error){
 result:=SiteAtlasCatalog{Industry:"fmcg",Version:1,SiteTypes:[]SiteType{},Capabilities:[]Capability{}}
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  err:=tx.QueryRowContext(ctx,`SELECT id::text FROM siteatlas.industry_templates
   WHERE tenant_id=$1::uuid AND code='fmcg' AND version=1 AND status='published'`,tenant).Scan(&result.TemplateID)
  if errors.Is(err,sql.ErrNoRows){return ErrNotFound}
  if err!=nil{return err}
  rows,err:=tx.QueryContext(ctx,`SELECT t.id::text,t.code,t.name,v.version,v.expected_technologies
   FROM siteatlas.site_types t JOIN siteatlas.site_type_versions v
    ON v.tenant_id=t.tenant_id AND v.site_type_id=t.id
   WHERE t.tenant_id=$1::uuid AND t.template_id=$2::uuid AND v.status='published'
   ORDER BY t.code,v.version DESC`,tenant,result.TemplateID)
  if err!=nil{return err}
  for rows.Next(){
   var kind SiteType;var expected []byte
   if err=rows.Scan(&kind.ID,&kind.Code,&kind.Name,&kind.Version,&expected);err!=nil{rows.Close();return err}
   if err=json.Unmarshal(expected,&kind.ExpectedTechnologies);err!=nil{rows.Close();return err}
   result.SiteTypes=append(result.SiteTypes,kind)
  }
  err=rows.Err();rows.Close();if err!=nil{return err}
  capRows,err:=tx.QueryContext(ctx,`SELECT id::text,code,name FROM siteatlas.capabilities
   WHERE tenant_id=$1::uuid AND template_id=$2::uuid ORDER BY code`,tenant,result.TemplateID)
  if err!=nil{return err}
  for capRows.Next(){var cap Capability;if err=capRows.Scan(&cap.ID,&cap.Code,&cap.Name);err!=nil{capRows.Close();return err};result.Capabilities=append(result.Capabilities,cap)}
  err=capRows.Err();capRows.Close()
  return err
 })
 return result,err
}
// CreateFMCGSite registers a synthetic site and capability assignments; it never
// creates verified equipment or deployments. Same-site capability names are unique.
func(s *Store)CreateFMCGSite(ctx context.Context,p identity.Principal,tenant string,req CreateSiteRequest)(CreatedSite,error){
 req.Code=strings.TrimSpace(req.Code);req.Name=strings.TrimSpace(req.Name)
 if !siteCode.MatchString(req.Code)||len(req.Name)<2||len(req.Name)>160||
 len(req.PrimaryTypeCode)==0||len(req.Capabilities)==0||len(req.Capabilities)>20{
  return CreatedSite{},ErrBadInput
 }
 seen:=map[string]bool{}
 for _,c:=range req.Capabilities{
  if len(c)==0||seen[c] {return CreatedSite{},ErrBadInput}
  seen[c]=true
 }
 sorted:=append([]string{},req.Capabilities...);sort.Strings(sorted)
 out:=CreatedSite{Code:req.Code,Name:req.Name,PrimaryTypeCode:req.PrimaryTypeCode,Capabilities:sorted,Classification:"synthetic"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  var templateID,versionID string
  err:=tx.QueryRowContext(ctx,`SELECT id::text FROM siteatlas.industry_templates
   WHERE tenant_id=$1::uuid AND code='fmcg' AND version=1 AND status='published'`,tenant).Scan(&templateID)
  if errors.Is(err,sql.ErrNoRows){return ErrNotFound}
  if err!=nil{return err}
  err=tx.QueryRowContext(ctx,`SELECT v.id::text FROM siteatlas.site_type_versions v
   JOIN siteatlas.site_types t ON t.tenant_id=v.tenant_id AND t.id=v.site_type_id
   WHERE t.tenant_id=$1::uuid AND t.template_id=$2::uuid AND t.code=$3
    AND v.version=1 AND v.status='published'`,tenant,templateID,req.PrimaryTypeCode).Scan(&versionID)
  if errors.Is(err,sql.ErrNoRows){return ErrBadInput}
  if err!=nil{return err}
  var count int
  err=tx.QueryRowContext(ctx,`SELECT count(*) FROM siteatlas.capabilities
   WHERE tenant_id=$1::uuid AND template_id=$2::uuid AND code=ANY($3::text[])`,
   tenant,templateID,pq.Array(sorted)).Scan(&count)
  if err!=nil{return err}
  if count!=len(sorted){return ErrBadInput}
  err=tx.QueryRowContext(ctx,`INSERT INTO platform.sites
   (tenant_id,site_code,display_name,classification,lifecycle)
   VALUES($1::uuid,$2,$3,'synthetic','candidate') RETURNING id::text`,
   tenant,req.Code,req.Name).Scan(&out.ID)
  if err!=nil{return err}
  _,err=tx.ExecContext(ctx,`INSERT INTO siteatlas.site_profiles(tenant_id,site_id,primary_type_version_id)
   VALUES($1::uuid,$2::uuid,$3::uuid)`,tenant,out.ID,versionID)
  if err!=nil{return err}
  for _,c:=range sorted{
   _,err=tx.ExecContext(ctx,`INSERT INTO siteatlas.site_capabilities
    (tenant_id,site_id,capability_id,verification)
    SELECT $1::uuid,$2::uuid,id,'candidate' FROM siteatlas.capabilities
    WHERE tenant_id=$1::uuid AND template_id=$3::uuid AND code=$4`,
    tenant,out.ID,templateID,c)
   if err!=nil{return err}
  }
  return nil
 })
 return out,err
}


type ClassifiedSite struct{
 ID string `json:"id"`
 Code string `json:"code"`
 Name string `json:"name"`
 Classification string `json:"classification"`
 PrimaryType string `json:"primary_type"`
 Capabilities []string `json:"capabilities"`
 RecordedDeployments int `json:"recorded_deployments"`
}
// ListFMCGSites never reports template expectations as installed deployments.
func(s *Store)ListFMCGSites(ctx context.Context,p identity.Principal,tenant string)([]ClassifiedSite,error){
 sites:=make([]ClassifiedSite,0)
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  rows,err:=tx.QueryContext(ctx,`SELECT s.id::text,s.site_code,s.display_name,s.classification,t.code,
   COALESCE((SELECT jsonb_agg(c.code ORDER BY c.code) FROM siteatlas.site_capabilities sc
     JOIN siteatlas.capabilities c ON c.tenant_id=sc.tenant_id AND c.id=sc.capability_id
     WHERE sc.tenant_id=s.tenant_id AND sc.site_id=s.id),'[]'::jsonb),
   (SELECT count(*) FROM siteatlas.deployments d WHERE d.tenant_id=s.tenant_id AND d.site_id=s.id)
   FROM platform.sites s
   JOIN siteatlas.site_profiles p ON p.tenant_id=s.tenant_id AND p.site_id=s.id
   JOIN siteatlas.site_type_versions v ON v.tenant_id=p.tenant_id AND v.id=p.primary_type_version_id
   JOIN siteatlas.site_types t ON t.tenant_id=v.tenant_id AND t.id=v.site_type_id
   JOIN siteatlas.industry_templates i ON i.tenant_id=t.tenant_id AND i.id=t.template_id
   WHERE s.tenant_id=$1::uuid AND i.code='fmcg' AND i.version=1
   ORDER BY s.site_code LIMIT 500`,tenant)
  if err!=nil{return err}
  defer rows.Close()
  for rows.Next(){
   var item ClassifiedSite;var raw []byte
   if err=rows.Scan(&item.ID,&item.Code,&item.Name,&item.Classification,&item.PrimaryType,&raw,&item.RecordedDeployments);err!=nil{return err}
   if err=json.Unmarshal(raw,&item.Capabilities);err!=nil{return err}
   sites=append(sites,item)
  }
  return rows.Err()
 })
 return sites,err
}
