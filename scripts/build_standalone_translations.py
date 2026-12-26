"""Build only reviewed-for-structure, explicitly unapproved standalone language files."""
from pathlib import Path
import hashlib,json,re
from html import escape
ROOT=Path(__file__).resolve().parents[1]
SOURCE=ROOT/"licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-1.txt"
TRANSLATIONS=ROOT/"licenses/translations/standalone-1.0-draft-1"
SITE=ROOT/"website"
ID="LicenseRef-MITCRL-Standalone-NoAI-1.0-draft-1"
PLACEHOLDERS=("[year]","[rights holder]","[project or precisely identified material]")
def collect():
    catalog=[dict(zip(("code","name"),line.split("\t"))) for line in (ROOT/"docs/licenses/languages.tsv").read_text(encoding="utf-8").splitlines()]
    assert len({r["code"] for r in catalog})==26
    assert all(re.fullmatch(r"[a-z]{2}(?:-[A-Za-z]{4})?",r["code"]) for r in catalog)
    data={}
    for item in catalog:
        code=item["code"]
        p=SOURCE if code=="en" else TRANSLATIONS/(code+".txt")
        if not p.is_file():continue
        text=p.read_bytes().decode("utf-8")
        assert ID in text and "CONSULTATION DRAFT 1" in text
        assert re.findall(r"^([1-8])\. ",text,re.M)==list("12345678"),code
        assert re.findall(r"^\(([a-g])\) ",text,re.M)==list("abcdefg"),code
        assert all(text.count(x)==1 for x in PLACEHOLDERS),code
        assert "\r" not in text and text.endswith("\n"),code
        data[code]=(item["name"],text)
    assert len(catalog)==26
    assert {p.stem for p in TRANSLATIONS.glob("*.txt")}==set(data)-{"en"}
    return catalog,data
def outputs():
    catalog,data=collect()
    sha=lambda s:hashlib.sha256(s.encode("utf-8")).hexdigest()
    paths={}
    # Keep offline support without one oversized generated source file.
    groups=[list(data)[i:i+5] for i in range(0,len(data),5)]
    for i,group in enumerate(groups):
        filename="standalone-data.js" if i==0 else f"standalone-data-{i}.js"
        obj=json.dumps({k:data[k][1] for k in group},ensure_ascii=False,separators=(",",":"))
        js='"use strict";\n// Generated informational consultation text; not legally approved.\n'
        if i==0:
            js+='globalThis.MITCRL_STANDALONE='+json.dumps(data["en"][1],ensure_ascii=False)+';\nglobalThis.MITCRL_TRANSLATIONS=Object.create(null);\n'
        js+='Object.assign(globalThis.MITCRL_TRANSLATIONS,'+obj+');\n'
        if i==len(groups)-1:js+='Object.freeze(globalThis.MITCRL_TRANSLATIONS);\n'
        paths[SITE/filename]=js.encode()
    rows=["# Standalone NoAI — translation review status","","Reference: "+ID,"","Source SHA-256: "+sha(data["en"][1]),"","All translations are informational, complete by structural check only. Native-language and independent legal review remain pending. The 26-language target includes the English original.","","| Language | Coverage | Exact SHA-256 | Native/legal review |","|---|---|---|---|"]
    links=[]
    for item in catalog:
        code,name=item["code"],item["name"]
        if code in data:
            text=data[code][1]
            rows.append(f"| {name} ({code}) | {'Original' if code=='en' else 'Full informational draft'} | `{sha(text)}` | Pending / pending |")
            dest="../mitcrl-noai-standalone-draft.txt" if code=="en" else f"../standalone/{code}.txt"
            if code!="en":paths[SITE/"standalone"/(code+".txt")]=text.encode()
            links.append(f'<li><a href="{dest}" lang="{code}" download="MITCRL-LICENSE-DRAFT-{code}.txt">{escape(name)} — {"original" if code=="en" else "full draft"}</a></li>')
        else:
            rows.append(f"| {name} ({code}) | Pending | — | Pending / pending |")
            links.append(f'<li><span lang="{code}">{escape(name)}</span> — translation pending</li>')
    paths[ROOT/"docs/licenses/STANDALONE-TRANSLATIONS.md"]=("\n".join(rows)+"\n").encode()
    html='''<!doctype html><html lang="en"><head><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'self'; img-src 'self'; base-uri 'none'; form-action 'none'"><meta name="referrer" content="no-referrer"><meta name="viewport" content="width=device-width,initial-scale=1"><title>MITCRL — License languages</title><link rel="stylesheet" href="../style.css"><link rel="icon" href="../favicon.svg" type="image/svg+xml"><link rel="canonical" href="https://mitcrl.com/languages/index.html"><meta property="og:url" content="https://mitcrl.com/languages/index.html"><meta property="og:site_name" content="MITCRL"></head><body><header><a class="brand" href="../index.html">MIT<span>CRL</span></a><nav><a href="../license.html">License</a><a href="../index.html#policy">Prepare license</a></nav></header><main><section class="hero"><h1>Standalone license languages</h1><p class="warning">Consultation drafts only. English is the reference text. The full translations require independent legal and native-language review.</p><p>'''+str(len(data))+''' of 26 language texts available (including English). Download a single text file, or prepare a personalized draft using the website generator.</p><ul class="language-grid">'''+''.join(links)+'''</ul><p>Earlier versions are preserved in the <a href="https://github.com/bren-wp/CODEREIGN/releases">release history</a>.</p></section></main><footer><a href="../index.html">MITCRL</a><a href="../license.html">License</a></footer></body></html>\n'''
    paths[SITE/"languages/index.html"]=html.encode()
    index=SITE/"index.html"
    options=''.join(f'<option value="{r["code"]}">{escape(r["name"])}</option>' for r in catalog if r["code"] in data)
    text,n=re.subn(r'<select name="licenseLanguage">.*?</select>','<select name="licenseLanguage">'+options+'</select>',index.read_text(encoding="utf-8"),count=1)
    assert n==1
    tags=''.join('<script defer src="'+("standalone-data.js" if i==0 else f"standalone-data-{i}.js")+'"></script>' for i in range(len(groups)))
    text,n=re.subn(r'(?:<script defer src="standalone-data(?:-[0-9]+)?\.js"></script>)+',tags,text,count=1)
    assert n==1, "Missing generated script tags"
    paths[index]=text.encode()
    return paths
if __name__=="__main__":
    for p,b in outputs().items():
        p.parent.mkdir(parents=True,exist_ok=True)
        p.write_bytes(b)
