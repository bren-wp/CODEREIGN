import copy, hashlib, json
from pathlib import Path
from jsonschema import Draft202012Validator, FormatChecker
root=Path(__file__).resolve().parents[1]
def read(path):return json.loads((root/path).read_text())
for name,example in [('policy','community'),('manifest','manifest'),('consent','consent')]:
 schema=read('schemas/'+name+'-0.2.0.schema.json')
 validator=Draft202012Validator(schema,format_checker=FormatChecker())
 Draft202012Validator.check_schema(schema)
 good=read('examples/'+example+'-0.2.0.json');validator.validate(good)
 for key in schema['required']:
  bad=copy.deepcopy(good);del bad[key];assert not validator.is_valid(bad),key
 bad=copy.deepcopy(good);bad['unexpected']=True;assert not validator.is_valid(bad)
 print('PASS',name,'valid fixture and',len(schema['required'])+1,'invalid cases')
manifest=read('examples/manifest-0.2.0.json')
consent=read('examples/consent-0.2.0.json')
for subject,file in [(manifest['workSha256'],'examples/example-work.txt'),(manifest['policySha256'],'examples/community-0.2.0.json'),(consent['manifestSha256'],'examples/manifest-0.2.0.json')]:
 assert hashlib.sha256((root/file).read_bytes()).hexdigest()==subject
print('PASS three exact byte digest bindings')
