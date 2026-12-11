# Adds or removes the install directory in the system PATH, keeping the raw REG_EXPAND_SZ value
# (so entries like %SystemRoot%\system32 are not expanded) and without NSIS's 1024-character string limit.
param([Parameter(Mandatory)][string]$Dir, [switch]$Remove)
$key = [Microsoft.Win32.Registry]::LocalMachine.OpenSubKey('SYSTEM\CurrentControlSet\Control\Session Manager\Environment', $true)
$old = [string]$key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
$parts = @($old -split ';' | Where-Object { $_ -and $_.TrimEnd('\') -ine $Dir.TrimEnd('\') })
if (-not $Remove) { $parts += $Dir }
$new = $parts -join ';'
if ($new -ne $old) { $key.SetValue('Path', $new, [Microsoft.Win32.RegistryValueKind]::ExpandString) }
$key.Close()
