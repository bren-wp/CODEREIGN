"""Build the original MITCRL static reference pages and immutable draft mirrors."""
from pathlib import Path
from html import escape
import hashlib
from xml.etree import ElementTree as ET

ROOT=Path(__file__).resolve().parents[1]
SITE=ROOT/"website"
ORIGIN="https://mitcrl.com"
def digest(data):return hashlib.sha256(data).hexdigest()
def page(file,title,description,body):
    url=ORIGIN+"/"+file
    site=f'''<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{escape(title)} — MITCRL</title><meta name="description" content="{escape(description,quote=True)}"><link rel="icon" href="favicon.svg" type="image/svg+xml"><link rel="stylesheet" href="style.css"><link rel="canonical" href="{url}"><meta property="og:url" content="{url}"><meta property="og:site_name" content="MITCRL"></head>
<body><a class="skip" href="#main">Skip to content</a><header><a class="brand" href="index.html">MIT<span>CRL</span></a><nav aria-label="Primary"><a href="license.html">License</a><a href="guide.html">Guide</a><a href="index.html#policy">Generator</a><a href="faq.html">FAQ</a><a href="languages/index.html">Languages</a></nav></header><main id="main" class="reference-body"><section class="hero"><h1>{escape(title)}</h1><p class="lead">{escape(description)}</p>{body}</section></main><footer><a href="{ORIGIN}">mitcrl.com</a><a href="about.html">About</a><a href="contact.html">Contact</a><a href="privacy.html">Privacy</a><a href="terms.html">Terms</a><a href="https://github.com/bren-wp/CODEREIGN">GitHub</a></footer></body></html>
'''
    (SITE/file).write_text(site,encoding="utf-8")
def section(title,text):return "<h2>"+escape(title)+"</h2><p>"+escape(text)+"</p>"

license_bytes=(ROOT/"LICENSE-MITCRL").read_bytes()
archive=SITE/"versions";archive.mkdir(exist_ok=True)
versions=[]
for folder in sorted((ROOT/"versions").glob("MITCRL-1.0-draft-*")):
    data=(folder/"LICENSE").read_bytes()
    target=archive/(folder.name+".txt");target.write_bytes(data)
    versions.append((folder.name,target.name,digest(data)))
rows="".join(f'<tr><td>{escape(name)}</td><td><a href="versions/{filename}" download>Download</a></td><td><code>{sha}</code></td></tr>' for name,filename,sha in reversed(versions))
page("license.html","The MITCRL license text","Read the exact English consultation draft and its immutable version history.",
     '<p class="warning">Both consultation proposals are non-operative. The existing software tooling license remains MIT. No registered trademark or legal approval is asserted.</p><div class="actions"><a class="button" href="mitcrl-noai-standalone-draft.txt" download>Download standalone draft</a><a href="index.html#policy">Prepare one license file</a><a href="languages/index.html">Choose language</a></div><p>Archived draft 4 identifier: <code>LicenseRef-MITCRL-1.0-draft-4</code><br>SHA-256: <code>'+digest(license_bytes)+'</code></p><pre id="canonical-license">'+escape(license_bytes.decode("utf-8"))+'</pre><h2>Version archive</h2><table><thead><tr><th>Version</th><th>Text</th><th>SHA-256</th></tr></thead><tbody>'+rows+'</tbody></table><p>Earlier material remains available via the repository history; no archived bytes have been rewritten.</p>')
clauses=[
("1 · Scope and definitions","Identify the exact material owned or controlled by the rights holder. External components and independent works retain their own rights. Covered AI activity includes direct and indirect collection, processing and model use."),
("2 · Ordinary use","The proposed grant is designed to allow ordinary use, commercial development, copying, modifying and distribution subject to the license conditions. AI activities require their own express permission."),
("3 · Notices","Preserve applicable copyright and license notices and the exact version. Recipients cannot grant rights beyond those received. Independent works need not be relicensed."),
("4 · AI configuration","Seven explicit purpose fields describe AI inference, training, fine-tuning, datasets, retrieval, evaluation and distillation. NoAI restricts every purpose. Configurable lets each purpose be chosen separately. Local or remote AI and associated input, retention and transfer follow the ultimate purpose."),
("5 · Reservation and consent","Restricted and unspecified purposes do not establish permission. A consent-required purpose needs a specific authorization. A routine signed consent record does not override an express prohibition."),
("6 · Exceptions and existing rights","Mandatory statutory exceptions and previous valid grants remain unaffected. Hosting and dependency terms must be reviewed before adoption."),
("7 · Breach and cure","The proposal contemplates a reasonable remedy process. Its final timing, termination and reinstatement rules require legal review; no automated finding establishes infringement."),
("8 · Warranties and other rights","No trademark or patent grant is implied. Final warranty, liability and jurisdiction terms require review."),
("9 · Versioning","Original draft bytes remain immutable; summaries are explanatory only. A hash binds bytes, not ownership or legal authority.")
]
page("guide.html","Guide to MITCRL","A plain-language guide to the standalone proposal, not a substitute for the text.",
     '<h2>Standalone NoAI: one file</h2><p>Identify the work and rights holder, review the ordinary-use grant, express prohibition of AI uses, notices, exceptions, breach, disclaimers and versioning. The proposed terms require no separate policy or program. <a href="languages/index.html">Read available language texts</a>.</p><h2>Archive: earlier configurable draft (nine clauses)</h2>'+"".join(section(t,d) for t,d in clauses)+'<p><a href="license.html">Read exact text</a> · <a href="languages/index.html">26 language guides</a></p>')
