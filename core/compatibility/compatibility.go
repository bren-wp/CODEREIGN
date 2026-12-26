// Package compatibility emits conservative, operation-specific review findings.
package compatibility
import("codereign/core/framework";"codereign/versions";"fmt")
type Result struct{
 Left string `json:"left"`
 Right string `json:"right"`
 Operation string `json:"operation"`
 State string `json:"state"`
 Reason string `json:"reason"`
 References []string `json:"references"`
 LegalConclusion bool `json:"legalConclusion"`
 BranchesExamined int `json:"branchesExamined,omitempty"`
 ExceptionReviewBranches int `json:"exceptionReviewBranches,omitempty"`
 PotentialConflictBranches int `json:"potentialConflictBranches,omitempty"`
}
func standard(s string)bool{switch s{case "MIT","Apache-2.0","BSD-2-Clause","BSD-3-Clause","GPL-2.0-only","GPL-2.0-or-later","GPL-3.0-only","GPL-3.0-or-later","AGPL-3.0-only","AGPL-3.0-or-later":return true};return false}
func copyleft(s string)bool{switch s{case "GPL-2.0-only","GPL-2.0-or-later","GPL-3.0-only","GPL-3.0-or-later","AGPL-3.0-only","AGPL-3.0-or-later":return true};return false}
func draft(s string)bool{return s==versions.Identifier||s==versions.LegacyIdentifier||s==versions.PreviousIdentifier||s==versions.Draft3Identifier||framework.Known(s)}
func compareID(left,right,operation string)(Result,error){
 r:=Result{Left:left,Right:right,Operation:operation,State:"manual-review",Reason:"Review exact text, dependency scope, distribution terms and rights ownership.",References:[]string{},LegalConclusion:false}
 if operation!="combine-distribute"&&operation!="separate-distribute"&&operation!="internal-use"{return r,fmt.Errorf("unsupported operation")}
 if (!standard(left)&&!draft(left))||(!standard(right)&&!draft(right)){r.State="unknown";r.Reason="Identifier or SPDX expression not covered by this rule set.";return r,nil}
 if draft(left)||draft(right){
  if left==versions.Identifier||right==versions.Identifier{r.References=append(r.References,"versions/MITCRL-1.0-draft-4/LICENSE")};if left==versions.Draft3Identifier||right==versions.Draft3Identifier{r.References=append(r.References,"versions/MITCRL-1.0-draft-3/LICENSE")};if left==versions.PreviousIdentifier||right==versions.PreviousIdentifier{r.References=append(r.References,"versions/MITCRL-1.0-draft-2/LICENSE")};if left==versions.LegacyIdentifier||right==versions.LegacyIdentifier{r.References=append(r.References,"Historical draft: commit 3e3b2196a111c08c15a2707191213625ac472925")};if left==framework.NoAI||right==framework.NoAI||left==framework.Configurable||right==framework.Configurable{r.References=append(r.References,"versions/MITCRL-1.0-draft-4/LICENSE")};if left==framework.Community||right==framework.Community||left==framework.Protected||right==framework.Protected||left==framework.Commercial||right==framework.Commercial{r.References=append(r.References,"licenses/drafts/CRL-DESIGN-0.1.0.md")}
  r.Reason="MITCRL or its legacy profile is non-operative; compatibility cannot be established against draft terms."
  if operation=="combine-distribute"&&(copyleft(left)||copyleft(right)){r.State="potential-conflict";r.Reason="Additional MITCRL use or redistribution restrictions may conflict with copyleft obligations for a combined distributed work; assess exact scope and text.";r.References=append(r.References,"https://www.gnu.org/licenses/gpl-3.0.html","https://www.gnu.org/licenses/old-licenses/gpl-2.0.html")}
  return r,nil
 }
 if left==right{r.State="same-identifier";r.Reason="Identifiers match; this does not establish compatible notices, provenance or legal scope."}
 return r,nil
}
