"use strict";
(() => {
  const panel=$("audioOptions"), choices=$("micChoice"), message=$("micMessage");
  const controls=[choices,$("micSave"),$("micRefresh"),$("micProbe"),$("micCues")];
  let probe, version=0;
  const lock=busy=>controls.forEach(c=>c.disabled=busy);
  async function loadOptions(){
    const token=++version;
    lock(true);
    message.textContent="در حال خواندن دستگاه‌ها…";
    try {
      const r=await dictationPost("audio",{Read:true});
      if(!r.ok)throw Error();
      const {Options,Devices}=await r.json();
      if(token!==version)return;
      choices.replaceChildren(new Option("پیش‌فرض ویندوز",""),...Devices.map(d=>new Option(d.Name,d.ID)));
      const missing=Options.Device && !Devices.some(d=>d.ID===Options.Device);
      if(missing)choices.add(new Option("میکروفون ذخیره‌شده در دسترس نیست",Options.Device));
      choices.value=Options.Device;
      $("micCues").checked=Options.Cues;
      message.textContent=missing?"میکروفون دیگری انتخاب کنید.":"در آزمایش فقط شدت صدا نمایش داده می‌شود.";
      lock(false);
    }catch{
      if(token!==version)return;
      message.textContent="فهرست دستگاه‌ها دریافت نشد.";
      $("micRefresh").disabled=false;
    }
  }
  $("audioOpen").onclick=()=>{panel.showModal();loadOptions();};
  $("micRefresh").onclick=loadOptions;
  $("micDismiss").onclick=()=>panel.close();
  panel.addEventListener("close",()=>{version++;probe?.abort();$("micMeter").value=0;});
  $("micSave").onclick=async()=>{
    const token=++version;
    lock(true);
    try {
      const r=await dictationPost("audio",{Device:choices.value,Cues:$("micCues").checked});
      if(!r.ok)throw Error();
      if(token===version){panel.close();say("تنظیمات صدا از ضبط بعدی اعمال می‌شود.");}
    }catch{if(token===version)message.textContent="ذخیره نشد. اتصال میکروفون را بررسی کنید.";}
    finally{if(token===version)lock(false);}
  };
  $("micProbe").onclick=async()=>{
    if(job){message.textContent="ابتدا ضبط یا تبدیل جاری را تمام کنید.";return;}
    const token=++version;
    const controller=probe=new AbortController();
    lock(true);
    message.textContent="صحبت کنید…";
    try {
      const r=await fetch("listen?probe=1",{method:"POST",headers:{"X-Transcript":"record","X-Mic-ID":choices.value},signal:controller.signal});
      if(!r.ok)throw Error();
      const reader=r.body.getReader();
      let peak=0,tail=new Uint8Array();
      for(;;){
        const {value,done}=await reader.read();
        if(done||token!==version)break;
        const data=new Uint8Array(tail.length+value.length);
        data.set(tail);data.set(value,tail.length);
        const size=data.length-data.length%4;
        tail=data.slice(size);
        let level=0;
        for(const v of new Float32Array(data.buffer,0,size/4))level=Math.max(level,Math.abs(v));
        peak=Math.max(peak,level);
        $("micMeter").value=Math.sqrt(level);
      }
      if(token===version)message.textContent=peak>0.005?"صدا دریافت شد.":"صدا خیلی ضعیف بود. ورودی را بررسی کنید.";
    }catch{if(token===version)message.textContent="به میکروفون دسترسی ندارم. اتصال و مجوز ویندوز را بررسی کنید.";}
    finally{controller.abort();if(token===version){lock(false);$("micMeter").value=0;}}
  };
})();
