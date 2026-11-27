// Package eventing implements infrastructure delivery for trusted, internal workers.
// It must NEVER be exposed as an unauthenticated HTTP handler or accept an arbitrary
// end-user supplied tenant. Domain event promotion remains separately governed.
package eventing

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "strings"
 "time"

 _ "github.com/lib/pq"
)

var (
 ErrConflict=errors.New("same source event ID has different payload")
 ErrLeaseLost=errors.New("delivery lease no longer owned by caller")
 ErrInvalid=errors.New("invalid source or tenant event")
)

type Service struct{ db *sql.DB }
type Receipt struct{
 ID string `json:"id"`
 OutboxID string `json:"outbox_id"`
 Duplicate bool `json:"duplicate"`
}
type Message struct{
 ID string `json:"id"`
 TenantID string `json:"tenant_id"`
 Payload json.RawMessage `json:"payload"`
 MessageType string `json:"message_type"`
 Attempt int `json:"attempt"`
 LeaseToken string `json:"lease_token"`
}
func Open(dsn string)(*Service,error){
 if strings.TrimSpace(dsn)=="" {return nil,errors.New("worker DATABASE_URL required")}
 db,err:=sql.Open("postgres",dsn);if err!=nil{return nil,err}
 db.SetMaxOpenConns(8);db.SetMaxIdleConns(4);db.SetConnMaxLifetime(20*time.Minute)
 return &Service{db:db},nil
}
func(s *Service)Close()error{return s.db.Close()}
func(s *Service)checkRole(ctx context.Context)error{
 var super,bypass,member bool
 err:=s.db.QueryRowContext(ctx,`SELECT r.rolsuper,r.rolbypassrls,
 pg_has_role(current_user,'operary_worker','member')
 FROM pg_roles r WHERE r.rolname=current_user`).Scan(&super,&bypass,&member)
 if err!=nil{return err}
 if super || bypass || !member{return errors.New("unsafe delivery role: dedicated non-privileged worker required")}
 return nil
}
func(s *Service)Ping(ctx context.Context)error{
 c,cancel:=context.WithTimeout(ctx,3*time.Second);defer cancel()
 if err:=s.db.PingContext(c);err!=nil{return err}
 return s.checkRole(c)
}
func(s *Service)tx(ctx context.Context,tenant string)(*sql.Tx,error){
 if strings.TrimSpace(tenant)=="" {return nil,ErrInvalid}
 if err:=s.checkRole(ctx);err!=nil{return nil,err}
 tx,err:=s.db.BeginTx(ctx,nil);if err!=nil{return nil,err}
 if _,err=tx.ExecContext(ctx,`SELECT set_config('app.tenant_id',$1,true)`,tenant);err!=nil{_ = tx.Rollback();return nil,err}
 return tx,nil
}
func token() (string,error) {
 var raw [16]byte
 if _,err:=rand.Read(raw[:]);err!=nil{return "",err}
 // UUID version 4, suitable for the database's typed lease token.
 raw[6]=(raw[6]&0x0f)|0x40;raw[8]=(raw[8]&0x3f)|0x80
 h:=hex.EncodeToString(raw[:])
 return h[:8]+"-"+h[8:12]+"-"+h[12:16]+"-"+h[16:20]+"-"+h[20:],nil
}
// Accept atomically persists the source receipt and a *generic* outbox intent.
// It does not change a Resolution Case or assert that the event was processed.
// Duplicate external IDs return their prior receipt, unless payload differs.
func(s *Service)Accept(ctx context.Context,tenant,source,eventID string,payload json.RawMessage)(Receipt,error){
 if len(source)==0||len(source)>128||len(eventID)==0||len(eventID)>256||
 len(payload)==0||len(payload)>1<<20||!json.Valid(payload){return Receipt{},ErrInvalid}
 tx,err:=s.tx(ctx,tenant);if err!=nil{return Receipt{},err}
 defer tx.Rollback()
 var result Receipt
 err=tx.QueryRowContext(ctx,`INSERT INTO platform.inbox_messages(tenant_id,source_key,external_event_id,payload)
 VALUES($1::uuid,$2,$3,$4::jsonb) ON CONFLICT (tenant_id,source_key,external_event_id)
 DO NOTHING RETURNING id::text`,tenant,source,eventID,string(payload)).Scan(&result.ID)
 if errors.Is(err,sql.ErrNoRows){
  result.Duplicate=true
  var same bool
  err=tx.QueryRowContext(ctx,`SELECT id::text,(payload=$4::jsonb) FROM platform.inbox_messages
   WHERE tenant_id=$1::uuid AND source_key=$2 AND external_event_id=$3`,
   tenant,source,eventID,string(payload)).Scan(&result.ID,&same)
  if err!=nil{return Receipt{},err}
  if !same{return Receipt{},ErrConflict}
 }else if err!=nil{return Receipt{},err}
 // Stable key per source and event, independent of HTTP retry timing.
 hash:=sha256.Sum256([]byte(source+"\\x00"+eventID))
 idem:=hex.EncodeToString(hash[:])
 err=tx.QueryRowContext(ctx,`INSERT INTO platform.outbox_messages(
 tenant_id,message_type,aggregate_kind,aggregate_id,payload,idempotency_key)
 VALUES($1::uuid,'source.received','inbox',$2::uuid,
 jsonb_build_object('receipt_id',$2::text,'source_key',$3::text,'event_id',$4::text),$5)
 ON CONFLICT(tenant_id,idempotency_key) DO NOTHING
 RETURNING id::text`,tenant,result.ID,source,eventID,idem).Scan(&result.OutboxID)
 if errors.Is(err,sql.ErrNoRows) {
  err=tx.QueryRowContext(ctx,`SELECT id::text FROM platform.outbox_messages
   WHERE tenant_id=$1::uuid AND idempotency_key=$2`,tenant,idem).Scan(&result.OutboxID)
 }
 if err!=nil{return Receipt{},err}
 if err=tx.Commit();err!=nil{return Receipt{},err}
 return result,nil
}
// Claim obtains one due message with SKIP LOCKED; a lease is *fenced* by a random
// token and expiry. Leasing is repeatable after worker crash without data loss.
func(s *Service)Claim(ctx context.Context,tenant,worker string,lease time.Duration)(Message,bool,error){
 if len(worker)<1||len(worker)>128||lease<time.Second||lease>time.Hour {
  return Message{},false,ErrInvalid
 }
 tokenValue,err:=token();if err!=nil{return Message{},false,err}
 tx,err:=s.tx(ctx,tenant);if err!=nil{return Message{},false,err}
 defer tx.Rollback()
 var m Message
 err=tx.QueryRowContext(ctx,`WITH candidate AS (
 SELECT id FROM platform.outbox_messages
 WHERE tenant_id=$1::uuid AND (
  (status='pending' AND available_at<=now()) OR
  (status='leased' AND lease_until<=now()))
 ORDER BY available_at,created_at
 FOR UPDATE SKIP LOCKED LIMIT 1
 )
 UPDATE platform.outbox_messages o SET status='leased',
  leased_by=$2,lease_token=$3::uuid,
  lease_until=now()+make_interval(secs => $4::int),
  last_attempt_at=now(),attempts=attempts+1
 FROM candidate c WHERE o.tenant_id=$1::uuid AND o.id=c.id
 RETURNING o.id::text,o.payload,o.message_type,o.attempts,o.lease_token::text`,
 tenant,worker,tokenValue,int(lease.Seconds())).Scan(&m.ID,&m.Payload,&m.MessageType,&m.Attempt,&m.LeaseToken)
 if errors.Is(err,sql.ErrNoRows){return Message{},false,nil}
 if err!=nil{return Message{},false,err}
 m.TenantID=tenant
 if err=tx.Commit();err!=nil{return Message{},false,err}
 return m,true,nil
}
// Finish uses lease token AND nonexpired lease fencing; stale worker completion is denied.
// Retry delay is bounded exponential 2s, 4s, 8s,... capped at 15 minutes.
// Error codes are intentionally low-detail to prevent payload leaks to telemetry.
func(s *Service)Finish(ctx context.Context,m Message,delivered bool,errorCode string,maxAttempts int)error{
 if maxAttempts<1||maxAttempts>100||len(errorCode)>128{return ErrInvalid}
 tx,err:=s.tx(ctx,m.TenantID);if err!=nil{return err}
 defer tx.Rollback()
 status:="delivered"
 delay:=0
 if !delivered{
  status="retry"
  if m.Attempt>=maxAttempts {status="dead"} else {
   delay=1<<min(m.Attempt,9)
   if delay>900{delay=900}
  }
 }
 var affectedID string
 err=tx.QueryRowContext(ctx,`UPDATE platform.outbox_messages
 SET status=CASE WHEN $3='retry' THEN 'pending' ELSE $3 END,
 lease_token=NULL,leased_by=NULL,lease_until=NULL,
 available_at=CASE WHEN $3='retry' THEN now()+make_interval(secs => $4::int) ELSE available_at END,
 delivered_at=CASE WHEN $3='delivered' THEN now() ELSE NULL END,
 dead_at=CASE WHEN $3='dead' THEN now() ELSE NULL END,
 last_error=CASE WHEN $3='delivered' THEN NULL ELSE $5 END
 WHERE tenant_id=$1::uuid AND id=$2::uuid AND lease_token=$6::uuid
 AND status='leased' AND lease_until>now()
 RETURNING id::text`,m.TenantID,m.ID,status,delay,errorCode,m.LeaseToken).Scan(&affectedID)
 if errors.Is(err,sql.ErrNoRows){return ErrLeaseLost}
 if err!=nil{return err}
 _,err=tx.ExecContext(ctx,`INSERT INTO platform.delivery_attempts(
 tenant_id,outbox_message_id,lease_token,attempt_number,outcome,error_code)
 VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6)`,
 m.TenantID,m.ID,m.LeaseToken,m.Attempt,status,errorCode)
 if err!=nil{return err}
 return tx.Commit()
}
