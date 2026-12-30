# Neveshta Voice — experimental community fork

Based on Ehsan Masoomi's Neveshta (GPL-3.0-or-later). This is an unofficial modified fork, not an upstream release or endorsement.

## Install models (Windows x64)
Install Python 3.11 x64 first. The desktop speech dialog includes an explicit model installation button. Open PowerShell in the installed app directory:
```powershell
.\voice\setup.ps1 fast
.\voice\setup.ps1 studio
```
Each engine uses its own virtual environment under LOCALAPPDATA\NeveshtaVoice. Initial setup requires internet; synthesis is local. Fast uses Tiny-Ava V2 with Persian G2P and English lexicon, lightweight CPU inference. Studio uses Persian Expressive Chatterbox, preferably CUDA; CPU may be slow. Studio needs a 3–20 second WAV owned or explicitly authorized by its speaker. No celebrity voice presets are included. Disclose synthetic speech as appropriate. For GPU acceleration install a compatible CUDA PyTorch build in the studio environment.

## Global dictation
Enable the checkbox in the running desktop window; minimize it, focus an editable field in another program and press Ctrl+Shift+Space to start (microphone only), then press it again to stop. Text is entered only if the original foreground window is still active; otherwise copy the transcript manually. Do not use in password fields. No clipboard access or automatic submission.

## CLI
```powershell
$python="$env:LOCALAPPDATA\NeveshtaVoice\fast\Scripts\python.exe"
& $python .\voice\voice.py tts --text "سلام، خوش آمدید." --output speech.wav
$studio="$env:LOCALAPPDATA\NeveshtaVoice\studio\Scripts\python.exe"
& $studio .\voice\voice.py tts --model studio --text-file narration.txt --reference my-voice.wav --consent --emotion 0.55 --output narration.wav
```
Use the fast environment with `voice.py transcribe --input recording.wav` for TinyASR transcription.

CLI never overwrites an existing output. WAV is 24kHz mono; use .mp3 output to encode MP3. Voice controls vary by engine. Studio speed/pitch are not supported yet.

## Agents / API
Configure MCP stdio with command set to the absolute path of the environment's Python and arguments set to the absolute path of voice/voice.py plus mcp. It offers list_models, generate_speech and transcribe_audio (PCM WAV). Use studio Python for studio calls, fast Python for fast calls. An opt-in API for fast speech is available:
```powershell
$env:NEVESHTA_API_TOKEN = [guid]::NewGuid().ToString("N")+[guid]::NewGuid().ToString("N")
& $python .\voice\voice.py serve
```
GET /v1/models and POST /v1/audio/speech at 127.0.0.1:8765 require Authorization: Bearer TOKEN. JSON body: text, model="fast", voice="mana", speed=1. WAV response. API rejects reference file paths. Do not expose this port to the internet; remote agents require an authenticated gateway. No automatic microphone access.

## Attribution
Powered by tiny-ava (Mehdi Allahyari / OncillaAI), https://huggingface.co/mehdi-hf/tiny-ava (CC BY 4.0); G2P MIT, architecture Apache-2.0. Studio checkpoint https://huggingface.co/ramin-mahmoodi/Chatterbox-Persian-Expressive declares MIT; review underlying training data and voice rights before commercial deployment. Weights are fetched separately, not redistributed here.

## Release and qualification
Preview release only after automated installer, CPU TTS and ASR smoke checks pass; GPU and interactive listening remain independent acceptance checks. Experimental implementation. Unit checks cover contracts, not actual inference quality. Required before release: Windows installer, real CPU and CUDA inference, Persian/English mixed text, pronunciation/number handling, long text, cancellation, STT regression, license and listening review. MP3 export, global dictation and agent ASR have implementation candidates but require runtime checks.

### Repeated download prompts on startup
The desktop recognizer includes fa.tzf.gz and silero_vad.onnx.gz inside Neveshta.exe. If a download manager prompts for these from 127.0.0.1, cancel the prompts. Saving copies in Downloads cannot repair the worker. Use a build with inline ASR endpoints. This leaves download manager settings unchanged. The separate Fast and Studio setup buttons are for text-to-speech.

### Large Telegram AAC recordings
Choose Upload File, select 1, 3, 5 or 10 minutes per window, then select or drop a raw ADTS .aac or .adts recording. Neveshta scans frame headers locally and decodes one window at a time in Edge or Chrome. It keeps one TinyASR session for the entire recording. The editor and local history contain one continuous transcript. Cancelling leaves the text recognized so far. The original recording is unchanged. The interval controls decoding, not the creation of separate audio files. M4A and other formats still use the standard browser decoder. The agent transcribe command accepts 16-bit PCM WAV up to 30 minutes per call.

Studio CPU narration has a 30-minute desktop deadline. Use shorter passages for slower hardware. During initial installation allow the auxiliary spacy-pkuseg model to finish downloading. A missing pkg_resources import prevents the Perth watermarker from loading. Use the pinned Studio dependencies and rerun setup in the same Windows account.
