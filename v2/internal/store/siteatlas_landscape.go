package store

import (
 "context"
 "database/sql"
 "errors"
 "regexp"
 "strings"

 "github.com/elkarto91/operary2.0/v2/internal/identity"
)

var landscapeCode = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{1,39}$`)
var recordID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

type AreaRecord struct {
 ID string `json:"id"`
 Code string `json:"code"`
 Name string `json:"name"`
 Kind string `json:"kind"`
 ParentID *string `json:"parent_id"`
}
type EquipmentRecord struct {
 ID string `json:"id"`
 AreaID string `json:"area_id"`
 Code string `json:"code"`
 Name string `json:"name"`
 Kind string `json:"kind"`
 EvidenceState string `json:"evidence_state"`
}
type DeploymentRecord struct {
 ID string `json:"id"`
 AreaID *string `json:"area_id"`
 EquipmentID *string `json:"equipment_id"`
 InstanceCode string `json:"instance_code"`
 Category string `json:"category"`
 Vendor string `json:"vendor"`
 Family string `json:"family"`
 Model string `json:"model"`
 Version string `json:"version"`
 EvidenceState string `json:"evidence_state"`
}
type SiteStructure struct {
 SiteID string `json:"site_id"`
 Areas []AreaRecord `json:"areas"`
 Equipment []EquipmentRecord `json:"equipment"`
 Deployments []DeploymentRecord `json:"deployments"`
}
type NewArea struct {
 Code string `json:"code"`
 Name string `json:"name"`
 Kind string `json:"kind"`
 ParentID *string `json:"parent_id"`
}
type NewEquipment struct {
 AreaID string `json:"area_id"`
 Code string `json:"code"`
 Name string `json:"name"`
 Kind string `json:"kind"`
}
type NewDeployment struct {
 AreaID *string `json:"area_id"`
 EquipmentID *string `json:"equipment_id"`
 InstanceCode string `json:"instance_code"`
 Category string `json:"category"`
 Vendor string `json:"vendor"`
 Family string `json:"family"`
 Model string `json:"model"`
 Version string `json:"version"`
}
func validName(s string) bool {return len(strings.TrimSpace(s))>=2&&len(strings.TrimSpace(s))<=160}
func validRef(p *string)bool{return p==nil||recordID.MatchString(*p)}
func verifyFMCGSite(ctx context.Context,tx *sql.Tx,tenant,siteID string)error{
 if !recordID.MatchString(siteID){return ErrBadInput}
 var exists bool
 err:=tx.QueryRowContext(ctx,`SELECT EXISTS(
   SELECT 1 FROM siteatlas.site_profiles p
   JOIN platform.sites s ON s.tenant_id=p.tenant_id AND s.id=p.site_id
   WHERE p.tenant_id=$1::uuid AND p.site_id=$2::uuid AND s.classification='synthetic'
 )`,tenant,siteID).Scan(&exists)
 if err!=nil{return err}
 if !exists{return ErrNotFound}
 return nil
}
func(s *Store)SiteStructure(ctx context.Context,p identity.Principal,tenant,siteID string)(SiteStructure,error){
 out:=SiteStructure{SiteID:siteID,Areas:[]AreaRecord{},Equipment:[]EquipmentRecord{},Deployments:[]DeploymentRecord{}}
 err:=s.withPrincipal(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,siteID);err!=nil{return err}
  rows,err:=tx.QueryContext(ctx,`SELECT id::text,code,name,area_kind,parent_id::text
    FROM siteatlas.areas WHERE tenant_id=$1::uuid AND site_id=$2::uuid
    ORDER BY code`,tenant,siteID)
  if err!=nil{return err}
  for rows.Next(){var area AreaRecord;var parent sql.NullString
   if err=rows.Scan(&area.ID,&area.Code,&area.Name,&area.Kind,&parent);err!=nil{rows.Close();return err}
   if parent.Valid{area.ParentID=&parent.String};out.Areas=append(out.Areas,area)
  }
  err=rows.Err();rows.Close();if err!=nil{return err}
  rows,err=tx.QueryContext(ctx,`SELECT id::text,area_id::text,equipment_code,display_name,equipment_kind,evidence_state
   FROM siteatlas.equipment WHERE tenant_id=$1::uuid AND site_id=$2::uuid ORDER BY equipment_code`,tenant,siteID)
  if err!=nil{return err}
  for rows.Next(){var item EquipmentRecord
   if err=rows.Scan(&item.ID,&item.AreaID,&item.Code,&item.Name,&item.Kind,&item.EvidenceState);err!=nil{rows.Close();return err}
   out.Equipment=append(out.Equipment,item)
  }
  err=rows.Err();rows.Close();if err!=nil{return err}
  rows,err=tx.QueryContext(ctx,`SELECT d.id::text,d.area_id::text,d.equipment_id::text,d.instance_code,
   p.category,p.vendor,p.family,p.model,COALESCE(d.version,''),d.assertion_status
   FROM siteatlas.deployments d
   JOIN siteatlas.technology_products p ON p.tenant_id=d.tenant_id AND p.id=d.product_id
   WHERE d.tenant_id=$1::uuid AND d.site_id=$2::uuid ORDER BY d.instance_code`,tenant,siteID)
  if err!=nil{return err}
  for rows.Next(){var d DeploymentRecord;var aID,eID sql.NullString
   if err=rows.Scan(&d.ID,&aID,&eID,&d.InstanceCode,&d.Category,&d.Vendor,&d.Family,&d.Model,&d.Version,&d.EvidenceState);err!=nil{rows.Close();return err}
   if aID.Valid{d.AreaID=&aID.String};if eID.Valid{d.EquipmentID=&eID.String}
   out.Deployments=append(out.Deployments,d)
  }
  err=rows.Err();rows.Close();return err
 })
 return out,err
}
func(s *Store)AddArea(ctx context.Context,p identity.Principal,tenant,siteID string,in NewArea)(AreaRecord,error){
 in.Code=strings.TrimSpace(in.Code);in.Name=strings.TrimSpace(in.Name);in.Kind=strings.TrimSpace(in.Kind)
 if !landscapeCode.MatchString(in.Code)||!validName(in.Name)||!validName(in.Kind)||!validRef(in.ParentID){return AreaRecord{},ErrBadInput}
 out:=AreaRecord{Code:in.Code,Name:in.Name,Kind:in.Kind,ParentID:in.ParentID}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,siteID);err!=nil{return err}
  return tx.QueryRowContext(ctx,`INSERT INTO siteatlas.areas(tenant_id,site_id,parent_id,code,name,area_kind)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6) RETURNING id::text`,tenant,siteID,in.ParentID,in.Code,in.Name,in.Kind).Scan(&out.ID)
 })
 return out,err
}
func(s *Store)AddEquipment(ctx context.Context,p identity.Principal,tenant,siteID string,in NewEquipment)(EquipmentRecord,error){
 in.Code=strings.TrimSpace(in.Code);in.Name=strings.TrimSpace(in.Name);in.Kind=strings.TrimSpace(in.Kind)
 if !recordID.MatchString(in.AreaID)||!landscapeCode.MatchString(in.Code)||!validName(in.Name)||!validName(in.Kind){return EquipmentRecord{},ErrBadInput}
 out:=EquipmentRecord{AreaID:in.AreaID,Code:in.Code,Name:in.Name,Kind:in.Kind,EvidenceState:"synthetic"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,siteID);err!=nil{return err}
  return tx.QueryRowContext(ctx,`INSERT INTO siteatlas.equipment
   (tenant_id,site_id,area_id,equipment_code,display_name,equipment_kind,evidence_state)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6,'synthetic') RETURNING id::text`,
   tenant,siteID,in.AreaID,in.Code,in.Name,in.Kind).Scan(&out.ID)
 })
 return out,err
}
func(s *Store)AddDeployment(ctx context.Context,p identity.Principal,tenant,siteID string,in NewDeployment)(DeploymentRecord,error){
 in.InstanceCode=strings.TrimSpace(in.InstanceCode)
 in.Category=strings.TrimSpace(in.Category);in.Vendor=strings.TrimSpace(in.Vendor)
 in.Family=strings.TrimSpace(in.Family);in.Model=strings.TrimSpace(in.Model)
 if !landscapeCode.MatchString(in.InstanceCode)||!validName(in.Category)||!validName(in.Vendor)||
 !validName(in.Family)||!validName(in.Model)||len(in.Version)>100||!validRef(in.AreaID)||!validRef(in.EquipmentID){return DeploymentRecord{},ErrBadInput}
 out:=DeploymentRecord{AreaID:in.AreaID,EquipmentID:in.EquipmentID,InstanceCode:in.InstanceCode,
  Category:in.Category,Vendor:in.Vendor,Family:in.Family,Model:in.Model,Version:in.Version,EvidenceState:"synthetic"}
 err:=s.withPrincipalWrite(ctx,p,tenant,func(tx *sql.Tx,a Actor)error{
  if !isAdmin(a){return ErrUnauthorised}
  if err:=verifyFMCGSite(ctx,tx,tenant,siteID);err!=nil{return err}
  // A technology product is a reusable model, not an installed instance.
  var productID string
  err:=tx.QueryRowContext(ctx,`INSERT INTO siteatlas.technology_products
   (tenant_id,vendor,family,model,category) VALUES($1::uuid,$2,$3,$4,$5)
   ON CONFLICT(tenant_id,vendor,family,model) DO NOTHING RETURNING id::text`,
   tenant,in.Vendor,in.Family,in.Model,in.Category).Scan(&productID)
  if errors.Is(err,sql.ErrNoRows){
   err=tx.QueryRowContext(ctx,`SELECT id::text FROM siteatlas.technology_products
    WHERE tenant_id=$1::uuid AND vendor=$2 AND family=$3 AND model=$4`,
    tenant,in.Vendor,in.Family,in.Model).Scan(&productID)
  }
  if err!=nil{return err}
  return tx.QueryRowContext(ctx,`INSERT INTO siteatlas.deployments
   (tenant_id,site_id,product_id,area_id,equipment_id,instance_code,version,lifecycle,assertion_status)
   VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,$7,'current','synthetic')
   RETURNING id::text`,tenant,siteID,productID,in.AreaID,in.EquipmentID,in.InstanceCode,in.Version).Scan(&out.ID)
 })
 return out,err
}
