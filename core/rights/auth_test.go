package rights
import("bytes";"crypto/ed25519";"crypto/rand";"encoding/hex";"encoding/json";"strings";"testing";"time";"codereign/core/framework")
func TestSignedConsent(t *testing.T){
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 p,e:=framework.Template(framework.Community,"P","H");if e!=nil{t.Fatal(e)}
 pb,_:=json.Marshal(p);work:=[]byte("example")
 m:=Manifest{"0.2.0","draft",framework.Community,Digest(work),Digest(pb)};mb,_:=json.Marshal(m)
 c:=Consent{"0.2.0","asserted",Digest(mb),"developer","aiTraining","2026-12-24T00:00:00Z","2026-12-26T00:00:00Z","record"}
 b,_:=json.Marshal(c);sig:=ed25519.Sign(priv,append([]byte(ConsentSignatureDomain),b...))
 keyHex:=[]byte(hex.EncodeToString(pub));sigHex:=[]byte(hex.EncodeToString(sig))
 r,e:=EvaluateSigned(mb,pb,bytes.NewReader(work),"aiTraining","developer",time.Date(2026,12,25,0,0,0,0,time.UTC),b,keyHex,sigHex);if e!=nil||r.Finding.State!="signed-consent-matches"||!r.Signature.SignatureValid||r.Signature.LegalAuthorityVerified{t.Fatal(r,e)}
 if _,_,e=VerifyConsentSignature(append(b,' '),keyHex,sigHex);e==nil{t.Fatal("tampered bytes accepted")}
 if _,_,e=VerifyConsentSignature(b,[]byte(strings.Repeat("00",32)),sigHex);e==nil{t.Fatal("wrong key accepted")}
 if _,_,e=VerifyConsentSignature(b,keyHex,[]byte("00"));e==nil{t.Fatal("short signature accepted")}
}
