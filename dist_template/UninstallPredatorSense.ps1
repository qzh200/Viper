# 卸载本机的 PredatorSense 组件：Microsoft Store 版应用、PredatorSense Installer
# （Burn 引导安装器）以及它留下的 MSI 组件（PredatorSense Config / Prerequisites）。
#
# 用法：由「卸载 PredatorSense 全家桶 (右键管理员运行).bat」以管理员身份调用，
# 也可以手动执行：powershell -ExecutionPolicy Bypass -File .\UninstallPredatorSense.ps1
# 预览（不删除任何东西）：powershell -ExecutionPolicy Bypass -File .\UninstallPredatorSense.ps1 -DryRun
[CmdletBinding()]
param(
    [switch]$DryRun
)

$ErrorActionPreference = 'Stop'

# 直接运行（不经过 .bat 的 chcp 65001）时也按 UTF-8 输出中文。
try { [Console]::OutputEncoding = [Text.Encoding]::UTF8 } catch { }

$appxName = 'ULICTekInc.PredatorSenseforNotebook'
$bundleName = 'PredatorSense Installer'
$uninstallRoots = @(
    'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*',
    'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*',
    'HKCU:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*'
)

function Write-Step([string]$Text) {
    Write-Host ''
    Write-Host "== $Text" -ForegroundColor Cyan
}

function Test-Admin {
    $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
    $principal = New-Object Security.Principal.WindowsPrincipal($identity)
    return $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
}

function Get-PredatorEntries {
    Get-ItemProperty $uninstallRoots -ErrorAction SilentlyContinue |
        Where-Object { $_.DisplayName -like 'PredatorSense*' }
}

function Get-ProductCode([string]$Command) {
    $match = [regex]::Match([string]$Command,
        '\{[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}\}')
    if ($match.Success) { return $match.Value }
    return ''
}

function Get-StorePackages {
    try {
        return @(Get-AppxPackage -Name $appxName -AllUsers -ErrorAction Stop)
    }
    catch {
        return @(Get-AppxPackage -Name $appxName -ErrorAction SilentlyContinue)
    }
}

function Split-Command([string]$Command) {
    if ($Command -match '^\s*"([^"]+)"\s*(.*)$') {
        return @($matches[1], $matches[2].Trim())
    }
    if ($Command -match '^\s*(\S+)\s*(.*)$') {
        return @($matches[1], $matches[2].Trim())
    }
    return @('', '')
}

if (-not $DryRun -and -not (Test-Admin)) {
    throw '请以管理员身份运行此脚本。'
}

Write-Host ''
Write-Host '==================================================='
Write-Host '     卸载 PredatorSense（商店版 / 安装器 / MSI 组件）'
Write-Host '==================================================='
Write-Host '只会移除 PredatorSense 自身的应用与组件，不会卸载 Viper。'
Write-Host '想先看会删什么，可在终端运行：命令行加上 -DryRun'

Write-Step '当前状态'
$entries = @(Get-PredatorEntries)
$packages = @(Get-StorePackages)

if ($packages.Count -eq 0 -and $entries.Count -eq 0) {
    Write-Host '没有找到 PredatorSense，可能已经卸载干净。'
    return
}

foreach ($package in $packages) {
    Write-Host ('  Store 应用 : {0} {1}' -f $package.Name, $package.Version)
}
foreach ($entry in $entries) {
    Write-Host ('  桌面组件   : {0} {1}  {2}' -f $entry.DisplayName, $entry.DisplayVersion, $entry.PSChildName)
}

if ($DryRun) {
    Write-Host ''
    Write-Host '预览模式：以上组件会被卸载，不会执行任何删除。' -ForegroundColor Yellow
    return
}

Write-Step '关闭 PredatorSense 进程'
$processes = @(Get-Process -Name 'PredatorSense*' -ErrorAction SilentlyContinue)
if ($processes.Count -eq 0) {
    Write-Host '  没有正在运行的 PredatorSense 进程。'
}
foreach ($process in $processes) {
    try {
        Stop-Process -Id $process.Id -Force -ErrorAction Stop
        Write-Host ('  已结束 {0}（PID {1}）' -f $process.ProcessName, $process.Id)
    }
    catch {
        Write-Host ('  结束 {0} 失败：{1}' -f $process.ProcessName, $_.Exception.Message) -ForegroundColor Yellow
    }
}

