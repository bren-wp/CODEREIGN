"use strict";
// Small, dependency-free ZIP writer. Fixed filenames, UTF-8 bytes, no compression.
(function(root){
 const enc=new TextEncoder();
 function crc32(bytes){let crc=0xffffffff;for(const b of bytes){crc^=b;for(let i=0;i<8;i++)crc=(crc>>>1)^((crc&1)?0xedb88320:0);}return (crc^0xffffffff)>>>0;}
 function zip(files){
  const local=[],central=[];let offset=0,centralSize=0;
  for(const [name,bytes] of files){
   if(!/^[A-Za-z0-9._-]+$/.test(name)||!(bytes instanceof Uint8Array)||bytes.length>1000000||files.length>16)throw new Error("Invalid archive entry");
   const n=enc.encode(name),c=crc32(bytes),h=new Uint8Array(30+n.length),v=new DataView(h.buffer);
   v.setUint32(0,0x04034b50,true);v.setUint16(4,20,true);v.setUint16(12,33,true);v.setUint32(14,c,true);v.setUint32(18,bytes.length,true);v.setUint32(22,bytes.length,true);v.setUint16(26,n.length,true);h.set(n,30);
   const d=new Uint8Array(46+n.length),w=new DataView(d.buffer);w.setUint32(0,0x02014b50,true);w.setUint16(4,20,true);w.setUint16(6,20,true);w.setUint16(14,33,true);w.setUint32(16,c,true);w.setUint32(20,bytes.length,true);w.setUint32(24,bytes.length,true);w.setUint16(28,n.length,true);w.setUint32(42,offset,true);d.set(n,46);
   local.push(h,bytes);central.push(d);offset+=h.length+bytes.length;centralSize+=d.length;
  }
  const end=new Uint8Array(22),e=new DataView(end.buffer);e.setUint32(0,0x06054b50,true);e.setUint16(8,files.length,true);e.setUint16(10,files.length,true);e.setUint32(12,centralSize,true);e.setUint32(16,offset,true);
  const bytes=new Uint8Array(offset+centralSize+22);let cursor=0;for(const part of [...local,...central,end]){bytes.set(part,cursor);cursor+=part.length;}return bytes;
 }
 async function create(review,data,draft,subtle){
  if(!subtle||typeof draft!=="string")throw new Error("Local SHA-256 required");
  const raw=enc.encode(draft),digest=Array.from(new Uint8Array(await subtle.digest("SHA-256",raw)),n=>n.toString(16).padStart(2,"0")).join("");
  if(digest!==review.licenseDigest)throw new Error("Canonical draft mismatch");
  const result=await review.notice(data,subtle);
  return {json:result.json,bytes:zip([["LICENSE-MITCRL-DRAFT.txt",raw],["MITCRL-POLICY.json",enc.encode(result.json)],["MITCRL-RIGHTS-NOTICE.txt",enc.encode(result.text)],["README.txt",enc.encode("MITCRL consultation review package\nPlatform-independent files; no software installation is needed.\nThese files are draft materials, not an operative grant. Preserve existing LICENSE files and upstream notices.\nReview the English draft, verify your rights and obtain approval before lawful adoption.\nOfficial project domain: https://mitcrl.com\n")]])};
 }
 const api={create};if(typeof module!=="undefined"&&module.exports)module.exports=api;else root.MITCRLBundle=api;
})(typeof globalThis!=="undefined"?globalThis:this);
