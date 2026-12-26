package rights

import (
 "bytes"
 "fmt"
 "io"
 "time"

 "codereign/core/policy"
)

// A snapshot is an explicit issuer assertion, not an online revocation service.
const RevocationSignatureDomain = "MITCRL-REVOCATIONS-0.1.0\x00"
const MaxRevokedConsents = 256
const MaxSnapshotLifetime = 24 * time.Hour

type RevocationSnapshot struct {
 SchemaVersion string `json:"schemaVersion"`
 Status string `json:"status"`
 ManifestSHA256 string `json:"manifestSha256"`
 IssuedAt string `json:"issuedAt"`
 ExpiresAt string `json:"expiresAt"`
 RevokedConsentSHA256 []string `json:"revokedConsentSha256"`
}

type RevocationFinding struct {
 Rights AuthenticatedRightsFinding `json:"rights"`
 SnapshotSignature SignatureVerification `json:"snapshotSignature"`
 SnapshotSHA256 string `json:"snapshotSha256"`
 ConsentListed bool `json:"consentListed"`
 SnapshotFreshAtEvaluation bool `json:"snapshotFreshAtEvaluation"`
 LatestSnapshotVerified bool `json:"latestSnapshotVerified"`
}

func ReadRevocationSnapshot(r io.Reader)(RevocationSnapshot,error){
 var s RevocationSnapshot
 _,e:=policy.ReadStrict(r,&s,[]string{"schemaVersion","status","manifestSha256","issuedAt","expiresAt","revokedConsentSha256"})
 if e!=nil{return s,e}
 i,ei:=time.Parse(time.RFC3339,s.IssuedAt)
 x,ex:=time.Parse(time.RFC3339,s.ExpiresAt)
 if s.SchemaVersion!="0.1.0"||s.Status!="asserted"||!digestPattern.MatchString(s.ManifestSHA256)||ei!=nil||ex!=nil||!x.After(i)||x.Sub(i)>MaxSnapshotLifetime||s.RevokedConsentSHA256==nil||len(s.RevokedConsentSHA256)>MaxRevokedConsents{return s,fmt.Errorf("invalid revocation snapshot")}
 seen:=map[string]bool{}
 for _,d:=range s.RevokedConsentSHA256{
  if !digestPattern.MatchString(d)||seen[d]{return s,fmt.Errorf("invalid or duplicate revoked consent digest")}
  seen[d]=true
 }
 return s,nil
}

// EvaluateWithRevocations requires exact signed snapshot bytes, the pinned
// manifest issuer, matching manifest digest and a fresh evaluation interval.
// The caller must independently obtain the latest snapshot; replay of another
// still-valid snapshot cannot be detected by this offline function.
func EvaluateWithRevocations(m,p []byte,work io.Reader,purpose,subject string,at time.Time,key,manifestSig,consent,consentSig,snapshot,snapshotSig []byte)(RevocationFinding,error){
 if consent==nil||consentSig==nil||snapshot==nil||snapshotSig==nil||at.IsZero(){return RevocationFinding{},fmt.Errorf("consent, signed snapshot and evaluation time required")}
 s,e:=ReadRevocationSnapshot(bytes.NewReader(snapshot));if e!=nil{return RevocationFinding{},e}
 sig,e:=verifyDetached(RevocationSignatureDomain,snapshot,key,snapshotSig);if e!=nil{return RevocationFinding{},e}
 if s.ManifestSHA256!=Digest(m){return RevocationFinding{},fmt.Errorf("snapshot manifest digest mismatch")}
 i,_:=time.Parse(time.RFC3339,s.IssuedAt);x,_:=time.Parse(time.RFC3339,s.ExpiresAt)
 if at.Before(i)||!at.Before(x){return RevocationFinding{},fmt.Errorf("snapshot is not fresh at evaluation time")}
 r,e:=EvaluateAuthenticated(m,p,work,purpose,subject,at,key,manifestSig,consent,consentSig);if e!=nil{return RevocationFinding{},e}
 if sig.PublicKeySHA256!=r.Manifest.Manifest.IssuerKeySHA256{return RevocationFinding{},fmt.Errorf("snapshot issuer key mismatch")}
 listed:=false
 for _,d:=range s.RevokedConsentSHA256{if d==Digest(consent){listed=true;break}}
 if r.Finding.State=="signed-consent-matches"{
  if listed{r.Finding.State="consent-revoked";r.Finding.Reason="Exact consent digest is listed in the verified issuer snapshot; do not rely on this consent."}else{r.Finding.Reason="Signed consent scope matches and the supplied fresh issuer snapshot does not list its exact digest. Latest snapshot, ownership and legal authority are not established."}
 }
 return RevocationFinding{r,sig,Digest(snapshot),listed,true,false},nil
}
