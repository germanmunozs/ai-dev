<#
.SYNOPSIS
Install ai-dev on Windows from a GitHub release, without Go or Git.

.DESCRIPTION
scripts/install.ps1 installs ai-dev.exe from a GitHub release. It runs on
Windows PowerShell 5.1 and PowerShell 7, needs no administrator rights,
verifies the archive against the release's SHA256SUMS and, when the GitHub
CLI is installed, its signed provenance attestation, and checks the
binary reports the version before installing it. It changes only
ai-dev.exe in the prefix: not the PATH, a profile, a configuration or a
credential (Feature 020, F020-FR-018, research R-18).

  powershell -ExecutionPolicy Bypass -File install.ps1 [-Version vX.Y.Z] [-Prefix <directory>]
  powershell -ExecutionPolicy Bypass -File install.ps1 -Uninstall [-Prefix <directory>]

Exit 0 on success, 1 on any failure, 2 on a usage error.

.PARAMETER Version
The release to install, vMAJOR.MINOR.PATCH; the latest release by default.

.PARAMETER Prefix
The directory of ai-dev.exe; %LOCALAPPDATA%\Programs\ai-dev by default.

.PARAMETER Uninstall
Remove ai-dev.exe from the prefix, only if it reports itself as ai-dev.
#>
[CmdletBinding()]
param(
    [string]$Version = '',
    [string]$Prefix = '',
    [switch]$Uninstall,
    [switch]$Help,
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Rest = @()
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$Repo = 'germanmunozs/ai-dev'
# The release source; tests point it at a local stand-in, as install.sh's.
$Releases = 'https://github.com/' + $Repo + '/releases'
if ($env:AI_DEV_RELEASES_URL) { $Releases = $env:AI_DEV_RELEASES_URL.TrimEnd('/') }

$Usage = @'
Install ai-dev from a GitHub release (Windows, amd64 or arm64).

  powershell -ExecutionPolicy Bypass -File install.ps1 [-Version vX.Y.Z] [-Prefix <directory>]
  powershell -ExecutionPolicy Bypass -File install.ps1 -Uninstall [-Prefix <directory>]

The default prefix is %LOCALAPPDATA%\Programs\ai-dev.
'@

# A failure, exit 1; a usage error, exit 2. Both end the script through
# the catch at the bottom, after the finally block has cleaned up.
$script:IsUsageError = $false
function Fail([string]$Message) { throw [System.InvalidOperationException]::new($Message) }
function UsageError([string]$Message) {
    $script:IsUsageError = $true
    throw [System.InvalidOperationException]::new($Message)
}
function Say([string]$Line) { [Console]::Out.WriteLine($Line) }

function Test-ReleaseVersion([string]$Value) { return $Value -cmatch '^v[0-9]+\.[0-9]+\.[0-9]+$' }

# Quote one value as a PowerShell single-quoted literal, for the PATH line
# shown to the person.
function Format-Literal([string]$Value) {
    # The regex escapes name the curly quotes PowerShell also ends a
    # literal at, so this file stays ASCII (Windows PowerShell 5.1 reads a
    # file without a BOM in the ANSI code page).
    return "'" + ($Value -replace '[''\u2018\u2019\u201A\u201B]', '$0$0') + "'"
}

function Get-Platform {
    $arch = ''
    try {
        $arch = [string][System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture
    } catch {
        $arch = ''
    }
    if (-not $arch) {
        $arch = $env:PROCESSOR_ARCHITECTURE
        if ($env:PROCESSOR_ARCHITEW6432) { $arch = $env:PROCESSOR_ARCHITEW6432 }
    }
    switch ($arch.ToUpperInvariant()) {
        { $_ -in 'X64', 'AMD64' } { return 'amd64' }
        'ARM64' { return 'arm64' }
        default { Fail ('unsupported architecture ' + $arch) }
    }
}

function Invoke-Download([string]$Url, [string]$OutFile) {
    Invoke-WebRequest -Uri $Url -OutFile $OutFile -UseBasicParsing -MaximumRedirection 10 | Out-Null
}

# Get-LatestVersion follows the redirect from /releases/latest to the tag
# page, without the rate-limited API, as install.sh does.
function Get-LatestVersion {
    try {
        $response = Invoke-WebRequest -Uri ($Releases + '/latest') -UseBasicParsing -MaximumRedirection 10
    } catch {
        Fail ('cannot reach ' + $Releases)
    }
    $final = ''
    $base = $response.BaseResponse
    if ($base.PSObject.Properties['ResponseUri'] -and $base.ResponseUri) {
        $final = $base.ResponseUri.AbsoluteUri
    } elseif ($base.PSObject.Properties['RequestMessage'] -and $base.RequestMessage) {
        $final = $base.RequestMessage.RequestUri.AbsoluteUri
    }
    $marker = $final.LastIndexOf('/tag/')
    if ($marker -lt 0) { Fail ('no release is published yet at ' + $Releases) }
    $tag = $final.Substring($marker + 5)
    if (-not (Test-ReleaseVersion $tag)) { Fail ('no release is published yet at ' + $Releases) }
    return $tag
}

# Test-AiDev reports whether path is ai-dev, by its version report.
function Test-AiDev([string]$Path, [string]$Want) {
    try {
        $out = & $Path version --format json 2>$null
        if ($LASTEXITCODE -ne 0) { return $false }
        $report = ($out -join "`n") | ConvertFrom-Json
        if ($report.schema_version -ne 'ai-dev.version/v1') { return $false }
        return (-not $Want) -or ($report.version -ceq $Want)
    } catch {
        return $false
    }
}

function Get-RandomName([string]$Kind) {
    return '.ai-dev.' + $Kind + '-' + [guid]::NewGuid().ToString('N').Substring(0, 16) + '.exe'
}

# Install-Binary puts staged in target's place as ai-dev update does on
# Windows (research R-17): a running ai-dev.exe can be renamed, not
# replaced, so it is renamed aside, the new file renamed in, and on failure
# the old one renamed back. The old file is removed when nothing runs it;
# otherwise the next ai-dev start removes it.
function Install-Binary([string]$Staged, [string]$Target) {
    if (-not (Test-Path -LiteralPath $Target)) {
        Move-Item -LiteralPath $Staged -Destination $Target
        return
    }
    $old = Join-Path (Split-Path -Parent $Target) (Get-RandomName 'old')
    Move-Item -LiteralPath $Target -Destination $old
    try {
        Move-Item -LiteralPath $Staged -Destination $Target
    } catch {
        $reason = $_.Exception.Message
        try {
            Move-Item -LiteralPath $old -Destination $Target
        } catch {
            throw ($reason + '; the previous ai-dev.exe is ' + $old + ': rename it to ai-dev.exe')
        }
        throw $reason
    }
    try { Remove-Item -LiteralPath $old -Force } catch { $null = $_ }
}

# Expand-AiDev extracts only the archive's ai-dev.exe into Dir, as ai-dev
# update does: an entry name that is rooted, has a drive or a .. component,
# or names ai-dev.exe twice, or an ai-dev.exe over 128 MiB, refuses the
# archive. It returns the extracted path, or an empty string.
function Expand-AiDev([string]$Archive, [string]$Dir) {
    Add-Type -AssemblyName System.IO.Compression
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [System.IO.Compression.ZipFile]::OpenRead($Archive)
    try {
        $found = $null
        foreach ($entry in $zip.Entries) {
            $name = $entry.FullName
            if ($name.StartsWith('/') -or $name.StartsWith('\') -or $name.Contains(':')) { return '' }
            foreach ($part in ($name -split '[/\\]')) {
                if ($part -eq '..') { return '' }
            }
            if ($name -ceq 'ai-dev.exe') {
                if ($found) { return '' }
                $found = $entry
            }
        }
        if (-not $found -or $found.Length -gt 128MB) { return '' }
        New-Item -ItemType Directory -Path $Dir | Out-Null
        $binary = Join-Path $Dir 'ai-dev.exe'
        [System.IO.Compression.ZipFileExtensions]::ExtractToFile($found, $binary, $false)
        if ((Get-Item -LiteralPath $binary).Length -ne $found.Length) { return '' }
        return $binary
    } finally {
        $zip.Dispose()
    }
}

function Invoke-Uninstall([string]$Dir) {
    $target = Join-Path $Dir 'ai-dev.exe'
    if (-not (Test-Path -LiteralPath $target -PathType Leaf)) {
        Say ('Nothing to remove: ' + $target + ' does not exist.')
        return
    }
    if (-not (Test-AiDev $target '')) { Fail ($target + ' does not look like ai-dev; not removing it') }
    try {
        Remove-Item -LiteralPath $target -Force
    } catch {
        Fail ('cannot remove ' + $target + ': it may be running')
    }
    Say ('Removed ' + $target + '.')
}

function Invoke-Install([string]$Dir, [string]$Wanted) {
    $arch = Get-Platform
    Say ('Platform: windows/' + $arch)
    if (-not $Wanted) { $Wanted = Get-LatestVersion }
    Say ('Version: ' + $Wanted)
    $asset = 'ai-dev_' + $Wanted + '_windows_' + $arch + '.zip'
    $base = $Releases + '/download/' + $Wanted + '/'

    $script:Work = Join-Path ([System.IO.Path]::GetTempPath()) ('ai-dev-install-' + [guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $script:Work | Out-Null
    $archive = Join-Path $script:Work $asset
    $sums = Join-Path $script:Work 'SHA256SUMS'
    Say ('Downloading ' + $asset)
    try { Invoke-Download ($base + $asset) $archive } catch { Fail ('cannot download ' + $asset + ' from release ' + $Wanted) }
    try { Invoke-Download ($base + 'SHA256SUMS') $sums } catch { Fail ('cannot download SHA256SUMS from release ' + $Wanted) }

    $expected = ''
    foreach ($line in [System.IO.File]::ReadAllLines($sums)) {
        $fields = $line.Trim() -split '\s+'
        if ($fields.Count -eq 2 -and ($fields[1] -ceq $asset -or $fields[1] -ceq ('*' + $asset))) {
            $expected = $fields[0].ToLowerInvariant()
            break
        }
    }
    if (-not $expected) { Fail ('SHA256SUMS has no entry for ' + $asset + '; nothing was installed') }
    $actual = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) { Fail ('checksum mismatch for ' + $asset + '; nothing was installed') }
    Say 'checksum verified'

    # gh runs only as an .exe: a batch gh would run through cmd.exe.
    $gh = Get-Command -Name 'gh' -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($gh -and ([System.IO.Path]::GetExtension($gh.Source) -ne '.exe')) {
        Say 'attestation not verified: gh is not an .exe, so it was not run; only the checksum was verified'
    } elseif ($gh) {
        & $gh.Source attestation verify $archive --repo $Repo *> $null
        if ($LASTEXITCODE -ne 0) { Fail ('the provenance attestation of ' + $asset + ' does not verify; nothing was installed') }
        Say 'attestation verified'
    } else {
        Say 'attestation not verified: gh is not installed; only the checksum was verified'
    }

    try {
        $binary = Expand-AiDev $archive (Join-Path $script:Work 'expanded')
    } catch {
        Fail ('the archive ' + $asset + ' cannot be extracted; nothing was installed')
    }
    if (-not $binary) { Fail ('the archive has no single ai-dev.exe file, or an unsafe entry; nothing was installed') }
    if (-not (Test-AiDev $binary $Wanted)) { Fail ('the downloaded binary does not report ' + $Wanted + '; nothing was installed') }

    New-Item -ItemType Directory -Path $Dir -Force | Out-Null
    $target = Join-Path $Dir 'ai-dev.exe'
    # Copy next to the target, then rename into place.
    $script:Staged = Join-Path $Dir (Get-RandomName 'update')
    Copy-Item -LiteralPath $binary -Destination $script:Staged
    try {
        Install-Binary $script:Staged $target
    } catch {
        Fail ('cannot install ' + $target + ': ' + $_.Exception.Message)
    }
    $script:Staged = ''
    Say ('installed ' + $target + ' (' + $Wanted + ')')

    $onPath = $false
    foreach ($entry in ($env:Path -split ';')) {
        if ($entry -and ($entry.TrimEnd('\') -ieq $Dir.TrimEnd('\'))) { $onPath = $true }
    }
    if (-not $onPath) {
        Say ''
        Say ($Dir + ' is not on your PATH. To add it for your user, run:')
        Say ("  [Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path', 'User') + ';' + " + (Format-Literal $Dir) + ", 'User')")
    }
    Say ''
    Say 'Shell completion (optional): ai-dev completion powershell | Out-String | Invoke-Expression'
    Say 'Git for Windows (2.45 or later) is needed only for ai-dev init and the repository checks.'
}

# Clear-Temporary removes one of the script's own temporary paths. A virus
# scanner, or a program that has just ended, can keep a file open for a
# moment, so it tries for about five seconds; then it says what is left.
# It never throws and never changes the exit code.
function Clear-Temporary([string]$Path) {
    for ($attempt = 1; $attempt -le 20; $attempt++) {
        if (-not (Test-Path -LiteralPath $Path)) { return }
        try { Remove-Item -LiteralPath $Path -Recurse -Force -ErrorAction Stop } catch { $null = $_ }
        if (-not (Test-Path -LiteralPath $Path)) { return }
        Start-Sleep -Milliseconds 250
    }
    [Console]::Error.WriteLine('ai-dev install: cannot remove ' + $Path + ': a file may be in use; you can delete it later')
}

$script:Work = ''
$script:Staged = ''
$code = 0
try {
    if ($Help) {
        Say $Usage
    } else {
        if ($Rest.Count -gt 0) { UsageError ('unknown argument: ' + ($Rest -join ' ')) }
        if ($Version -and -not (Test-ReleaseVersion $Version)) { UsageError ('version ' + $Version + ' is not vMAJOR.MINOR.PATCH') }
        if ($Uninstall -and $Version) { UsageError '-Uninstall takes no -Version' }
        if ($PSVersionTable.PSVersion.Major -lt 6) {
            # Windows PowerShell 5.1 may not offer TLS 1.2 by default.
            [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor [System.Net.SecurityProtocolType]::Tls12
        }
        if (-not $Prefix) {
            if (-not $env:LOCALAPPDATA) { Fail 'LOCALAPPDATA is not set; give -Prefix' }
            $Prefix = Join-Path $env:LOCALAPPDATA 'Programs\ai-dev'
        }
        $Prefix = [System.IO.Path]::GetFullPath($Prefix)
        if ($Uninstall) { Invoke-Uninstall $Prefix } else { Invoke-Install $Prefix $Version }
    }
} catch {
    [Console]::Error.WriteLine('ai-dev install: ' + $_.Exception.Message)
    $code = 1
    if ($script:IsUsageError) {
        [Console]::Error.WriteLine($Usage)
        $code = 2
    }
} finally {
    if ($script:Staged) { Clear-Temporary $script:Staged }
    if ($script:Work) { Clear-Temporary $script:Work }
}
exit $code
