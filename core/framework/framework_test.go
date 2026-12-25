package framework
import "testing"
func TestProfiles(t *testing.T){
 if len(Profiles())!=3{t.Fatal("three profiles expected")}
 c,e:=Template(Community,"P","H");if e!=nil||c.Permissions["redistribute"]!="allowed"||c.Permissions["aiTraining"]!="consent-required"{t.Fatal(c,e)}
 p,e:=Template(Protected,"P","H");if e!=nil||p.Permissions["redistribute"]!="consent-required"{t.Fatal(p,e)}
 a,e:=Template(Commercial,"P","H");if e!=nil||a.Permissions["personal"]!="consent-required"{t.Fatal(a,e)}
 c.Permissions["aiTraining"]="allowed";p2,_:=Template(Community,"P","H");if p2.Permissions["aiTraining"]!="consent-required"{t.Fatal("shared map")}
}
