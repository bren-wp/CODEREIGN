package rights

import (
 "bytes"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "testing"
 "time"

 "codereign/core/framework"
 "codereign/core/policy"
)

func TestNoAIRejectsAllPurposesEvenWithSignedConsent(t *testing.T) {
 p,e:=framework.Template(framework.NoAI,"Example","Owner")
 if e!=nil {t.Fatal(e)}
 work:=[]byte("covered work")
 pb,_:=json.Marshal(p)
 m:=Manifest{"0.2.0","draft",framework.NoAI,Digest(work),Digest(pb)}
 mb,_:=json.Marshal(m)
 at:=time.Date(2026,12,25,0,0,0,0,time.UTC)
 pub,priv,e:=ed25519.GenerateKey(rand.Reader)
 if e!=nil {t.Fatal(e)}
 for _,purpose:=range policy.AIPurposes() {
  t.Run(purpose,func(t *testing.T){
   c:=Consent{"0.2.0","asserted",Digest(mb),"developer",purpose,"2026-12-24T00:00:00Z","2026-12-26T00:00:00Z","local-record"}
   cb,_:=json.Marshal(c)
   sig:=ed25519.Sign(priv,append([]byte(ConsentSignatureDomain),cb...))
   r,e:=EvaluateSigned(mb,pb,bytes.NewReader(work),purpose,"developer",at,cb,[]byte(hex.EncodeToString(pub)),[]byte(hex.EncodeToString(sig)))
   if e!=nil||!r.Signature.SignatureValid||r.Finding.State!="declared-restricted"||r.Finding.LegalAuthorityVerified {t.Fatalf("%+v %v",r,e)}
  })
 }
 r,e:=Evaluate(mb,pb,bytes.NewReader(work),"personal","developer",at,nil)
 if e!=nil||r.State!="declared-allowed" {t.Fatal(r,e)}
 if _,e:=Evaluate(mb,pb,bytes.NewReader(work),"unknownAI","developer",at,nil);e==nil{t.Fatal("unknown AI purpose accepted")}
 for _,purpose:=range policy.AIPurposes(){
  for _,bad:=range []string{"allowed","consent-required","unspecified"} {
   p.Permissions[purpose]=bad
   b,_:=json.Marshal(p);m.PolicySHA256=Digest(b);manifest,_:=json.Marshal(m)
   if _,_,e:=VerifyManifest(manifest,b,bytes.NewReader(work));e==nil{t.Fatalf("restriction downgrade accepted: %s %s",purpose,bad)}
  }
  p.Permissions[purpose]="restricted"
 }
 p.SchemaVersion="0.1.0"
 for _,k:=range []string{"aiRetrieval","aiEvaluation","aiDistillation"}{delete(p.Permissions,k)}
 b,_:=json.Marshal(p);m.PolicySHA256=Digest(b);manifest,_:=json.Marshal(m)
 if _,_,e:=VerifyManifest(manifest,b,bytes.NewReader(work));e==nil{t.Fatal("incomplete legacy schema bypassed strict profile")}
}

func TestConfigurablePurposeIsolation(t *testing.T) {
 p,e:=framework.Template(framework.Configurable,"Example","Owner")
 if e!=nil {t.Fatal(e)}
 for _,k:=range policy.AIPurposes(){p.Permissions[k]="restricted"}
 p.Permissions["aiInference"]="allowed"
 p.Permissions["aiEvaluation"]="consent-required"
 work:=[]byte("covered work")
 pb,_:=json.Marshal(p)
 m:=Manifest{"0.2.0","draft",framework.Configurable,Digest(work),Digest(pb)};mb,_:=json.Marshal(m)
 at:=time.Date(2026,12,25,0,0,0,0,time.UTC)
 for purpose,want:=range map[string]string{"aiInference":"declared-allowed","aiTraining":"declared-restricted","aiEvaluation":"consent-required","aiRetrieval":"declared-restricted"}{
  r,e:=Evaluate(mb,pb,bytes.NewReader(work),purpose,"developer",at,nil)
  if e!=nil||r.State!=want{t.Fatalf("%s: %+v %v",purpose,r,e)}
 }
}
