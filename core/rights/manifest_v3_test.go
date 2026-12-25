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

func TestAuthenticatedManifestV3(t *testing.T){
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 other,otherPriv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 key:=[]byte(hex.EncodeToString(pub));otherKey:=[]byte(hex.EncodeToString(other))
 p,e:=framework.Template(framework.Configurable,"Example","Owner");if e!=nil{t.Fatal(e)}
 p.Permissions["aiInference"]="restricted"
 pb,_:=json.Marshal(p);work:=[]byte("exact work")
 m,e:=NewManifestV3(framework.Configurable,pb,bytes.NewReader(work),key);if e!=nil{t.Fatal(e)}
 mb,_:=json.Marshal(m)
 sign:=func(domain string,data []byte,priv ed25519.PrivateKey)[]byte{return []byte(hex.EncodeToString(ed25519.Sign(priv,append([]byte(domain),data...))))}
 ms:=sign(ManifestSignatureDomain,mb,priv)
 v,_,e:=VerifyManifestV3(mb,pb,bytes.NewReader(work),key,ms);if e!=nil||!v.IntegrityVerified||!v.Signature.SignatureValid||v.Signature.LegalAuthorityVerified{t.Fatal(v,e)}
 for _,x:=range []struct{name string;m,p,w,key,sig []byte}{
  {"manifest bytes changed",append(append([]byte(nil),mb...),' '),pb,work,key,ms},
  {"policy changed",mb,append(append([]byte(nil),pb...),' '),work,key,ms},
  {"work changed",mb,pb,[]byte("other work"),key,ms},
  {"wrong key",mb,pb,work,otherKey,ms},
  {"signature wrong domain",mb,pb,work,key,sign(ConsentSignatureDomain,mb,priv)},
  {"issuer mismatch with valid other signature",mb,pb,work,otherKey,sign(ManifestSignatureDomain,mb,otherPriv)},
 }{t.Run(x.name,func(t *testing.T){if _,_,e:=VerifyManifestV3(x.m,x.p,bytes.NewReader(x.w),x.key,x.sig);e==nil{t.Fatal("invalid binding accepted")}})}
 altered:=m;altered.LicenseSHA256=strings.Repeat("0",64);bad,_:=json.Marshal(altered)
 if _,_,e:=VerifyManifestV3(bad,pb,bytes.NewReader(work),key,sign(ManifestSignatureDomain,bad,priv));e==nil{t.Fatal("signed wrong license accepted")}
 at:=time.Date(2026,12,25,0,0,0,0,time.UTC)
 c:=Consent{"0.2.0","asserted",Digest(mb),"developer","aiTraining","2026-12-24T00:00:00Z","2026-12-26T00:00:00Z","record"}
 cb,_:=json.Marshal(c);cs:=sign(ConsentSignatureDomain,cb,priv)
 r,e:=EvaluateAuthenticated(mb,pb,bytes.NewReader(work),"aiTraining","developer",at,key,ms,cb,cs);if e!=nil||r.Finding.State!="signed-consent-matches"||r.ConsentSignature==nil{t.Fatal(r,e)}
 r,e=EvaluateAuthenticated(mb,pb,bytes.NewReader(work),"aiTraining","developer",at,key,ms,nil,nil);if e!=nil||r.Finding.State!="consent-required"{t.Fatal(r,e)}
 r,e=EvaluateAuthenticated(mb,pb,bytes.NewReader(work),"aiTraining","different-subject",at,key,ms,cb,cs);if e!=nil||r.Finding.State!="consent-required"{t.Fatal(r,e)}
 r,e=EvaluateAuthenticated(mb,pb,bytes.NewReader(work),"aiTraining","developer",at.Add(24*time.Hour),key,ms,cb,cs);if e!=nil||r.Finding.State!="consent-required"{t.Fatal(r,e)}
 if _,e=EvaluateAuthenticated(mb,pb,bytes.NewReader(work),"aiTraining","developer",at,key,ms,cb,sign(ConsentSignatureDomain,cb,otherPriv));e==nil{t.Fatal("different consent signer accepted")}
 if _,e=EvaluateAuthenticated(mb,pb,bytes.NewReader(work),"aiTraining","developer",at,key,ms,cb,nil);e==nil{t.Fatal("partial consent accepted")}
 c.Purpose="aiInference";cb,_=json.Marshal(c);cs=sign(ConsentSignatureDomain,cb,priv)
 r,e=EvaluateAuthenticated(mb,pb,bytes.NewReader(work),"aiInference","developer",at,key,ms,cb,cs);if e!=nil||r.Finding.State!="declared-restricted"{t.Fatal(r,e)}
}
