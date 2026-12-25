// Version 0.3.0 adds signed, license-bound manifest evidence.
// A cryptographic key is not proof of legal ownership or authority.
package rights

import (
 "bytes"
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "io"
 "strings"
 "time"

 "codereign/core/framework"
 "codereign/core/policy"
 "codereign/versions"
)

const ManifestSignatureDomain = "MITCRL-MANIFEST-0.3.0\x00"

type ManifestV3 struct {
 SchemaVersion string `json:"schemaVersion"`
 Status string `json:"status"`
 Profile string `json:"profile"`
 LicenseID string `json:"licenseId"`
 LicenseSHA256 string `json:"licenseSha256"`
 WorkSHA256 string `json:"workSha256"`
 PolicySHA256 string `json:"policySha256"`
 IssuerKeySHA256 string `json:"issuerKeySha256"`
}

type AuthenticatedManifestFinding struct {
 Manifest ManifestV3 `json:"manifest"`
 Signature SignatureVerification `json:"signature"`
 IntegrityVerified bool `json:"integrityVerified"`
}

type AuthenticatedRightsFinding struct {
 Manifest AuthenticatedManifestFinding `json:"manifest"`
 Finding Finding `json:"finding"`
 ConsentSignature *SignatureVerification `json:"consentSignature,omitempty"`
}

func currentProfile(id string) bool {return id==framework.NoAI||id==framework.Configurable}

func decodePublicKey(keyHex []byte)(ed25519.PublicKey,error) {
 if len(keyHex)>policy.MaxBytes{return nil,fmt.Errorf("public key document too large")}
 b,e:=hex.DecodeString(strings.TrimSpace(string(keyHex)))
 if e!=nil||len(b)!=ed25519.PublicKeySize{return nil,fmt.Errorf("expected 32-byte Ed25519 public key in hex")}
 return ed25519.PublicKey(b),nil
}

func verifyDetached(domain string,data,keyHex,sigHex []byte)(SignatureVerification,error){
 if len(data)>policy.MaxBytes||len(sigHex)>policy.MaxBytes{return SignatureVerification{},fmt.Errorf("signature input too large")}
 key,e:=decodePublicKey(keyHex);if e!=nil{return SignatureVerification{},e}
 sig,e:=hex.DecodeString(strings.TrimSpace(string(sigHex)))
 if e!=nil||len(sig)!=ed25519.SignatureSize{return SignatureVerification{},fmt.Errorf("expected 64-byte detached signature in hex")}
 if !ed25519.Verify(key,append([]byte(domain),data...),sig){return SignatureVerification{},fmt.Errorf("invalid detached signature")}
 return SignatureVerification{true,Digest(key),false},nil
}

func ReadManifestV3(r io.Reader)(ManifestV3,error){
 var m ManifestV3
 _,e:=policy.ReadStrict(r,&m,[]string{"schemaVersion","status","profile","licenseId","licenseSha256","workSha256","policySha256","issuerKeySha256"})
 if e!=nil{return m,e}
 if m.SchemaVersion!="0.3.0"||m.Status!="draft"||!currentProfile(m.Profile)||m.LicenseID!=versions.Identifier{return m,fmt.Errorf("unsupported draft manifest version, profile or license")}
 for _,d:=range []string{m.LicenseSHA256,m.WorkSHA256,m.PolicySHA256,m.IssuerKeySHA256}{if !digestPattern.MatchString(d){return m,fmt.Errorf("invalid manifest digest")}}
 if m.LicenseSHA256!=Digest([]byte(versions.Draft())){return m,fmt.Errorf("canonical license digest mismatch")}
 return m,nil
}

func workDigest(work io.Reader)(string,error){
 h:=sha256.New();if _,e:=io.Copy(h,work);e!=nil{return "",e};return hex.EncodeToString(h.Sum(nil)),nil
}

