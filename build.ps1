$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Push-Location $root
try {
    New-Item -ItemType Directory -Force -Path 'bin' | Out-Null

    $commands = @(
        'viper',
        'viperui',
        'agcheck',
        'fanproto',
        'winkey'
    )

    # viperui 是图形程序，用 windowsgui 子系统，双击时不会弹出控制台窗口；其余是命令行工具。
    $guiCommands = @('viperui')

    foreach ($name in $commands) {
        $goArgs = @('build', '-o', "bin/$name.exe")
        if ($guiCommands -contains $name) {
            $goArgs += @('-ldflags', '-H windowsgui')
        }
        $goArgs += "./cmd/$name"
        & go @goArgs
        if ($LASTEXITCODE -ne 0) {
            throw "构建 $name 失败"
        }
        Write-Host "built bin/$name.exe"
    }
}
finally {
    Pop-Location
}
