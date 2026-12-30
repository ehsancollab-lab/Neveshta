// Exercise compiled styles and the actual settings handlers in Windows Chrome.
// Only the native hotkey service is stubbed here.
const fs = require("node:fs");
const path = require("node:path");
const os = require("node:os");
const { pathToFileURL } = require("node:url");
const { spawnSync } = require("node:child_process");
const assert = require("node:assert/strict");
const chrome = [process.env.ProgramFiles, process.env["ProgramFiles(x86)"]]
  .filter(Boolean).map(root => path.join(root, "Google/Chrome/Application/chrome.exe")).find(f => fs.existsSync(f));
assert(chrome, "Chrome required");
const read = file => fs.readFileSync("app/"+file, "utf8");
const html = read("index.html").split("<script")[0].replace(/<link[^>]+>/g, "");
const ui = read("ui.js");
const script = ui.slice(ui.indexOf("let prefs;"), ui.indexOf("async function events()"));
const dir = fs.mkdtempSync(path.join(os.tmpdir(), "neveshta-ui-"));
const file = path.join(dir, "check.html");
const stub = `
const $=id=>document.getElementById(id),say=console.log;
const dictationPost=async(_,v)=>v.Read?Response.json({Enabled:false,Mods:6,Key:32,Delay:20,Overlay:true}):v.Key===65?new Response("conflict",{status:409}):new Response(null,{status:204});
`;
const test = `
setTimeout(async()=>{
 const check=(ok,name)=>{if(!ok){document.body.dataset.failure=name;throw Error(name)}};
 check(dToggle.offsetWidth===36 && dToggle.offsetHeight===21,"switch");
 dToggle.checked=true; await dToggle.onchange();
 check(prefs.Enabled,"enable");
 $("dictationOpen").click();
 $("dCapture").click();
 $("dCapture").dispatchEvent(new KeyboardEvent("keydown",{code:"KeyK",ctrlKey:true,altKey:true,cancelable:true}));
 check($("dMods").value==="3" && $("dKey").value==="75","capture");
 $("dCapture").click();
 $("dCapture").dispatchEvent(new KeyboardEvent("keydown",{key:"Escape",cancelable:true}));
 check(dPanel.open && $("dCapture").getAttribute("aria-pressed")==="false","capture cancel");
 $("dReset").click();
 $("dKey").value="65"; await $("dSave").onclick();
 check(dPanel.open && $("dError").textContent.includes("اشغال") && prefs.Key===32,"conflict");
 $("dKey").value="112"; $("dHold").checked=true; await $("dSave").onclick();
 check(!dPanel.open && prefs.Hold && shortcut(prefs)==="Ctrl + Shift + F1","hold");
 $("dictationOpen").click(); $("dReset").click(); await $("dSave").onclick();
 check(!prefs.Hold && prefs.Key===32,"reset");
 $("speechOpen").focus(); $("speechOpen").click();
 check(document.activeElement===$("speechText"),"initial focus");
 const close=$("speechDialog").querySelector(".modal-close");
 close.focus();
 close.dispatchEvent(new KeyboardEvent("keydown",{key:"Tab",bubbles:true,cancelable:true}));
 check(document.activeElement===$("speechModel"),"tab wrap");
 close.click();
 check(!$("speechDialog").open && document.activeElement===$("speechOpen"),"focus restore");
 $("speechOpen").click();
 $("speechText").value="سلام";
 window.fetch=()=>new Promise(()=>{});
 $("speechGenerate").click(); $("speechClose").click();
 check($("stopSpeech").open,"confirm pending work");
 $("keepSpeech").click();
 check($("speechDialog").open && !$("stopSpeech").open,"continue");
 $("speechReferenceRow").hidden=false; $("customVoice").hidden=false;
 check($("speechConsent").offsetWidth===17,"consent");
 check($("speechModel").offsetHeight===42,"select");
 $("speechClose").click(); $("abortSpeech").click();
 check(!$("speechDialog").open && !$("stopSpeech").open,"confirmed close");
 document.body.dataset.result="pass";
},50);
`;
fs.writeFileSync(file,html+"<style>"+read("style.css")+read("controls.css")+"</style><script>"+read("dialogs.js")+"\n"+read("speech.js")+"\n"+stub+script+test+"</script>");
const run=spawnSync(chrome,["--headless","--disable-gpu","--no-first-run","--user-data-dir="+path.join(dir,"profile"),"--virtual-time-budget=2000","--dump-dom",pathToFileURL(file).href],{encoding:"utf8",timeout:45000});
assert.equal(run.status,0,String(run.error||run.stderr));
assert(run.stdout.includes('data-result="pass"'),run.stdout.match(/data-failure="[^"]+"/)?.[0] || run.stderr);
console.log("PASS compiled controls, conflict, hold, reset and speech form");
