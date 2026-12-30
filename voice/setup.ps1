param([ValidateSet("fast","studio")][string]$Model="fast", [switch]$Cuda)
$ErrorActionPreference="Stop"
Set-Location $PSScriptRoot
$venv=Join-Path $env:LOCALAPPDATA "NeveshtaVoice\$Model"
if (!(Test-Path "$venv\Scripts\python.exe")) {
  py -3.11 -m venv $venv
  if ($LASTEXITCODE) {throw "Install Python 3.11 x64 first"}
}
$python="$venv\Scripts\python.exe"
if ($Cuda -and $Model -ne "studio") {throw "CUDA is for studio only"}
& $python -m pip install -r "requirements-$Model.txt"
if ($LASTEXITCODE) {throw "Dependency installation failed"}
if ($Cuda) { Write-Host "Ensure CUDA-capable PyTorch is installed for your driver; testing device availability."; & $python -c "import torch; assert torch.cuda.is_available(), 'CUDA not available'"; if ($LASTEXITCODE) {throw "Install the compatible CUDA PyTorch build first"} }
& $python voice.py install $Model
if ($LASTEXITCODE) {throw "Model installation failed"}
