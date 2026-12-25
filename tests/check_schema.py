import copy
import json
from pathlib import Path
from jsonschema import Draft202012Validator
root = Path(__file__).resolve().parents[1]
schema = json.loads((root / "schemas/policy.schema.json").read_text())
Draft202012Validator.check_schema(schema)
validator = Draft202012Validator(schema)
example = json.loads((root / "examples/community.json").read_text())
cases = [("valid example", example, True)]
for field, value in [("schemaVersion","1.0"), ("status","approved"), ("project"," "), ("rightsHolder",""), ("unknown","yes")]:
    item = copy.deepcopy(example); item[field] = value
    cases.append((field, item, False))
item = copy.deepcopy(example); del item["permissions"]["datasets"]; cases.append(("missing permission",item,False))
item = copy.deepcopy(example); item["permissions"]["aiTraining"]="yes"; cases.append(("wrong permission",item,False))
item = copy.deepcopy(example); item["permissions"]["extra"]="allowed"; cases.append(("extra permission",item,False))
for name,item,expected in cases:
    assert validator.is_valid(item) == expected, name
    print("PASS",name)
print(f"{len(cases)}/{len(cases)} schema checks passed.")
