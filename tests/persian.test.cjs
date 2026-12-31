const test=require("node:test");
const assert=require("node:assert/strict");
const P=require("../app/persian");
const rule=(from,to,scope="",type="word")=>({from,to,scope,type});
const run=(s,o={})=>P.transform(s,{...P.defaults(),...o});
test("raw mode preserves source exactly",()=>assert.equal(run(" می خوام,  1?\nسلام")," می خوام,  1?\nسلام"));
test("normalize Persian without collapsing paragraphs",()=>assert.equal(run("مي خوام پروژه ها,چطور؟\nكتاب هاي من",{light:true}),"می‌خوام پروژه‌ها، چطور؟\nکتاب‌های من"));
test("developer vocabulary, literal replacement, longest phrase and no recursion",()=>{
 const rules=[rule("گیت","git"),rule("گیت هاب","$&"),rule("git","X"),rule("سی++","C++")];
 assert.equal(run("گیت هاب، گیت سی++ پی آر",{rules,developer:true}),"$&، git C++ PR");
});
test("project overrides, boundaries and disabled rules",()=>{
 const rules=[rule("داده","A"),rule("داده","B","کار"),{...rule("من","C"),enabled:false}];
 assert.equal(run("دادگاه داده داده‌ها من",{rules,project:"کار"}),"دادگاه B داده‌ها من");
 assert.equal(run("داده",{rules}),"A");
});
test("snippets only match a full explicit command",()=>{
 const rules=[rule("ریویو","خط اول\nخط دوم","","snippet")];
 assert.equal(run("میانبر ریویو.",{rules}),"خط اول\nخط دوم");
 assert.equal(run("در مورد میانبر ریویو",{rules}),"در مورد میانبر ریویو");
});
test("technical content is protected",()=>{
 const raw="https://a.com/123 foo1@example.org D:\\x123\\file.txt `می خوام 42` v3.1.0";
 assert.equal(run(raw,{numbers:true,light:true}),raw);
});
test("numeric conversion is explicit and bounded",()=>{
 assert.equal(run("ساعت هشت و نیم، بیست و پنج درصد، نه دی 1405",{numbers:true}),"ساعت ۸:۳۰، ۲۵٪، ۹ دی ۱۴۰۵");
 assert.equal(run("ساعت چهل",{numbers:true}),"ساعت چهل");
});
test("import append is transactional",()=>{
 const c={...P.defaults(),rules:[rule("ری اکت","React")]};
 assert.throws(()=>P.importRules("ري اکت,Other",c,true));
 assert.equal(c.rules.length,1);
 assert.equal(P.importRules("تست,test",c,true).rules.length,2);
});
test("CSV quotes and multiline roundtrip",()=>{
 const c={...P.defaults(),rules:[rule("آزمون",'سلام, "دنیا"\nدوم',"الف","snippet")]};
 assert.equal(P.importRules(P.csv(c),P.defaults(),true).rules[0].to,c.rules[0].to);
 assert.throws(()=>P.csv({...c,rules:[rule("نام","=1+2")]}));
});
test("import cannot enable automatic changes",()=>{
 const c=P.importRules('{"auto":true,"rules":[]}',P.defaults(),false);
 assert.equal(c.auto,false);
 assert.throws(()=>run("x",{rules:[rule("","x")]}));
});
test("malformed CSV never silently enables a rule",()=>{
 for(const csv of ['a,b,word,,false','"a"b,c','a,b"c"','"a,b']) {
   assert.throws(()=>P.importRules(csv,P.defaults(),true));
 }
});
test("reject oversized or ambiguous dictionaries",()=>{
 assert.throws(()=>run("x",{rules:Array.from({length:501},(_,i)=>rule(String(i),"x"))}));
 assert.throws(()=>run("x",{rules:[rule("گیت هاب","A"),rule("گیت‌هاب","B")]}));
 assert.throws(()=>run("x".repeat(250001)));
});
