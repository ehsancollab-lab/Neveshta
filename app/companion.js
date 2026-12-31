"use strict";
(() => {
  const button = document.getElementById("minimizeVoice");
  button.onclick = async () => {
    const title = document.title;
    const marker = "NVH-" + crypto.randomUUID().replaceAll("-", "");
    button.disabled = true;
    document.title = marker;
    try {
      for (let attempt = 0; attempt < 5; attempt++) {
        await new Promise(resolve => setTimeout(resolve, 70));
        if (!document.hasFocus()) break;
        const response = await fetch("dictation/minimize", {
          method: "POST",
          headers: {"X-Transcript": "dictation", "X-Window-Marker": marker}
        });
        if (response.ok) return;
      }
      say("پنجره شناسایی نشد. از دکمهٔ کوچک‌سازی ویندوز استفاده کنید.");
    } catch {
      say("ارتباط با نوشتا برقرار نشد.");
    } finally {
      document.title = title;
      button.disabled = false;
    }
  };
})();
