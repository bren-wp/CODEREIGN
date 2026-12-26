package compatibility

import (
 "strings"
 "testing"
 "codereign/core/framework"
)
func TestBoundedExpressions(t *testing.T){
 for _,c:=range []struct{l,r,state string;branches,conflicts int}{
  {"GPL-3.0-only OR MIT",framework.NoAI,"manual-review",2,1},
  {"MIT AND GPL-3.0-only",framework.NoAI,"potential-conflict",1,1},
  {"(MIT OR BSD-2-Clause) AND GPL-3.0-only",framework.NoAI,"potential-conflict",2,2},
  {"MIT OR BSD-2-Clause AND GPL-3.0-only",framework.NoAI,"manual-review",2,1},
  {"GPL-3.0-only WITH Classpath-exception-2.0",framework.NoAI,"unknown",0,0},
  {"(MIT OR GPL-3.0-only",framework.NoAI,"unknown",0,0},
  {"MIT OR Unknown-License",framework.NoAI,"unknown",0,0},
  {strings.Repeat("(",20)+"MIT"+strings.Repeat(")",20),framework.NoAI,"unknown",0,0},
 }{r,e:=Compare(c.l,c.r,"combine-distribute");if e!=nil||r.State!=c.state||r.BranchesExamined!=c.branches||r.PotentialConflictBranches!=c.conflicts||r.LegalConclusion{t.Fatalf("%s: %+v %v",c.l,r,e)}}
 r,e:=Compare(framework.NoAI,"GPL-3.0-only","combine-distribute");if e!=nil||len(r.References)<1||r.References[0]!="versions/MITCRL-1.0-draft-4/LICENSE"{t.Fatal(r,e)}
}

func TestKnownExceptionPairs(t *testing.T){
 for _,c:=range []struct{l,state string;branches,exceptions,conflicts int}{
  {"GPL-2.0-only WITH Classpath-exception-2.0","manual-review",1,1,0},
  {"GPL-3.0-only WITH GCC-exception-3.1","manual-review",1,1,0},
  {"Apache-2.0 WITH LLVM-exception OR GPL-3.0-only","manual-review",2,1,1},
  {"(GPL-2.0-only WITH Classpath-exception-2.0) AND GPL-3.0-only","potential-conflict",1,1,1},
  {"MIT WITH LLVM-exception","unknown",0,0,0},
  {"(MIT OR Apache-2.0) WITH LLVM-exception","unknown",0,0,0},
  {"Apache-2.0 WITH LLVM-exception WITH LLVM-exception","unknown",0,0,0},
 }{r,e:=Compare(c.l,framework.NoAI,"combine-distribute");if e!=nil||r.State!=c.state||r.BranchesExamined!=c.branches||r.ExceptionReviewBranches!=c.exceptions||r.PotentialConflictBranches!=c.conflicts||r.LegalConclusion{t.Fatalf("%s: %+v %v",c.l,r,e)};if c.exceptions>0&&len(r.References)==0{t.Fatal("missing exception reference")}}
}
