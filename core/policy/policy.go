package policy

import (
 "bytes"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "strings"
 "unicode/utf8"
)

const MaxBytes = 65536
type Policy struct {
 SchemaVersion string `json:"schemaVersion"`
 Status string `json:"status"`
 Project string `json:"project"`
 RightsHolder string `json:"rightsHolder"`
 Permissions map[string]string `json:"permissions"`
}
var keys = []string{"personal","commercial","modify","redistribute","aiInference","aiTraining","fineTuning","datasets"}
func Read(r io.Reader) (Policy,error) {
 var p Policy
 b,e:=io.ReadAll(io.LimitReader(r,MaxBytes+1)); if e!=nil{return p,e}
 if len(b)>MaxBytes{return p,errors.New("policy exceeds 64 KiB")}
 if !utf8.Valid(b){return p,errors.New("invalid UTF-8")}
 d:=json.NewDecoder(bytes.NewReader(b))
 if e=unique(d,0);e!=nil{return p,e}
 var fields map[string]json.RawMessage
 if e=json.Unmarshal(b,&fields);e!=nil{return p,e}
 for k:=range fields{switch k{case "schemaVersion","status","project","rightsHolder","permissions":default:return p,fmt.Errorf("unknown field: %s",k)}}
 d=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields()
 if e=d.Decode(&p);e!=nil{return p,e}
 if e=d.Decode(new(any));e!=io.EOF{return p,errors.New("expected exactly one JSON document")}
 if p.SchemaVersion!="0.1.0"||p.Status!="draft"{return p,errors.New("expected schemaVersion 0.1.0 and draft status")}
 for _,s:=range []string{p.Project,p.RightsHolder}{if strings.TrimSpace(s)==""||utf8.RuneCountInString(s)>200{return p,errors.New("project and rightsHolder must contain 1–200 characters")}}
 if len(p.Permissions)!=len(keys){return p,errors.New("expected all eight permission fields")}
 for _,k:=range keys{switch p.Permissions[k]{case "allowed","restricted","consent-required","unspecified":default:return p,fmt.Errorf("invalid or missing permission: %s",k)}}
 return p,nil
}
func unique(d *json.Decoder,depth int)error{
 if depth>16{return errors.New("JSON nesting exceeds 16")}
 t,e:=d.Token();if e!=nil{return e}
 switch t{case json.Delim('{'):
 seen:=map[string]bool{}
 for d.More(){x,e:=d.Token();if e!=nil{return e};k,ok:=x.(string);if !ok{return errors.New("invalid key")}; f:=strings.ToLower(k);if seen[f]{return fmt.Errorf("duplicate key: %s",k)};seen[f]=true;if e=unique(d,depth+1);e!=nil{return e}}
 _,e=d.Token();return e
 case json.Delim('['):for d.More(){if e=unique(d,depth+1);e!=nil{return e}};_,e=d.Token();return e
 };return nil
}
