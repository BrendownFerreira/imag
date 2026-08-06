# Install imag CLI on Windows: go install (+ PATH sync) or GitHub Release .exe
$ErrorActionPreference = 'Stop'
$Repo = 'BrendownFerreira/imag'
$Module = "github.com/$Repo/cmd/imag"

function Write-Log([string]$Message) { Write-Host $Message }

function Get-GoBinImag {
    $gopath = (& go env GOPATH 2>$null | Out-String).Trim()
    if (-not $gopath) { return $null }
    # first GOPATH entry only
    if ($gopath.Contains(';')) { $gopath = $gopath.Split(';')[0] }
    $p = Join-Path $gopath "bin\imag.exe"
    if (Test-Path $p) { return $p }
    return $null
}

function Get-PreferredGobin {
    # If a user bin is already on PATH and writable, install THERE so `imag` updates in place.
    $candidates = @(
        (Join-Path $env:USERPROFILE '.local\bin'),
        (Join-Path $env:USERPROFILE 'bin'),
        (Join-Path $env:USERPROFILE 'go\bin')
    )
    $pathParts = @($env:Path -split ';' | ForEach-Object { $_.Trim().TrimEnd('\') } | Where-Object { $_ })
    foreach ($dir in $candidates) {
        $dirNorm = $dir.TrimEnd('\')
        $onPath = $false
        foreach ($p in $pathParts) {
            if ([string]::Equals($p, $dirNorm, [System.StringComparison]::OrdinalIgnoreCase)) {
                $onPath = $true
                break
            }
        }
        if (-not $onPath) { continue }
        try {
            New-Item -ItemType Directory -Force -Path $dir | Out-Null
            $probe = Join-Path $dir '.imag-write-test'
            Set-Content -Path $probe -Value 'ok' -ErrorAction Stop
            Remove-Item -Force $probe -ErrorAction SilentlyContinue
            return $dir
        } catch {
            continue
        }
    }
    return $null
}

function Install-WithGo {
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) { return $false }

    $gobin = Get-PreferredGobin
    if ($gobin) {
        Write-Log "GOBIN=$gobin (user bin already on PATH — go install updates the command in place)"
        $env:GOBIN = $gobin
    } else {
        Write-Log "GOBIN not forced; go install → `$(go env GOPATH)\bin"
        Remove-Item Env:GOBIN -ErrorAction SilentlyContinue
    }

    Write-Log "Installing via: go install $Module@latest"
    & go install "$Module@latest"
    if ($LASTEXITCODE -ne 0) { return $false }

    # Always try to refresh PATH copy from the binary we just installed.
    $fresh = $null
    if ($env:GOBIN) {
        $cand = Join-Path $env:GOBIN 'imag.exe'
        if (Test-Path $cand) { $fresh = $cand }
    }
    if (-not $fresh) { $fresh = Get-GoBinImag }
    if ($fresh) {
        Write-Log "Syncing global PATH entry from: $fresh"
        & $fresh -install-path -yes
        if ($LASTEXITCODE -ne 0) {
            Write-Log "Warning: -install-path failed (exit $LASTEXITCODE). Run manually: & '$fresh' -install-path -yes"
        }
    } else {
        Write-Log "Warning: could not find imag.exe after go install"
    }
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
    & $dest -install-path -yes
    return $dest
}

if (Install-WithGo) {
    Write-Log 'go install + PATH sync finished.'
} else {
    Write-Log 'go not available; using GitHub Releases…'
    Install-FromRelease | Out-Null
}

Write-Log '--- imag -version ---'
if (Get-Command imag -ErrorAction SilentlyContinue) {
    & imag -version
    Write-Log '--- imag -check-path ---'
    & imag -check-path
} else {
    $fallback = Get-GoBinImag
    if (-not $fallback) { $fallback = Join-Path $env:USERPROFILE '.local\bin\imag.exe' }
    if (Test-Path $fallback) {
        Write-Log "PATH not updated in this shell. Binary at: $fallback"
        & $fallback -version
        & $fallback -check-path
    }
}

Write-Log 'Done.'
