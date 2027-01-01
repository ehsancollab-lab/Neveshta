"use strict";
const $ = (id) => document.getElementById(id),
  out = $("out"),
  mic = $("mic"),
  file = $("file"),
  pick = $("pick"),
  copy = $("copy"),
  menu = $("menu"),
  list = $("list"),
  side = $("side"),
  statusText = $("status");
const icon = (k) => icons[k] || "";
document.querySelectorAll("i").forEach((i) => (i.innerHTML = icon(i.dataset.i)));
const say = (t) => (statusText.textContent = t),
  fa = (n) => n.toLocaleString("fa-IR"),
  date = (ms, full = false) =>
    new Date(ms).toLocaleString("fa-IR", {
      day: "numeric",
      month: "long",
      year: "numeric",
      ...(full ? { hour: "2-digit", minute: "2-digit" } : {}),
    });
let items = [],
  folder = "",
  mode = "live",
  selected = null,
  job = null,
  ready = false,
  worker,
  active = null,
  processing = false;
let queue = Promise.resolve(),
  pending = 0,
  broken = false;
const narrow = () => window.innerWidth < 781;
function collapse(on) {
  side.classList.toggle("mini", on);
  $("panel").setAttribute("aria-expanded", !on);
  draw();
}
$("panel").onclick = () => collapse(!side.classList.contains("mini"));
const folded = new Set();

const post = (path, body, key) =>
  fetch(path, { method: "POST", headers: { "X-Transcript": key }, body: JSON.stringify(body) });
function save(item) {
  const data = structuredClone(item);
  pending++;
  queue = queue
    .then(async () => {
      const r = await post("history", data, "save");
      if (!r.ok) throw Error();
    })
    .catch(() => {
      broken = true;
      $("saveState").textContent = "ذخیره نشد؛ متن را کپی کن";
    })
    .finally(() => {
      pending--;
    });
}
window.onbeforeunload = (e) => {
  if (pending || job || broken) {
    e.preventDefault();
    e.returnValue = true;
  }
};
const obj = (kind, title, parent = "") => ({
  kind,
  title,
  id: crypto.randomUUID(),
  folder: parent,
  pinned: false,
  text: "",
  created: Date.now(),
});
function button(parent, k, t, fn, cls = "") {
  const b = document.createElement("button");
  b.className = cls;
  b.innerHTML = "<i>" + icon(k) + "</i>";
  b.title = t;
  if (cls !== "options") {
    const s = document.createElement("span");
    s.textContent = t;
    s.dir = "auto";
    b.append(s);
  }
  b.onclick = fn;
  parent.append(b);
  return b;
}
function line(parent, cls, t) {
  const d = document.createElement("div");
  d.className = cls;
  d.textContent = t;
  parent.append(d);
  return d;
}

function visit(i) {
  if (job) return say("اول تبدیل فعلی رو تموم کن.");
  selected = i;
  folder = i.kind === "folder" ? i.id : i.folder;
  out.value = i.text;
  out.scrollTop = 0;
  say("");
  document.querySelector("main").scrollTop = 0;
  if (narrow()) collapse(true);
  sync();
}
function row(parent, i, pin = false) {
  const el = line(parent, "item" + (parent === list && selected === i ? " current" : ""), "");
  const kind = i.kind === "folder" ? "folder" : i.kind === "live" ? "wave" : "file";
  button(el, pin ? "pin" : kind, i.title, () => visit(i));
  button(el, "dots", "گزینه‌های " + i.title, (e) => openMenu(i, e.currentTarget), "options");
  el.oncontextmenu = (e) => {
    e.preventDefault();
    openMenu(i, el.lastChild);
  };
}
function draw() {
  const scroll = list.scrollTop;
  list.replaceChildren();
  const sorted = items.slice().sort((a, b) => b.created - a.created);
  function group(key, name, entries, add) {
    if (side.classList.contains("mini")) {
      button(
        list,
        key,
        name,
        () => {
          folded.delete(key);
          collapse(false);
          $(key + "Group").scrollIntoView({ block: "nearest" });
        },
        "options",
      );
      return;
    }
    const h = line(list, "group" + (folded.has(key) ? " fold" : ""), "");
    h.id = key + "Group";
    const toggle = button(
      h,
      "down",
      name,
      () => {
        if (folded.has(key)) folded.delete(key);
        else folded.add(key);
        draw();
      },
      "toggle",
    );
    toggle.setAttribute("aria-expanded", !folded.has(key));
    if (add)
      button(
        h,
        "plus",
        key === "folder" ? "ساخت پوشه" : "تبدیل جدید",
        () => {
          if (!job) add();
        },
        "options",
      ).disabled = !!job;
    if (!folded.has(key)) for (const i of entries) row(list, i, key === "pin");
  }
  group(
    "pin",
    "سنجاق شده ها",
    sorted.filter((i) => i.pinned),
  );
  group(
    "folder",
    "پوشه‌ها",
    sorted.filter((i) => i.kind === "folder" && !i.pinned),
    () => dialog("folder"),
  );
  group(
    "wave",
    "فایل های اخیر",
    sorted.filter((i) => i.kind !== "folder" && !i.pinned),
    fresh,
  );
  list.scrollTop = scroll;
}

