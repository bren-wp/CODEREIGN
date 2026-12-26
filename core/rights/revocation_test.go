package rights

import (
 "bytes"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "strings"
 "testing"
 "time"
 "codereign/core/framework"
)

func TestRevocationSnapshot(t *testing.T){
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 _,other,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 key:=[]byte(hex.EncodeToString(pub))
 sign:=func(domain string,data []byte,k ed25519.PrivateKey)[]byte{return []byte(hex.EncodeToString(ed25519.Sign(k,append([]byte(domain),data...))))}
 project,e:=framework.Template(framework.Configurable,"Example","Owner");if e!=nil{t.Fatal(e)}
 project.Permissions["aiInference"]="restricted"
 pb,_:=json.Marshal(project);work:=[]byte("work")
 m,e:=NewManifestV3(framework.Configurable,pb,bytes.NewReader(work),key);if e!=nil{t.Fatal(e)}
 mb,_:=json.Marshal(m);ms:=sign(ManifestSignatureDomain,mb,priv)
 at:=time.Date(2026,12,25,12,0,0,0,time.UTC)
 c:=Consent{"0.2.0","asserted",Digest(mb),"developer","aiTraining","2026-12-24T00:00:00Z","2026-12-27T00:00:00Z","record"}
 cb,_:=json.Marshal(c);cs:=sign(ConsentSignatureDomain,cb,priv)
 s:=RevocationSnapshot{"0.1.0","asserted",Digest(mb),"2026-12-25T00:00:00Z","2026-12-26T00:00:00Z",[]string{}}
 run:=func(s RevocationSnapshot,at time.Time,k ed25519.PrivateKey)(RevocationFinding,error){b,_:=json.Marshal(s);return EvaluateWithRevocations(mb,pb,bytes.NewReader(work),c.Purpose,"developer",at,key,ms,cb,cs,b,sign(RevocationSignatureDomain,b,k))}
 r,e:=run(s,at,priv);if e!=nil||r.Rights.Finding.State!="signed-consent-matches"||!r.SnapshotFreshAtEvaluation||r.LatestSnapshotVerified||r.ConsentListed{t.Fatal(r,e)}
 s.RevokedConsentSHA256=[]string{Digest(cb)}
 r,e=run(s,at,priv);if e!=nil||r.Rights.Finding.State!="consent-revoked"||!r.ConsentListed{t.Fatal(r,e)}
 if _,e=run(s,at,other);e==nil{t.Fatal("wrong signer accepted")}
 if _,e=run(s,at.Add(12*time.Hour),priv);e==nil{t.Fatal("expired snapshot accepted")}
 if _,e=run(s,at.Add(-13*time.Hour),priv);e==nil{t.Fatal("future snapshot accepted")}
 bad:=s;bad.ManifestSHA256=strings.Repeat("0",64);if _,e=run(bad,at,priv);e==nil{t.Fatal("wrong manifest accepted")}
 bad=s;bad.RevokedConsentSHA256=[]string{Digest(cb),Digest(cb)};if _,e=run(bad,at,priv);e==nil{t.Fatal("duplicate accepted")}
 bad=s;bad.ExpiresAt="2026-12-27T00:00:00Z";if _,e=run(bad,at,priv);e==nil{t.Fatal("long lifetime accepted")}
 bad=s;bad.RevokedConsentSHA256=nil;if _,e=run(bad,at,priv);e==nil{t.Fatal("null list accepted")}
 c.Purpose="aiInference";cb,_=json.Marshal(c);cs=sign(ConsentSignatureDomain,cb,priv)
 s.RevokedConsentSHA256=[]string{Digest(cb)}
 r,e=run(s,at,priv);if e!=nil||r.Rights.Finding.State!="declared-restricted"{t.Fatal(r,e)}
 b,_:=json.Marshal(s)
 if _,e=EvaluateWithRevocations(mb,pb,bytes.NewReader(work),c.Purpose,"developer",at,key,ms,cb,cs,b,sign(ConsentSignatureDomain,b,priv));e==nil{t.Fatal("wrong domain accepted")}
 if _,e=EvaluateWithRevocations(mb,pb,bytes.NewReader(work),c.Purpose,"developer",at,key,ms,cb,cs,b,nil);e==nil{t.Fatal("missing snapshot signature accepted")}
}
