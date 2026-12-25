package main
import("codereign/core/policy";"crypto/sha256";"encoding/json";"fmt";"io";"os")
func run(args []string,out io.Writer)error{
 if len(args)!=2{return fmt.Errorf("usage: codereign validate|inspect|digest POLICY.json")}
 if args[0]!="validate"&&args[0]!="inspect"&&args[0]!="digest"{return fmt.Errorf("unknown command: %s",args[0])}
 info,e:=os.Lstat(args[1]);if e!=nil{return e};if !info.Mode().IsRegular(){return fmt.Errorf("regular file required")}
 f,e:=os.Open(args[1]);if e!=nil{return e};defer f.Close()
 if args[0]=="digest"{h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{return e};_,e=fmt.Fprintf(out,"%x\n",h.Sum(nil));return e}
 p,e:=policy.Read(f);if e!=nil{return e}
 if args[0]=="inspect"{enc:=json.NewEncoder(out);enc.SetIndent("","  ");return enc.Encode(p)}
 _,e=fmt.Fprintln(out,"Valid draft structure; no legal compliance finding.");return e
}
func main(){if e:=run(os.Args[1:],os.Stdout);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