function openMenu(i, b) {
  if (job) return say("بعد از پایان تبدیل می‌تونی تاریخچه رو ویرایش کنی.");
  menu.replaceChildren();
  menu.hidden = false;
  const action = (k, t, fn) =>
    button(menu, k, t, () => {
      menu.hidden = true;
      b.focus({preventScroll:true});
      fn();
    });
  action("pin", i.pinned ? "برداشتن سنجاق" : "سنجاق کردن", () => {
    i.pinned = !i.pinned;
    folded.delete(i.pinned ? "pin" : i.kind === "folder" ? "folder" : "wave");
    save(i);
    sync();
  });
  action("edit", "تغییر نام", () => dialog("rename", i));
  if (i.kind !== "folder") action("folder", "انتقال به پوشه", () => dialog("move", i));
  action("trash", "حذف", () => dialog("delete", i));
  const r = b.getBoundingClientRect();
  menu.style.left = Math.max(6, Math.min(innerWidth - 207, r.left)) + "px";
  menu.style.top = Math.max(6, Math.min(innerHeight - menu.offsetHeight - 8, r.bottom)) + "px";
}
document.addEventListener("pointerdown", (e) => {
  if (!menu.contains(e.target)) menu.hidden = true;
  if (narrow() && !side.classList.contains("mini") && e.target.closest("main") && !e.target.closest("#panel"))
    collapse(true);
});
document.onkeydown = (e) => {
  if (e.key === "Escape") menu.hidden = true;
};
list.onscroll = window.onresize = document.querySelector("main").onscroll = () => (menu.hidden = true);
const folders = () => items.filter((x) => x.kind === "folder");
function dialog(type, i) {
  const box = $("dialog"),
    name = $("name"),
    target = $("target"),
    del = type === "delete",
    move = type === "move";
  $("question").textContent = {
    folder: "پوشهٔ جدید",
    rename: "تغییر نام",
    move: "انتقال به پوشه",
    delete: "حذف «" + i?.title + "»؟",
  }[type];
  $("detail").textContent = del
    ? i.kind === "folder"
      ? "متن‌ها در تاریخچه باقی می‌مونن."
      : "این متن از دستگاهت حذف می‌شه."
    : "";
  if (job) return;
  target.after(name);
  $("yes").classList.toggle("danger", del);
  name.value = type === "rename" ? i.title : "";
  name.placeholder = "نام پوشه";
  target.hidden = !move;
  target.replaceChildren(
    new Option("بدون پوشه", ""),
    ...folders().map((x) => new Option(x.title, x.id)),
    new Option("＋ ساخت پوشهٔ جدید", "new"),
  );
  target.value = i?.folder || "";
  target.onchange = () => {
    name.hidden = del || (move && target.value !== "new");
    if (!name.hidden) name.focus();
  };
  target.onchange();
  $("yes").textContent = del ? "حذف" : move ? "انتقال" : "ذخیره";
  $("no").onclick = () => box.close();
  $("form").onsubmit = (e) => {
    e.preventDefault();
    let title = name.value.trim();
    if (!name.hidden && !title) return name.focus();
    if (del) {
      for (const child of items.filter((x) => x.folder === i.id)) {
        child.folder = "";
        save(child);
      }
      if (folder === i.id) folder = "";
      items = items.filter((x) => x !== i);
      save({ id: i.id, kind: "delete" });
      if (selected === i) {
        selected = null;
        out.value = "";
        say("");
      }
    } else if (type === "rename") {
      i.title = title;
      save(i);
    } else {
      let dest = target.value;
      if (!move || dest === "new") {
        folded.delete("folder");
        const f = obj("folder", title);
        items.push(f);
        save(f);
        dest = f.id;
      }
      if (move) {
        i.folder = dest;
        save(i);
        if (selected === i) folder = dest;
      } else {
        folder = dest;
        selected = items.find((x) => x.id === dest);
        out.value = "";
        say("");
      }
    }
    box.close();
    if (narrow()) collapse(true);
    sync();
  };
  box.showModal();
  if (del) $("no").focus();
  else if (!name.hidden) {name.focus();name.select();}
}

