package compatibility

import (
 "fmt"
 "strings"
 "unicode"
)

const maxExpressionBytes=1024
const maxBranches=32
const maxBranchIDs=16
type expressionParser struct{tokens []string;pos int}

func tokenize(input string)([]string,error){
 if len(input)>maxExpressionBytes{return nil,fmt.Errorf("expression too long")}
 var tokens []string
 var word strings.Builder
 flush:=func(){if word.Len()>0{tokens=append(tokens,word.String());word.Reset()}}
 for _,r:=range input{
  switch{
  case unicode.IsSpace(r):flush()
  case r=='('||r==')':flush();tokens=append(tokens,string(r))
  case r>='A'&&r<='Z'||r>='a'&&r<='z'||r>='0'&&r<='9'||r=='-'||r=='.'||r=='+'||r==':':word.WriteRune(r)
  default:return nil,fmt.Errorf("invalid token")
  }
 }
 flush();if len(tokens)==0||len(tokens)>128{return nil,fmt.Errorf("invalid token count")};return tokens,nil
}
func (p *expressionParser) take(s string)bool{if p.pos<len(p.tokens)&&p.tokens[p.pos]==s{p.pos++;return true};return false}
// Exact reviewed pairs only; unknown or mismatched exceptions fail closed.
var supportedExceptions=map[string]string{
 "GPL-2.0-only WITH Classpath-exception-2.0":"https://spdx.org/licenses/Classpath-exception-2.0.html",
 "GPL-3.0-only WITH GCC-exception-3.1":"https://spdx.org/licenses/GCC-exception-3.1.html",
 "Apache-2.0 WITH LLVM-exception":"https://spdx.org/licenses/LLVM-exception.html",
}
func (p *expressionParser) atom(depth int)([][]string,error){
 if depth>16{return nil,fmt.Errorf("nesting limit")}
 if p.take("("){r,e:=p.or(depth+1);if e!=nil{return nil,e};if !p.take(")"){return nil,fmt.Errorf("missing closing parenthesis")};return r,nil}
 if p.pos>=len(p.tokens){return nil,fmt.Errorf("expected identifier")}
 id:=p.tokens[p.pos];p.pos++;if !standard(id)&&!draft(id){return nil,fmt.Errorf("identifier or exception not covered")}
 if p.take("WITH"){
  if p.pos>=len(p.tokens){return nil,fmt.Errorf("expected exception")}
  id+=" WITH "+p.tokens[p.pos];p.pos++
  if _,ok:=supportedExceptions[id];!ok{return nil,fmt.Errorf("unsupported license-exception pair")}
 }
 return [][]string{{id}},nil
}
func (p *expressionParser) and(depth int)([][]string,error){
 a,e:=p.atom(depth);if e!=nil{return nil,e}
 for p.take("AND"){
  b,e:=p.atom(depth);if e!=nil{return nil,e};if len(a)*len(b)>maxBranches{return nil,fmt.Errorf("branch limit")}
  var out [][]string
  for _,x:=range a{for _,y:=range b{if len(x)+len(y)>maxBranchIDs{return nil,fmt.Errorf("branch identifier limit")};z:=append(append([]string(nil),x...),y...);out=append(out,z)}}
  a=out
 }
 return a,nil
}
func (p *expressionParser) or(depth int)([][]string,error){
 a,e:=p.and(depth);if e!=nil{return nil,e}
 for p.take("OR"){b,e:=p.and(depth);if e!=nil{return nil,e};if len(a)+len(b)>maxBranches{return nil,fmt.Errorf("branch limit")};a=append(a,b...)}
 return a,nil
}
func alternatives(s string)([][]string,error){
 tokens,e:=tokenize(s);if e!=nil{return nil,e};p:=expressionParser{tokens:tokens}
 a,e:=p.or(0);if e!=nil{return nil,e};if p.pos!=len(tokens){return nil,fmt.Errorf("unsupported trailing tokens or WITH exception")};return a,nil
}

// Compare conservatively examines all bounded AND/OR alternatives.
// It never chooses a license alternative on behalf of a rights holder.
func Compare(left,right,operation string)(Result,error){
 if (standard(left)||draft(left))&&(standard(right)||draft(right)){return compareID(left,right,operation)}
 r:=Result{Left:left,Right:right,Operation:operation,State:"unknown",Reason:"Unsupported or invalid bounded license expression.",References:[]string{},LegalConclusion:false}
 if operation!="combine-distribute"&&operation!="separate-distribute"&&operation!="internal-use"{return r,fmt.Errorf("unsupported operation")}
 a,e:=alternatives(left);if e!=nil{return r,nil};b,e:=alternatives(right);if e!=nil{return r,nil}
 if len(a)*len(b)>128{return r,nil}
 refs:=map[string]bool{}
 for _,x:=range a{for _,y:=range b{
  conflict:=false;exception:=false
  for _,l:=range x{for _,rr:=range y{
   // Do not treat a recognized exception as automatically compatible or
   // infer an exception-free conflict for the affected pair.
   lr,lx:=supportedExceptions[l];rrr,rx:=supportedExceptions[rr]
   if lx||rx{
    exception=true
    for _,ref:=range []string{lr,rrr}{if ref!=""&&!refs[ref]{refs[ref]=true;r.References=append(r.References,ref)}}
    continue
   }
   finding,e:=compareID(l,rr,operation);if e!=nil{return r,e}
   if finding.State=="potential-conflict"{conflict=true}
   for _,ref:=range finding.References{if !refs[ref]{refs[ref]=true;r.References=append(r.References,ref)}}
  }}
  r.BranchesExamined++;if exception{r.ExceptionReviewBranches++};if conflict{r.PotentialConflictBranches++}
 }}
 r.State="manual-review";r.Reason="All supported AND/OR/WITH alternatives were examined. No legal compatibility or election of an alternative is established."
 if r.PotentialConflictBranches==r.BranchesExamined{r.State="potential-conflict";r.Reason="Every examined alternative contains a potential license conflict; independent scope review required."}else if r.PotentialConflictBranches>0{r.Reason="Some alternatives contain potential conflicts; rights holder must determine the available and applicable license alternative."}
 if r.ExceptionReviewBranches>0{r.Reason+=" Recognized exceptions require independent review of their exact applicability."}
 return r,nil
}
