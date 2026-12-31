# Agent notes

Unofficial GPL-3.0 fork of Neveshta. Change only `hamedtkd/Neveshta`; never push to the upstream repository.

- Desktop: Go (`*.go`, Windows only) serving the embedded UI in `app/`.
- Speech: Python 3.11 in `voice/` (CLI, loopback API, MCP stdio). Usage is in `Voice.md`.

## Checks
```powershell
python -m unittest discover -s voice -v
node --test tests/aac.test.cjs tests/stream.test.cjs
./restore-assets.ps1
go test ./...
./build.ps1
```
CI (`.github/workflows/voice-check.yml`) runs these plus real Fast and Studio inference. A release needs both jobs green and a local install of the built installer.

## Rules
- Add every new root Go file to the `Source.zip` list in `build.ps1`.
- Keep the API on 127.0.0.1 with a bearer token.
- Never commit tokens, personal audio or transcripts.
- Dictation must type only into the window that had focus when recording started, and never press Enter or use the clipboard.

Keep focus checks fail-closed. Never read destination text in the dictation engine. Exercise a disposable ChatGPT editor without submitting. Run node tests/controls.cjs after Tailwind compilation.

Live dictation sends cumulative committed snapshots scoped to one recording. Never retry an uncertain insertion, rewrite prior input, or type partial ASR guesses.
