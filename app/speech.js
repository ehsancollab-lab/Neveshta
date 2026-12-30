"use strict";
(() => {
  const el=id=>document.getElementById(id);
  const dialog=el("speechDialog"), audio=el("speechAudio"), status=el("speechStatus");
  let url=null, pending=null, format="wav";
  el("speechModel").onchange=()=>{const studio=el("speechModel").value==="studio";el("speechReferenceRow").hidden=!studio;el("speechSpeedRow").hidden=studio;el("speechVoiceRow").hidden=studio;};
  el("speechOpen").onclick=()=>dialog.showModal();
  const stop=el("stopSpeech");
  dialog.addEventListener("cancel",event=>{
    if(!pending)return;
    event.preventDefault();
    if(!stop.open)stop.showModal();
  });
  el("keepSpeech").onclick=()=>stop.close();
  el("abortSpeech").onclick=()=>{
    stop.close();
    pending?.abort();
    dialog.close();
  };
  el("speechClose").onclick=()=>dialog.querySelector(".modal-close").click();
  dialog.addEventListener("close",()=>{if(!dialog.open){pending?.abort();audio.pause();}});
  el("speechSetup").onclick=async()=>{
    el("speechSetup").disabled=true;
    try {const response=await fetch("voice/setup",{method:"POST",headers:{"X-Transcript":"voice","Content-Type":"application/json"},body:JSON.stringify({model:el("speechModel").value})});if(!response.ok)throw Error(await response.text());status.textContent="پنجره نصب باز شد؛ پس از اتمام، دوباره تلاش کنید.";}
    catch(e){status.textContent=e.message;}finally{el("speechSetup").disabled=false;}
  };
  el("speechGenerate").onclick=async()=>{
    if(pending)return;
    const text=el("speechText").value.trim(),speed=Number(el("speechSpeed").value);
    if(!text||!Number.isFinite(speed)||speed<.7||speed>1.3){status.textContent="متن و سرعت معتبر وارد کنید.";return;}
    pending=new AbortController();el("speechGenerate").disabled=true;status.textContent="در حال تولید صدا…";
    try {
      const model=el("speechModel").value;
      const body={text,model,format:el("speechFormat").value,voice:el("speechVoice").value,speed:model==="studio"?1:speed};
      if(model==="studio"){
        const ref=el("speechReference").files[0];
        if(!ref||ref.size>10000000||!el("speechConsent").checked)throw Error("فایل WAV معتبر و رضایت صاحب صدا ضروری است.");
        const data=await new Promise((resolve,reject)=>{const reader=new FileReader();reader.onload=()=>resolve(reader.result.split(",")[1]);reader.onerror=reject;reader.readAsDataURL(ref);});
        Object.assign(body,{reference:data,consent:true,emotion:Number(el("speechEmotion").value)});
      }
      const r=await fetch("voice",{method:"POST",headers:{"X-Transcript":"voice","Content-Type":"application/json"},body:JSON.stringify(body),signal:pending.signal});
      if(!r.ok)throw Error(await r.text());
      if(pending.signal.aborted)return; if(url)URL.revokeObjectURL(url);format=body.format;url=URL.createObjectURL(await r.blob());audio.src=url;audio.hidden=false;el("speechDownload").disabled=false;status.textContent="آماده";
    }catch(e){status.textContent=e.name==="AbortError"?"تولید لغو شد.":String(e.message);}
    finally{if(stop.open)stop.close();pending=null;el("speechGenerate").disabled=false;}
  };
  el("speechDownload").onclick=()=>{if(!url)return;const a=document.createElement("a");a.href=url;a.download="speech."+format;a.click();};
})();
