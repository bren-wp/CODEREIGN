"use strict";
const assert=require("node:assert/strict"),fs=require("node:fs"),generator=require("../website/license-generator.js");
require("../website/standalone-data.js");
for(let i=1;i<=5;i++)require("../website/standalone-data-"+i+".js");
assert.equal(Object.keys(globalThis.MITCRL_TRANSLATIONS).length,26);
assert.ok(Object.isFrozen(globalThis.MITCRL_TRANSLATIONS));
const template=globalThis.MITCRL_STANDALONE;
assert.deepEqual(Buffer.from(template),fs.readFileSync("website/mitcrl-noai-standalone-draft.txt"));
const result=generator.prepare(template,"Projekt čćž","Example $& Owner",2026);
assert.equal(result,template.replace("[year]","2026").replace("[rights holder]",()=> "Example $& Owner").replace("[project or precisely identified material]","Projekt čćž"));
assert.ok(result.includes("non-operative consultation proposal"));
assert.throws(()=>generator.prepare(template,"bad\nname","Owner",2026));
assert.throws(()=>generator.prepare(template,"Project","","2026"));
assert.throws(()=>generator.prepare(template,"Project","Owner","bad"));
assert.throws(()=>generator.prepare("wrong","Project","Owner",2026));
for(const [code,text] of Object.entries(globalThis.MITCRL_TRANSLATIONS)){
 const path=code==="en"?"website/mitcrl-noai-standalone-draft.txt":"website/standalone/"+code+".txt";
 assert.deepEqual(Buffer.from(text),fs.readFileSync(path));
 assert.equal(generator.prepare(text,"Projekt","Owner",2026),text.replace("[year]","2026").replace("[rights holder]","Owner").replace("[project or precisely identified material]","Projekt"));
}
assert.throws(()=>generator.prepare(template,"bad\u202ename","Owner",2026));
assert.throws(()=>generator.prepare(template,"bad\u200fname","Owner",2026));
assert.throws(()=>generator.prepare(template,"[year]","Owner",2026));
console.log("PASS direct one-file generator, exact terms, safe substitutions and invalid input rejection");
for(const invalid of ["x".repeat(201),"x\u0000y","x\u2028y","x\ud800y","[rights holder]","x\u2066y"]){
 assert.throws(()=>generator.prepare(template,invalid,"Holder",2026));
 assert.throws(()=>generator.prepare(template,"Work",invalid,2026));
}
const literal="<script>alert(1)</script>";
assert.ok(generator.prepare(template,literal,"Holder",2026).includes(literal));
assert.equal(generator.prepare(template,"देवनागरी","صاحب الحقوق",2026).includes("صاحب الحقوق"),true);