function count() {
  $("writingReview").hidden=!!job || !selected || selected.kind==="folder";
  copy.disabled = $("export").disabled = !out.value.trim();
  $("editor").hidden = selected?.kind === "folder" || (!selected && !out.value);
  $("count").textContent = fa(out.value.trim() ? out.value.trim().split(/\s+/).length : 0) + " کلمه";
}
function sync() {
  const read = !!selected && !job,
    isFolder = read && selected.kind === "folder";
  $("switch").hidden = read;
  $("reader").hidden = !read;
  $("fileView").hidden = read || mode !== "file";
  $("liveView").hidden = read || mode !== "live";
  $("folderIcon").hidden = $("files").hidden = !isFolder;
  $("clock").hidden = $("source").hidden = !(job && mode === "live");
  $("files").replaceChildren();
  if (read) {
    $("title").textContent = selected.title;
    $("date").textContent = date(selected.created, true);
    $("more").onclick = (e) => openMenu(selected, e.currentTarget);
    if (isFolder) {
      const entries = items
        .filter((i) => i.folder === selected.id && i.kind !== "folder")
        .sort((a, b) => b.created - a.created);
      $("date").textContent = fa(entries.length) + " فایل";
      for (const item of entries) row($("files"), item);
      if (!entries.length) line($("files"), "empty", "هنوز هیچ فایلی رو به این پوشه اضافه نکردی!");
    }
  }

  for (const k of ["upload", "live"]) {
    const b = $(k);
    b.disabled = !!job;
    b.classList.toggle("selected", (k === "live") === (mode === "live"));
  }
  out.readOnly = !read;
  out.placeholder =
    mode === "live" ? "بعد از شروع ضبط، متن گفتارت اینجا میاد…" : "متن فایل اینجا نمایش داده می‌شه…";
  mic.disabled = !ready || processing;
  pick.disabled = !ready || !!job;
  pick.hidden = !!job;
  $("aacOptions").hidden = !!job;
  $("progress").hidden = !job || mode !== "file";
  $("new").disabled = !!job;
  count();
  draw();
  wave();
}
function fresh() {
  if (job) return;
  if (selected && selected.kind !== "folder") folder = "";
  selected = null;
  out.value = "";
  say("");
  sync();
  if (narrow()) collapse(true);
}
$("new").onclick = fresh;
$("upload").onclick = () => {
  mode = "file";
  fresh();
};
$("live").onclick = () => {
  mode = "live";
  fresh();
};
out.oninput = () => {
  count();
  if (!job && selected && selected.kind !== "folder") {
    selected.text = out.value;
    save(selected);
  }
};
copy.onclick = async () => {
  try {
    await navigator.clipboard.writeText(out.value);
  } catch {
    out.select();
    if (!document.execCommand("copy")) return say("برای کپی Ctrl+C بزن");
  }
  copy.querySelector("span").textContent = "کپی شد";
  setTimeout(() => (copy.querySelector("span").textContent = "کپی متن"), 1500);
};

