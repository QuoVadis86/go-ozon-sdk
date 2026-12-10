$ErrorActionPreference = 'Stop'

$repo = 'QuoVadis86/go-ozon-sdk'
$release = Invoke-RestMethod -Uri "https://api.github.com/repos/$repo/releases/latest" -TimeoutSec 300
$tag = [string]$release.tag_name
if ($tag -notmatch '^v[0-9]+\.[0-9]+\.[0-9]+$') {
    throw "Invalid latest release version: $tag"
}

$architecture = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()
switch ($architecture) {
    'X64' { $arch = 'amd64' }
    'Arm64' { $arch = 'arm64' }
    default { throw "Unsupported Windows CPU architecture: $architecture" }
}

$archive = "ozon-$tag-windows-$arch.zip"
$baseUrl = "https://github.com/$repo/releases/download/$tag"
$workDir = Join-Path ([System.IO.Path]::GetTempPath()) ("ozon-install-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $workDir | Out-Null
try {
    $checksumsPath = Join-Path $workDir 'checksums.txt'
    $archivePath = Join-Path $workDir $archive
    Invoke-WebRequest -Uri "$baseUrl/checksums.txt" -OutFile $checksumsPath -UseBasicParsing -TimeoutSec 300
    Invoke-WebRequest -Uri "$baseUrl/$archive" -OutFile $archivePath -UseBasicParsing -TimeoutSec 300

    $expected = @()
    foreach ($line in Get-Content $checksumsPath) {
        if ($line -match '^([0-9a-fA-F]{64})\s+\*?(?:\./)?(.+)$' -and $Matches[2] -ceq $archive) {
            $expected += $Matches[1]
        }
    }
    if ($expected.Count -ne 1) {
        throw "Missing or duplicate SHA-256 checksum for $archive"
    }
    $actual = (Get-FileHash -Path $archivePath -Algorithm SHA256).Hash
    if ($actual -ine $expected[0]) {
        throw "SHA-256 checksum mismatch for $archive"
    }

    $extractDir = Join-Path $workDir 'extracted'
    Expand-Archive -Path $archivePath -DestinationPath $extractDir
    $files = @(Get-ChildItem -LiteralPath $extractDir -Recurse -File)
    if ($files.Count -ne 1 -or $files[0].FullName -cne (Join-Path $extractDir 'ozon.exe')) {
        throw 'Release archive must contain only ozon.exe'
    }

    $installDir = if ($env:OZON_INSTALL_DIR) { $env:OZON_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\ozon' }
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
    $installDir = (Resolve-Path -LiteralPath $installDir).Path
    Copy-Item -LiteralPath $files[0].FullName -Destination (Join-Path $installDir 'ozon.exe') -Force
    Write-Host "Installed ozon $tag to $(Join-Path $installDir 'ozon.exe')"

    $pathEntries = @($env:Path -split ';' | Where-Object { $_ })
    if ($installDir -notin $pathEntries) {
        $env:Path = "$env:Path;$installDir"
    }
    if (-not $env:OZON_INSTALL_DIR) {
        $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
        $userEntries = @($userPath -split ';' | Where-Object { $_ })
        if ($installDir -notin $userEntries) {
            [Environment]::SetEnvironmentVariable('Path', (($userEntries + $installDir) -join ';'), 'User')
            Write-Host 'Added ozon to your user PATH. New terminals can run ozon directly.'
        }
    } elseif ($installDir -notin $pathEntries) {
        Write-Host "Add $installDir to your user PATH for future terminals."
    }
} finally {
    Remove-Item -LiteralPath $workDir -Recurse -Force -ErrorAction SilentlyContinue
}
