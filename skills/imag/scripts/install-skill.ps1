# Copy skills/imag into Claude / Grok / generic agent skill directories.
param(
    [ValidateSet('User', 'Project')]
    [string]$Scope = 'User'
)

$ErrorActionPreference = 'Stop'
$SkillSrc = Resolve-Path (Join-Path $PSScriptRoot '..')
$Name = Split-Path $SkillSrc -Leaf

if (-not (Test-Path (Join-Path $SkillSrc 'SKILL.md'))) {
    throw "SKILL.md not found in $SkillSrc"
}

$targets = @()
if ($Scope -eq 'Project') {
    $root = (Get-Location).Path
    $targets += @(
        (Join-Path $root ".claude\skills\$Name"),
        (Join-Path $root ".grok\skills\$Name"),
        (Join-Path $root ".agents\skills\$Name")
    )
} else {
    $userHome = $env:USERPROFILE
    if (-not $userHome) { $userHome = $env:HOME }
    $targets += @(
        (Join-Path $userHome ".claude\skills\$Name"),
        (Join-Path $userHome ".grok\skills\$Name"),
        (Join-Path $userHome ".agents\skills\$Name")
    )
}

function Copy-Skill([string]$Dest) {
    if (Test-Path $Dest) { Remove-Item -Recurse -Force $Dest }
    New-Item -ItemType Directory -Force -Path $Dest | Out-Null
    Copy-Item -Path (Join-Path $SkillSrc '*') -Destination $Dest -Recurse -Force
    Write-Host "Installed skill → $Dest"
}

foreach ($t in $targets) {
    Copy-Skill $t
}

$versionFile = Join-Path (Split-Path (Split-Path $SkillSrc -Parent) -Parent) 'VERSION'
if (-not (Test-Path $versionFile)) {
    $versionFile = Join-Path (Split-Path $SkillSrc -Parent) 'VERSION'
}
if (Test-Path $versionFile) {
    Write-Host "Repo VERSION: $((Get-Content $versionFile -Raw).Trim())"
}

Write-Host "Scope: $Scope"
Write-Host "Source: $SkillSrc"
Write-Host 'Done. Restart agent session or reload skills if needed.'
