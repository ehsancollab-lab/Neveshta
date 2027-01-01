$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
$zip=Join-Path ([System.IO.Path]::GetTempPath()) "Neveshta-3.0.1-Source.zip"
$dst=Join-Path ([System.IO.Path]::GetTempPath()) ("neveshta-" + [guid]::NewGuid())
try {
 Invoke-WebRequest "https://github.com/ehsancollab-lab/Neveshta/releases/download/v3.0.1/Neveshta-3.0.1-Source.zip" -OutFile $zip
 if ((Get-FileHash $zip -Algorithm SHA256).Hash.ToLowerInvariant() -ne "7a66655f62fd732e646c75d6968d1e5754f7eb59a9abb126940f34667d5bb99e") {throw "Source distribution checksum mismatch"}
 Expand-Archive $zip $dst
 $root=Get-ChildItem $dst -Recurse -Filter main.go | Where-Object {Test-Path (Join-Path $_.DirectoryName "app")} | Select-Object -First 1
 if (!$root) {throw "Cannot locate upstream source"}
 $src=$root.DirectoryName
 foreach ($ext in @("*.gz","*.wasm","*.woff2","*.ttf")) {Get-ChildItem (Join-Path $src app) -File -Filter $ext | Copy-Item -Destination app}
 Copy-Item (Join-Path $src "brand/neveshta.ico") brand
 Copy-Item (Join-Path $src "icon_windows_amd64.syso") .
 if (!(Get-ChildItem app -Filter *.wasm) -or !(Get-ChildItem app -Filter *.gz)) {throw "ASR assets are missing"}
} finally {Remove-Item $dst -Recurse -Force -ErrorAction SilentlyContinue; Remove-Item $zip -Force -ErrorAction SilentlyContinue}
