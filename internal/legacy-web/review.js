"use strict";
// Local draft preparation only. Never rewrite the canonical license bytes.
(function(root){
 const purposes=["personal","commercial","modify","redistribute","aiInference","aiTraining","fineTuning","datasets","aiRetrieval","aiEvaluation","aiDistillation"];
 const states=new Set(["allowed","restricted","consent-required","unspecified"]);
 const licenseId="LicenseRef-MITCRL-1.0-draft-4";
 const licenseDigest="d6d5f027145ea5b35e0f88965f3bb64b10341ab1d7b4ae3ea734da6d3fedd8f0";
 function name(value){
  if(typeof value!=="string")throw new Error("Missing required field");
  const s=value.trim();
  if(!s||Array.from(s).length>200||/[\x00-\x1f\x7f]/.test(s))throw new Error("Invalid project or rights holder");
  return s;
 }
 function policy(data){
  const permissions={};
  for(const key of purposes){
   if(!states.has(data[key]))throw new Error("Invalid purpose state");
   permissions[key]=data[key];
  }
  return {schemaVersion:"0.2.0",status:"draft",project:name(data.project),rightsHolder:name(data.rightsHolder),permissions};
 }
 function serialize(p){return JSON.stringify(p,null,2)+"\n";}
 function profile(p){return purposes.slice(4).every(k=>p.permissions[k]==="restricted")?"LicenseRef-MITCRL-NoAI-1.0-draft-4":"LicenseRef-MITCRL-Configurable-1.0-draft-4";}
 async function notice(data,subtle){
  const p=policy(data),year=String(data.year).trim();
  if(!/^[0-9]{4}$/.test(year)||Number(year)<1900)throw new Error("Invalid year");
  if(!subtle)throw new Error("SHA-256 unavailable");
  const json=serialize(p),digest=await subtle.digest("SHA-256",new TextEncoder().encode(json));
  const hex=Array.from(new Uint8Array(digest),n=>n.toString(16).padStart(2,"0")).join("");
  return {json,text:[
   "MITCRL PROJECT RIGHTS NOTICE — CONSULTATION DRAFT ONLY",
   "This is a non-operative review record. It does not grant, revoke or replace any license.",
   "Project: "+p.project,"Proposed rights holder: "+p.rightsHolder,"Copyright designation for review: "+year+" "+p.rightsHolder,
   "License identifier: "+licenseId,"Canonical draft SHA-256: "+licenseDigest,
   "Draft profile: "+profile(p),"Policy file: MITCRL-POLICY.json","Policy SHA-256: "+hex,
   "Official project domain: https://mitcrl.com",
   "Before lawful adoption: verify ownership, existing licenses, exact scope and mandatory exceptions; obtain review of finalized terms.",
   "Keep the exact policy and unchanged English draft with this notice. Do not copy over an existing LICENSE.",""
  ].join("\n")};
 }
 const api={purposes,licenseId,licenseDigest,policy,serialize,profile,notice};
 if(typeof module!=="undefined"&&module.exports)module.exports=api;else root.MITCRLReview=api;
})(typeof globalThis!=="undefined"?globalThis:this);
