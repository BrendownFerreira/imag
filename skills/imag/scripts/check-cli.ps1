# Verify imag CLI presence, PATH, and min version vs repo VERSION / skill metadata.
$ErrorActionPreference = 'Continue'
$SkillRoot = Resolve-Path (Join-Path $PSScriptRoot '..')
$RepoRoot = Resolve-Path (Join-Path $SkillRoot '..\..')
$versionFile = Join-Path $RepoRoot 'VERSION'
$min = $null
if (Test-Path $versionFile) { $min = (Get-Content $versionFile -Raw).Trim() }

Write-Host '=== which imag ==='
$cmd = Get-Command imag -ErrorAction SilentlyContinue
if (-not $cmd) {
    Write-Host 'FAIL: imag not on PATH'
    Write-Host 'Install: .\skills\imag\scripts\install-cli.ps1'
    exit 1
}
Write-Host $cmd.Source

Write-Host '=== imag -version ==='
& imag -version
$ver = (& imag -version 2>$null | Out-String).Trim()

Write-Host '=== imag -check-path ==='
& imag -check-path
Write-Host "check-path exit: $LASTEXITCODE"

if ($min) {
    Write-Host "=== min VERSION from repo: $min ==="
    if ($ver -and ($ver -ne $min) -and -not $ver.Contains($min.TrimStart('v'))) {
        Write-Host "WARN: running '$ver' — skill/repo expects around '$min'. Upgrade if flags fail."
    } else {
        Write-Host "OK: version looks aligned ($ver)"
    }
}

Write-Host 'Done.'
exit 0
