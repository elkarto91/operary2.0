// Package store executes tenant-scoped SQL through a least-privilege runtime role.
// A caller-selected tenant is only a selector; resolve_actor verifies the JWT subject's membership.
package store

import (
 "context"
 "database/sql"
 "errors"
 "fmt"
 "time"

 _ "github.com/lib/pq"
 "github.com/elkarto91/operary2.0/v2/internal/identity"
)
var ErrUnauthorised=errors.New("actor has no access to selected tenant")
type Store struct{ db *sql.DB }
type Site struct { ID string `json:"id"`;Code string `json:"code"`;Name string `json:"name"`;Status string `json:"status"` }
type Actor struct {ID string `json:"id"`;DisplayName string `json:"display_name"`;Roles []string `json:"roles"`}
func Open(dsn string)(*Store,error){
 if dsn=="" {return nil,errors.New("DATABASE_URL required")}
 db,err:=sql.Open("postgres",dsn);if err!=nil{return nil,err}
 db.SetMaxOpenConns(12);db.SetMaxIdleConns(4);db.SetConnMaxLifetime(20*time.Minute)
 return &Store{db:db},nil
}
func (s *Store)Close()error{return s.db.Close()}
func(s *Store)Ping(ctx context.Context)error{
 ctx,cancel:=context.WithTimeout(ctx,2*time.Second);defer cancel()
 if err:=s.db.PingContext(ctx);err!=nil{return err}
 var super,bypass,member bool
 err:=s.db.QueryRowContext(ctx,`SELECT r.rolsuper,r.rolbypassrls,
 pg_has_role(current_user,'operary_app','member')
 FROM pg_roles r WHERE r.rolname=current_user`).Scan(&super,&bypass,&member)
 if err!=nil{return err}
 if super || bypass || !member {return errors.New("unsafe database runtime role: require non-privileged operary_app membership")}
 return nil
}
// Resolve is a deliberately narrow security-definer function: SELECT cannot read other tenants.
// Never run application queries as migration-owner/superuser.
func(s *Store) withPrincipal(ctx context.Context,p identity.Principal,tenantID string, fn func(*sql.Tx,Actor)error)error{
 return s.withPrincipalMode(ctx,p,tenantID,true,fn)
}
func(s *Store) withPrincipalWrite(ctx context.Context,p identity.Principal,tenantID string, fn func(*sql.Tx,Actor)error)error{
 return s.withPrincipalMode(ctx,p,tenantID,false,fn)
}
func(s *Store) withPrincipalMode(ctx context.Context,p identity.Principal,tenantID string,readOnly bool,fn func(*sql.Tx,Actor)error)error{
 if tenantID=="" {return ErrUnauthorised}
 if err:=s.Ping(ctx);err!=nil{return err}
 tx,err:=s.db.BeginTx(ctx,&sql.TxOptions{ReadOnly:readOnly});if err!=nil{return err}
 defer tx.Rollback()
 var actor Actor
 var name string
 err=tx.QueryRowContext(ctx,`SELECT actor_id::text, display_name
 FROM platform.resolve_actor($1::uuid,$2,$3)`,tenantID,p.Issuer,p.Subject).Scan(&actor.ID,&name)
 if errors.Is(err,sql.ErrNoRows){return ErrUnauthorised}
 if err!=nil{return err}
 actor.DisplayName=name
 // SET LOCAL (true) prevents tenant context surviving pooled connections.
 if _,err=tx.ExecContext(ctx,"SELECT set_config('app.tenant_id',$1,true)",tenantID);err!=nil{return err}
 rows,err:=tx.QueryContext(ctx,`SELECT role_code FROM platform.memberships WHERE tenant_id=$1::uuid AND actor_id=$2::uuid ORDER BY role_code`,tenantID,actor.ID);if err!=nil{return err}
 for rows.Next(){var role string;if err=rows.Scan(&role);err!=nil{rows.Close();return err};actor.Roles=append(actor.Roles,role)}
 err=rows.Err();rows.Close();if err!=nil{return err}
 if len(actor.Roles)==0{return ErrUnauthorised}
 if err=fn(tx,actor);err!=nil{return err}
 if err=tx.Commit();err!=nil{return fmt.Errorf("tenant transaction commit: %w",err)}
 return nil
}
func(s *Store)Me(ctx context.Context,p identity.Principal,tenantID string)(Actor,error){
 var actor Actor
 err:=s.withPrincipal(ctx,p,tenantID,func(_ *sql.Tx,a Actor)error{actor=a;return nil})
 return actor,err
}
func(s *Store)Sites(ctx context.Context,p identity.Principal,tenantID string)([]Site,error){
 sites:=make([]Site,0)
 err:=s.withPrincipal(ctx,p,tenantID,func(tx *sql.Tx,a Actor)error{
 rows,err:=tx.QueryContext(ctx,`SELECT s.id::text,s.site_code,s.display_name,s.lifecycle
 FROM platform.sites s WHERE s.tenant_id=$1::uuid
 AND (
 EXISTS (SELECT 1 FROM platform.memberships m WHERE m.tenant_id=s.tenant_id AND m.actor_id=$2::uuid AND m.role_code='tenant_admin')
 OR EXISTS (SELECT 1 FROM platform.site_grants g WHERE g.tenant_id=s.tenant_id AND g.actor_id=$2::uuid AND g.site_id=s.id)
 )
 ORDER BY s.site_code LIMIT 500`,tenantID,a.ID)
 if err!=nil{return err};defer rows.Close()
 for rows.Next(){var site Site;if err:=rows.Scan(&site.ID,&site.Code,&site.Name,&site.Status);err!=nil{return err};sites=append(sites,site)}
 return rows.Err()
 })
 return sites,err
}
