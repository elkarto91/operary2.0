//go:build integration

package eventing

import (
 "context"
 "encoding/json"
 "errors"
 "os"
 "testing"
 "time"
)

const tenantA="cccccccc-cccc-4ccc-8ccc-cccccccccccc"
const tenantB="dddddddd-dddd-4ddd-8ddd-dddddddddddd"
const tenantLease="eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
const tenantDead="ffffffff-ffff-4fff-8fff-ffffffffffff"
const tenantRetry="77777777-7777-4777-8777-777777777777"
const tenantReclaim="88888888-8888-4888-8888-888888888888"

func integrationService(t *testing.T)*Service{
 t.Helper()
 dsn:=os.Getenv("OPERARY_TEST_WORKER_DATABASE_URL")
 if dsn=="" {t.Skip("restricted worker database connection is required")}
 svc,err:=Open(dsn);if err!=nil{t.Fatal(err)}
 t.Cleanup(func(){_ = svc.Close()})
 if err=svc.Ping(context.Background());err!=nil{t.Fatalf("unsafe worker role: %v",err)}
 return svc
}
func TestAcceptIdempotencyAndIsolation(t *testing.T){
 svc:=integrationService(t)
 ctx:=context.Background()
 a,err:=svc.Accept(ctx,tenantA,"mock-mes","fixture-idempotency-1",json.RawMessage(`{"state":"warning"}`))
 if err!=nil{t.Fatal(err)}
 if a.Duplicate||a.OutboxID==""{t.Fatalf("first delivery invalid: %+v",a)}
 duplicate,err:=svc.Accept(ctx,tenantA,"mock-mes","fixture-idempotency-1",json.RawMessage(`{"state":"warning"}`))
 if err!=nil{t.Fatal(err)}
 if !duplicate.Duplicate||duplicate.ID!=a.ID||duplicate.OutboxID!=a.OutboxID{t.Fatalf("idempotency broken: %#v %#v",a,duplicate)}
 if _,err=svc.Accept(ctx,tenantA,"mock-mes","fixture-idempotency-1",json.RawMessage(`{"state":"normal"}`));!errors.Is(err,ErrConflict){t.Fatalf("payload conflict accepted: %v",err)}
 other,err:=svc.Accept(ctx,tenantB,"mock-mes","fixture-idempotency-1",json.RawMessage(`{"state":"warning"}`))
 if err!=nil{t.Fatal(err)}
 if other.ID==a.ID||other.Duplicate{t.Fatalf("tenant B should get independent receipt: %+v",other)}
}
func TestDeliveryClaimFinishAndFencing(t *testing.T){
 svc:=integrationService(t);ctx:=context.Background()
 a,err:=svc.Accept(ctx,tenantLease,"mock-plc-gateway","fixture-fenced-1",json.RawMessage(`{"kind":"line-stop"}`))
 if err!=nil{t.Fatal(err)}
 m,ok,err:=svc.Claim(ctx,tenantLease,"worker-A",time.Minute)
 if err!=nil||!ok{t.Fatalf("claim failed: %v %v",ok,err)}
 if m.ID!=a.OutboxID{t.Fatalf("unexpected claim message: %s expected %s",m.ID,a.OutboxID)}
 if m.Attempt!=1{t.Fatalf("unexpected claim count %d",m.Attempt)}
 _,ok,err=svc.Claim(ctx,tenantLease,"worker-B",time.Minute)
 if err!=nil||ok{t.Fatalf("duplicate concurrent claim: %v %v",ok,err)}
 stale:=m;stale.LeaseToken="33333333-3333-4333-8333-333333333333"
 if err=svc.Finish(ctx,stale,true,"",3);!errors.Is(err,ErrLeaseLost){t.Fatalf("stale lease accepted: %v",err)}
 if err=svc.Finish(ctx,m,true,"",3);err!=nil{t.Fatal(err)}
 if err=svc.Finish(ctx,m,true,"",3);!errors.Is(err,ErrLeaseLost){t.Fatalf("duplicate delivery completion accepted: %v",err)}
 _,ok,err=svc.Claim(ctx,tenantLease,"worker-A",time.Minute)
 if err!=nil||ok{t.Fatalf("delivered message reclaimed: %v %v",ok,err)}
}
func TestDeadLetterAndIndependentTenants(t *testing.T){
 svc:=integrationService(t);ctx:=context.Background()
 _,err:=svc.Accept(ctx,tenantDead,"mock-warehouse","fixture-dead-1",json.RawMessage(`{"kind":"test"}`));if err!=nil{t.Fatal(err)}
 m,ok,err:=svc.Claim(ctx,tenantDead,"worker-B",time.Minute)
 if err!=nil||!ok{t.Fatalf("tenant B claim failure: %v",err)}
 if m.TenantID!=tenantDead{t.Fatal("wrong tenant claimed")}
 if err=svc.Finish(ctx,m,false,"DOWNSTREAM_UNAVAILABLE",1);err!=nil{t.Fatal(err)}
 _,ok,err=svc.Claim(ctx,tenantDead,"worker-B",time.Minute)
 if err!=nil||ok{t.Fatalf("dead letter silently redelivered: %v %v",ok,err)}
}
func TestInvalidPayloadDenied(t *testing.T){
 svc:=integrationService(t)
 if _,err:=svc.Accept(context.Background(),tenantA,"source","bad",json.RawMessage(`{"unterminated"`));!errors.Is(err,ErrInvalid){t.Fatal("invalid JSON accepted")}
}

