# Initialization of paths based on developer constants
$PersistenceDir = Join-Path $env:LOCALAPPDATA "Programs\CrashReporter"
$PersistenceName = "CrashReporter.exe"
$HiddenPath = Join-Path $PersistenceDir $PersistenceName
$StartupLnk = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\Startup\CrashReporter.lnk"

Write-Output "[*] Starting safe cleanup of Windows..."

# ==========================================
# 1. KILL PROCESSES
# ==========================================
Write-Output "[*] Stopping malicious processes..."

Get-Process | Where-Object { $_.Name -eq "CrashReporter" -or ($_.Path -and $_.Path -ieq $HiddenPath) } | ForEach-Object {
    Write-Output "[+] Terminating: $($_.Name) (PID: $($_.Id))"
    Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
}

Get-Process | Where-Object { $_.Name -eq "Billy" } | ForEach-Object {
    Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
}

Start-Sleep -Milliseconds 500

# ==========================================
# 2. CLEAN REGISTRY (Run, RunOnce, Terminal Server load)
# ==========================================
Write-Output "[*] Cleaning autostart registry entries..."

$RunKeys = @(
    "HKCU:\Software\Microsoft\Windows\CurrentVersion\Run",
    "HKCU:\Software\Microsoft\Windows\CurrentVersion\RunOnce",
    "HKCU:\Software\Microsoft\Windows NT\CurrentVersion\Windows"
)
$TargetValues = @("CrashReporter Update", "CrashReporter", "CrashReporterUpdate", "load")

foreach ($Key in $RunKeys) {
    if (Test-Path $Key) {
        foreach ($Value in $TargetValues) {
            $RegProp = Get-ItemProperty -Path $Key -Name $Value -ErrorAction SilentlyContinue
            if ($null -ne $RegProp -and $RegProp.$Value -like "*CrashReporter*") {
                Write-Output "[+] Removing registry value: $Key -> $Value"
                Remove-ItemProperty -Path $Key -Name $Value -ErrorAction SilentlyContinue
            }
        }
    }
}

# ==========================================
# 3. CLEAN COM HIJACKING & SHELL EXTENSION
# ==========================================
Write-Output "[*] Restoring COM classes and context menu..."

$CLSIDs = @("{01575CFE-9A55-4003-A5E1-F38D1EBDCBE1}", "{373984C9-B845-449B-91E7-45AC83036ADE}")
foreach ($Clsid in $CLSIDs) {
    $ComPath = "HKCU:\Software\Classes\CLSID\$Clsid"
    if (Test-Path $ComPath) {
        Write-Output "[+] Removing hijacked COM class: $Clsid"
        Remove-Item -Path $ComPath -Recurse -Force -ErrorAction SilentlyContinue
    }
}

$ShellPath = "HKCU:\Software\Classes\*\shell\OpenWithCrashReporter"
if (Test-Path $ShellPath) {
    Write-Output "[+] Removing fake shell extension..."
    Remove-Item -Path $ShellPath -Recurse -Force -ErrorAction SilentlyContinue
}

# ==========================================
# 4. REMOVE STARTUP SHORTCUT
# ==========================================
Write-Output "[*] Cleaning Startup folder..."
if (Test-Path -LiteralPath $StartupLnk) {
    Write-Output "[+] Removing startup shortcut: $StartupLnk"
    Set-ItemProperty -LiteralPath $StartupLnk -Name Attributes -Value "Normal" -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $StartupLnk -Force -ErrorAction SilentlyContinue
}

# ==========================================
# 5. REMOVE MALICIOUS BINARIES
# ==========================================
Write-Output "[*] Removing program files..."

if (Test-Path -LiteralPath $HiddenPath) {
    Set-ItemProperty -LiteralPath $HiddenPath -Name Attributes -Value "Normal" -ErrorAction SilentlyContinue
    Write-Output "[+] Deleting hidden binary: $HiddenPath"
    Remove-Item -LiteralPath $HiddenPath -Force -ErrorAction SilentlyContinue
}

if (Test-Path -LiteralPath $PersistenceDir) {
    $Leftovers = Get-ChildItem -LiteralPath $PersistenceDir -Force -ErrorAction SilentlyContinue
    if ($null -eq $Leftovers -or $Leftovers.Count -eq 0) {
        Remove-Item -LiteralPath $PersistenceDir -Force -ErrorAction SilentlyContinue
    }
}

$TempCopy = Join-Path $env:TEMP "CrashReporter.exe"
if (Test-Path -LiteralPath $TempCopy) {
    Write-Output "[+] Deleting temp copy: $TempCopy"
    Remove-Item -LiteralPath $TempCopy -Force -ErrorAction SilentlyContinue
}

$TempUpdateDir = "$env:TEMP\WindowsUpdate"
if (Test-Path $TempUpdateDir) {
    Write-Output "[+] Clearing migration folder in Temp..."
    Remove-Item -Path $TempUpdateDir -Recurse -Force -ErrorAction SilentlyContinue
}

Write-Output "[+] System is completely clean!"
Write-Output "[!] NOTE: if the agent watchdog was running, it may restore registry/files. Kill all CrashReporter processes and re-run if artifacts reappear."