Write-Step '卸载 Microsoft Store 版 PredatorSense'
if ($packages.Count -eq 0) {
    Write-Host '  未安装。'
}
foreach ($package in $packages) {
    try {
        Remove-AppxPackage -Package $package.PackageFullName -AllUsers -ErrorAction Stop
        Write-Host ('  已卸载 {0}' -f $package.PackageFullName)
    }
    catch {
        Write-Host ('  卸载 {0} 失败：{1}' -f $package.PackageFullName, $_.Exception.Message) -ForegroundColor Yellow
    }
}

try {
    $provisioned = @(Get-AppxProvisionedPackage -Online -ErrorAction Stop |
        Where-Object { $_.DisplayName -like '*PredatorSense*' -or $_.PackageName -like '*PredatorSense*' })
    foreach ($package in $provisioned) {
        Remove-AppxProvisionedPackage -Online -PackageName $package.PackageName -ErrorAction Stop | Out-Null
        Write-Host ('  已移除预装包 {0}' -f $package.PackageName)
    }
}
catch {
    Write-Host ('  检查预装包失败（可忽略）：{0}' -f $_.Exception.Message) -ForegroundColor Yellow
}

Write-Step '卸载 PredatorSense Installer'
$bundle = $entries | Where-Object { $_.DisplayName -eq $bundleName } | Select-Object -First 1
if (-not $bundle) {
    Write-Host '  未安装。'
}
else {
    $command = $bundle.QuietUninstallString
    if (-not $command) { $command = $bundle.UninstallString }
    $parts = Split-Command ([string]$command)
    if (-not $parts[0] -or -not (Test-Path -LiteralPath $parts[0])) {
        Write-Host '  注册表里的卸载程序不存在，跳过。' -ForegroundColor Yellow
    }
    else {
        Write-Host ('  执行：{0} {1}' -f $parts[0], $parts[1])
        $process = Start-Process -FilePath $parts[0] -ArgumentList $parts[1] -Wait -PassThru
        Write-Host ('  安装器退出码 {0}' -f $process.ExitCode)
    }
}

Write-Step '清理 PredatorSense 的 MSI 组件'
$leftovers = @(Get-PredatorEntries | Where-Object { $_.DisplayName -ne $bundleName })
if ($leftovers.Count -eq 0) {
    Write-Host '  没有剩余组件。'
}
foreach ($entry in $leftovers) {
    $productCode = Get-ProductCode $entry.UninstallString
    if (-not $productCode) {
        Write-Host ('  {0}：不是 MSI 组件，跳过' -f $entry.DisplayName) -ForegroundColor Yellow
        continue
    }
    $process = Start-Process msiexec.exe -ArgumentList '/x', $productCode, '/qn', '/norestart' -Wait -PassThru
    switch ($process.ExitCode) {
        0 { Write-Host ('  已卸载 {0}（{1}）' -f $entry.DisplayName, $productCode) }
        1605 { Write-Host ('  {0} 已经不在了' -f $entry.DisplayName) }
        3010 { Write-Host ('  已卸载 {0}，需要重启才能完成' -f $entry.DisplayName) -ForegroundColor Yellow }
        default {
            Write-Host ('  卸载 {0} 失败，退出码 {1}' -f $entry.DisplayName, $process.ExitCode) -ForegroundColor Yellow
        }
    }
}

Write-Step '结果'
$remainingPackages = @(Get-StorePackages)
$remainingEntries = @(Get-PredatorEntries)
if ($remainingPackages.Count -eq 0 -and $remainingEntries.Count -eq 0) {
    Write-Host 'PredatorSense 已卸载干净。' -ForegroundColor Green
}
else {
    foreach ($package in $remainingPackages) {
        Write-Host ('  仍然存在：{0}' -f $package.PackageFullName) -ForegroundColor Yellow
    }
    foreach ($entry in $remainingEntries) {
        Write-Host ('  仍然存在：{0}' -f $entry.DisplayName) -ForegroundColor Yellow
    }
    Write-Host '如果上面的条目仍在，请重启后再运行一次本脚本。' -ForegroundColor Yellow
}

Write-Host ''
Write-Host '提示：官方卸载器可能移除了 AASSvc / AcerLightingService，Viper 需要它们。' -ForegroundColor Yellow
Write-Host '      如要继续使用 Viper，请重新运行「安装原厂核心服务 (右键管理员运行).bat」'
