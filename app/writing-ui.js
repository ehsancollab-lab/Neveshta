"use strict";
(() => {
  const P=PersianWriting, panel=$("writingDialog"), compare=$("writingCompare");
  const flags={commands:"wCommands",fillers:"wFillers",repeats:"wRepeats",mixed:"wMixed",light:"wLight",numbers:"wNumbers",auto:"wAuto",developer:"wDeveloper"};
  let saved=P.defaults(), draft, revision=0, editing=-1, review, initial;
  const error=text=>$("wError").textContent=text;
  const attempt=fn=>async()=>{
    error("");
    try{await fn();}catch(e){error(e instanceof SyntaxError?"فایل JSON معتبر نیست.":e.message);}
  };
  function config(){
    const c={...draft,project:$("wProject").value};
    for(const [k,id] of Object.entries(flags))c[k]=$(id).checked;
    return P.validate(c);
  }
  function preview(){
    try{$("wPreview").textContent=P.transform($("wSample").value,config());}
    catch(e){$("wPreview").textContent=e.message;}
  }
  function edit(i=-1){
    editing=i;
    const r=draft.rules[i];
    $("wType").value=r?.type||"word";
    $("wScope").value=r?.scope||"";
    $("wFrom").value=r?.from||"";
    $("wTo").value=r?.to||"";
    $("wClear").hidden=!r;
    $("wAdd").textContent=r?"ثبت تغییر":"افزودن قانون";
    if(r)$("wFrom").focus();
  }
  function render(){
    const list=$("wRules");
    list.replaceChildren();
    draft.rules.forEach((r,i)=>{
      const row=document.createElement("div"),toggle=document.createElement("input"),title=document.createElement("span");
      toggle.type="checkbox";
      toggle.checked=r.enabled;
      toggle.setAttribute("aria-label","فعال‌سازی "+r.from);
      toggle.onchange=()=>{r.enabled=toggle.checked;preview();};
      title.textContent=(r.scope?"["+r.scope+"] ":"")+(r.type==="snippet"?"میانبر ":"")+r.from+" ← "+r.to.slice(0,100);
      row.append(toggle,title);
      for(const [name,fn] of [["ویرایش",()=>edit(i)],["حذف",()=>{draft.rules.splice(i,1);edit();render();}]]){
        const b=document.createElement("button");
        b.textContent=name;b.onclick=fn;row.append(b);
      }
      list.append(row);
    });
    preview();
  }
  window.writingFinal=text=>{
    if(!saved.auto)return text;
    const result=P.transform(text,saved);
    if(!result.trim() || result.length>10000)throw Error();
    return result;
  };
  $("wTech").textContent=P.builtins.map(([a,b])=>a+" ← "+b).join("، ");
  $("writingOpen").onclick=()=>{
    draft=structuredClone(saved);
    for(const [k,id] of Object.entries(flags))$(id).checked=draft[k];
    $("wProject").value=draft.project;
    $("wSample").value="";
    edit();error("");render();panel.showModal();
  };
  for(const id of [...Object.values(flags),"wSample","wProject"])$(id).oninput=preview;
  $("wDismiss").onclick=()=>panel.close();
  $("wClear").onclick=()=>edit();
  $("wAdd").onclick=attempt(()=>{
    const next=config();
    next.rules[editing<0?next.rules.length:editing]={
      type:$("wType").value,scope:$("wScope").value,from:$("wFrom").value,
      to:$("wTo").value,enabled:draft.rules[editing]?.enabled??true
    };
    draft=P.validate(next);edit();render();
  });
  $("wImport").onclick=()=>$("wFile").click();
  $("wFile").onchange=attempt(async()=>{
    const file=$("wFile").files[0];
    if(!file)return;
    $("wFile").value="";
    if(file.size>500000)throw Error("فایل حداکثر ۵۰۰ کیلوبایت باشد.");
    const current=draft,source=await file.text();
    if(panel.open && current===draft){
      draft=P.importRules(source,config(),/\.csv$/i.test(file.name));edit();render();
    }
  });
  for(const format of ["CSV","JSON"]){
    $("w"+format).onclick=attempt(()=>{
      const body=format==="CSV"?"\ufeff"+P.csv(config()):JSON.stringify(config(),null,2);
      const a=document.createElement("a");
      a.download="neveshta-rules."+format.toLowerCase();
      a.href=URL.createObjectURL(new Blob([body],{type:"text/plain;charset=utf-8"}));
      a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000);
    });
  }
  $("wSave").onclick=attempt(async()=>{
    if(editing>=0||$("wFrom").value.trim()||$("wTo").value.trim())throw Error("ابتدا قانون را ثبت یا پاک کنید.");
    const next=config();
    $("wSave").disabled=true;
    try{
      const response=await dictationPost("writing",{Revision:revision,Data:next});
      if(!response.ok)throw Error(response.status===409?"تنظیمات در پنجره دیگری تغییر کرده. برنامه را دوباره باز کنید.":"ذخیره انجام نشد.");
      revision=(await response.json()).Revision;
      saved=next;panel.close();say("تنظیمات نگارش ذخیره شد.");
    }finally{$("wSave").disabled=false;}
  });
  $("writingReview").onclick=()=>{
    if(job||!selected||selected.kind==="folder")return;
    review=selected;initial=out.value;
    $("wRaw").value=review.raw??initial;
    try{$("wEdited").value=P.transform($("wRaw").value,saved);}
    catch(e){say(e.message);return;}
    compare.showModal();
  };
  function apply(text){
    if(job||review!==selected||out.value!==initial)return;
    review.raw??=initial;
    out.value=text;
    out.oninput();compare.close();
  }
  $("wApply").onclick=()=>apply($("wEdited").value);
  $("wRestore").onclick=()=>apply($("wRaw").value);
  $("wBack").onclick=()=>compare.close();
  dictationPost("writing",{Read:true}).then(async response=>{
    if(!response.ok)throw Error();
    const record=await response.json();
    if(record.Data)saved=P.validate(record.Data);
    revision=record.Revision;
    $("writingOpen").disabled=false;
  }).catch(()=>say("خواندن تنظیمات نگارش ناموفق بود. متن خام باقی می‌ماند."));
})();
