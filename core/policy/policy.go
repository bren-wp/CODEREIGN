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
// ReadStrict applies bounded parsing, exact top-level keys, duplicate rejection and typed decoding.
func ReadStrict(r io.Reader, dst any, required []string) ([]byte,error) {
 b,e:=io.ReadAll(io.LimitReader(r,MaxBytes+1)); if e!=nil{return nil,e}
 if len(b)>MaxBytes{return nil,errors.New("document exceeds 64 KiB")}
 if !utf8.Valid(b){return nil,errors.New("invalid UTF-8")}
 d:=json.NewDecoder(bytes.NewReader(b))
 if e=unique(d,0);e!=nil{return nil,e}
 var fields map[string]json.RawMessage
 if e=json.Unmarshal(b,&fields);e!=nil{return nil,e}
 if len(fields)!=len(required){return nil,errors.New("missing or unknown top-level field")}
 for _,k:=range required{v,ok:=fields[k];if !ok||string(v)=="null"{return nil,fmt.Errorf("missing or null field: %s",k)}}
 d=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields()
 if e=d.Decode(dst);e!=nil{return nil,e}
 if e=d.Decode(new(any));e!=io.EOF{return nil,errors.New("expected exactly one JSON document")}
 return b,nil
}
var additional = []string{"aiRetrieval","aiEvaluation","aiDistillation"}
// AIPurposes lists all independently evaluated AI purposes in version 0.2.0.
func AIPurposes() []string {result:=append([]string(nil),keys[4:]...);return append(result,additional...)}
func Purposes(version string) []string {
 result:=append([]string(nil),keys...)
 if version=="0.2.0"{result=append(result,additional...)}
 return result
}
func Read(r io.Reader) (Policy,error) {
 var p Policy
 _,e:=ReadStrict(r,&p,[]string{"schemaVersion","status","project","rightsHolder","permissions"});if e!=nil{return p,e}
 return p,Validate(p)
}
// Validate also protects callers constructing Policy directly, not just JSON readers.
func Validate(p Policy) error {
 if (p.SchemaVersion!="0.1.0"&&p.SchemaVersion!="0.2.0")||p.Status!="draft"{return errors.New("expected schemaVersion 0.1.0 or 0.2.0 and draft status")}
 for _,s:=range []string{p.Project,p.RightsHolder}{if strings.TrimSpace(s)==""||utf8.RuneCountInString(s)>200{return errors.New("project and rightsHolder must contain 1–200 characters")}}
 purposes:=Purposes(p.SchemaVersion)
 if len(p.Permissions)!=len(purposes){return errors.New("incorrect permission fields for schema version")}
 for _,k:=range purposes{switch p.Permissions[k]{case "allowed","restricted","consent-required","unspecified":default:return fmt.Errorf("invalid or missing permission: %s",k)}}
 return nil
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
