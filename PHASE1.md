# Phase 1 — isolated Windows acceptance

Based on the PR 3 snapshot b0d5b888. Do not merge this branch into PR 3.
Reconcile with the final Preview 3 changes before targeting main.

- Launch at sign-in is an optional installer component using --tray. The browser may appear briefly during startup. Disable via Windows Startup Apps or remove the Neveshta Voice shortcut from shell:startup. Uninstall removes it. No administrator access needed.
- Use پنهان کردن کنار ساعت in the dedicated browser app, verify the taskbar item disappears, then click the notification icon to restore. Right-click for the restore/cancel menu. Test Explorer restart and unavailable tray. Ordinary browser launches must not expose the hide button. Closing the browser window ends the UI session.
- While recording global dictation, press Escape. Verify zero text, and that Escape is not reserved at idle. Retest push-to-talk, toggle and the existing recording shortcut.
- Switch away during dictation. With no keys sent, return to the same original field within 60 seconds and explicitly press Alt+Shift+Z. Verify another field, protected input and expired or repeated attempts do not receive text. Partial sends must never automatically repeat. No clipboard or Enter.
- Hotkeys require availability in Windows. Use the existing history if the retry shortcut is unavailable.
- Check recording and feedback position on two monitors including a negative origin. Drag and verify the anchor is kept within that monitor for this session.
- Validate a disposable ChatGPT composer manually without sending, then Notepad and VS Code. No destination content should be collected by the app.
