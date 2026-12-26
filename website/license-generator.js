"use strict";
(function(root){
 function prepare(template,project,holder,year){
  function name(v){if(typeof v!=="string"||/[\uD800-\uDFFF]/u.test(v))throw new Error("Missing field");v=v.trim();if(!v||/\[year\]|\[rights holder\]|\[project or precisely identified material\]/.test(v)||Array.from(v).length>200||/[\x00-\x1f\x7f-\x9f\u061c\u200e\u200f\u2028\u2029\u202a-\u202e\u2066-\u2069]/.test(v))throw new Error("Invalid name");return v;}
  project=name(project);holder=name(holder);year=String(year).trim();
  if(!/^[0-9]{4}$/.test(year)||Number(year)<1900)throw new Error("Invalid year");
  const values={"[year]":year,"[rights holder]":holder,"[project or precisely identified material]":project};
  const counts=Object.fromEntries(Object.keys(values).map(k=>[k,0]));
  const output=template.replace(/\[year\]|\[rights holder\]|\[project or precisely identified material\]/g,key=>{counts[key]++;return values[key];});
  if(Object.values(counts).some(n=>n!==1)||!template.split("\n").slice(0,3).some(line=>line.includes("1.0")&&line.includes("CONSULTATION DRAFT 1"))||!template.includes("LicenseRef-MITCRL-Standalone-NoAI-1.0-draft-1"))throw new Error("Unexpected license template");
  return output;
 }
 if(typeof module!=="undefined"&&module.exports){module.exports={prepare};return;}
 const form=document.querySelector("#form"),status=document.querySelector("#status"),preview=document.querySelector("#preview"),lang=document.querySelector("#lang");
 let language="en", preparedUrl=null;
 const retry=document.querySelector("#download-retry");
 function clearPrepared(){if(preparedUrl)URL.revokeObjectURL(preparedUrl);preparedUrl=null;retry.hidden=true;retry.removeAttribute("href");retry.removeAttribute("download");preview.hidden=true;preview.textContent="";}
 const translations={en:{licenseLanguage:"License language",title:"A license for work you want to keep out of AI systems.",intro:"MITCRL is a proposed license for ordinary use, copying and distribution that expressly excludes AI activities. One text file; no installation.",draft:"CONSULTATION DRAFT",download:"Download license draft",read:"Read the license",generate:"Prepare license",languages:"Languages",faq:"FAQ",formTitle:"Prepare your license",project:"Project or covered work",holder:"Copyright holder",year:"Copyright year",submit:"Download text",retry:"Download the prepared draft",warning:"This consultation proposal is not an operative grant. Review the finalized license before applying it to a project.",ordinary:"Ordinary use",ordinaryDesc:"Proposed permission to use, modify, distribute and sell for non-AI purposes.",noai:"No AI activities",noaiDesc:"The proposed license directly excludes AI training, inference, assistance, datasets, retrieval, evaluation and distillation.",rights:"Respect existing rights",rightsDesc:"Preserve prior grants, third-party notices and mandatory legal exceptions.",resources:"Learn about MITCRL",adoption:"Adoption guide",done:"Prepared one text file for review. No rights granted.",invalid:"Check the project, holder and year."},hr:{licenseLanguage:"Jezik licence",title:"Licenca za djela koja želite zaštititi od korištenja u AI sustavima.",intro:"MITCRL je prijedlog licence za redovnu uporabu, umnožavanje i distribuciju, uz izričitu zabranu aktivnosti umjetne inteligencije. Jedna tekstualna datoteka, bez instalacije.",draft:"NACRT ZA RASPRAVU",download:"Preuzmite nacrt licence",read:"Pročitajte licencu",generate:"Pripremi licencu",languages:"Jezici",faq:"Česta pitanja",formTitle:"Pripremite nacrt licence",project:"Projekt ili obuhvaćeno djelo",holder:"Nositelj autorskih prava",year:"Godina autorskog prava",submit:"Preuzmite tekst",retry:"Preuzmite pripremljeni nacrt",warning:"Ovaj nacrt nije pravno važeća dozvola. Prije primjene provjerite konačni tekst licence.",ordinary:"Redovno korištenje",ordinaryDesc:"Predložena dozvola korištenja, izmjene, distribucije i prodaje za svrhe koje nisu AI.",noai:"Zabrana aktivnosti umjetne inteligencije",noaiDesc:"Predložena licenca izravno isključuje treniranje, zaključivanje, pomoć umjetne inteligencije, pripremu skupova podataka, dohvat, vrednovanje i destilaciju modela.",rights:"Očuvanje postojećih prava",rightsDesc:"Očuvajte prethodne dozvole, obavijesti trećih strana i obvezne zakonske iznimke.",resources:"Više o licenci MITCRL",adoption:"Upute za primjenu",done:"Pripremljena je jedna tekstualna datoteka za pregled. Prava nisu dodijeljena.",invalid:"Provjerite projekt, nositelja i godinu."}};
 function render(){document.documentElement.lang=language;for(const e of document.querySelectorAll("[data-key]"))e.textContent=translations[language][e.dataset.key];lang.textContent=language==="en"?"Hrvatski":"English";}
 lang.addEventListener("click",()=>{language=language==="en"?"hr":"en";render();status.textContent="";});
 form.elements.year.value=String(new Date().getFullYear());
 form.addEventListener("input",()=>{clearPrepared();status.textContent="";});
 window.addEventListener("pagehide",clearPrepared);
 form.addEventListener("submit",e=>{
  e.preventDefault();
  try{
   clearPrepared();
   const selected=form.elements.licenseLanguage.value;
   if(!Object.hasOwn(root.MITCRL_TRANSLATIONS,selected))throw new Error("Unknown language");
   const text=prepare(root.MITCRL_TRANSLATIONS[selected],form.elements.project.value,form.elements.holder.value,form.elements.year.value);
   preview.dir=selected==="ar"?"rtl":"ltr";preview.lang=selected;preview.textContent=text;preview.hidden=false;
   preparedUrl=URL.createObjectURL(new Blob([text],{type:"text/plain;charset=utf-8"}));
   retry.href=preparedUrl;retry.download="MITCRL-LICENSE-DRAFT-"+selected+".txt";retry.hidden=false;retry.click();
   status.textContent=translations[language].done;
  }catch{clearPrepared();status.textContent=translations[language].invalid;}
 });
 render();
 if(Object.keys(root.MITCRL_TRANSLATIONS||{}).length===26&&Object.isFrozen(root.MITCRL_TRANSLATIONS))document.querySelector("#fields").disabled=false;
})(typeof globalThis!=="undefined"?globalThis:this);
