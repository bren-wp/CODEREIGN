package versions
import("os";"strings";"testing")
func TestDraftMirror(t *testing.T){b,e:=os.ReadFile("../website/mitcrl-license-draft.txt");if e!=nil{t.Fatal(e)};if string(b)!=Draft(){t.Fatal("website draft differs from canonical version")};root,e:=os.ReadFile("../LICENSE-MITCRL");if e!=nil{t.Fatal(e)};if string(root)!=Draft(){t.Fatal("root draft differs from canonical version")};if !strings.Contains(Draft(),"CONSULTATION DRAFT")||!strings.Contains(Draft(),Identifier){t.Fatal("draft status or identifier missing")}}
