Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
Name "Neveshta Voice (community fork)"
OutFile "..\out\Neveshta-Voice-Setup-3.1.0-preview-x64.exe"
InstallDir "$LOCALAPPDATA\Programs\NeveshtaVoice"
RequestExecutionLevel user
SetCompressor /SOLID zlib
!define MUI_ICON "..\brand\neveshta.ico"
!define MUI_UNICON "..\brand\neveshta.ico"
!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\Neveshta.exe"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
VIProductVersion "3.1.0.0"
VIAddVersionKey "ProductName" "Neveshta"
VIAddVersionKey "FileDescription" "Neveshta Setup"
VIAddVersionKey "FileVersion" "3.1.0"
VIAddVersionKey "LegalCopyright" "GPL-3.0-or-later"
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\NeveshtaVoice"
Function .onInit
 ${IfNot} ${RunningX64}
 MessageBox MB_OK "Neveshta requires 64-bit Windows."
 Abort
 ${EndIf}
 SetRegView 64
FunctionEnd
Section "Neveshta Voice"
 SectionIn RO
 SetShellVarContext current
 SetOutPath "$INSTDIR"
 File "..\out\Neveshta.exe"
 File "..\brand\neveshta.ico"
 File "..\Guide.txt"
 File "..\Voice.md"
 SetOutPath "$INSTDIR\voice"
 File "..\voice\*.py"
 File "..\voice\*.txt"
 File "..\voice\setup.ps1"
 SetOutPath "$INSTDIR"
 File /oname=LICENSE.txt "..\LICENSE"
 File "..\licenses\*.txt"
 File "..\out\Source.zip"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateShortcut "$DESKTOP\Neveshta Voice.lnk" "$INSTDIR\Neveshta.exe" "" "$INSTDIR\neveshta.ico"
 CreateShortcut "$SMPROGRAMS\Neveshta Voice.lnk" "$INSTDIR\Neveshta.exe" "" "$INSTDIR\neveshta.ico"
 SetRegView 64
 WriteRegStr HKCU "${KEY}" "DisplayName" "Neveshta Voice (community fork)"
 WriteRegStr HKCU "${KEY}" "DisplayVersion" "3.1.0"
 WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\neveshta.ico"
 WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
 WriteRegStr HKCU "${KEY}" "InstallLocation" "$INSTDIR"
 WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
 WriteRegDWORD HKCU "${KEY}" "NoModify" 1
SectionEnd
Section /o "Start Neveshta in the notification area at sign-in"
 SetShellVarContext current
 CreateShortcut "$SMSTARTUP\Neveshta Voice.lnk" "$INSTDIR\Neveshta.exe" "--tray" "$INSTDIR\neveshta.ico"
SectionEnd
Section "Uninstall"
 SetShellVarContext current
 Delete "$SMSTARTUP\Neveshta Voice.lnk"
 SetShellVarContext current
 SetRegView 64
 Delete "$DESKTOP\Neveshta Voice.lnk"
 Delete "$SMPROGRAMS\Neveshta Voice.lnk"
 Delete "$INSTDIR\Neveshta.exe"
 Delete "$INSTDIR\neveshta.ico"
 Delete "$INSTDIR\Guide.txt"
 Delete "$INSTDIR\Voice.md"
 Delete "$INSTDIR\voice\engine.py"
 Delete "$INSTDIR\voice\asr.py"
 Delete "$INSTDIR\voice\voice.py"
 Delete "$INSTDIR\voice\test_voice.py"
 Delete "$INSTDIR\voice\test_integration.py"
 Delete "$INSTDIR\voice\requirements-fast.txt"
 Delete "$INSTDIR\voice\requirements-studio.txt"
 Delete "$INSTDIR\voice\setup.ps1"
 RMDir "$INSTDIR\voice"
 Delete "$INSTDIR\Source.zip"
 Delete "$INSTDIR\LICENSE.txt"
 Delete "$INSTDIR\OFL.txt"
 Delete "$INSTDIR\Silero.txt"
 Delete "$INSTDIR\THIRD-PARTY-NOTICES.txt"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "${KEY}"
SectionEnd
