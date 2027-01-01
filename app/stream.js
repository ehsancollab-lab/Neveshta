"use strict";

// Only immutable ASR commits enter this queue. Keep at most one waiting
// snapshot while Windows types. Never retry an uncertain SendInput result.
function createDictationStream(session, post) {
  let latest="", running=null, error=null, cancelled=null, closed=false;
  const normalize=text=>text.trim().replace(/\s+/gu," ");
  function cancel(){
    closed=true;
    return cancelled ??= post("cancel",{session});
  }
  async function send(text,more){
    try {
      const response=await post("insert",{session,text,more});
      if(!response.ok)error=response;
      return response;
    } catch {
      return error=new Response("uncertain",{status:503});
    }
  }
  async function drain(){
    let sent;
    do {
      sent=latest;
      await send(sent,true);
    } while(!closed && !error && sent!==latest);
    running=null;
  }
  return {
    push(text){
      const full=normalize(text);
      if(!full || full===latest || closed || error)return;
      latest=full;
      if(!running)running=drain();
    },
    cancel,
    async finish(text){
      closed=true;
      await running;
      if(cancelled)return cancelled;
      if(!error)await send(normalize(text),false);
      if(error){
        if(error.headers.get("X-Recovery")==="available"){
          // Only a confirmed zero-input failure can offer the complete transcript.
          const reply=await post("cancel",{session,recoveryText:normalize(text)});
          if(reply.ok && reply.headers.get("X-Recovery")==="ready"){
            return new Response(await error.text(),{status:409,headers:{"X-Recovery":"ready"}});
          }
        }else await cancel().catch(()=>{});
        return error;
      }
      return new Response(null,{status:204});
    }
  };
}
if(typeof module!=="undefined")module.exports=createDictationStream;
