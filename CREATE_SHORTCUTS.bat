@echo off
color 0E
cls

echo.
echo =============================================
echo     KRISHI - Create Desktop Shortcuts
echo =============================================
echo.
echo This will create shortcuts on your desktop
echo for easy access to KRISHI!
echo.
pause

:: Get desktop path
set DESKTOP=%USERPROFILE%\Desktop

:: Create shortcut for main launcher
echo Creating START_FARMCHAIN shortcut...
powershell "$s=(New-Object -COM WScript.Shell).CreateShortcut('%DESKTOP%\🚀 Start KRISHI.lnk');$s.TargetPath='%~dp0START_FARMCHAIN.bat';$s.WorkingDirectory='%~dp0';$s.Save()"

:: Create shortcut for demo mode
echo Creating QUICK_DEMO shortcut...
powershell "$s=(New-Object -COM WScript.Shell).CreateShortcut('%DESKTOP%\⚡ KRISHI Demo.lnk');$s.TargetPath='%~dp0QUICK_DEMO.bat';$s.WorkingDirectory='%~dp0';$s.Save()"

:: Create shortcut for stop
echo Creating STOP shortcut...
powershell "$s=(New-Object -COM WScript.Shell).CreateShortcut('%DESKTOP%\🛑 Stop KRISHI.lnk');$s.TargetPath='%~dp0STOP_FARMCHAIN.bat';$s.WorkingDirectory='%~dp0';$s.Save()"

echo.
echo =============================================
echo    Shortcuts Created Successfully!
echo =============================================
echo.
echo Check your desktop for:
echo  🚀 Start KRISHI
echo  ⚡ KRISHI Demo
echo  🛑 Stop KRISHI
echo.
echo You can now launch KRISHI from desktop!
echo.
pause
