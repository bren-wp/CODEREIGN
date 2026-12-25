// Package compatibility emits conservative, operation-specific review findings.
package compatibility
import("codereign/core/framework";"fmt")
type Result struct{
 Left string `json:"left"`
 Right string `json:"right"`
 Operation string `json:"operation"`
 State string `json:"state"`
 Reason string `json:"reason"`
 References []string `json:"references"`
 LegalConclusion bool `json:"legalConclusion"`
}
func standard(s string)bool{switch s{case "MIT","Apache-2.0","BSD-2-Clause","BSD-3-Clause","GPL-2.0-only","GPL-2.0-or-later","GPL-3.0-only","GPL-3.0-or-later","AGPL-3.0-only","AGPL-3.0-or-later":return true};return false}
func copyleft(s string)bool{switch s{case "GPL-2.0-only","GPL-2.0-or-later","GPL-3.0-only","GPL-3.0-or-later","AGPL-3.0-only","AGPL-3.0-or-later":return true};return false}
func Compare(left,right,operation string)(Result,error){
 r:=Result{Left:left,Right:right,Operation:operation,State:"manual-review",Reason:"Review exact text, dependency scope, distribution terms and rights ownership.",References:[]string{},LegalConclusion:false}
 if operation!="combine-distribute"&&operation!="separate-distribute"&&operation!="internal-use"{return r,fmt.Errorf("unsupported operation")}
 if (!standard(left)&&!framework.Known(left))||(!standard(right)&&!framework.Known(right)){r.State="unknown";r.Reason="Identifier or SPDX expression not covered by this rule set.";return r,nil}
 if framework.Known(left)||framework.Known(right){
  r.References=append(r.References,"licenses/drafts/CRL-DESIGN-0.1.0.md")
  r.Reason="CRL is non-operative; compatibility cannot be established against draft terms."
  if operation=="combine-distribute"&&(copyleft(left)||copyleft(right)){r.State="potential-conflict";r.Reason="Additional CRL use or redistribution restrictions may conflict with copyleft obligations for a combined distributed work; assess exact scope and text.";r.References=append(r.References,"https://www.gnu.org/licenses/gpl-3.0.html","https://www.gnu.org/licenses/old-licenses/gpl-2.0.html")}
  return r,nil
 }
 if left==right{r.State="same-identifier";r.Reason="Identifiers match; this does not establish compatible notices, provenance or legal scope."}
 return r,nil
}
