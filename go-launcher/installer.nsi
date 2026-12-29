Unicode True

!include "MUI2.nsh"

Name "Qamal 3D"
OutFile "Qamal-3D-Setup.exe"
InstallDir "$LOCALAPPDATA\Programs\Qamal 3D"
InstallDirRegKey HKCU "Software\Qamal 3D" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma

!define MUI_ICON "icon.ico"
!define MUI_UNICON "icon.ico"
!define MUI_ABORTWARNING

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\Qamal-3D.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Qamal 3D ойынын іске қосу"
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"

Section "Qamal 3D" SecMain
  SetOutPath "$INSTDIR"
  File "Qamal-3D.exe"
  File "icon.ico"

  WriteUninstaller "$INSTDIR\Uninstall.exe"

  WriteRegStr HKCU "Software\Qamal 3D" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Qamal3D" "DisplayName" "Qamal 3D"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Qamal3D" "DisplayVersion" "5.0.0"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Qamal3D" "Publisher" "Qamal 3D"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Qamal3D" "DisplayIcon" "$INSTDIR\Qamal-3D.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Qamal3D" "UninstallString" "$INSTDIR\Uninstall.exe"
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Qamal3D" "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Qamal3D" "NoRepair" 1

  CreateDirectory "$SMPROGRAMS\Qamal 3D"
  CreateShortcut "$SMPROGRAMS\Qamal 3D\Qamal 3D.lnk" "$INSTDIR\Qamal-3D.exe" "" "$INSTDIR\icon.ico" 0
  CreateShortcut "$SMPROGRAMS\Qamal 3D\Uninstall Qamal 3D.lnk" "$INSTDIR\Uninstall.exe" "" "$INSTDIR\icon.ico" 0
  CreateShortcut "$DESKTOP\Qamal 3D.lnk" "$INSTDIR\Qamal-3D.exe" "" "$INSTDIR\icon.ico" 0
SectionEnd

Section "Uninstall"
  Delete "$DESKTOP\Qamal 3D.lnk"
  Delete "$SMPROGRAMS\Qamal 3D\Qamal 3D.lnk"
  Delete "$SMPROGRAMS\Qamal 3D\Uninstall Qamal 3D.lnk"
  RMDir "$SMPROGRAMS\Qamal 3D"

  Delete "$INSTDIR\Qamal-3D.exe"
  Delete "$INSTDIR\icon.ico"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"

  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Qamal3D"
  DeleteRegKey HKCU "Software\Qamal 3D"
SectionEnd
