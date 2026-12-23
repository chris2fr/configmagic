; ConfigMagic Windows installer: per user, no administrator rights needed.
; Build with build-installer.sh (makensis -DVERSION=... -DAPP=... [-DCLI=...] -DOUT=...).
Unicode true
!include "MUI2.nsh"
!include "FileFunc.nsh"
!include "LogicLib.nsh"
!include "WinMessages.nsh"

!ifndef VERSION
  !define VERSION "0.0.0"
!endif

!define UNKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\ConfigMagic"

; -DSIGN: the uninstaller, then the installer, are signed as they are written; a failure stops the build
!ifdef SIGN
  !ifndef SIGNCMD
    !define SIGNCMD 'pwsh -NoProfile -NonInteractive -ExecutionPolicy Bypass -File "${__FILEDIR__}\sign.ps1"'
  !endif
  !uninstfinalize '${SIGNCMD} "%1"' = 0
  !finalize '${SIGNCMD} "%1"' = 0
!endif

Name "ConfigMagic"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\ConfigMagic"
InstallDirRegKey HKCU "Software\ConfigMagic" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma
VIProductVersion "${VERSION}.0"
VIAddVersionKey "CompanyName" "resdigita.org"
VIAddVersionKey "ProductName" "ConfigMagic"
VIAddVersionKey "FileDescription" "ConfigMagic installer"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "resdigita.org"

!define MUI_ICON "..\..\build\windows\icon.ico"
!define MUI_UNICON "..\..\build\windows\icon.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\ConfigMagic.exe"

!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "French"
!insertmacro MUI_LANGUAGE "Russian"

LangString SecApp ${LANG_ENGLISH} "ConfigMagic"
LangString SecApp ${LANG_FRENCH} "ConfigMagic"
LangString SecApp ${LANG_RUSSIAN} "ConfigMagic"
LangString SecPath ${LANG_ENGLISH} "Command line: configmagic in any terminal (PATH)"
LangString SecPath ${LANG_FRENCH} "Ligne de commande : configmagic dans tout terminal (PATH)"
LangString SecPath ${LANG_RUSSIAN} "Командная строка: configmagic в любом терминале (PATH)"
LangString SecDesktop ${LANG_ENGLISH} "Shortcut on the desktop"
LangString SecDesktop ${LANG_FRENCH} "Raccourci sur le bureau"
LangString SecDesktop ${LANG_RUSSIAN} "Ярлык на рабочем столе"

Section "$(SecApp)" S1
  SectionIn RO
  SetOutPath "$INSTDIR"
  File "/oname=ConfigMagic.exe" "${APP}"
!ifdef CLI
  SetOutPath "$INSTDIR\bin"
  File "/oname=configmagic.exe" "${CLI}"
  SetOutPath "$INSTDIR"
  File "/oname=path.ps1" "path.ps1"
!endif
  WriteUninstaller "$INSTDIR\uninstall.exe"
  CreateShortcut "$SMPROGRAMS\ConfigMagic.lnk" "$INSTDIR\ConfigMagic.exe"
  WriteRegStr HKCU "Software\ConfigMagic" "InstallDir" "$INSTDIR"
  ; configmagic:// links open the app (they only prefill the Clone form)
  WriteRegStr HKCU "Software\Classes\configmagic" "" "URL:ConfigMagic"
  WriteRegStr HKCU "Software\Classes\configmagic" "URL Protocol" ""
  WriteRegStr HKCU "Software\Classes\configmagic\shell\open\command" "" '"$INSTDIR\ConfigMagic.exe" "%1"'
  WriteRegStr HKCU "${UNKEY}" "DisplayName" "ConfigMagic"
  WriteRegStr HKCU "${UNKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNKEY}" "Publisher" "resdigita.org"
  WriteRegStr HKCU "${UNKEY}" "URLInfoAbout" "https://www.configmagic.com/"
  WriteRegStr HKCU "${UNKEY}" "DisplayIcon" "$INSTDIR\ConfigMagic.exe"
  WriteRegStr HKCU "${UNKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNKEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegDWORD HKCU "${UNKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNKEY}" "NoRepair" 1
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  WriteRegDWORD HKCU "${UNKEY}" "EstimatedSize" $0
SectionEnd

!ifdef CLI
Section "$(SecPath)" S3
  nsExec::ExecToLog 'powershell -NoProfile -ExecutionPolicy Bypass -File "$INSTDIR\path.ps1" add "$INSTDIR\bin"'
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000
SectionEnd
!endif

Section "$(SecDesktop)" S2
  CreateShortcut "$DESKTOP\ConfigMagic.lnk" "$INSTDIR\ConfigMagic.exe"
SectionEnd

; The language dialog starts on the one chosen in the app, when the app has been used before.
Function .onInit
  ClearErrors
  FileOpen $0 "$PROFILE\.configmagic\lang" r
  ${IfNot} ${Errors}
    FileRead $0 $1
    FileClose $0
    StrCpy $1 $1 2
    ${If} $1 == "fr"
      StrCpy $LANGUAGE ${LANG_FRENCH}
    ${ElseIf} $1 == "ru"
      StrCpy $LANGUAGE ${LANG_RUSSIAN}
    ${ElseIf} $1 == "en"
      StrCpy $LANGUAGE ${LANG_ENGLISH}
    ${EndIf}
  ${EndIf}
  !insertmacro MUI_LANGDLL_DISPLAY
FunctionEnd

; Only what was installed is removed: projects and settings in the user's folders stay.
Section "Uninstall"
  IfFileExists "$INSTDIR\path.ps1" 0 +3
  nsExec::ExecToLog 'powershell -NoProfile -ExecutionPolicy Bypass -File "$INSTDIR\path.ps1" remove "$INSTDIR\bin"'
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000
  Delete "$INSTDIR\ConfigMagic.exe"
  Delete "$INSTDIR\bin\configmagic.exe"
  RMDir "$INSTDIR\bin"
  Delete "$INSTDIR\path.ps1"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\ConfigMagic.lnk"
  Delete "$DESKTOP\ConfigMagic.lnk"
  DeleteRegKey HKCU "Software\Classes\configmagic"
  DeleteRegKey HKCU "Software\ConfigMagic"
  DeleteRegKey HKCU "${UNKEY}"
SectionEnd
