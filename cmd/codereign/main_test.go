package main
import("bytes";"encoding/json";"os";"path/filepath";"testing";"codereign/core/framework";"codereign/core/rights")
func TestCLIEndToEnd(t *testing.T){
 dir:=t.TempDir();p:=filepath.Join(dir,"policy.json");w:=filepath.Join(dir,"work.txt");m:=filepath.Join(dir,"manifest.json")
 var out bytes.Buffer
 if e:=run([]string{"template",framework.Community,"P","H"},&out);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(p,out.Bytes(),0600);e!=nil{t.Fatal(e)};if e:=os.WriteFile(w,[]byte("work"),0600);e!=nil{t.Fatal(e)}
 out.Reset();if e:=run([]string{"manifest",framework.Community,p,w},&out);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(m,out.Bytes(),0600);e!=nil{t.Fatal(e)}
 out.Reset();if e:=run([]string{"evaluate",m,p,w,"aiTraining","actor","2026-12-25T00:00:00Z"},&out);e!=nil{t.Fatal(e)}
 var r rights.Finding;if e:=json.Unmarshal(out.Bytes(),&r);e!=nil||r.State!="consent-required"{t.Fatal(r,e)}
 if e:=os.WriteFile(w,[]byte("changed"),0600);e!=nil{t.Fatal(e)}
 if e:=run([]string{"evaluate",m,p,w,"aiTraining","actor","2026-12-25T00:00:00Z"},&out);e==nil{t.Fatal("changed work accepted")}
}
