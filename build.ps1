$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
New-Item -ItemType Directory -Force out | Out-Null
& npx.cmd --yes tailwindcss@3.4.17 --input controls.css --content ./app/index.html --output app/controls.css --minify
if ($LASTEXITCODE -or !(Test-Path app/controls.css)) {throw 'Tailwind build failed'}
go build -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w" -o out/Neveshta.exe .
if ($LASTEXITCODE) {throw 'Build failed'}
tar.exe -a -cf out/Source.zip --exclude=__pycache__ controls.css app brand docs installer licenses third_party tests writing.go writing_test.go audio_options_windows.go companion_windows.go companion_windows_test.go main_test.go main.go voice_windows.go dictation_windows.go focus_windows.go typing.go typing_test.go restore-assets.ps1 voice Voice.md widget.go history.go capture_windows.go mini_windows.go go.mod icon_windows_amd64.syso build.ps1 README.md BRAND.md BUILD.md RELEASE.md LICENSE Guide.txt
if ($LASTEXITCODE) {throw 'Source archive failed'}
$compiler = Join-Path ${env:ProgramFiles(x86)} 'NSIS\makensis.exe'
if (!(Test-Path $compiler)) {$compiler = 'makensis.exe'}
& $compiler /INPUTCHARSET UTF8 installer/setup.nsi
if ($LASTEXITCODE) {throw 'Installer failed'}
