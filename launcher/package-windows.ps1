param([string]$Destination)
$ErrorActionPreference = 'Stop'
$projectDir = Split-Path -Parent $PSScriptRoot
& (Join-Path $PSScriptRoot 'build-windows.ps1')
if (-not $Destination) { $Destination = Join-Path $projectDir 'release\christmas-tree-windows.zip' }
$Destination = [IO.Path]::GetFullPath($Destination)
New-Item -ItemType Directory -Path (Split-Path -Parent $Destination) -Force | Out-Null
$releaseBase = Join-Path $projectDir 'release'
New-Item -ItemType Directory -Path $releaseBase -Force | Out-Null
$staging = Join-Path $releaseBase ('staging-' + [Guid]::NewGuid().ToString('N'))
$package = Join-Path $staging 'ChristmasTree'
New-Item -ItemType Directory -Path $package -Force | Out-Null
try {
    $launcherName = [string]::Concat([char]0x542F, [char]0x52A8, [char]0x5723, [char]0x8BDE, [char]0x6811, '.exe')
    foreach ($name in @($launcherName, 'index.html', 'photos.json', 'LICENSE', 'vendor')) {
        Copy-Item -LiteralPath (Join-Path $projectDir $name) -Destination $package -Recurse
    }
    New-Item -ItemType Directory -Path (Join-Path $package 'images') -Force | Out-Null
    $usageName = [string]::Concat([char]0x4F7F, [char]0x7528, [char]0x8BF4, [char]0x660E, '.txt')
    Copy-Item -LiteralPath (Join-Path $projectDir $usageName) -Destination $package
    Compress-Archive -LiteralPath $package -DestinationPath $Destination -CompressionLevel Optimal -Force
    Get-FileHash -LiteralPath $Destination -Algorithm SHA256 | Format-List
} finally {
    $resolvedBase = [IO.Path]::GetFullPath($releaseBase).TrimEnd('\') + '\'
    $resolvedStaging = [IO.Path]::GetFullPath($staging)
    if (-not $resolvedStaging.StartsWith($resolvedBase, [StringComparison]::OrdinalIgnoreCase)) {
        throw 'Refusing to clean a path outside the package staging directory.'
    }
    Remove-Item -LiteralPath $resolvedStaging -Recurse -Force
}
