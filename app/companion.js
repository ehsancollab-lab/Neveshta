"use strict";
(() => {
  const button = document.getElementById("minimizeVoice");
  const flags = new URLSearchParams(location.hash.slice(1));
  const key = flags.get("desktop");
  if (!key || !/^[a-f0-9]{32}$/.test(key)) return;
  const startup = flags.get("tray") === "1";
  if (startup) history.replaceState(null, "", "#desktop=" + key);
  button.hidden = false;
  async function connect(hide) {
    if (button.disabled) return;
    const title = document.title;
    const marker = "NVH-" + crypto.randomUUID().replaceAll("-", "");
    button.disabled = true;
    document.title = marker;
    try {
      for (let attempt = 0; attempt < 8; attempt++) {
        await new Promise(resolve => setTimeout(resolve, 80));
        const response = await fetch(hide ? "dictation/minimize" : "dictation/attach", {
          method: "POST",
          headers: {"X-Transcript": "dictation", "X-Window-Marker": marker, "X-Desktop-Key": key}
        });
        if (response.ok) return;
      }
      if (hide) say("پنجره یا آیکون کنار ساعت شناسایی نشد. نوشتا باز ماند.");
    } catch {
      if (hide) say("ارتباط با نوشتا برقرار نشد.");
    } finally {
      document.title = title;
      button.disabled = false;
    }
  }
  button.onclick = () => connect(true);
  connect(startup);
})();
