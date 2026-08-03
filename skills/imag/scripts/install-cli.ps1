# Install imag CLI on Windows: prefer go install, else GitHub Release .exe
$ErrorActionPreference = 'Stop'
$Repo = 'BrendownFerreira/imag'
$Module = "github.com/$Repo/cmd/imag"

function Write-Log([string]$Message) { Write-Host $Message }

function Install-WithGo {
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) { return $false }
    Write-Log "Installing via: go install $Module@latest"
    & go install "$Module@latest"
    if ($LASTEXITCODE -ne 0) { return $false }
    return $true
}

function Install-FromRelease {
    $headers = @{ 'User-Agent' = 'imag-install-cli' }
    $tag = $null
    try {
        $latest = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers $headers
        $tag = $latest.tag_name
    } catch {
        $all = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases" -Headers $headers
        if ($all.Count -gt 0) { $tag = $all[0].tag_name }
    }
    if (-not $tag) { throw "Could not resolve a GitHub release tag for $Repo" }

    $name = "imag-$tag-windows-amd64.exe"
    $url = "https://github.com/$Repo/releases/download/$tag/$name"
    Write-Log "Downloading $url"

    $destDir = Join-Path $env:USERPROFILE '.local\bin'
    New-Item -ItemType Directory -Force -Path $destDir | Out-Null
    $dest = Join-Path $destDir 'imag.exe'
    $tmp = Join-Path $env:TEMP $name
    Invoke-WebRequest -Uri $url -OutFile $tmp -UseBasicParsing
    Copy-Item -Force $tmp $dest
    Remove-Item -Force $tmp -ErrorAction SilentlyContinue

    Write-Log "Installed: $dest"
    Write-Log "If imag is not found, add $destDir to User PATH or run: & '$dest' -install-path"
    return $dest
}

if (Install-WithGo) {
    Write-Log 'go install finished.'
} else {
    Write-Log 'go not available; using GitHub Releases…'
    Install-FromRelease | Out-Null
}

if (Get-Command imag -ErrorAction SilentlyContinue) {
    Write-Log '--- imag -version ---'
    & imag -version
    Write-Log '--- imag -check-path ---'
    & imag -check-path
} else {
    $fallback = Join-Path $env:USERPROFILE '.local\bin\imag.exe'
    if (Test-Path $fallback) {
        Write-Log "PATH not updated in this shell. Binary at: $fallback"
        & $fallback -version
    }
}

Write-Log 'Done.'
