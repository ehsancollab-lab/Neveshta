Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
Name "Neveshta"
OutFile "..\out\Neveshta-Setup-3.0.1-x64.exe"
InstallDir "$LOCALAPPDATA\Programs\Neveshta"
RequestExecutionLevel user
SetCompressor /SOLID zlib
!define MUI_ICON "..\brand\neveshta.ico"
!define MUI_UNICON "..\brand\neveshta.ico"
!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\Neveshta.exe"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
VIProductVersion "3.0.1.0"
VIAddVersionKey "ProductName" "Neveshta"
VIAddVersionKey "FileDescription" "Neveshta Setup"
VIAddVersionKey "FileVersion" "3.0.1"
VIAddVersionKey "LegalCopyright" "GPL-3.0-or-later"
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\TranscriptApp"
Function .onInit
 ${IfNot} ${RunningX64}
 MessageBox MB_OK "Neveshta requires 64-bit Windows."
 Abort
 ${EndIf}
 SetRegView 64
 ReadRegStr $0 HKCU "${KEY}" "InstallLocation"
 StrCmp $0 "$LOCALAPPDATA\Programs\Neveshte" 0 +2
 StrCpy $INSTDIR "$LOCALAPPDATA\Programs\Neveshte"
 StrCmp $0 "$LOCALAPPDATA\Programs\Transcript App" 0 +2
 StrCpy $INSTDIR "$LOCALAPPDATA\Programs\Transcript App"
FunctionEnd
Section
 SetShellVarContext current
 SetOutPath "$INSTDIR"
 File "..\out\Neveshta.exe"
 File "..\brand\neveshta.ico"
 File "..\Guide.txt"
 File /oname=LICENSE.txt "..\LICENSE"
 File "..\licenses\*.txt"
 File "..\out\Source.zip"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 StrCmp $INSTDIR "$LOCALAPPDATA\Programs\Transcript App" 0 fresh
 Delete "$DESKTOP\Transcript App.lnk"
 Delete "$SMPROGRAMS\Transcript App.lnk"
 Delete "$INSTDIR\Transcript.exe"
 Delete "$INSTDIR\app.ico"
 fresh:
 StrCmp $INSTDIR "$LOCALAPPDATA\Programs\Neveshte" 0 +5
 Delete "$DESKTOP\نوشته.lnk"
 Delete "$SMPROGRAMS\نوشته.lnk"
 Delete "$INSTDIR\Neveshte.exe"
 Delete "$INSTDIR\neveshte.ico"
 Delete "$DESKTOP\نوشتا.lnk"
 Delete "$SMPROGRAMS\نوشتا.lnk"
 CreateShortcut "$DESKTOP\Neveshta.lnk" "$INSTDIR\Neveshta.exe" "" "$INSTDIR\neveshta.ico"
 CreateShortcut "$SMPROGRAMS\Neveshta.lnk" "$INSTDIR\Neveshta.exe" "" "$INSTDIR\neveshta.ico"
 SetRegView 64
 WriteRegStr HKCU "${KEY}" "DisplayName" "Neveshta"
 WriteRegStr HKCU "${KEY}" "DisplayVersion" "3.0.1"
 WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\neveshta.ico"
 WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
 WriteRegStr HKCU "${KEY}" "InstallLocation" "$INSTDIR"
 WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
 WriteRegDWORD HKCU "${KEY}" "NoModify" 1
SectionEnd
Section "Uninstall"
 SetShellVarContext current
 SetRegView 64
 Delete "$DESKTOP\Neveshta.lnk"
 Delete "$SMPROGRAMS\Neveshta.lnk"
 Delete "$INSTDIR\Neveshta.exe"
 Delete "$INSTDIR\neveshta.ico"
 Delete "$INSTDIR\Guide.txt"
 Delete "$INSTDIR\Source.zip"
 Delete "$INSTDIR\LICENSE.txt"
 Delete "$INSTDIR\OFL.txt"
 Delete "$INSTDIR\Silero.txt"
 Delete "$INSTDIR\THIRD-PARTY-NOTICES.txt"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "${KEY}"
SectionEnd
