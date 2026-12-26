package main

import(
 "bytes"
 "codereign/core/compatibility"
 "codereign/core/framework"
 "codereign/core/policy"
 "codereign/core/rights"
 "codereign/versions"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "time"
)
const version="0.2.11-dev"
func openRegular(path string)(*os.File,error){
 info,e:=os.Lstat(path);if e!=nil{return nil,e};if !info.Mode().IsRegular(){return nil,fmt.Errorf("regular file required")}
 f,e:=os.Open(path);if e!=nil{return nil,e};actual,e:=f.Stat();if e!=nil||!actual.Mode().IsRegular()||!os.SameFile(info,actual){f.Close();return nil,fmt.Errorf("file changed while opening")};return f,nil
}
func readBounded(path string)([]byte,error){f,e:=openRegular(path);if e!=nil{return nil,e};defer f.Close();b,e:=io.ReadAll(io.LimitReader(f,policy.MaxBytes+1));if e==nil&&len(b)>policy.MaxBytes{return nil,fmt.Errorf("document exceeds 64 KiB")};return b,e}
func output(out io.Writer,v any)error{enc:=json.NewEncoder(out);enc.SetIndent("","  ");return enc.Encode(v)}
func run(args []string,out io.Writer)error{
 if len(args)==0{return fmt.Errorf("usage: codereign version|license|profiles|template|check-policy|validate|inspect|digest|manifest|manifest-v3|verify-manifest|verify-manifest-signed|evaluate-authenticated|evaluate-revocations|verify-consent|evaluate|evaluate-signed|compatibility")}
 switch args[0]{
 case "version":if len(args)!=1{return fmt.Errorf("usage: version")};_,e:=fmt.Fprintln(out,version);return e
 case "license":if len(args)!=1{return fmt.Errorf("usage: license")};_,e:=fmt.Fprint(out,versions.Draft());return e
 case "profiles":if len(args)!=1{return fmt.Errorf("usage: profiles")};return output(out,framework.Profiles())
 case "template":
  if len(args)!=4{return fmt.Errorf("usage: template PROFILE PROJECT HOLDER")};p,e:=framework.Template(args[1],args[2],args[3]);if e!=nil{return e};b,e:=json.Marshal(p);if e!=nil{return e};if _,e=policy.Read(bytes.NewReader(b));e!=nil{return e};return output(out,p)
 case "check-policy":
  if len(args)!=3{return fmt.Errorf("usage: check-policy PROFILE POLICY")};b,e:=readBounded(args[2]);if e!=nil{return e};p,e:=policy.Read(bytes.NewReader(b));if e!=nil{return e};if e=framework.CheckPolicy(args[1],p);e!=nil{return e};return output(out,map[string]any{"profile":args[1],"policyMatchesProfile":true,"legalAuthorityVerified":false})
 case "manifest":
  if len(args)!=4{return fmt.Errorf("usage: manifest PROFILE POLICY WORK")};if !framework.Known(args[1]){return fmt.Errorf("unknown draft profile")};b,e:=readBounded(args[2]);if e!=nil{return e};p,e:=policy.Read(bytes.NewReader(b));if e!=nil{return e};if e=framework.CheckPolicy(args[1],p);e!=nil{return e};f,e:=openRegular(args[3]);if e!=nil{return e};defer f.Close();h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{return e};return output(out,rights.Manifest{SchemaVersion:"0.2.0",Status:"draft",Profile:args[1],WorkSHA256:fmt.Sprintf("%x",h.Sum(nil)),PolicySHA256:rights.Digest(b)})
 case "manifest-v3":
  if len(args)!=5{return fmt.Errorf("usage: manifest-v3 PROFILE POLICY WORK TRUSTED_PUBLIC_KEY_HEX")}
  p,e:=readBounded(args[2]);if e!=nil{return e};w,e:=openRegular(args[3]);if e!=nil{return e};defer w.Close()
  key,e:=readBounded(args[4]);if e!=nil{return e};m,e:=rights.NewManifestV3(args[1],p,w,key);if e!=nil{return e};return output(out,m)
 case "verify-manifest-signed":
  if len(args)!=6{return fmt.Errorf("usage: verify-manifest-signed MANIFEST POLICY WORK TRUSTED_PUBLIC_KEY_HEX MANIFEST_SIGNATURE_HEX")}
  m,e:=readBounded(args[1]);if e!=nil{return e};p,e:=readBounded(args[2]);if e!=nil{return e};w,e:=openRegular(args[3]);if e!=nil{return e};defer w.Close()
  key,e:=readBounded(args[4]);if e!=nil{return e};sig,e:=readBounded(args[5]);if e!=nil{return e}
  v,_,e:=rights.VerifyManifestV3(m,p,w,key,sig);if e!=nil{return e};return output(out,v)
 case "evaluate-authenticated":
  if len(args)!=9&&len(args)!=11{return fmt.Errorf("usage: evaluate-authenticated MANIFEST POLICY WORK PURPOSE SUBJECT RFC3339_TIME TRUSTED_PUBLIC_KEY_HEX MANIFEST_SIGNATURE_HEX [CONSENT CONSENT_SIGNATURE_HEX]")}
  m,e:=readBounded(args[1]);if e!=nil{return e};p,e:=readBounded(args[2]);if e!=nil{return e};w,e:=openRegular(args[3]);if e!=nil{return e};defer w.Close()
  at,e:=time.Parse(time.RFC3339,args[6]);if e!=nil{return e};key,e:=readBounded(args[7]);if e!=nil{return e};sig,e:=readBounded(args[8]);if e!=nil{return e}
  var c,cs []byte
  if len(args)==11{c,e=readBounded(args[9]);if e!=nil{return e};cs,e=readBounded(args[10]);if e!=nil{return e}}
  v,e:=rights.EvaluateAuthenticated(m,p,w,args[4],args[5],at,key,sig,c,cs);if e!=nil{return e};return output(out,v)
 case "evaluate-revocations":
  if len(args)!=13{return fmt.Errorf("usage: evaluate-revocations MANIFEST POLICY WORK PURPOSE SUBJECT RFC3339_TIME TRUSTED_PUBLIC_KEY_HEX MANIFEST_SIGNATURE_HEX CONSENT CONSENT_SIGNATURE_HEX SNAPSHOT SNAPSHOT_SIGNATURE_HEX")}
  m,e:=readBounded(args[1]);if e!=nil{return e};p,e:=readBounded(args[2]);if e!=nil{return e};w,e:=openRegular(args[3]);if e!=nil{return e};defer w.Close()
  at,e:=time.Parse(time.RFC3339,args[6]);if e!=nil{return e};key,e:=readBounded(args[7]);if e!=nil{return e};ms,e:=readBounded(args[8]);if e!=nil{return e}
  c,e:=readBounded(args[9]);if e!=nil{return e};cs,e:=readBounded(args[10]);if e!=nil{return e};s,e:=readBounded(args[11]);if e!=nil{return e};ss,e:=readBounded(args[12]);if e!=nil{return e}
  v,e:=rights.EvaluateWithRevocations(m,p,w,args[4],args[5],at,key,ms,c,cs,s,ss);if e!=nil{return e};return output(out,v)
 case "verify-manifest":
  if len(args)!=4{return fmt.Errorf("usage: verify-manifest MANIFEST POLICY WORK")};m,e:=readBounded(args[1]);if e!=nil{return e};p,e:=readBounded(args[2]);if e!=nil{return e};w,e:=openRegular(args[3]);if e!=nil{return e};defer w.Close()
  manifest,_,e:=rights.VerifyManifest(m,p,w);if e!=nil{return e};return output(out,map[string]any{"integrityVerified":true,"manifest":manifest,"legalAuthorityVerified":false})
 case "verify-consent":
  if len(args)!=4{return fmt.Errorf("usage: verify-consent CONSENT TRUSTED_PUBLIC_KEY_HEX SIGNATURE_HEX")};c,e:=readBounded(args[1]);if e!=nil{return e};key,e:=readBounded(args[2]);if e!=nil{return e};sig,e:=readBounded(args[3]);if e!=nil{return e}
  _,r,e:=rights.VerifyConsentSignature(c,key,sig);if e!=nil{return e};return output(out,r)
 case "evaluate-signed":
  if len(args)!=10{return fmt.Errorf("usage: evaluate-signed MANIFEST POLICY WORK PURPOSE SUBJECT RFC3339_TIME CONSENT TRUSTED_PUBLIC_KEY_HEX SIGNATURE_HEX")}
  m,e:=readBounded(args[1]);if e!=nil{return e};p,e:=readBounded(args[2]);if e!=nil{return e};w,e:=openRegular(args[3]);if e!=nil{return e};defer w.Close()
  at,e:=time.Parse(time.RFC3339,args[6]);if e!=nil{return e};c,e:=readBounded(args[7]);if e!=nil{return e};key,e:=readBounded(args[8]);if e!=nil{return e};sig,e:=readBounded(args[9]);if e!=nil{return e}
  r,e:=rights.EvaluateSigned(m,p,w,args[4],args[5],at,c,key,sig);if e!=nil{return e};return output(out,r)
 case "evaluate":
  if len(args)!=7&&len(args)!=8{return fmt.Errorf("usage: evaluate MANIFEST POLICY WORK PURPOSE SUBJECT RFC3339_TIME [CONSENT]")}
  m,e:=readBounded(args[1]);if e!=nil{return e};p,e:=readBounded(args[2]);if e!=nil{return e};w,e:=openRegular(args[3]);if e!=nil{return e};defer w.Close()
  at,e:=time.Parse(time.RFC3339,args[6]);if e!=nil{return e};var c *rights.Consent
  if len(args)==8{b,e:=readBounded(args[7]);if e!=nil{return e};v,e:=rights.ReadConsent(bytes.NewReader(b));if e!=nil{return e};c=&v}
  r,e:=rights.Evaluate(m,p,w,args[4],args[5],at,c);if e!=nil{return e};return output(out,r)
 case "compatibility":
  if len(args)!=4{return fmt.Errorf("usage: compatibility LEFT RIGHT OPERATION")};r,e:=compatibility.Compare(args[1],args[2],args[3]);if e!=nil{return e};return output(out,r)
 case "validate","inspect","digest":
  if len(args)!=2{return fmt.Errorf("usage: %s FILE",args[0])};f,e:=openRegular(args[1]);if e!=nil{return e};defer f.Close()
  if args[0]=="digest"{h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{return e};_,e=fmt.Fprintf(out,"%x\n",h.Sum(nil));return e}
  p,e:=policy.Read(f);if e!=nil{return e};if args[0]=="inspect"{return output(out,p)};_,e=fmt.Fprintln(out,"Valid draft structure; no legal compliance finding.");return e
 default:return fmt.Errorf("unknown command: %s",args[0])
 }
}
func main(){if e:=run(os.Args[1:],os.Stdout);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
