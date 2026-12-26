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

noai_policy=read('examples/noai-0.2.0.json')
noai_manifest=read('examples/noai-manifest-0.2.0.json')
Draft202012Validator(read('schemas/policy-0.2.0.schema.json')).validate(noai_policy)
Draft202012Validator(read('schemas/manifest-0.2.0.schema.json')).validate(noai_manifest)
assert noai_manifest['policySha256']==hashlib.sha256((root/'examples/noai-0.2.0.json').read_bytes()).hexdigest()
assert noai_manifest['workSha256']==hashlib.sha256((root/'examples/example-work.txt').read_bytes()).hexdigest()
print('PASS NoAI sample schema and exact manifest bindings')

manifest_v3=read('examples/noai-manifest-0.3.0.json')
schema_v3=read('schemas/manifest-0.3.0.schema.json')
Draft202012Validator.check_schema(schema_v3)
v3=Draft202012Validator(schema_v3);v3.validate(manifest_v3)
for field in schema_v3['required']:
 bad=copy.deepcopy(manifest_v3);del bad[field];assert not v3.is_valid(bad)
for field,path in [('licenseSha256','LICENSE-MITCRL'),('workSha256','examples/example-work.txt'),('policySha256','examples/noai-0.2.0.json')]:
 assert manifest_v3[field]==hashlib.sha256((root/path).read_bytes()).hexdigest()
key=bytes.fromhex((root/'examples/fixture-public-key.hex').read_text())
assert manifest_v3['issuerKeySha256']==hashlib.sha256(key).hexdigest()
print('PASS signed manifest v3 schema, 8 missing-field rejections and 4 exact bindings')

revocation_schema=read("schemas/revocation-0.1.0.schema.json")
Draft202012Validator.check_schema(revocation_schema)
rv=Draft202012Validator(revocation_schema,format_checker=FormatChecker())
snapshot={"schemaVersion":"0.1.0","status":"asserted","manifestSha256":"a"*64,"issuedAt":"2026-12-25T00:00:00Z","expiresAt":"2026-12-26T00:00:00Z","revokedConsentSha256":["b"*64]}
rv.validate(snapshot)
for key in snapshot:
 bad=copy.deepcopy(snapshot);del bad[key];assert not rv.is_valid(bad)
for values in [None,["b"*64,"b"*64],["bad"],[f"{i:064x}" for i in range(257)]]:
 bad=copy.deepcopy(snapshot);bad["revokedConsentSha256"]=values;assert not rv.is_valid(bad)
print("PASS revocation snapshot schema and 10 invalid cases; runtime signature and time checks require Go CI")