page("compare.html","MITCRL and standard MIT","Different licensing purposes; neither an automatic compatibility finding nor legal advice.",
     '<p class="warning">MITCRL is a source-available consultation proposal, not an OSI-approved license. The MIT grant in the existing repository remains operative.</p><table><thead><tr><th>Topic</th><th>Standard MIT</th><th>MITCRL draft 4</th></tr></thead><tbody><tr><td>Ordinary use and commerce</td><td>Broad permission with required notices</td><td>Proposes broad ordinary use with version and notice conditions</td></tr><tr><td>AI activity</td><td>No express AI-specific restriction in the standard text</td><td>Seven independent purpose declarations and an express NoAI option</td></tr><tr><td>Policy file</td><td>Not required by standard MIT</td><td>Exact project declaration and SHA-256 scope proposed</td></tr><tr><td>Compatibility</td><td>Assess actual dependencies and notices</td><td>Additional restrictions may conflict with copyleft; use conservative findings</td></tr><tr><td>Current status</td><td>Established standard license</td><td>Non-operative consultation draft</td></tr></tbody></table><p><a href="https://opensource.org/license/mit">Standard MIT text</a> · <a href="license.html">MITCRL draft</a> · <a href="verify.html">Technical verification</a></p>')
page("adoption.html","Prepare your project","A practical review checklist for a future lawfully adopted standalone MITCRL license.",
     '<ol><li>Confirm ownership and preserve prior licenses and third-party notices.</li><li>Review the <a href="mitcrl-noai-standalone-draft.txt">standalone NoAI proposal</a> and obtain legal approval of finalized terms.</li><li>Enter the rights holder, year and covered work in the <a href="index.html#policy">text generator</a>.</li><li>After approval, put the finalized plain-text LICENSE at the project root and include it in distributions.</li><li>Respect prior grants and mandatory legal exceptions. No extra software or policy document is required by the proposed standalone terms.</li></ol><p>The present draft grants no rights and must not replace an existing license.</p>')

page("faq.html","Questions and answers","Clarifications about project configuration, license scope, and AI restrictions.",
     "".join('<details><summary>'+escape(q)+'</summary><p>'+escape(a)+'</p></details>' for q,a in [
     ("Can I use MITCRL today?","The current text is a consultation draft. Prepare review files, but do not present them as an approved operative license."),
     ("Can I prohibit all AI use?","The standalone NoAI proposal expressly excludes all seven AI purposes, including assistance and inference, directly in the text. A finalized grant requires lawful adoption."),
     ("Can I allow inference but prohibit training?","Not under the standalone NoAI proposal. The earlier configurable draft is retained for historical review only."),
     ("Can a signed consent override a prohibition?","No. The standalone proposal requires separate express authorization beyond its restricted grant. Ordinary signed consent does not automatically override an express prohibition."),
     ("Does a policy prevent scraping?","No. A declaration and license communicate intended rights; they are not a technical firewall."),
     ("Is the custom identifier an official SPDX listing?","No. LicenseRef-MITCRL-1.0-draft-4 is a project-specific custom reference, not a listed SPDX license."),
     ("Can I change an existing repository's license?","Only where you have authority and after reviewing previous grants, contributor rights and dependencies. Earlier valid grants are not retroactively withdrawn."),
     ("Who publishes the project?","Brendigo LTD is the owner-selected publisher designation; the legal entity status remains pending verification. The official selected domain is mitcrl.com."),
     ("Is this a registered trademark?","No registered trademark is claimed. The owner reports no other identical registered mark; independent prior-rights review remains pending.")]))
