; Folder2Iso installer for all users: installs into Program Files (asks for administrator rights),
; adds the folder to the system PATH and registers the Explorer context-menu entries.
; Any installed version is uninstalled first.
; Build: makensis -DVERSION=1.0.2 -DEXE=path\to\folder2iso.exe -DOUTFILE=path\to\setup.exe folder2iso.nsi

!ifndef VERSION
  !define VERSION "0.0.0"
!endif
!ifndef NUMVER
  !define NUMVER "${VERSION}" ; numeric X.Y.Z; pass it separately for prerelease versions
!endif
!ifndef EXE
  !define EXE "..\folder2iso\folder2iso.exe"
!endif
!ifndef OUTFILE
  !define OUTFILE "folder2iso-${VERSION}-setup.exe"
!endif

!define APP "Folder2Iso"
!define UNINST_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP}"
!define MENU_SELECTED "Software\Classes\Directory\shell\${APP}"
!define MENU_INSIDE "Software\Classes\Directory\Background\shell\${APP}"

Unicode true
Name "${APP} ${VERSION}"
OutFile "${OUTFILE}"
InstallDir "$PROGRAMFILES64\${APP}"
RequestExecutionLevel admin
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!define MUI_ICON "..\folder2iso\folder2iso.ico"
!define MUI_UNICON "..\folder2iso\folder2iso.ico"
!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "..\LICENSE"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

VIProductVersion "${NUMVER}.0"
VIAddVersionKey "ProductName" "${APP}"
VIAddVersionKey "FileDescription" "${APP} installer"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "MIT License"

Function .onInit
  SetShellVarContext all
  SetRegView 64 ; the 64-bit registry, which 64-bit Explorer and the system PATH use
  ReadRegStr $0 HKLM "${UNINST_KEY}" "UninstallString"
  StrCmp $0 "" done
  ReadRegStr $1 HKLM "${UNINST_KEY}" "InstallLocation"
  ReadRegStr $2 HKLM "${UNINST_KEY}" "DisplayVersion"
  MessageBox MB_OKCANCEL|MB_ICONINFORMATION "${APP} $2 is installed. It will be uninstalled before ${APP} ${VERSION} is installed." /SD IDOK IDOK uninstall
  Abort
uninstall:
  ; _?= runs the old uninstaller in place so ExecWait really waits for it.
  ExecWait '$0 /S _?=$1' $3
  StrCmp $3 "0" +3
    MessageBox MB_OK|MB_ICONSTOP "Uninstalling ${APP} $2 failed (code $3). Setup cannot continue." /SD IDOK
    Abort
  Delete "$1\uninstall.exe"
  RMDir "$1"
  StrCpy $INSTDIR $1 ; reinstall where the user had it
done:
FunctionEnd

Function un.onInit
  SetShellVarContext all
  SetRegView 64
FunctionEnd

Section "Install"
  SetOutPath "$INSTDIR"
  File "/oname=folder2iso.exe" "${EXE}"
  File "..\folder2iso\folder2iso.ico"
  File "..\LICENSE"
  File "..\README.md"
  File "..\COMMANDS.md"
  WriteUninstaller "$INSTDIR\uninstall.exe"

  ; Right-click on selected folders: convert exactly those folders.
  WriteRegStr HKLM "${MENU_SELECTED}" "" "Convert to ISO"
  WriteRegStr HKLM "${MENU_SELECTED}" "Icon" "$INSTDIR\folder2iso.ico"
  WriteRegStr HKLM "${MENU_SELECTED}" "MultiSelectModel" "Player"
  WriteRegStr HKLM "${MENU_SELECTED}\command" "" '"$INSTDIR\folder2iso.exe" shell --selected "%1"'
  ; Right-click on the empty area inside a folder: convert every subfolder.
  WriteRegStr HKLM "${MENU_INSIDE}" "" "Convert all subfolders to ISO"
  WriteRegStr HKLM "${MENU_INSIDE}" "Icon" "$INSTDIR\folder2iso.ico"
  WriteRegStr HKLM "${MENU_INSIDE}\command" "" '"$INSTDIR\folder2iso.exe" shell --source "%V"'

  InitPluginsDir
  File "/oname=$PLUGINSDIR\path.ps1" "path.ps1"
  nsExec::ExecToLog '"$SYSDIR\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -ExecutionPolicy Bypass -File "$PLUGINSDIR\path.ps1" -Dir "$INSTDIR"'
  Pop $0
  StrCmp $0 "0" +2
    DetailPrint "Warning: could not add $INSTDIR to PATH (exit $0)."
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000

  WriteRegStr HKLM "${UNINST_KEY}" "DisplayName" "${APP}"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${UNINST_KEY}" "Publisher" "Folder2Iso"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\folder2iso.ico"
  WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${UNINST_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  DeleteRegKey HKLM "${MENU_SELECTED}"
  DeleteRegKey HKLM "${MENU_INSIDE}"
  InitPluginsDir
  File "/oname=$PLUGINSDIR\path.ps1" "path.ps1"
  nsExec::ExecToLog '"$SYSDIR\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -ExecutionPolicy Bypass -File "$PLUGINSDIR\path.ps1" -Dir "$INSTDIR" -Remove'
  Pop $0
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000
  Delete "$INSTDIR\folder2iso.exe"
  Delete "$INSTDIR\folder2iso.ico"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\README.md"
  Delete "$INSTDIR\COMMANDS.md"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKLM "${UNINST_KEY}"
SectionEnd
