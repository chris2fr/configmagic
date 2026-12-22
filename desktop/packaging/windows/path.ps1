# path.ps1 add|remove DIR: add a folder to, or take it out of, the user's PATH.
# Reads and writes the registry value unexpanded, so entries such as %USERPROFILE%\bin stay as they are.
param([Parameter(Mandatory)][ValidateSet('add', 'remove')][string]$Action, [Parameter(Mandatory)][string]$Dir)
$ErrorActionPreference = 'Stop'
$key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment')
$old = [string]$key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
$parts = @($old -split ';' | Where-Object { $_ -ne '' })
$others = @($parts | Where-Object { $_.TrimEnd('\') -ne $Dir.TrimEnd('\') })
if ($Action -eq 'add') { $others += $Dir }
if (($others -join ';') -ne ($parts -join ';')) {
    $key.SetValue('Path', ($others -join ';'), [Microsoft.Win32.RegistryValueKind]::ExpandString)
}
$key.Close()
