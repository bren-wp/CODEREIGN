package rights

import(
 "bytes"
 "crypto/ed25519"
 "encoding/hex"
 "fmt"
 "io"
 "strings"
 "time"
)

// ConsentSignatureDomain separates consent signatures from unrelated signatures.
// Sign the prefix (including NUL) followed by exact consent JSON bytes.
const ConsentSignatureDomain = "MITCRL-CONSENT-0.2.0\x00"
type SignatureVerification struct{
 SignatureValid bool `json:"signatureValid"`
 PublicKeySHA256 string `json:"publicKeySha256"`
 LegalAuthorityVerified bool `json:"legalAuthorityVerified"`
}
func VerifyConsentSignature(data,keyHex,sigHex []byte)(Consent,SignatureVerification,error){
 c,e:=ReadConsent(bytes.NewReader(data));if e!=nil{return c,SignatureVerification{},e}
 key,e:=hex.DecodeString(strings.TrimSpace(string(keyHex)));if e!=nil||len(key)!=ed25519.PublicKeySize{return c,SignatureVerification{},fmt.Errorf("expected 32-byte Ed25519 public key in hex")}
 sig,e:=hex.DecodeString(strings.TrimSpace(string(sigHex)));if e!=nil||len(sig)!=ed25519.SignatureSize{return c,SignatureVerification{},fmt.Errorf("expected 64-byte detached signature in hex")}
 message:=append([]byte(ConsentSignatureDomain),data...)
 if !ed25519.Verify(ed25519.PublicKey(key),message,sig){return c,SignatureVerification{},fmt.Errorf("invalid consent signature")}
 return c,SignatureVerification{true,Digest(key),false},nil
}
type AuthenticatedFinding struct{
 Finding Finding `json:"finding"`
 Signature SignatureVerification `json:"signature"`
}
func EvaluateSigned(m,p []byte,work io.Reader,purpose,subject string,at time.Time,consent,key,sig []byte)(AuthenticatedFinding,error){
 c,v,e:=VerifyConsentSignature(consent,key,sig);if e!=nil{return AuthenticatedFinding{},e}
 finding,e:=Evaluate(m,p,work,purpose,subject,at,&c);if e!=nil{return AuthenticatedFinding{},e}
 if finding.State=="asserted-consent-matches"{finding.State="signed-consent-matches";finding.Reason="Signature verifies against the caller-supplied public key and scope matches; signer identity, legal authority and revocation are not established."}
 return AuthenticatedFinding{finding,v},nil
}