$("export").onclick = () => {
  const link = document.createElement("a"),
    title = (selected || job)?.title || "نوشتا";
  link.download = title.replace(/[\\/:*?"<>|]/g, "-") + ".txt";
  link.href = URL.createObjectURL(new Blob(["\ufeff", out.value], { type: "text/plain;charset=utf-8" }));
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 30000);
};
const canvas = $("wave"),
  ctx = canvas.getContext("2d"),
  samples = [];
function wave() {
  const w = canvas.clientWidth;
  if (!w) return;
  const scale = devicePixelRatio || 1;
  canvas.width = w * scale;
  canvas.height = 90 * scale;
  ctx.scale(scale, scale);
  const bars = Math.floor(w / 9);
  for (let i = 0; i < bars; i++) {
    const a = samples[samples.length - bars + i] || 0;
    const h = 3 + Math.min(85, Math.pow(a, 0.61) * 155);
    ctx.fillStyle = a > 0.01 ? "#999" : "#cecece";
    ctx.beginPath();
    ctx.roundRect(i * 9 + 2, (90 - h) / 2, 4.5, h, 2.25);
    ctx.fill();
  }
}
new ResizeObserver(wave).observe(canvas);
function levels(x) {
  for (let i = 0; i < x.length; i += 800) {
    let s = 0;
    for (let j = i; j < Math.min(x.length, i + 800); j++) s += x[j] * x[j];
    samples.push(Math.sqrt(s / 800));
  }
  if (samples.length > 180) samples.splice(0, samples.length - 180);
  if (!document.hidden) wave();
}
let supplied = 0,
  consumed = 0;
let stateQueue = Promise.resolve(),
  pct = 0,
  timer,
  live = false,
  result = "",
  partial = "",
  notice = "",
  lastSave = 0,
  lastPaint = 0,
  paintTimer;
const time = (sec) =>
  [Math.floor(sec / 3600), Math.floor(sec / 60) % 60, Math.floor(sec) % 60]
    .map((n) => String(n).padStart(2, "0"))
    .join(":");
let feedback=null;
function widget() {
  const s = {
    mode: job ? (processing ? "finish" : mode) : "",
    job: job?.id || "",
    start: job?.created || 0,
    percent: pct,
    dictating,
    hidden: dictating ? !!prefs?.Overlay : document.hidden,
  };
  if(!job && feedback)Object.assign(s,feedback);
  stateQueue = stateQueue.then(() => post("state", s, "state")).catch(() => {});
}
document.onvisibilitychange = () => {
  widget();
  if (!document.hidden) wave();
};
let dictating = false, outputStream=null, committedBase="";
const dictationPost=(method,body={})=>post("dictation/"+method,body,"dictation");
let prefs;
const dToggle=$("dictationEnabled"), dPanel=$("dictationPanel");
const reasons={
  revision:"متن نهایی با قسمت تایپ‌شده تفاوت داشت. برای جلوگیری از تکرار، درج متوقف شد.",
  uncertain:"نتیجهٔ درج مشخص نیست. پیش از کپی، کادر مقصد را بررسی کنید.",
  conflict:"این میانبر در ویندوز اشغال است. ترکیب دیگری انتخاب کنید.",
  busy:"ابتدا ضبط و درج متن را تمام کنید.",
  storage:"ذخیرهٔ تنظیمات روی دیسک انجام نشد.",
  held:"کلید میانبر هنوز پایین بود. بعد از توقف کلیدها را رها کنید.",
  unverified:"کادر نوشتن در شروع ضبط تأیید نشد. ابتدا داخل کادر متن کلیک کنید.",
  focus:"پنجره یا کادر مقصد تغییر کرد. برای حفظ حریم خصوصی درج متوقف شد.",
  partial:"فوکوس یا وضعیت کلیدها تغییر کرد. بخشی از متن ممکن است درج شده باشد.",
  blocked:"ویندوز ارسال کلیدها را نپذیرفت. سطح دسترسی برنامهٔ مقصد را بررسی کنید.",
  missing:"مقصد ضبط دیگر در دسترس نیست.",
  "Invalid text":"متن برای درج خودکار طولانی است."
};
const shortcut=p=>[p.Mods&2?"Ctrl":"",p.Mods&4?"Shift":"",p.Mods&1?"Alt":"",
  p.Key===32?"Space":p.Key>=112?"F"+(p.Key-111):String.fromCharCode(p.Key)].filter(Boolean).join(" + ");
function showPrefs(p){
  prefs=p;
  dToggle.checked=p.Enabled;
  $("dictationKeys").textContent=shortcut(p);
  $("dictationOpen").disabled=dToggle.disabled=false;
}
async function configure(p){
  const r=await dictationPost("settings",p);
  if(!r.ok)throw Error(reasons[(await r.text()).trim()]||"ارتباط با میانبر ویندوز برقرار نشد.");
  if(p.Read){
    const settings=await r.json();
    if(settings.Warning)say(reasons[settings.Warning]);
    showPrefs(settings);
  }else showPrefs(p);
}
configure({Read:true}).catch(()=>say("تنظیمات تایپ صوتی در دسترس نیست."));
dToggle.onchange=async()=>{
  const Enabled=dToggle.checked;
  dToggle.checked=prefs.Enabled;
  dToggle.disabled=$("dictationOpen").disabled=true;
  try {await configure({...prefs,Enabled});say("");}
  catch(e){showPrefs(prefs);say(e.message);}
};
for(const n of [32,...Array.from({length:10},(_,i)=>48+i),...Array.from({length:26},(_,i)=>65+i),...Array.from({length:11},(_,i)=>112+i)])
  $("dKey").add(new Option(shortcut({Mods:0,Key:n}),n));
function editPrefs(p){
  for(const name of ["Key","Mods","Delay"])$("d"+name).value=p[name];
  for(const name of ["Remember","Overlay","Hold","FinalOnly"])$("d"+name).checked=p[name];
  $("dError").textContent="";
  previewKeys();
}
const captureKey=$("dCapture");
function previewKeys(){
  const keys=shortcut({Mods:Number($("dMods").value),Key:Number($("dKey").value)});
  $("dPreview").replaceChildren(...keys.split(" + ").map(key=>{
    const cap=document.createElement("kbd");
    cap.textContent=key;
    return cap;
  }));
}
function endCapture(){
  captureKey.setAttribute("aria-pressed","false");
  captureKey.textContent="ثبت با صفحه‌کلید";
}
captureKey.onclick=()=>{
  captureKey.focus();
  captureKey.setAttribute("aria-pressed","true");
  captureKey.textContent="میانبر را بزنید · Esc برای لغو";
};
captureKey.onblur=endCapture;
captureKey.onkeydown=e=>{
  if(captureKey.getAttribute("aria-pressed")!=="true" || e.key==="Tab")return;
  e.preventDefault();
  if(e.key==="Escape"){$("dError").textContent="";endCapture();return;}
  if(["Shift","Alt","Control"].includes(e.key))return;
  const mods=Number(e.altKey)+2*Number(e.ctrlKey)+4*Number(e.shiftKey);
  const code=e.code;
  // Some Windows input providers deliver a virtual key but no scan code.
  // Limit that fallback to the same allowlist as the native hotkey service.
  const vk=e.keyCode;
  const fallback=(vk===32 || (vk>=48&&vk<=57) || (vk>=65&&vk<=90) || (vk>=112&&vk<=122))?vk:0;
  const key=code==="Space"?32:/^F([1-9]|10|11)$/.test(code)?111+Number(code.slice(1)):
    /^(Key[A-Z]|Digit[0-9])$/.test(code)?code.at(-1).charCodeAt(0):(!code||code==="Unidentified")?fallback:0;
  if(e.metaKey||!(mods&3)||!key){
    $("dError").textContent="از Ctrl یا Alt همراه حرف، عدد، فاصله یا F1 تا F11 استفاده کنید.";
    return;
  }
  $("dMods").value=mods;
  $("dKey").value=key;
  $("dError").textContent="";
  endCapture();
  previewKeys();
};
$("dMods").onchange=$("dKey").onchange=()=>{$("dError").textContent="";previewKeys();};
dPanel.addEventListener("close",endCapture);
$("dictationOpen").onclick=()=>{editPrefs(prefs);dPanel.showModal();};
$("dReset").onclick=()=>editPrefs({Key:32,Mods:6,Delay:20,Overlay:true});
$("dClose").onclick=()=>dPanel.close();
$("dSave").onclick=async()=>{
  const next={...prefs};
  for(const name of ["Key","Mods","Delay"])next[name]=Number($("d"+name).value);
  for(const name of ["Remember","Overlay","Hold","FinalOnly"])next[name]=$("d"+name).checked;
  $("dSave").disabled=true;
  try {await configure(next);dPanel.close();say("");}
  catch(e){$("dError").textContent=e.message;}
  finally{$("dSave").disabled=false;}
};
let pendingInsertion=null;
function cancelDictation(){
  if(pendingInsertion){
    const task=pendingInsertion;
    task.cancelled=true;
    $("cancelDictation").hidden=true;
    task.stream.cancel().catch(()=>say("توقف درج تأیید نشد. کادر مقصد را بررسی کنید."));
    say("درخواست توقف ارسال شد. متن قبلی پاک نمی‌شود.");
    return;
  }
  if(!dictating || !job)return;
  dictating=false;
  notice="ادامهٔ درج لغو شد. متن قبلی پاک نمی‌شود.";
  $("cancelDictation").hidden=true;
  mic.disabled=true;
  active?.abort();
  (outputStream ? outputStream.cancel() : dictationPost("cancel")).catch(()=>say("لغو درج به ویندوز نرسید. برنامه را دوباره باز کنید."));
}
$("cancelDictation").onclick=cancelDictation;
async function events() {
  try {
    const r = await fetch("alive");
    const reader = r.body.getReader();
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      if (value.includes(2)) {
        if (ready && !job && !document.querySelector("dialog[open]") && $("dictationEnabled").checked) {
          dictating=true; outputStream=null; $("cancelDictation").hidden=false; mic.click();
        } else dictationPost("cancel").catch(()=>{});
      }
      if (value.includes(4) && (pendingInsertion || dictating && job)) {
        cancelDictation();
      } else if (value.includes(3) && dictating && active) mic.click();
      if (value.includes(1) && job) {
        if (mode === "file") cancel();
        else if (active) mic.click();
      }
    }
  } catch {}
  setTimeout(events, 1800);
}
events();
const label = mic.querySelector("span");
function start(kind, title) {
  feedback=null;
  supplied = consumed = 0;
  job = obj(kind, title, folder);
  selected = null;
  mode = kind;
  out.value = "";
  pct = 0;
  result = partial = notice = committedBase = "";
  lastSave = lastPaint = 0;
  samples.length = 0;
  sync();
  widget();
  const tick = () =>
    ($(kind === "file" ? "elapsed" : "clock").textContent = time((Date.now() - job.created) / 1000));
  tick();
  timer = setInterval(tick, 500);
  say("");
}
function paint(force = false) {
  if (!job) return;
  const now = Date.now();
  if (!force && now - lastPaint < 220) {
    clearTimeout(paintTimer);
    paintTimer = setTimeout(() => paint(), 225);
    return;
  }
  lastPaint = now;
  const text = result + (partial && result ? " " : "") + partial;
  if (!text.trim()) return;
  const follow = out.scrollHeight - out.clientHeight - out.scrollTop < 65;
  out.value = text;
  if (mode === "live" && $("source").textContent === "میکروفون و سیستم") $("source").hidden = true;
  if (follow) out.scrollTop = out.scrollHeight;
  $("editor").hidden = false;
  copy.disabled = $("export").disabled = false;
  if (now - lastSave > 1000) count();
  if (force || now - lastSave > 4500) {
    if (!items.includes(job)) {
      folded.delete("wave");
      items.push(job);
      draw();
    }
    job.text = text;
    save(job);
    lastSave = now;
    count();
  }
}
function finish(msg = "") {
  if (!job) return;
  clearTimeout(paintTimer);
  clearInterval(timer);
  paint(true);
  $("cancelDictation").hidden=true;
  if (dictating) {
    dictating=false;
    let text=out.value.trim();
    if(text && !msg && !notice && prefs?.FinalOnly!==false && window.writingFinal){
      try {
        const edited=window.writingFinal(text);
        if(edited!==text){
          job.raw=out.value;
          job.text=out.value=edited;
          save(job);
          text=edited;
        }
      } catch {notice="اصلاح متن کامل نشد. متن خام را بررسی کنید.";}
    }
    const insert=!!(text && !msg && !notice);
    const indicator=feedback={job:job.id,hidden:!!prefs?.Overlay,mode:"inserting"};
    const task={stream:outputStream,cancelled:false};
    if(insert && outputStream){
      pendingInsertion=task;
      $("cancelDictation").textContent="توقف ادامهٔ درج";
      $("cancelDictation").hidden=false;
    }
    const action=outputStream ? (insert ? outputStream.finish(text) : outputStream.cancel()) : dictationPost("cancel");
    outputStream=null;
    action.then(async r=>{
      const reason=r.ok?"":(await r.text()).trim();
      if(feedback!==indicator)return;
      indicator.mode=r.ok&&insert&&!task.cancelled?"success":"failure";
      if(!r.ok && r.headers.get("X-Recovery")==="ready")say(reasons[reason]+" به همان کادر برگردید و تا یک دقیقه Alt + Shift + Z بزنید.");
      else if(!r.ok)say((reasons[reason]||"درج متوقف شد.")+" متن کامل در نوشتا در دسترس است.");
    }).catch(()=>{
      indicator.mode="failure";
      if(feedback===indicator)say("پاسخ ویندوز دریافت نشد. قبل از کپی، کادر مقصد را بررسی کنید.");
    }).finally(()=>{
      if(pendingInsertion===task){
        pendingInsertion=null;
        if(!dictating)$("cancelDictation").hidden=true;
      }
      if(feedback!==indicator)return;
      widget();
      setTimeout(()=>{if(feedback===indicator){feedback=null;widget();}},indicator.mode==="success"?1100:3500);
    });
  }
  selected = items.includes(job) ? job : null;
  job = null;
  aacJob = null;
  processing = live = false;
  active = null;
  label.textContent = "شروع ضبط";
  mic.classList.remove("on");
  mic.firstChild.innerHTML = icon("mic");
  $("source").textContent = "میکروفون و صدای سیستم";
  $("clock").textContent = "00:00:00";
  samples.length = 0;
  widget();
  sync();
  say(msg || notice || (selected ? "" : "گفتاری تشخیص داده نشد."));
}
function cancel() {
  if (!job || mode !== "file") return;
  worker?.terminate();
  ready = false;
  if (aacJob && result.trim()) {
    finish("تبدیل لغو شد. متن تا اینجا ذخیره شد.");
    init().catch(failed);
    return;
  }
  if (items.includes(job)) {
    items = items.filter((i) => i !== job);
    save({ id: job.id, kind: "delete" });
  }
  out.value = result = partial = "";
  finish("تبدیل لغو شد.");
  init().catch(failed);
}
$("cancel").onclick = cancel;
function progress(n, duration) {
  pct = n;
  $("bar").value = n;
  $("percent").textContent = fa(n) + "٪";
  $("stage").textContent =
    n === 100 ? "تبدیل کامل شد" : n === 99 ? "در حال نهایی کردن متن…" : "در حال تبدیل گفتار…";
  $("duration").textContent = time((n * duration) / 100) + " / " + time(duration);
  widget();
}
const words = (a) => a.map((w, i) => (i && !w.join && !w.text.startsWith("\n") ? " " : "") + w.text).join("");
function render(ev) {
  if (!ev.length) return;
  for (const e of ev) {
    if (e.type === "partial") partial = words([...e.open, ...e.tail]);
    else if (e.type === "commit" || e.type === "replace") {
      const text = words(e.words);
      if (e.type === "replace") result = committedBase + text;
      else if (text)
        result +=
          (result && !result.endsWith("\n")
            ? result.length - result.lastIndexOf("\n") > 325
              ? "\n\n"
              : " "
            : "") + text;
      partial = "";
    }
  }
  if(dictating && outputStream && !prefs.FinalOnly && !(prefs.Hold && (prefs.Mods&1))){
    outputStream.push(result);
  }
  paint();
}
let lengthSec = 0, aacJob = null;
async function decodePart(blob, token) {
  const bytes = await blob.arrayBuffer();
  if (job !== token) return;
  const a = await new OfflineAudioContext(1, 1, 16000).decodeAudioData(bytes);
  if (job !== token) return;
  if (!aacJob) lengthSec = a.duration;
  const x = a.getChannelData(0).slice();
  for (let c = 1; c < a.numberOfChannels; c++) {
    const ch = a.getChannelData(c);
    for (let i = 0; i < x.length; i++) x[i] += ch[i];
  }
  if (a.numberOfChannels > 1) for (let i = 0; i < x.length; i++) x[i] /= a.numberOfChannels;
  const more = !!aacJob && aacJob.index + 1 < aacJob.parts.length;
  worker.postMessage({ type: "file", file: "fa", lang: "fa", x, more }, [x.buffer]);
}
async function nextAAC(token) {
  const {blob, parts, index} = aacJob;
  const part = parts[index];
  $("filename").textContent = "بخش " + fa(index + 1) + " از " + fa(parts.length) + " · " + blob.name;
  progress(Math.floor(100 * part.from / lengthSec), lengthSec);
  try {
    await decodePart(blob.slice(part.start, part.end), token);
  } catch {
    if (job !== token) return;
    worker.terminate();
    ready = false;
    finish("خواندن بخش " + fa(index + 1) + " ممکن نشد. متن قبلی حفظ شده است.");
    init().catch(failed);
  }
}
function failed(e) {
  console.error(e);
  ready = false;
  active?.abort();
  worker?.terminate();
  if (job) finish("پردازش متوقف شد.");
  sync();
  say("خطای موتور گفتار؛ برنامه رو دوباره باز کن.");
}
async function read(path) {
  const r = await fetch(path);
  if (!r.ok) throw Error(path);
  const data = await r.arrayBuffer();
  if (!data.byteLength) throw Error("Empty local asset: " + path);
  return new Uint8Array(data)[0] === 31
    ? new Response(new Blob([data]).stream().pipeThrough(new DecompressionStream("gzip"))).arrayBuffer()
    : data;
}
async function fast(k) {
  const b = await read(k + "-r.wasm").catch(() => null);
  return b && WebAssembly.validate(b) ? b : read(k + ".wasm");
}
async function init() {
  const threads =
    navigator.hardwareConcurrency >= 8
      ? 4
      : navigator.hardwareConcurrency >= 6
        ? 3
        : navigator.hardwareConcurrency >= 4
          ? 2
          : 1;
  const [wasm, vad, model, mt] = await Promise.all([
    fast("tinyasr"),
    read("asr/vad"),
    read("asr/acoustic"),
    threads > 1 ? fast("mt").catch(() => null) : null,
  ]);
  const w = (worker = new Worker("worker.js"));
  w.onerror = failed;
  w.onmessage = ({ data: m }) => {
    if (w !== worker) return;
    switch (m.type) {
      case "ready":
        w.postMessage({ type: "model", file: "fa", buf: model }, [model]);
        break;
      case "loaded":
        ready = true;
        sync();
        if (statusText.textContent === "در حال آماده‌سازی…") say("");
        break;
      case "boundary":
        partial = "";
        if (result && !m.liveCut) result = result.trimEnd() + "\n\n";
        committedBase=result ? result.trimEnd()+(m.liveCut?" ":"\n\n") : "";
        break;
      case "consumed":
        consumed += m.samples;
        if (processing) finalProgress();
        break;
      case "stopped":
        finish();
        break;
      case "events":
        if (job) render(m.ev);
        break;
      case "filepart":
        if (job && aacJob) {
          paint(true);
          aacJob.index++;
          nextAAC(job);
        }
        break;
      case "progress":
        if (job) {
          const part = aacJob?.parts[aacJob.index];
          const fraction = part ? (part.from + m.done * (part.to - part.from)) / lengthSec : m.done;
          const n = Math.min(99, Math.floor(fraction * 100));
          if (n > pct) progress(n, lengthSec);
        }
        break;
      case "filedone":
        if (job) {
          progress(100, lengthSec);
          finish(result ? "تبدیل کامل شد · ۱۰۰٪" : "");
        }
        break;
      case "error":
        failed(m.text);
    }
  };
  w.postMessage({ type: "init", wasm, vad, mt, threads }, [wasm, vad, ...(mt ? [mt] : [])]);
}
async function convert(blob) {
  if (!ready || job) return;
  if (selected) folder = selected.kind === "folder" ? selected.id : "";
  start("file", blob.name);
  const token = job;
  $("filename").textContent = blob.name;
  $("duration").textContent = "";
  $("stage").textContent = "در حال خواندن فایل…";
  $("percent").textContent = "";
  $("bar").removeAttribute("value");
  try {
    if (/\.(aac|adts)$/i.test(blob.name)) {
      const parts = await indexAAC(blob, 60 * Number($("aacMinutes").value), () => job !== token);
      if (job !== token) return;
      lengthSec = parts[parts.length - 1].to;
      aacJob = {blob, parts, index: 0};
      await nextAAC(token);
    } else {
      await decodePart(blob, token);
      if (job === token) progress(0, lengthSec);
    }
  } catch (e) {
    if (token === job) finish("صدا خوانده نشد. سالم بودن فایل و قالب آن را بررسی کنید.");
  }
}
pick.onclick = () => file.click();
file.onchange = () => {
  if (file.files.length) convert(file.files[0]);
  file.value = "";
};
window.ondragover = (e) => {
  e.preventDefault();
  if (!job && !selected) {
    if (mode !== "file") {
      mode = "file";
      sync();
    }
    pick.classList.add("drag");
  }
};
window.ondragleave = () => pick.classList.remove("drag");
window.ondrop = (e) => {
  e.preventDefault();
  window.ondragleave();
  if (e.dataTransfer.files.length) convert(e.dataTransfer.files[0]);
};
window.addEventListener("pagehide", () => {
  active?.abort();
  navigator.sendBeacon("closed", "");
});
function finalProgress() {
  const fraction = supplied ? Math.min(99, Math.floor((consumed * 100) / supplied)) : 0;
  $("source").hidden = false;
  $("source").textContent = "در حال نهایی کردن متن… " + fa(fraction) + "٪";
  say("");
}
mic.onclick = async () => {
  if (active) {
    active.abort();
    mic.disabled = true;
    say("در حال نهایی کردن متن…");
    return;
  }
  if (!ready || job) return;
  start(
    "live",
    "ضبط زنده · " + new Date().toLocaleTimeString("fa-IR", { hour: "2-digit", minute: "2-digit" }),
  );
  const token = job,
    controller = (active = new AbortController());
  label.textContent = "توقف ضبط";
  mic.firstChild.innerHTML = icon("stop");
  mic.classList.add("on");
  $("source").textContent = "اتصال به دستگاه‌های صدا…";
  try {
    const r = await fetch(dictating ? "listen?mic=1" : "listen", {
      method: "POST",
      headers: { "X-Transcript": "record" },
      signal: controller.signal,
    });
    if (!r.ok) throw Error("audio");
    $("source").textContent = { both: "میکروفون و سیستم", mic: "فقط میکروفون", fixture: "آزمایش با نمونهٔ محلی · میکروفون خاموش", system: "فقط صدای سیستم" }[
      r.headers.get("X-Source")
    ];
    const streamLive=dictating && !prefs.FinalOnly && !(prefs.Hold && (prefs.Mods&1));
    if(dictating){
      const session=Number(r.headers.get("X-Dictation"));
      if(!Number.isSafeInteger(session)||session<1)throw Error("missing recording session");
      outputStream=createDictationStream(session,dictationPost);
      $("cancelDictation").textContent=streamLive?"توقف ادامهٔ درج":"توقف بدون درج";
    }
    live=true;
    worker.postMessage({ type: "start", file: "fa", lang: "fa",streamLive });
    const reader = r.body.getReader();
    let rest = new Uint8Array();
    while (!controller.signal.aborted) {
      const { done: end, value } = await reader.read();
      if (end) break;
      const buf = new Uint8Array(rest.length + value.length);
      buf.set(rest);
      buf.set(value, rest.length);
      const size = buf.length - (buf.length % 3200);
      rest = buf.slice(size);
      if (size) {
        const x = new Float32Array(buf.buffer, 0, size / 4);
        supplied += x.length;
        levels(x);
        worker.postMessage({ type: "audio", x }, [x.buffer]);
      }
    }
    if (!controller.signal.aborted) notice = "ارتباط با دستگاه صدا قطع شد.";
  } catch (e) {
    if (!controller.signal.aborted)
      notice = live ? "دریافت صدا قطع شد." : "دستگاه صدا یا دسترسی میکروفون رو بررسی کن.";
  } finally {
    controller.abort();
    if (job !== token) return;
    active = null;
    mic.disabled = true;
    if (live) {
      processing = true;
      widget();
      finalProgress();
      worker.postMessage({ type: "stop" });
    } else finish();
  }
};
async function boot() {
  try {
    const r = await fetch("history");
    if (!r.ok) throw Error();
    items = await r.json();
    if (!r.headers.has("X-Damaged")) $("recover").disabled = false;
    if (r.headers.has("X-Damaged")) throw Error();
  } catch {
    $("saveState").textContent = "خواندن تاریخچه کامل نشد.";
  }
  sync();
  init().catch(failed);
}
collapse(narrow());
boot();
document
  .querySelectorAll(".brand,.bottom")
  .forEach((button) => (button.onclick = () => $("about").showModal()));


