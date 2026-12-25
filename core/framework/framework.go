// Package framework models proposed, non-operative CODEREIGN license profiles.
// It does not issue licenses or assert legal approval.
package framework

import(
 "fmt"
 "strings"
 "codereign/core/policy"
)
type Profile struct {
 ID string `json:"id"`
 Status string `json:"status"`
 PolicyVersion string `json:"policyVersion"`
 Description string `json:"description"`
}
const NoAI="LicenseRef-MITCRL-NoAI-1.0-draft-4"
const Configurable="LicenseRef-MITCRL-Configurable-1.0-draft-4"
const Community="LicenseRef-Codereign-Community-1.0-draft"
const Protected="LicenseRef-Codereign-Protected-1.0-draft"
const Commercial="LicenseRef-Codereign-Commercial-1.0-draft"
func Profiles() []Profile {
 return []Profile{
 {Community,"draft","0.2.0","Ordinary use and redistribution intended; separate consent for selected AI activities."},
 {Protected,"draft","0.2.0","Additional redistribution consent intended."},
 {Commercial,"draft","0.2.0","Separate negotiated authorization intended."},
 {NoAI,"draft","0.2.0","All AI purposes expressly restricted; ordinary non-AI use intended."},
 {Configurable,"draft","0.2.0","Each AI purpose configured independently; no affirmative AI permission by default."},
 }
}
func Known(id string)bool{for _,p:=range Profiles(){if p.ID==id{return true}};return false}
// Template returns a new independent policy map, not an operative grant.
func Template(id,project,holder string)(policy.Policy,error){
 if !Known(id){return policy.Policy{},fmt.Errorf("unknown draft profile")}
 if strings.TrimSpace(project)==""||strings.TrimSpace(holder)==""{return policy.Policy{},fmt.Errorf("project and rights holder required")}
 p:=policy.Policy{SchemaVersion:"0.2.0",Status:"draft",Project:project,RightsHolder:holder,Permissions:map[string]string{}}
 for _,k:=range policy.Purposes("0.2.0"){p.Permissions[k]="consent-required"}
 if id!=Commercial{for _,k:=range []string{"personal","commercial","modify","redistribute"}{p.Permissions[k]="allowed"};if id!=NoAI&&id!=Configurable{p.Permissions["aiInference"]="allowed"}}
 if id==NoAI{for _,k:=range policy.AIPurposes(){p.Permissions[k]="restricted"}}
 if id==Protected{p.Permissions["redistribute"]="consent-required"}
 return p,nil
}

// CheckPolicy enforces the immutable maximum of the selected draft profile.
// Explicit restrictions in NoAI cannot be downgraded to consent or omission.
func CheckPolicy(id string,p policy.Policy)error{
 if e:=policy.Validate(p);e!=nil{return e}
 t,e:=Template(id,p.Project,p.RightsHolder);if e!=nil{return e}
 if (id==NoAI||id==Configurable)&&p.SchemaVersion!="0.2.0"{return fmt.Errorf("MITCRL profile requires complete 0.2.0 policy")}
 for k,v:=range p.Permissions{
  if id!=Configurable&&v=="allowed"&&t.Permissions[k]!="allowed"{return fmt.Errorf("policy broadens draft profile permission: %s",k)}
 }
 if id==NoAI{for _,k:=range policy.AIPurposes(){if p.Permissions[k]!="restricted"{return fmt.Errorf("NoAI requires explicit restriction: %s",k)}}}
 return nil
}
