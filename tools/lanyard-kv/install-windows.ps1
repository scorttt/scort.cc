# Registers a logon task that runs lanyard-kv.exe (built by build.ps1). Re-run to update; remove with:
#   Unregister-ScheduledTask -TaskName lanyard-kv -Confirm:$false
$action = New-ScheduledTaskAction -Execute (Join-Path $PSScriptRoot "lanyard-kv.exe") -WorkingDirectory $PSScriptRoot
$trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
# default time limit is 3 days, which would kill it
$settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
    -RestartCount 999 -RestartInterval (New-TimeSpan -Minutes 1)

Stop-ScheduledTask -TaskName lanyard-kv -ErrorAction SilentlyContinue
Register-ScheduledTask -TaskName lanyard-kv -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
Start-ScheduledTask -TaskName lanyard-kv
Write-Host "lanyard-kv installed and started"
