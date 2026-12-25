package compatibility
import("testing";"codereign/core/framework";"codereign/versions")
func TestCompare(t *testing.T){
 for _,c:=range []struct{l,r,op,state string}{
 {"MIT","MIT","combine-distribute","same-identifier"},
 {"GPL-3.0-only",versions.Identifier,"combine-distribute","potential-conflict"},
 {versions.Identifier,"MIT","separate-distribute","manual-review"},
 {versions.LegacyIdentifier,"MIT","separate-distribute","manual-review"},
 {versions.PreviousIdentifier,"MIT","separate-distribute","manual-review"},
 {"GPL-3.0-only",framework.Community,"combine-distribute","potential-conflict"},
 {framework.Protected,"MIT","separate-distribute","manual-review"},
 {"MIT OR Apache-2.0","MIT","internal-use","manual-review"},
 {"GPL-3.0-only",framework.Commercial,"internal-use","manual-review"},
 }{r,e:=Compare(c.l,c.r,c.op);if e!=nil||r.State!=c.state||r.LegalConclusion{t.Fatalf("%+v %v",r,e)}}
 if _,e:=Compare("MIT","MIT","invalid");e==nil{t.Fatal("unsupported operation accepted")}
}
