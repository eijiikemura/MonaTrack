; Copyright 2026 eiji ikemura
; SPDX-License-Identifier: Apache-2.0
Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
!include "WinVer.nsh"
Name "MonaTrack"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\MonaTrack"
RequestExecutionLevel user
SetCompressor /SOLID lzma
VIProductVersion "${NUMERIC_VERSION}.0"
VIAddVersionKey "ProductName" "MonaTrack"
VIAddVersionKey "FileDescription" "MonaTrack Installer"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "Copyright 2026 eiji ikemura"
!define MUI_ICON "..\..\gui\build\windows\icon.ico"
!define MUI_UNICON "..\..\gui\build\windows\icon.ico"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "..\..\LICENSE"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Japanese"
Function .onInit
  ${IfNot} ${IsNativeAMD64}
    MessageBox MB_ICONSTOP "MonaTrack requires Windows x64."
    Abort
  ${EndIf}
  ${IfNot} ${AtLeastWin10}
    MessageBox MB_ICONSTOP "MonaTrack requires Windows 11 or later."
    Abort
  ${EndIf}
FunctionEnd
Section "MonaTrack" SEC_APP
  SetShellVarContext current
  ; Install WebView2 per user only if it is missing. Never disable TLS checks.
  SetRegView 64
  ReadRegStr $0 HKLM "SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
  ${If} $0 == ""
    SetRegView 32
    ReadRegStr $0 HKLM "SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
  ${EndIf}
  ${If} $0 == ""
    ReadRegStr $0 HKCU "SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
  ${EndIf}
  ${If} $0 == ""
    InitPluginsDir
    SetOutPath "$PLUGINSDIR"
    File "MicrosoftEdgeWebview2Setup.exe"
    ExecWait '"$PLUGINSDIR\MicrosoftEdgeWebview2Setup.exe" /silent /install' $1
    ${If} $1 != 0
      ${If} $1 != 3010
        MessageBox MB_ICONSTOP "WebView2 installation failed. Exit code: $1"
        Abort
      ${EndIf}
    ${EndIf}
  ${EndIf}
  SetRegView 64
  SetOutPath "$INSTDIR"
  File /r "${STAGE}\*"
  CreateShortcut "$SMPROGRAMS\MonaTrack.lnk" "$INSTDIR\MonaTrack-GUI.exe"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MonaTrack" "DisplayName" "MonaTrack"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MonaTrack" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MonaTrack" "Publisher" "eiji ikemura"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MonaTrack" "DisplayIcon" "$INSTDIR\MonaTrack-GUI.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MonaTrack" "UninstallString" '$\"$INSTDIR\Uninstall.exe$\"'
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MonaTrack" "QuietUninstallString" '$\"$INSTDIR\Uninstall.exe$\" /S'
SectionEnd
Section "Uninstall"
  SetShellVarContext current
  SetRegView 64
  Delete "$SMPROGRAMS\MonaTrack.lnk"
  Delete "$INSTDIR\MonaTrack-GUI.exe"
  Delete "$INSTDIR\monatrack.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\README.md"
  Delete "$INSTDIR\README.en.md"
  Delete "$INSTDIR\assets\readme\monatrack-demo-ja.gif"
  Delete "$INSTDIR\assets\readme\monatrack-demo-en.gif"
  Delete "$INSTDIR\assets\readme\README.md"
  RMDir "$INSTDIR\assets\readme"
  RMDir "$INSTDIR\assets"
  Delete "$INSTDIR\THIRD_PARTY_NOTICES.md"
  Delete "$INSTDIR\GUI-LICENSES.txt"
  Delete "$INSTDIR\GO-LICENSE"
  Delete "$INSTDIR\GO-PATENTS"
  Delete "$INSTDIR\config.example.yaml"
  Delete "$INSTDIR\sample.spdx.json"
  RMDir /r "$INSTDIR\third_party"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\MonaTrack"
  ; Keep user settings, diagnosis history and OS credential-store entries.
SectionEnd