page("verify.html","Check your license","Read the exact version, preserve prior rights and confirm the authorized rights holder.",
     '<p>A finalized standalone license is a plain-text legal document, not a software application. Review the <a href="mitcrl-noai-standalone-draft.txt">original standalone consultation text</a>, confirm its version, identity and scope, and compare the release checksum if needed. No separate program or declaration is necessary to read it.</p><p>No technical check establishes legal authority or compliance. This proposal is not operative.</p>')

page("projects.html","Project adoption evidence","A transparent register of verified adoption evidence, not popularity counters.",
     '<p class="warning">No third-party adoption is claimed or invented. The current CODEREIGN repository contains a draft NoAI declaration and preserves its operative MIT tooling license. This is not a verified final MITCRL adoption.</p><table><thead><tr><th>Project</th><th>Status</th><th>Evidence</th></tr></thead><tbody><tr><td>CODEREIGN / MITCRL</td><td>Draft declaration only</td><td><a href="mitcrl-noai-standalone-draft.txt">Exact policy</a> · <a href="https://github.com/bren-wp/CODEREIGN">Repository</a></td></tr></tbody></table><p>Future listings require a direct versioned license file, project authority, exact commit and date, plus review. A proposal or unmerged PR is not adoption.</p>')
page("about.html","About MITCRL","A creator-rights licensing project with local, evidence-based technical tooling.",
     '<p>MITCRL is the public license and website identity. CODEREIGN is its optional native tooling repository. The owner-selected publisher designation is Brendigo LTD; public contact details are sourced from <a href="https://brendigo.com">brendigo.com</a>. Legal entity status and final license approval remain pending.</p><p>Official selected domain: <a href="https://mitcrl.com">mitcrl.com</a>. The project is independent, and does not claim certification or registered trademark protection.</p>')
page("privacy.html","Privacy","What the local website source does and does not process.",
     '<p>The standalone license text generator process input in the browser. The static source does not send the form to an application backend, run analytics or require an account. Downloads are generated locally. External links lead to separate services with their own policies. Hosting infrastructure may process connection and request logs; its actual configuration must be reviewed before publishing a final privacy policy.</p><p>Contact <a href="mailto:info@brendigo.com">info@brendigo.com</a> with privacy questions. This development notice does not claim verified hosting compliance.</p>')
page("terms.html","Website terms and status","Review the project materials without mistaking a consultation draft for an operative grant.",
     '<p>This website source provides information and development tools. Review the exact version, preserve prior rights and obtain proper authorization before applying a license. The project does not guarantee legal enforceability, compatibility, third-party compliance or technical blocking. No additional permission is granted by a download, signature verification, sitemap or generated review notice.</p><p>Existing rights and mandatory legal protections remain unaffected. <a href="license.html">Read the proposed license text</a>.</p>')
page("contact.html","Contact","Contact the project using the publisher’s published address.",
     '<p>Email: <a href="mailto:info@brendigo.com">info@brendigo.com</a>.</p><p>Publisher website: <a href="https://brendigo.com">brendigo.com</a>. Development issues: <a href="https://github.com/bren-wp/CODEREIGN/issues">GitHub Issues</a>. Do not post private keys, confidential source code or personal legal documents publicly.</p>')
# Present the standalone proposal first; retain the exact earlier version in the reader.
reader=SITE/"license.html"
content=reader.read_text(encoding="utf-8")
i=content.index('<pre id="canonical-license">')
content=content[:i]+'<h2>Standalone NoAI proposal</h2><p>One plain-text license draft; no additional documents are required by the proposed terms.</p><p><a class="button" href="mitcrl-noai-standalone-draft.txt" download>Download standalone draft</a></p><pre id="standalone-license">'+escape((SITE/"mitcrl-noai-standalone-draft.txt").read_text(encoding="utf-8"))+'</pre><h2 id="archive">Earlier configurable consultation draft</h2>'+content[i:]
reader.write_text(content,encoding="utf-8")
ns="http://www.sitemaps.org/schemas/sitemap/0.9";ET.register_namespace("",ns);u=ET.Element("{"+ns+"}urlset")
for p in sorted(SITE.rglob("*.html")):
    rel=p.relative_to(SITE).as_posix()
    ET.SubElement(ET.SubElement(u,"{"+ns+"}url"),"{"+ns+"}loc").text=ORIGIN+("/" if rel=="index.html" else "/"+rel)
ET.indent(u);(SITE/"sitemap.xml").write_bytes(ET.tostring(u,encoding="utf-8",xml_declaration=True)+b"\n")
