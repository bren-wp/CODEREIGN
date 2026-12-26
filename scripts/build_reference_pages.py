"""Generate the public license reader, concise reference pages and sitemap."""
from pathlib import Path
from html import escape
from xml.etree import ElementTree as ET
ROOT=Path(__file__).resolve().parents[1]
SITE=ROOT/"website"
ORIGIN="https://mitcrl.com"
CSP="default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'none'; base-uri 'none'; form-action 'none'; object-src 'none'"
def page(file,title,description,body):
    url=ORIGIN+"/"+file
    return f'''<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="{CSP}"><meta name="referrer" content="no-referrer"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{escape(title)} — MITCRL</title><meta name="description" content="{escape(description,quote=True)}"><link rel="icon" href="favicon.svg" type="image/svg+xml"><link rel="stylesheet" href="style.css"><link rel="canonical" href="{url}"><meta property="og:url" content="{url}"><meta property="og:site_name" content="MITCRL"></head>
<body><a class="skip" href="#main">Skip to content</a><header><a class="brand" href="index.html">MIT<span>CRL</span></a><nav aria-label="Primary"><a href="license.html">License</a><a href="adoption.html">Adoption</a><a href="index.html#policy">Prepare license</a><a href="languages/index.html">Languages</a><a href="faq.html">FAQ</a></nav></header><main id="main" class="reference-body"><section class="hero"><h1>{escape(title)}</h1><p class="lead">{escape(description)}</p>{body}</section></main><footer><a href="index.html">MITCRL</a><a href="privacy.html">Privacy</a><a href="terms.html">Terms</a><a href="contact.html">Contact</a><a href="https://github.com/bren-wp/CODEREIGN">GitHub</a></footer></body></html>
'''
def outputs():
    p=ROOT/"licenses/drafts/MITCRL-NoAI-STANDALONE-1.0-draft-1.txt"
    data=p.read_bytes()
    pages={
      "license.html":("The MITCRL license","The English reference text, available as a single plain-text file.",'<p class="warning">Consultation draft only. It grants no rights.</p><p><a class="button" href="mitcrl-noai-standalone-draft.txt" download>Download the draft</a> · <a href="languages/index.html">Translations</a></p><pre id="standalone-license">'+escape(data.decode("utf-8"))+'</pre><p><a href="https://github.com/bren-wp/CODEREIGN/releases">Earlier versions and release history</a></p>'),
      "adoption.html":("How to use MITCRL","A single LICENSE file is intended to state both the ordinary permissions and the AI restrictions.",'<ol><li>Confirm the copyright holder and the exact work covered. Check existing grants, contributors and third-party material.</li><li>After independent legal approval of the final license, choose the approved original text. Fill in the year, holder and work.</li><li>Place the complete approved text in the root LICENSE file and include the required notices in distributions.</li><li>For public online material, publish appropriate machine-readable reservations where required by applicable law. A LICENSE file alone may not suffice for text and data mining reservations. Access controls can limit unauthorized access but cannot guarantee compliance.</li></ol><p>The draft is not ready for adoption. See <a href="faq.html">frequently asked questions</a>.</p>'),
      "faq.html":("Frequently asked questions","What the proposed MITCRL NoAI license does and does not do.",'<details><summary>Does it prohibit AI training and assistance?</summary><p>The proposed text expressly excludes training, fine-tuning, inference, AI assistance, datasets, embeddings, retrieval, evaluation, distillation and collection or transfer for those purposes, subject to mandatory law and separate authorized permission.</p></details><details><summary>Will every AI system obey it?</summary><p>No license controls every external system. A valid license states the terms under which copyright permissions are granted. A service may fail to read or honor restrictions; technical access controls and lawful remedies are separate.</p></details><details><summary>Do I need extra files?</summary><p>The proposed standalone terms require one license text, not an application or policy file. The proposed permission requires one license text, but for publicly accessible online material the law may require a separate machine-readable reservation of text and data mining rights. This does not guarantee compliance.</p></details><details><summary>Can I adopt this version?</summary><p>No. It is a consultation draft. Final legal approval and express adoption by the authorized rights holder are still required. Translations are informational.</p></details><details><summary>Is MITCRL an open-source or registered trademark certification?</summary><p>No such certification or registration is claimed. Existing MIT grants remain unaffected.</p></details>'),
      "privacy.html":("Privacy","The license generator works inside your browser.",'<p>The public source does not send entered names or years to a server, set tracking cookies or load third-party scripts. Files are created locally. The actual hosting provider may record requests and must be reviewed before publication.</p>'),
      "terms.html":("Website terms","The site publishes drafts for review, not operative licenses.",'<p>Downloads are not legal approval or a grant of rights. Review the exact version and obtain authorization before adoption. No guarantee of third-party compliance, compatibility, enforcement or legal validity is made. Mandatory rights and earlier grants remain unaffected.</p>'),
      "contact.html":("Contact","MITCRL project and publisher information.",'<p>Publisher designation: Brendigo LTD (provided by the owner; legal entity status unverified).</p><p><a href="https://brendigo.com">brendigo.com</a> · <a href="mailto:info@brendigo.com">info@brendigo.com</a></p><p>Do not post confidential documents or security details in public issues.</p>'),
    }
    out={SITE/name:page(name,*args).encode() for name,args in pages.items()}
    out[SITE/"mitcrl-noai-standalone-draft.txt"]=data
    ns="http://www.sitemaps.org/schemas/sitemap/0.9"
    ET.register_namespace("",ns); u=ET.Element("{"+ns+"}urlset")
    for rel in sorted(["index.html","languages/index.html",*pages]):
        ET.SubElement(ET.SubElement(u,"{"+ns+"}url"),"{"+ns+"}loc").text=ORIGIN+("/" if rel=="index.html" else "/"+rel)
    ET.indent(u);out[SITE/"sitemap.xml"]=ET.tostring(u,encoding="utf-8",xml_declaration=True)+b"\n"
    return out
if __name__=="__main__":
    for p,b in outputs().items():p.write_bytes(b)