// NewManifestV3 binds a local policy, one regular work file (as supplied
// by the caller), the exact embedded draft and externally selected public key.
func NewManifestV3(profile string,pbytes []byte,work io.Reader,keyHex []byte)(ManifestV3,error){
 if !currentProfile(profile){return ManifestV3{},fmt.Errorf("current MITCRL profile required")}
 key,e:=decodePublicKey(keyHex);if e!=nil{return ManifestV3{},e}
 p,e:=policy.Read(bytes.NewReader(pbytes));if e!=nil{return ManifestV3{},e}
 if e=framework.CheckPolicy(profile,p);e!=nil{return ManifestV3{},e}
 digest,e:=workDigest(work);if e!=nil{return ManifestV3{},e}
 return ManifestV3{"0.3.0","draft",profile,versions.Identifier,Digest([]byte(versions.Draft())),digest,Digest(pbytes),Digest(key)},nil
}

// VerifyManifestV3 rejects a self-selected issuer unless its key matches the
// independently supplied trusted key. It checks signatures before streaming work.
func VerifyManifestV3(mbytes,pbytes []byte,work io.Reader,keyHex,sigHex []byte)(AuthenticatedManifestFinding,policy.Policy,error){
 m,e:=ReadManifestV3(bytes.NewReader(mbytes));if e!=nil{return AuthenticatedManifestFinding{},policy.Policy{},e}
 sig,e:=verifyDetached(ManifestSignatureDomain,mbytes,keyHex,sigHex);if e!=nil{return AuthenticatedManifestFinding{},policy.Policy{},e}
 if sig.PublicKeySHA256!=m.IssuerKeySHA256{return AuthenticatedManifestFinding{},policy.Policy{},fmt.Errorf("manifest issuer key mismatch")}
 p,e:=policy.Read(bytes.NewReader(pbytes));if e!=nil{return AuthenticatedManifestFinding{},p,e}
 if Digest(pbytes)!=m.PolicySHA256{return AuthenticatedManifestFinding{},p,fmt.Errorf("policy digest mismatch")}
 if e=framework.CheckPolicy(m.Profile,p);e!=nil{return AuthenticatedManifestFinding{},p,e}
 d,e:=workDigest(work);if e!=nil{return AuthenticatedManifestFinding{},p,e}
 if d!=m.WorkSHA256{return AuthenticatedManifestFinding{},p,fmt.Errorf("work digest mismatch")}
 return AuthenticatedManifestFinding{m,sig,true},p,nil
}

// EvaluateAuthenticated uses the same pinned issuer key for both signatures.
// Nil consent and signature are permitted; a partially supplied pair is rejected.
func EvaluateAuthenticated(m,p []byte,work io.Reader,purpose,subject string,at time.Time,key,manifestSig,consent,consentSig []byte)(AuthenticatedRightsFinding,error){
 mf,pr,e:=VerifyManifestV3(m,p,work,key,manifestSig);if e!=nil{return AuthenticatedRightsFinding{},e}
 var c *Consent
 var v *SignatureVerification
 if (consent==nil)!=(consentSig==nil){return AuthenticatedRightsFinding{},fmt.Errorf("consent and signature must both be supplied")}
 if consent!=nil{
  record,s,e:=VerifyConsentSignature(consent,key,consentSig);if e!=nil{return AuthenticatedRightsFinding{},e}
  if s.PublicKeySHA256!=mf.Manifest.IssuerKeySHA256{return AuthenticatedRightsFinding{},fmt.Errorf("consent issuer key mismatch")}
  c=&record;v=&s
 }
 f,e:=evaluateVerified(mf.Manifest.Profile,pr,m,purpose,subject,at,c);if e!=nil{return AuthenticatedRightsFinding{},e}
 if f.State=="asserted-consent-matches"{f.State="signed-consent-matches";f.Reason="Verified manifest and consent signatures share the pinned issuer key and scope matches; legal authority and revocation are not established."}
 return AuthenticatedRightsFinding{mf,f,v},nil
}