func TestRetryBackoffAndRecovery(t *testing.T){
 svc:=integrationService(t);ctx:=context.Background()
 _,err:=svc.Accept(ctx,tenantRetry,"mock-cmms","fixture-retry-1",json.RawMessage(`{"kind":"retry"}`))
 if err!=nil{t.Fatal(err)}
 m,ok,err:=svc.Claim(ctx,tenantRetry,"worker-retry",time.Minute)
 if err!=nil||!ok{t.Fatalf("initial claim: %v %v",ok,err)}
 if err=svc.Finish(ctx,m,false,"DOWNSTREAM_UNAVAILABLE",2);err!=nil{t.Fatal(err)}
 _,ok,err=svc.Claim(ctx,tenantRetry,"worker-retry",time.Minute)
 if err!=nil||ok{t.Fatalf("backoff not enforced: %v %v",ok,err)}
 time.Sleep(2300*time.Millisecond) // first exponential retry uses a 2s delay
 second,ok,err:=svc.Claim(ctx,tenantRetry,"worker-retry",time.Minute)
 if err!=nil||!ok || second.Attempt!=2{t.Fatalf("backoff recovery failed: %v %v %#v",ok,err,second)}
 if err=svc.Finish(ctx,second,true,"",2);err!=nil{t.Fatal(err)}
}
func TestExpiredLeaseReclaimedAndOldWorkerFenced(t *testing.T){
 svc:=integrationService(t);ctx:=context.Background()
 _,err:=svc.Accept(ctx,tenantReclaim,"mock-dcs","fixture-reclaim-1",json.RawMessage(`{"kind":"reclaim"}`))
 if err!=nil{t.Fatal(err)}
 first,ok,err:=svc.Claim(ctx,tenantReclaim,"crashed-worker",time.Second)
 if err!=nil||!ok{t.Fatalf("first claim: %v %v",ok,err)}
 time.Sleep(1250*time.Millisecond)
 second,ok,err:=svc.Claim(ctx,tenantReclaim,"recovery-worker",time.Minute)
 if err!=nil||!ok || second.Attempt!=2{t.Fatalf("reclaim failed: %v %v %#v",ok,err,second)}
 if second.LeaseToken==first.LeaseToken{t.Fatal("reclaimed lease reused token")}
 if err=svc.Finish(ctx,first,true,"",3);!errors.Is(err,ErrLeaseLost){t.Fatalf("stale worker override: %v",err)}
 if err=svc.Finish(ctx,second,true,"",3);err!=nil{t.Fatal(err)}
}
