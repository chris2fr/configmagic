# test-installer.ps1 -Arch amd64|arm64: install silently, check, uninstall. For CI (changes the user's PATH).
param([Parameter(Mandatory)][string]$Arch)
$ErrorActionPreference = 'Stop'
$setup = (Resolve-Path "dist/ConfigMagic-windows-$Arch-setup.exe").Path
$dir = Join-Path $env:LOCALAPPDATA 'Programs\ConfigMagic'
function UserPath { [Environment]::GetEnvironmentVariable('Path', 'User') }
function Check($ok, $what) { if (-not $ok) { throw "installer test failed: $what" } else { "ok: $what" } }

$before = UserPath
$p = Start-Process -FilePath $setup -ArgumentList '/S' -Wait -PassThru
Check ($p.ExitCode -eq 0) 'installs silently'
Check (Test-Path "$dir\ConfigMagic.exe") 'the app is there'
Check (Test-Path "$dir\uninstall.exe") 'the uninstaller is there'
Check (Test-Path "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\ConfigMagic.lnk") 'Start menu shortcut'
Check (Test-Path 'HKCU:\Software\Classes\configmagic\shell\open\command') 'configmagic:// is registered'
Check (Test-Path "$dir\bin\configmagic.exe") 'the command line program is there'
Check ((UserPath) -split ';' -contains "$dir\bin") 'its folder is on PATH'
if ($Arch -eq 'amd64') {
    & "$dir\bin\configmagic.exe" version
    Check ($LASTEXITCODE -eq 0) 'the command line program runs'
}
# _?= keeps the uninstaller in place, so -Wait really waits for it
$p = Start-Process -FilePath "$dir\uninstall.exe" -ArgumentList '/S', "_?=$dir" -Wait -PassThru
Check ($p.ExitCode -eq 0) 'uninstalls silently'
Check (-not (Test-Path "$dir\ConfigMagic.exe")) 'the app is gone'
Check (-not (Test-Path 'HKCU:\Software\Classes\configmagic')) 'the link handler is gone'
Check ((UserPath) -split ';' -notcontains "$dir\bin") 'PATH is cleaned up'
Check (((UserPath) -split ';' | Where-Object { $_ }).Count -eq ($before -split ';' | Where-Object { $_ }).Count) 'the rest of PATH is as before'
