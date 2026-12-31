## Build

This fork also requires Node.js with npm for builds. build.ps1 compiles controls.css with Tailwind 3.4.17 before embedding the UI. For direct Go builds first run the following command. The installed app requires no Node runtime.

```powershell
npx.cmd --yes tailwindcss@3.4.17 --input controls.css --content ./app/index.html --output app/controls.css --minify
```

Use Go 1.23.5 or later, NSIS 3.11 and Windows PowerShell with tar.exe. The versioned [complete source distribution](https://github.com/ehsancollab-lab/Neveshta/releases/download/v3.0.1/Neveshta-3.0.1-Source.zip) includes the model, WASM modules, fonts and Windows icon resource. The Git repository contains the editable source and documentation; use the complete source distribution for all bundled runtime assets. Extract it and run the build from that folder; do not use GitHub’s automatically generated Source code archive as a substitute. Run `./build.ps1` from PowerShell. Outputs are placed in `out/`. For a standalone executable, run this on Windows x64.

```powershell
go build -trimpath -ldflags="-H windowsgui -s -w" -o Neveshta.exe .
```

If starting from the installed Source.zip, restore the model and WASM files first. From the extracted source directory, run the installed Neveshta.exe with `--extract` in a separate empty directory and copy the resulting app/*.gz and app/*.wasm into the source app directory.

The launcher serves the embedded interface over a random loopback address. Windows WASAPI captures the default input and output only when recording is requested. TinyASR runs locally with up to four CPU threads. Large files are decoded in memory and may require additional RAM. Recognition is Persian only.

## Credits and licensing

- Application code and bundled TinyASR snapshot are GPL-3.0-or-later. See [LICENSE](LICENSE).
- [TinyASR source snapshot](https://github.com/dkaraush/tinyasr/tree/39021c5372df3d311c9968583c60331e03ab097b) is included in third_party/tinyasr. The Persian model and four WebAssembly builds come from this revision. The web worker is adapted from its demo. The mt and -r variants correspond to threaded and relaxed SIMD builds.
- [Silero VAD](licenses/Silero.txt) is MIT licensed. [Dastkhat](licenses/OFL.txt) uses the SIL Open Font License. See [font notices](licenses/THIRD-PARTY-NOTICES.txt).
- Brand artwork by Ehsan Masoomi. The four original SVG exports are in brand/. To regenerate the Windows icon resource, run `go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico brand/neveshta.ico -o icon_windows_amd64.syso`.

After restoring assets, run go test ./..., ./build.ps1 and node tests/controls.cjs. Run the signed-in desktop acceptance separately. CI does not exercise a real ChatGPT composer.

For repeatable Windows acceptance with a synthetic speech clip, convert it using
`ffmpeg -i synthetic.wav -ac 1 -ar 16000 -f f32le sample.f32le`.
Launch the installed executable with `--qa-dictation sample.f32le` (50 ms to 60 seconds).
This explicit test mode replays the clip instead of opening the microphone for global dictation only.
Use a disposable editable field. Start and stop with the registered shortcut.
The transcript is saved locally and typed using the normal focus checks.
Restart without arguments to verify actual microphone operation separately.
