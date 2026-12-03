$ErrorActionPreference = 'Stop'
$projectDir = Split-Path -Parent $PSScriptRoot
$compiler = Join-Path $env:WINDIR 'Microsoft.NET\Framework64\v4.0.30319\csc.exe'
if (-not (Test-Path -LiteralPath $compiler)) {
    $compiler = Join-Path $env:WINDIR 'Microsoft.NET\Framework\v4.0.30319\csc.exe'
}
if (-not (Test-Path -LiteralPath $compiler)) { throw 'Windows .NET Framework C# compiler not found.' }
$launcherName = [string]::Concat([char]0x542F, [char]0x52A8, [char]0x5723, [char]0x8BDE, [char]0x6811, '.exe')
$outputPath = Join-Path $projectDir $launcherName
$sourcePath = Join-Path $PSScriptRoot 'ChristmasTree.cs'
& $compiler /nologo /target:exe /platform:anycpu /optimize+ /codepage:65001 /reference:System.Core.dll "/out:$outputPath" $sourcePath
if ($LASTEXITCODE -ne 0) { throw 'Launcher compilation failed.' }
Write-Output "Built $outputPath"
