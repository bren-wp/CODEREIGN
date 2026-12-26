from pathlib import Path
import importlib.util,json,sys
sys.dont_write_bytecode=True
root=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("translation_status",root/"scripts/translation_status.py")
m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
actual=json.loads((root/"docs/licenses/translation-status.json").read_text(encoding="utf-8"))
assert actual==m.ledger()
rows=actual["languages"];assert len(rows)==len({r["code"] for r in rows})==26
assert sum(r["coverage"]=="canonical-original" for r in rows)==1
assert all(r["nativeReview"]=="pending" and r["legalReview"]=="pending" for r in rows)
assert actual["allLegalReviewsComplete"] is False
print("PASS translation ledger: 26 languages,",sum(r["coverage"]=="full-informational-draft" for r in rows),"full informational translations; no false approval")
