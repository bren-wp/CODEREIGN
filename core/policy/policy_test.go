package policy
import("strings";"testing";"os")
func TestRead(t *testing.T){b,e:=os.ReadFile("../../examples/community.json");if e!=nil{t.Fatal(e)};s:=string(b)
 cases:=[]struct{name,body string;valid bool}{
 {"valid",s,true},
 {"unknown",strings.Replace(s,"\"status\":", "\"unknown\":1,\"status\":",1),false},
 {"duplicate",strings.Replace(s,"\"status\":", "\"status\":\"draft\",\"status\":",1),false},
 {"invalid-permission",strings.Replace(s,"\"allowed\"","\"yes\"",1),false},
 {"extra-document",s+"{}",false},
 {"empty-holder",strings.Replace(s,"Example rights holder"," ",1),false},
 {"wrong-version",strings.Replace(s,"0.1.0","1.0.0",1),false},
 {"too-large",s+strings.Repeat(" ",MaxBytes),false},
 {"malformed","{",false},
 {"invalid-utf8",s+"\xff",false},
 }
 for _,c:=range cases{t.Run(c.name,func(t *testing.T){_,e:=Read(strings.NewReader(c.body));if (e==nil)!=c.valid{t.Fatalf("validation result: %v",e)}})}
}
