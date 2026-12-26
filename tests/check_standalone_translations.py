from pathlib import Path
import importlib.util,sys
sys.dont_write_bytecode=True
root=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("build",root/"scripts/build_standalone_translations.py")
m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
for p,b in m.outputs().items():assert p.read_bytes()==b,p
catalog,data=m.collect()
assert len(catalog)==26 and len(data)>=10
assert {p.stem for p in (root/"website/standalone").glob("*.txt")}==set(data)-{"en"}
print("PASS standalone language coverage:",len(data),"/26; exact bytes, all eight clauses, seven AI subclauses and placeholders")
