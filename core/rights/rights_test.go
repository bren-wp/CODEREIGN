package rights
import("bytes";"encoding/json";"strings";"testing";"time";"codereign/core/framework")
func TestEvaluation(t *testing.T){
 p,e:=framework.Template(framework.Community,"Example","Owner");if e!=nil{t.Fatal(e)}
 pb,_:=json.Marshal(p);work:=[]byte("example bytes")
 m:=Manifest{"0.2.0","draft",framework.Community,Digest(work),Digest(pb)}
 mb,_:=json.Marshal(m);at:=time.Date(2026,12,25,0,0,0,0,time.UTC)
 c:=Consent{"0.2.0","asserted",Digest(mb),"developer","aiTraining","2026-12-24T00:00:00Z","2026-12-26T00:00:00Z","local-record-1"}
 for _,v:=range []struct{name,purpose,subject,state string;input *Consent;when time.Time}{
 {"ordinary","personal","developer","declared-allowed",nil,at},
 {"missing consent","aiTraining","developer","consent-required",nil,at},
 {"matching","aiTraining","developer","asserted-consent-matches",&c,at},
 {"wrong subject","aiTraining","other","consent-required",&c,at},
 {"wrong purpose","fineTuning","developer","consent-required",&c,at},
 {"expired","aiTraining","developer","consent-required",&c,at.Add(24*time.Hour)},
 {"premature","aiTraining","developer","consent-required",&c,at.Add(-48*time.Hour)},
 {"retrieval separate","aiRetrieval","developer","consent-required",&c,at},
 }{t.Run(v.name,func(t *testing.T){r,e:=Evaluate(mb,pb,bytes.NewReader(work),v.purpose,v.subject,v.when,v.input);if e!=nil||r.State!=v.state||r.LegalAuthorityVerified{t.Fatalf("%+v %v",r,e)}})}
 if _,e=Evaluate(mb,pb,strings.NewReader("changed"),"personal","developer",at,nil);e==nil{t.Fatal("tampered work accepted")}
 if _,e=Evaluate(mb,append(pb,' '),bytes.NewReader(work),"personal","developer",at,nil);e==nil{t.Fatal("changed policy accepted")}
 p.Permissions["aiTraining"]="allowed";pb,_=json.Marshal(p);m.PolicySHA256=Digest(pb);mb,_=json.Marshal(m)
 if _,e=Evaluate(mb,pb,bytes.NewReader(work),"personal","developer",at,nil);e==nil{t.Fatal("broadened profile accepted")}
}
func TestStrictConsent(t *testing.T){
 good:=Consent{"0.2.0","asserted",strings.Repeat("a",64),"developer","aiTraining","2026-12-24T00:00:00Z","2026-12-26T00:00:00Z","record"}
 b,_:=json.Marshal(good)
 if _,e:=ReadConsent(bytes.NewReader(b));e!=nil{t.Fatal(e)}
 good.NotAfter=good.NotBefore;b,_=json.Marshal(good)
 if _,e:=ReadConsent(bytes.NewReader(b));e==nil{t.Fatal("invalid range accepted")}
}
