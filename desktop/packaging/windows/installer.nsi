; ConfigMagic Windows installer: per user, no administrator rights needed.
; Build with build-installer.sh (makensis -DVERSION=... -DAPP=... [-DCLI=...] -DOUT=...).
Unicode true
!include "MUI2.nsh"
!include "FileFunc.nsh"

!ifndef VERSION
  !define VERSION "0.0.0"
!endif

!define UNKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\ConfigMagic"

Name "ConfigMagic"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\ConfigMagic"
InstallDirRegKey HKCU "Software\ConfigMagic" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma
VIProductVersion "${VERSION}.0"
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
LangString SecDesktop ${LANG_ENGLISH} "Shortcut on the desktop"
LangString SecDesktop ${LANG_FRENCH} "Raccourci sur le bureau"
LangString SecDesktop ${LANG_RUSSIAN} "Ярлык на рабочем столе"

Section "$(SecApp)" S1
  SectionIn RO
  SetOutPath "$INSTDIR"
  File "/oname=ConfigMagic.exe" "${APP}"
!ifdef CLI
  File "/oname=configmagic-cli.exe" "${CLI}"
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

Section "$(SecDesktop)" S2
  CreateShortcut "$DESKTOP\ConfigMagic.lnk" "$INSTDIR\ConfigMagic.exe"
SectionEnd

Function .onInit
  !insertmacro MUI_LANGDLL_DISPLAY
FunctionEnd

; Only what was installed is removed: projects and settings in the user's folders stay.
Section "Uninstall"
  Delete "$INSTDIR\ConfigMagic.exe"
  Delete "$INSTDIR\configmagic-cli.exe"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\ConfigMagic.lnk"
  Delete "$DESKTOP\ConfigMagic.lnk"
  DeleteRegKey HKCU "Software\Classes\configmagic"
  DeleteRegKey HKCU "Software\ConfigMagic"
  DeleteRegKey HKCU "${UNKEY}"
SectionEnd
