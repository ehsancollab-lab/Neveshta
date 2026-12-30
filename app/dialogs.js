"use strict";
// Native modal dialogs keep the rest of the app inert and restore the opener.
for (const panel of document.querySelectorAll("dialog")) {
  const close = document.createElement("button");
  close.type = "button";
  close.className = "modal-close";
  close.setAttribute("aria-label", "بستن پنجره");
  close.textContent = "×";
  panel.append(close);
  const dismiss = () => {
    if (panel.open && panel.dispatchEvent(new Event("cancel", {cancelable:true}))) panel.close();
  };
  close.onclick = dismiss;
  const outside = e => {
    const r = panel.getBoundingClientRect();
    return e.target === panel && (e.clientX < r.left || e.clientX >= r.right ||
      e.clientY < r.top || e.clientY >= r.bottom);
  };
  let pointer = null;
  panel.addEventListener("pointerdown", e => {
    pointer = e.button === 0 && outside(e) ? e.pointerId : null;
  });
  panel.addEventListener("pointercancel", () => {pointer = null;});
  panel.addEventListener("pointerup", e => {
    const match = pointer === e.pointerId && outside(e);
    pointer = null;
    if (match) {
      // Wait until click dispatch so the pointer cannot activate the page underneath.
      panel.addEventListener("click", ev => { if (outside(ev)) dismiss(); }, {once:true});
    }
  });
  panel.addEventListener("keydown", e => {
    if (e.key !== "Tab" || e.defaultPrevented) return;
    const controls = [...panel.querySelectorAll("a[href],button,input,textarea,select,audio[controls],[tabindex]")]
      .filter(el => el.tabIndex >= 0 && !el.disabled && el.getClientRects().length);
    const first = controls[0], last = controls.at(-1);
    if (first && document.activeElement === (e.shiftKey ? first : last)) {
      e.preventDefault();
      (e.shiftKey ? last : first).focus();
    }
  });
  panel.addEventListener("close", () => {pointer=null; panel.scrollTop=0;});
}
