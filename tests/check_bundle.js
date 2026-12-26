"use strict";
const assert=require("node:assert/strict"),fs=require("node:fs"),crypto=require("node:crypto");
const review=require("../internal/legacy-web/review.js"),bundle=require("../internal/legacy-web/bundle.js");
require("../internal/legacy-web/license-data.js");
(async()=>{
 const draft=globalThis.MITCRL_DRAFT;
 assert.deepEqual(Buffer.from(draft),fs.readFileSync("LICENSE-MITCRL"));
 const data={project:"Projekt čćž",rightsHolder:"Owner",year:"2026",...Object.fromEntries(review.purposes.map((k,i)=>[k,i<4?"allowed":"restricted"]))};
 const subtle=crypto.webcrypto.subtle;
 const a=await bundle.create(review,data,draft,subtle),b=await bundle.create(review,data,draft,subtle);
 assert.deepEqual(a.bytes,b.bytes);
 await assert.rejects(bundle.create(review,data,draft+"x",subtle));
 await assert.rejects(bundle.create(review,data,draft,null));
 await assert.rejects(bundle.create(review,{...data,year:"bad"},draft,subtle));
 fs.writeFileSync(process.argv[2],a.bytes,{flag:"wx"});
})().catch(err=>{console.error(err);process.exitCode=1;});