// Read the former shared store only after an explicit request.
const recovery = $("legacy"), choices = $("choices"), info = $("recoveryInfo");
let legacyItems = [];
$("dismiss").onclick = () => recovery.close();
recovery.onclose = () => { legacyItems = []; choices.replaceChildren(); };
choices.onchange = () => { $("restore").disabled = !choices.querySelector(":checked"); };
$("recover").onclick = async () => {
  if (job || pending || broken) {
    $("about").close();
    say("بعد از پایان تبدیل و ذخیرهٔ تاریخچه دوباره امتحان کن.");
    return;
  }
  $("about").close();
  $("restore").disabled = true;
  info.textContent = "در حال خواندن تاریخچهٔ قبلی…";
  recovery.showModal();
  try {
    const response = await fetch("history?source=legacy");
    if (!response.ok) throw Error();
    const records = await response.json();
    if (!recovery.open) return;
    const known = new Set(items.map(item => item.id));
    legacyItems = records.filter(item => !known.has(item.id)).sort((a,b) => b.created-a.created);
    info.textContent = legacyItems.length ? "فقط موارد انتخاب‌شده کپی می‌شن. نسخهٔ قبلی دست‌نخورده می‌مونه." : "مورد تازه‌ای برای بازیابی پیدا نشد.";
    if (response.headers.has("X-Damaged")) info.textContent += " بعضی فایل‌ها قابل خواندن نبودن.";
    choices.replaceChildren();
    for (const item of legacyItems) {
      const row = document.createElement("label"), box = document.createElement("input");
      box.type = "checkbox";
      box.value = item.id;
      row.append(box, (item.kind === "folder" ? "پوشه · " : "") + item.title + " · " + date(item.created));
      choices.append(row);
    }
  } catch { info.textContent = "خواندن تاریخچهٔ قبلی ممکن نشد."; }
};
$("restore").onclick = async () => {
  const ids = new Set([...choices.querySelectorAll(":checked")].map(box => box.value));
  const selectedRecords = legacyItems.filter(record => ids.has(record.id));
  const parents = new Set([...items, ...selectedRecords].filter(record => record.kind === "folder").map(record => record.id));
  for (const record of selectedRecords) {
    if (record.kind === "folder" || !parents.has(record.folder)) record.folder = "";
    items.push(record);
    save(record);
  }
  recovery.close();
  sync();
  await queue;
  if (!broken) say(fa(selectedRecords.length) + " مورد بازیابی شد.");
};
