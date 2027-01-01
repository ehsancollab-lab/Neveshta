"use strict";
const PersianWriting = (() => {
  const builtins = [
    ["گیت هاب","GitHub"],["پی آر","PR"],["ام سی پی","MCP"],["ری اکت","React"],
    ["تیلویند","Tailwind CSS"],["تیل ویند","Tailwind CSS"],["شاد سی ان","shadcn/ui"],
    ["تایپ اسکریپت","TypeScript"],["نکست جی اس","Next.js"],["وی اس کد","VS Code"],
    ["کدکس","Codex"],["کلاد کد","Claude Code"],["چت جی پی تی","ChatGPT"],["ای پی آی","API"]
  ];
  const defaults = () => ({auto:false,commands:false,fillers:false,repeats:false,mixed:false,light:false,developer:false,numbers:false,project:"",rules:[]});
  const letters = s=>s.replace(/[يى]/g,"ی").replace(/ك/g,"ک");
  const key = s=>letters(s).trim().replace(/[ \t\u200c]+/g," ").toLowerCase();
  const fail = s=>{throw Error(s)};
  function validate(v) {
    if(!v || !Array.isArray(v.rules) || v.rules.length>500)fail("حداکثر ۵۰۰ قانون مجاز است.");
    const c=defaults(),seen=new Set();
    for(const k of ["light","developer","numbers","auto","commands","fillers","repeats","mixed"]) c[k]=v[k]===true;
    if(typeof v.project!=="string" || v.project.length>60)fail("نام پروژه معتبر نیست.");
    c.project=v.project.trim();
    for(const r of v.rules){
      if(!r || !["word","snippet"].includes(r.type) ||
         typeof r.from!=="string" || typeof r.to!=="string" || typeof r.scope!=="string" ||
         !r.from.trim() || !r.to.trim() || r.from.length>96 || r.scope.length>60 ||
         /[\r\n]/.test(r.from) || /[\x00-\x08\x0b-\x1f\x7f]/.test(r.to) ||
         r.to.length>(r.type==="snippet"?4000:200))fail("عبارت، جایگزین یا محدوده نامعتبر است.");
      const id=JSON.stringify([r.type,key(r.scope),key(r.from)]);
      if(seen.has(id))fail("قانون تکراری در یک محدوده مجاز نیست.");
      seen.add(id);
      c.rules.push({type:r.type,scope:r.scope.trim(),from:r.from.trim(),to:r.to.trim(),enabled:r.enabled!==false});
    }
    if(new TextEncoder().encode(JSON.stringify(c)).length>480000)fail("حجم قوانین بیش از حد مجاز است.");
    return c;
  }
  const digits=s=>s.replace(/[0-9٠-٩]/g,d=>"۰۱۲۳۴۵۶۷۸۹"[d.charCodeAt(0)%16]);
  const months="فروردین|اردیبهشت|خرداد|تیر|مرداد|شهریور|مهر|آبان|آذر|دی|بهمن|اسفند";
  const spoken="صفر یک دو سه چهار پنج شش هفت هشت نه ده یازده دوازده سیزده چهارده پانزده شانزده هفده هجده نوزده بیست سی چهل پنجاه شصت هفتاد هشتاد نود".split(" ");
  function number(s){
    const [a,b]=s.split(" و "),i=spoken.indexOf(a),j=spoken.indexOf(b);
    if(i<0 || (b && (i<20 || j<1 || j>9)))return null;
    return (i<=20?i:20+(i-20)*10)+(b?j:0);
  }
  const amount="("+spoken.join("|")+")(?: و ("+spoken.slice(1,10).join("|")+"))?";
  const value=(a,b)=>number(b?a+" و "+b:a);
  const boundary="(?<![\\p{L}\\p{N}_‌])",end="(?![\\p{L}\\p{N}_‌])";
  function numbers(s){
    s=s.replace(new RegExp(boundary+"ساعت "+amount+"( و نیم)?"+end,"gu"),(all,a,b,half)=>{
      const n=value(a,b);
      return n==null||n>23?all:"ساعت "+n+(half?":30":"");
    });
    s=s.replace(new RegExp(boundary+amount+" (درصد|"+months+")"+end,"gu"),(all,a,b,u)=>{
      const n=value(a,b);
      if(n==null)return all;
      if(u==="درصد")return n+"٪";
      return n>0 && n<=31?n+" "+u:all;
    });
    return digits(s);
  }
  function clean(s,c){
    if(c.light) s=letters(s)
      .replace(/(?<![\p{L}‌])(ن?می) +((?:خوا|کن|رو|شو|گ|بین|دون|دان|نویس|تون|توان|رس|آی|خور|خوان)[آ-ی]+)(?![\p{L}‌])/gu,"$1‌$2")
      .replace(/([آ-ی]) +(ها|های|هایی)(?![\p{L}‌])/gu,"$1‌$2")
      .replace(/([آ-ی]) *\?/g,"$1؟").replace(/([آ-ی]) *,/g,"$1،")
      .replace(/ +([،؛؟!])/g,"$1").replace(/([،؛؟!])(?=[آ-ی])/g,"$1 ");
    return c.numbers?numbers(s):s;
  }
  const escape=s=>s.replace(/[.*+?^${}()|[\]\\]/g,"\\$&");
  // Spoken commands are text only. Never interpret generated dictionary values.
  const marks=new Map([
    ["نقطه","."],["ویرگول","،"],["کاما","،"],["علامت سوال","؟"],["علامت سؤال","؟"],
    ["علامت تعجب","!"],["دو نقطه",":"],["نقطه ویرگول","؛"],["خط جدید","\n"],["پاراگراف جدید","\n\n"]
  ]);
  const command=new RegExp(boundary+"فرمان[ \\t‌]+("+[...marks.keys()]
    .sort((a,b)=>b.length-a.length).map(x=>x.replaceAll(" ","[ \\t‌]+").replaceAll("ی","[یيى]").replaceAll("ک","[کك]")).join("|")+")"+end,"gu");
  function spokenCleanup(s,c){
    // Use a deliberately small list. Preserve emphasis, negations, names and numbers.
    if(c.fillers)s=s.replace(/(?<![\p{L}\p{N}_‌])(?:اِ?م{2,}|اِ?ه{2,}|هوممم+)(?:[،,])?[ \t]+(?=\S)/gu,"");
    if(c.repeats)s=s.replace(/(?<![\p{L}\p{N}_‌])(من|ما|شما|این|اون|که|برای|از|به|در|رو|را|یک)(?:[ \t]+\1)+(?![\p{L}\p{N}_‌])/gu,"$1");
    if(c.mixed)s=s.replace(/(?<=[آ-ی])(?=[a-zA-Z])|(?<=[a-zA-Z])(?=[آ-ی])/gu," ");
    return s;
  }
  function transform(raw,config){
    const c=validate(config);
    if(raw.length>250000)fail("برای ویرایش، متن را به بخش‌های کوتاه‌تر تقسیم کنید.");
    const words=new Map(c.developer?builtins:[]), snippets=new Map();
    for(const scope of new Set(["",key(c.project)])){
      for(const r of c.rules){
        if(!r.enabled || key(r.scope)!==scope)continue;
        (r.type==="snippet"?snippets:words).set(key(r.from),r.to);
      }
    }
    const trigger=key(raw).replace(/[.؟!،]+$/u,"").trim();
    if(trigger.startsWith("میانبر ") && snippets.has(trigger.slice(7)))return snippets.get(trigger.slice(7));
    const variants=[...words.keys()].sort((a,b)=>b.length-a.length)
      .map(s=>escape(s).replace(/ /g,"[ \\t‌]+").replace(/ی/g,"[يىی]").replace(/ک/g,"[كک]"));
    const re=variants.length?new RegExp(boundary+"(?:"+variants.join("|")+")"+end,"giu"):null;
    function replace(s){
      if(!re)return clean(s,c);
      let result="",offset=0;
      for(const m of s.matchAll(re)){
        result+=clean(s.slice(offset,m.index),c)+(words.get(key(m[0]))??m[0]);
        offset=m.index+m[0].length;
        if(result.length>300000)fail("خروجی بیش از حد طولانی است.");
      }
      return result+clean(s.slice(offset),c);
    }
    function processPlain(s,followedByLiteral){
      s=spokenCleanup(s,c);
      if(!c.commands || !s.includes("فرمان"))return replace(s);
      let result="",offset=0;
      for(const m of s.matchAll(command)){
        const mark=marks.get(key(m[1]));
        const before=s.slice(offset,m.index).replace(/[ \t]+$/u,"");
        if(!before && offset>0 && result.endsWith(" "))result=result.slice(0,-1);
        result+=replace(before)+mark;
        offset=m.index+m[0].length;
        if(s[offset]===".")offset++;
        while(s[offset]===" " || s[offset]==="\t")offset++;
        if(!mark.includes("\n") && (offset<s.length || followedByLiteral) && !/[\n\r،؟!؛.]/.test(s[offset]))result+=" ";
        if(result.length>300000)fail("خروجی بیش از حد طولانی است.");
      }
      return result+replace(s.slice(offset));
    }
    // Preserve literal code, links, addresses, technical identifiers and paths.
    const protectedText=/(`[^`]*`|(?:https?:\/\/|www\.|[A-Za-z]:[\\/]|\/)[^\s]+|(?<!\S)[^\s@]+@[^\s@]+|(?<![A-Za-z_0-9])[A-Za-z_][\w./:+-]*\d[\w./:+-]*|#\d+|\b\d+(?:\.\d+){2,}\b)/giu;
    let output="";
    const parts=raw.split(protectedText);
    for(const [i,s] of parts.entries()){
      output+=i%2?s:processPlain(s,i+1<parts.length);
      if(output.length>300000)fail("خروجی بیش از حد طولانی است.");
    }
    return output;
  }
  function csvRules(text){
    const rows=[];let row=[],cell="",quoted=false,closed=false;
    for(let i=0;i<text.length;i++){
      const ch=text[i];
      if(closed && ch!=="," && ch!=="\n")fail("بعد از گیومه جداکننده لازم است.");
      if(ch==='"'){
        if(!quoted && cell)fail("گیومه داخل ستون CSV معتبر نیست.");
        if(quoted && text[i+1]==='"'){cell+='"';i++;}
        else {closed=quoted;quoted=!quoted;}
      }else if(!quoted && (ch==="," || ch==="\n")){
        row.push(cell);cell="";closed=false;
        if(ch==="\n"){rows.push(row);row=[];}
      }else cell+=ch;
    }
    if(quoted)fail("گیومه در CSV بسته نشده است.");
    rows.push([...row,cell]);
    return rows.filter(r=>r.some(Boolean)).map(r=>{
      if(r.length!==2 && r.length!==5)fail("ستون‌های CSV معتبر نیستند.");
      const [from,to,type="word",scope="",enabled="1"]=r;
      if(enabled!=="0" && enabled!=="1")fail("ستون فعال‌سازی باید 0 یا 1 باشد.");
      return {from,to,type,scope,enabled:enabled==="1"};
    });
  }
  function csv(c){
    return validate(c).rules.map(r=>[r.from,r.to,r.type,r.scope,r.enabled?"1":"0"].map(v=>{
      if(/^[=+@-]/.test(v))fail("برای این عبارت از خروجی JSON استفاده کنید.");
      return '"'+v.replaceAll('"','""')+'"';
    }).join(",")).join("\n");
  }
  function importRules(text,c,isCSV){
    text=text.replace(/^\uFEFF/,"").replace(/\r\n?/g,"\n");
    const rules=isCSV?csvRules(text):JSON.parse(text).rules;
    if(!Array.isArray(rules))fail("فایل معتبر نیست.");
    return validate({...c,rules:[...c.rules,...rules]});
  }
  return {defaults,validate,transform,builtins,importRules,csv};
})();
if(typeof module!=="undefined")module.exports=PersianWriting;
