# Installs the impulse-compute CLI (and `impulse` alias) from GitHub Releases on Windows,
# verifying the archive's SHA-256 against SHA256SUMS before installing.
#
# Usage:
#   irm https://impulsecompute.io/install.ps1 | iex
#   $env:IMPULSE_COMPUTE_VERSION="0.3.0"; irm https://impulsecompute.io/install.ps1 | iex

$ErrorActionPreference = "Stop"
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$Repo = "ImpulseHosting/impulse-compute-cli"
$InstallDir = if ($env:INSTALL_DIR) { $env:INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "ImpulseCompute\bin" }

$OsArch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
switch ($OsArch) {
  "x64"   { $Arch = "amd64" }
  "amd64" { $Arch = "amd64" }
  "arm64" { $Arch = "arm64" }
  default { throw "impulse-compute: unsupported Windows architecture: $OsArch" }
}

if ($env:IMPULSE_COMPUTE_VERSION) {
  $Ver = $env:IMPULSE_COMPUTE_VERSION.TrimStart("v")
} else {
  $Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ "User-Agent" = "impulse-compute-installer" }
  if (-not $Release.tag_name) {
    throw "impulse-compute: could not determine latest release version"
  }
  $Ver = $Release.tag_name.TrimStart("v")
}

$Archive = "impulse-compute_${Ver}_windows_${Arch}.zip"
$BaseUrl = "https://github.com/$Repo/releases/download/v${Ver}"

$TmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("impulse-compute-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $TmpDir -Force | Out-Null

try {
  $ArchivePath = Join-Path $TmpDir $Archive
  $SumsPath = Join-Path $TmpDir "SHA256SUMS"

  Write-Host "Downloading $Archive..."
  Invoke-WebRequest -Uri "$BaseUrl/$Archive" -OutFile $ArchivePath -UseBasicParsing
  Invoke-WebRequest -Uri "$BaseUrl/SHA256SUMS" -OutFile $SumsPath -UseBasicParsing

  $Expected = $null
  foreach ($Line in (Get-Content $SumsPath)) {
    if ($Line -match '^([0-9a-fA-F]{64})\s+\*?(.+)$') {
      if ($Matches[2].Trim() -eq $Archive) {
        $Expected = $Matches[1].ToLowerInvariant()
        break
      }
    }
  }
  if (-not $Expected) {
    throw "impulse-compute: $Archive not found in SHA256SUMS"
  }

  $Actual = (Get-FileHash -Path $ArchivePath -Algorithm SHA256).Hash.ToLowerInvariant()
  if ($Actual -ne $Expected) {
    throw "impulse-compute: SHA-256 mismatch for $Archive (expected $Expected, got $Actual)"
  }

  $ExtractDir = Join-Path $TmpDir "extract"
  Expand-Archive -Path $ArchivePath -DestinationPath $ExtractDir -Force

  New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
  $BinSrc = Join-Path $ExtractDir "impulse-compute.exe"
  if (-not (Test-Path $BinSrc)) {
    throw "impulse-compute: impulse-compute.exe missing from archive"
  }

  $TargetMain = Join-Path $InstallDir "impulse-compute.exe"
  $TargetAlias = Join-Path $InstallDir "impulse.exe"
  Copy-Item -Path $BinSrc -Destination $TargetMain -Force
  Copy-Item -Path $BinSrc -Destination $TargetAlias -Force

  $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
  $PathEntries = @()
  if ($UserPath) { $PathEntries = $UserPath.Split(";") | Where-Object { $_ -ne "" } }
  if ($PathEntries -notcontains $InstallDir) {
    $NewPath = if ($UserPath) { "$UserPath;$InstallDir" } else { $InstallDir }
    [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
    Write-Host "Added $InstallDir to your user PATH."
  }
  if (($env:PATH -split ";") -notcontains $InstallDir) {
    $env:PATH = "$InstallDir;$env:PATH"
  }

  Write-Host "Installed impulse-compute $Ver (windows/$Arch) to $TargetMain (alias: $TargetAlias)"
  Write-Host "Run 'impulse login --browser' or 'impulse-compute login --browser' to sign in."
} finally {
  Remove-Item -Path $TmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
