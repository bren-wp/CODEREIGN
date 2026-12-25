// Package rights evaluates declared policy and asserted consent record scope.
// Results are technical findings only; authority, signatures and legal validity are not established.
package rights
import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "io"
 "regexp"
 "strings"
 "time"
 "unicode/utf8"
 "codereign/core/framework"
 "codereign/core/policy"
)
var digestPattern=regexp.MustCompile("^[0-9a-f]{64}$")
type Manifest struct{
 SchemaVersion string `json:"schemaVersion"`
 Status string `json:"status"`
 Profile string `json:"profile"`
 WorkSHA256 string `json:"workSha256"`
 PolicySHA256 string `json:"policySha256"`
}
type Consent struct{
 SchemaVersion string `json:"schemaVersion"`
 Status string `json:"status"`
 ManifestSHA256 string `json:"manifestSha256"`
 Subject string `json:"subject"`
 Purpose string `json:"purpose"`
 NotBefore string `json:"notBefore"`
 NotAfter string `json:"notAfter"`
 Evidence string `json:"evidence"`
}
type Finding struct{
 State string `json:"state"`
 Purpose string `json:"purpose"`
 Declared string `json:"declared"`
 Reason string `json:"reason"`
 LegalAuthorityVerified bool `json:"legalAuthorityVerified"`
}
func Digest(b []byte)string{h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func nonempty(s string)bool{return strings.TrimSpace(s)!=""&&utf8.RuneCountInString(s)<=200}
func ReadManifest(r io.Reader)(Manifest,[]byte,error){
 var m Manifest
 b,e:=policy.ReadStrict(r,&m,[]string{"schemaVersion","status","profile","workSha256","policySha256"})
 if e!=nil{return m,nil,e}
 if m.SchemaVersion!="0.2.0"||m.Status!="draft"||!framework.Known(m.Profile)||!digestPattern.MatchString(m.WorkSHA256)||!digestPattern.MatchString(m.PolicySHA256){return m,nil,fmt.Errorf("invalid draft manifest")}
 return m,b,nil
}
func ReadConsent(r io.Reader)(Consent,error){
 var c Consent
 _,e:=policy.ReadStrict(r,&c,[]string{"schemaVersion","status","manifestSha256","subject","purpose","notBefore","notAfter","evidence"})
 if e!=nil{return c,e}
 start,e1:=time.Parse(time.RFC3339,c.NotBefore);end,e2:=time.Parse(time.RFC3339,c.NotAfter)
 known:=false;for _,p:=range policy.Purposes("0.2.0"){if p==c.Purpose{known=true}}
 if c.SchemaVersion!="0.2.0"||c.Status!="asserted"||!digestPattern.MatchString(c.ManifestSHA256)||!nonempty(c.Subject)||!nonempty(c.Evidence)||!known||e1!=nil||e2!=nil||!end.After(start){return c,fmt.Errorf("invalid asserted consent")}
 return c,nil
}
// VerifyManifest validates exact byte bindings and profile constraints without a consent decision.
func VerifyManifest(mbytes,pbytes []byte,work io.Reader)(Manifest,policy.Policy,error){
 m,_,e:=ReadManifest(bytes.NewReader(mbytes));if e!=nil{return m,policy.Policy{},e}
 p,e:=policy.Read(bytes.NewReader(pbytes));if e!=nil{return m,p,e}
 if Digest(pbytes)!=m.PolicySHA256{return m,p,fmt.Errorf("policy digest mismatch")}
 h:=sha256.New();if _,e=io.Copy(h,work);e!=nil{return m,p,e}
 if hex.EncodeToString(h.Sum(nil))!=m.WorkSHA256{return m,p,fmt.Errorf("work digest mismatch")}
 template,e:=framework.Template(m.Profile,p.Project,p.RightsHolder);if e!=nil{return m,p,e}
 for k,v:=range p.Permissions{if v=="allowed"&&template.Permissions[k]!="allowed"{return m,p,fmt.Errorf("policy broadens draft profile permission: %s",k)}}
 return m,p,nil
}
func Evaluate(mbytes,pbytes []byte,work io.Reader,purpose,subject string,at time.Time,c *Consent)(Finding,error){
 m,p,e:=VerifyManifest(mbytes,pbytes,work);if e!=nil{return Finding{},e}
 template,e:=framework.Template(m.Profile,p.Project,p.RightsHolder);if e!=nil{return Finding{},e}
 if !nonempty(subject)||at.IsZero(){return Finding{},fmt.Errorf("subject and evaluation time required")}
 declared,ok:=p.Permissions[purpose];if !ok{declared="unspecified"}
 base,known:=template.Permissions[purpose]
 if !known{return Finding{},fmt.Errorf("unknown purpose")}
 if declared=="allowed"&&base!="allowed"{return Finding{},fmt.Errorf("policy broadens draft profile permission: %s",purpose)}
 // Evaluate every supplied permission for profile consistency, not only the requested purpose.
 for k,v:=range p.Permissions{if v=="allowed"&&template.Permissions[k]!="allowed"{return Finding{},fmt.Errorf("policy broadens draft profile permission: %s",k)}}
 f:=Finding{Purpose:purpose,Declared:declared,LegalAuthorityVerified:false}
 switch declared{
 case "allowed":f.State="declared-allowed";f.Reason="Draft policy declares permission; no operative grant or authority verified."
 case "restricted":f.State="declared-restricted";f.Reason="Draft declaration restricts this purpose; mandatory law and additional agreements are not evaluated."
 case "consent-required":
  f.State="consent-required";f.Reason="No matching asserted consent record."
  if c!=nil{
   start,e1:=time.Parse(time.RFC3339,c.NotBefore);end,e2:=time.Parse(time.RFC3339,c.NotAfter)
   if e1==nil&&e2==nil&&end.After(start)&&c.SchemaVersion=="0.2.0"&&c.Status=="asserted"&&nonempty(c.Evidence)&&c.ManifestSHA256==Digest(mbytes)&&c.Subject==subject&&c.Purpose==purpose&&!at.Before(start)&&at.Before(end){f.State="asserted-consent-matches";f.Reason="Subject, purpose, exact manifest and half-open validity match; evidence and authority NOT authenticated."}
  }
 default:f.State="unspecified";f.Reason="No affirmative declaration for this purpose."
 }
 return f,nil
}
