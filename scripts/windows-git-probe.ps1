# Feature 020 (T088, research R-21): measures what Git Management needs to
# know about Git for Windows before it is designed for Windows. It changes
# nothing outside -WorkDir and the sentinel files it plants and removes; it
# is run by .github/workflows/windows-git-probe.yml on GitHub's Windows
# runners, never on a person's machine.
#
#   pwsh -File scripts/windows-git-probe.ps1 -Git <git.exe> -Label <name> -WorkDir <dir> -Out <report.md>
#
# The report is Markdown: one section per R-21 item. Configuration values
# whose key names a credential, token, header or URL are redacted.
param(
    [Parameter(Mandatory = $true)][string]$Git,
    [Parameter(Mandatory = $true)][string]$Label,
    [Parameter(Mandatory = $true)][string]$WorkDir,
    [Parameter(Mandatory = $true)][string]$Out
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version 3.0

$report = [System.Collections.Generic.List[string]]::new()
function Say([string]$text) { $report.Add($text) }
function Block([string]$text) { Say '```text'; Say ($text.TrimEnd()); Say '```' }

function Redact([string]$text) {
    $lines = foreach ($line in ($text -split "`r?`n")) {
        if ($line -match '(?i)(credential|token|password|extraheader|authorization|\burl\b|insteadof|pushurl)[^=]*=') {
            ($line -replace '=.*$', '=<redacted>')
        } else { $line }
    }
    $lines -join "`n"
}

# Run runs a program with arguments, stdin closed, a timeout, and an
# optional environment; it returns exit code, stdout and stderr.
function Run {
    param([string]$File, [string[]]$Arguments, [string]$Directory = $WorkDir, [hashtable]$Environment = @{},
        [string[]]$Unset = @(), [int]$TimeoutSeconds = 60, [switch]$Clean)
    $info = [System.Diagnostics.ProcessStartInfo]::new($File)
    if ($Clean) { $info.Environment.Clear() }
    foreach ($a in $Arguments) { $info.ArgumentList.Add($a) }
    $info.WorkingDirectory = $Directory
    $info.UseShellExecute = $false
    $info.RedirectStandardInput = $true
    $info.RedirectStandardOutput = $true
    $info.RedirectStandardError = $true
    foreach ($name in $Unset) { [void]$info.Environment.Remove($name) }
    foreach ($key in $Environment.Keys) { $info.Environment[$key] = [string]$Environment[$key] }
    try { $process = [System.Diagnostics.Process]::Start($info) }
    catch { return [pscustomobject]@{ Code = 'not started'; Out = ''; Err = $_.Exception.Message } }
    $process.StandardInput.Close()
    $stdout = $process.StandardOutput.ReadToEndAsync()
    $stderr = $process.StandardError.ReadToEndAsync()
    if (-not $process.WaitForExit($TimeoutSeconds * 1000)) {
        $process.Kill($true)
        $process.WaitForExit()
        return [pscustomobject]@{ Code = 'timeout'; Out = $stdout.Result; Err = $stderr.Result }
    }
    $process.WaitForExit()
    [pscustomobject]@{ Code = $process.ExitCode; Out = $stdout.Result; Err = $stderr.Result }
}

function G {
    param([string[]]$Arguments, [string]$Directory = $WorkDir, [hashtable]$Environment = @{}, [string[]]$Unset = @(),
        [int]$TimeoutSeconds = 60, [switch]$Clean)
    Run -File $Git -Arguments $Arguments -Directory $Directory -Environment $Environment -Unset $Unset -TimeoutSeconds $TimeoutSeconds -Clean:$Clean
}

function Show([string]$title, $result) {
    Say "$title (exit $($result.Code))"
    $text = $result.Out
    if ($result.Err) { $text += "`n[stderr]`n" + $result.Err }
    Block (Redact $text)
}

function FileId([string]$path) {
    $r = Run -File 'fsutil.exe' -Arguments @('file', 'queryfileid', $path)
    ($r.Out.Trim() -replace '^.*:\s*', '')
}

function Describe([string]$path) {
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { return "| ``$path`` | absent | | |" }
    $item = Get-Item -LiteralPath $path
    $hash = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant()
    "| ``$path`` | $($item.Length) | ``$($hash.Substring(0, 16))`` | ``$(FileId $path)`` |"
}

New-Item -ItemType Directory -Force -Path $WorkDir | Out-Null
$WorkDir = (Resolve-Path -LiteralPath $WorkDir).Path
$Git = (Resolve-Path -LiteralPath $Git).Path

Say "# Git for Windows probe: $Label"
Say ''
Say "Runner: $env:RUNNER_OS $env:RUNNER_ARCH ($env:ImageOS $env:ImageVersion); OS $([System.Environment]::OSVersion.VersionString); process architecture $([System.Runtime.InteropServices.RuntimeInformation]::ProcessArchitecture)."
Say "Git invoked: ``$Git``."
Say ''

# Each section runs in its own try, so a failure is reported and the next
# section still runs; the report is written whatever happens.
$sections = [System.Collections.Generic.List[string]]::new()
function Fail([string]$name, $record) {
    Say "**Section failed:** $($record.Exception.Message) (line $($record.InvocationInfo.ScriptLineNumber))"
    Say ''
    $sections.Add($name)
}

# ---------------------------------------------------------------- (1) layout
try {
Say '## (1) Layout'
Say ''
Show 'git version --build-options' (G @('version', '--build-options'))
$execPath = (G @('--exec-path')).Out.Trim()
foreach ($flag in '--exec-path', '--html-path', '--man-path', '--info-path') { Show "git $flag" (G @($flag)) }
$execWin = $execPath -replace '/', '\'
# <root>\<mingw64|clangarm64|mingw32>\libexec\git-core
$mingw = Split-Path (Split-Path $execWin -Parent) -Parent
$root = Split-Path $mingw -Parent
Say "Derived: MINGW prefix ``$mingw``, installation root ``$root``."
Say ''
Say '| File | Size | SHA-256 (first 16) | File ID |'
Say '|---|---|---|---|'
foreach ($candidate in @($Git, (Join-Path $root 'cmd\git.exe'), (Join-Path $root 'bin\git.exe'), (Join-Path $mingw 'bin\git.exe'),
        (Join-Path $execWin 'git.exe'), (Join-Path $root 'git-bash.exe'), (Join-Path $root 'usr\bin\sh.exe'))) {
    Say (Describe $candidate)
}
Say ''
$onPath = (Get-Command git -All -ErrorAction SilentlyContinue | ForEach-Object Source) -join "`n"
Say 'git on PATH, in order:'
Block $onPath
Say 'Environment a launcher adds (an alias run through each candidate prints its environment; only names that differ from the probe''s own are shown):'
$own = @{}
Get-ChildItem env: | ForEach-Object { $own[$_.Name.ToUpperInvariant()] = $_.Value }
foreach ($launcher in @($Git, (Join-Path $root 'cmd\git.exe'), (Join-Path $root 'bin\git.exe'), (Join-Path $mingw 'bin\git.exe'))) {
    if (-not (Test-Path -LiteralPath $launcher)) { continue }
    $r = Run -File $launcher -Arguments @('-c', 'alias.probe-env=!env', 'probe-env')
    $diff = foreach ($line in ($r.Out -split "`n")) {
        $name, $value = $line -split '=', 2
        if (-not $name) { continue }
        $upper = $name.ToUpperInvariant()
        if (-not $own.ContainsKey($upper) -or ($upper -ne 'PATH' -and $own[$upper] -ne $value)) { "$name=$value" }
        elseif ($upper -eq 'PATH') { 'PATH starts with: ' + (($value -split ':')[0..3] -join ':') }
    }
    Say "``$launcher`` (exit $($r.Code)):"
    Block (Redact (($diff | Sort-Object) -join "`n"))
}

} catch { Fail 'layout' $_ }

# ------------------------------------------------------- (2) configuration sources
try {
Say '## (2) Configuration, attribute and ignore sources'
Say ''
$home1 = Join-Path $WorkDir 'home'
$xdg = Join-Path $WorkDir 'xdg'
New-Item -ItemType Directory -Force -Path $home1, (Join-Path $xdg 'git') | Out-Null
$repo = Join-Path $WorkDir 'repo'
Remove-Item -Recurse -Force -LiteralPath $repo -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force -Path $repo | Out-Null
$isolated = @{ HOME = $home1; XDG_CONFIG_HOME = $xdg }
Show 'git init (isolated HOME and XDG)' (G @('init', '-q', $repo) -Environment $isolated -Unset @('GIT_CONFIG_NOSYSTEM'))
Say 'Local configuration git init wrote:'
Block (Get-Content -Raw -LiteralPath (Join-Path $repo '.git\config'))
Show 'git config --list --show-origin --show-scope (isolated HOME and XDG)' (G @('config', '--list', '--show-origin', '--show-scope') -Directory $repo -Environment $isolated -Unset @('GIT_CONFIG_NOSYSTEM'))
Show 'git config --list --show-origin --show-scope (the runner''s own HOME)' (G @('config', '--list', '--show-origin', '--show-scope') -Directory $repo)
Show 'git config --system --list --show-origin' (G @('config', '--system', '--list', '--show-origin') -Directory $repo)
Show 'GIT_CONFIG_NOSYSTEM=1 git config --list --show-origin --show-scope (isolated)' (G @('config', '--list', '--show-origin', '--show-scope') -Directory $repo -Environment @{ HOME = $home1; XDG_CONFIG_HOME = $xdg; GIT_CONFIG_NOSYSTEM = '1' })

# Sentinels: each candidate file gets its own key (configuration) or
# attribute; which ones Git reports says which files it reads, in what order
# and scope. Files that already exist are not touched.
$programData = if ($env:ProgramData) { $env:ProgramData } else { 'C:\ProgramData' }
$configCandidates = [ordered]@{
    programdata  = Join-Path $programData 'Git\config'
    rootetc      = Join-Path $root 'etc\gitconfig'
    mingwetc     = Join-Path $mingw 'etc\gitconfig'
    mingwshare   = Join-Path $mingw 'share\git-core\gitconfig'
    userprofile  = Join-Path $env:USERPROFILE '.gitconfig'
    appdata      = Join-Path $env:APPDATA 'Git\config'
    home         = Join-Path $home1 '.gitconfig'
    homexdg      = Join-Path $home1 '.config\git\config'
    xdg          = Join-Path $xdg 'git\config'
}
$planted = [System.Collections.Generic.List[string]]::new()
$appended = @{}
foreach ($name in $configCandidates.Keys) {
    $path = $configCandidates[$name]
    New-Item -ItemType Directory -Force -Path (Split-Path $path -Parent) | Out-Null
    $line = "`n[probe]`n`t$name = 1`n"
    if (Test-Path -LiteralPath $path) {
        $appended[$path] = [System.IO.File]::ReadAllBytes($path)
        [System.IO.File]::AppendAllText($path, $line)
    } else {
        [System.IO.File]::WriteAllText($path, $line)
        $planted.Add($path)
    }
}
$attrCandidates = [ordered]@{
    programdata = Join-Path $programData 'Git\attributes'
    rootetc     = Join-Path $root 'etc\gitattributes'
    mingwetc    = Join-Path $mingw 'etc\gitattributes'
    mingwshare  = Join-Path $mingw 'share\git-core\gitattributes'
    xdg         = Join-Path $xdg 'git\attributes'
    appdata     = Join-Path $env:APPDATA 'Git\attributes'
    homexdg     = Join-Path $home1 '.config\git\attributes'
}
$ignoreCandidates = [ordered]@{
    xdg      = Join-Path $xdg 'git\ignore'
    appdata  = Join-Path $env:APPDATA 'Git\ignore'
    homexdg  = Join-Path $home1 '.config\git\ignore'
    rootetc  = Join-Path $root 'etc\gitignore'
    mingwetc = Join-Path $mingw 'etc\gitignore'
}
foreach ($name in $attrCandidates.Keys) {
    $path = $attrCandidates[$name]
    New-Item -ItemType Directory -Force -Path (Split-Path $path -Parent) | Out-Null
    $line = "`nprobe-target.txt probe-attr-$name`n"
    if (Test-Path -LiteralPath $path) { $appended[$path] = [System.IO.File]::ReadAllBytes($path); [System.IO.File]::AppendAllText($path, $line) }
    else { [System.IO.File]::WriteAllText($path, $line); $planted.Add($path) }
}
foreach ($name in $ignoreCandidates.Keys) {
    $path = $ignoreCandidates[$name]
    New-Item -ItemType Directory -Force -Path (Split-Path $path -Parent) | Out-Null
    $line = "`nprobe-ignored-$name.txt`n"
    if (Test-Path -LiteralPath $path) { $appended[$path] = [System.IO.File]::ReadAllBytes($path); [System.IO.File]::AppendAllText($path, $line) }
    else { [System.IO.File]::WriteAllText($path, $line); $planted.Add($path) }
}
try {
    Say 'Sentinel configuration files (each defines its own `probe.<name>`):'
    Say ''
    Say '| Name | Path | Existed before |'
    Say '|---|---|---|'
    foreach ($name in $configCandidates.Keys) { Say "| $name | ``$($configCandidates[$name])`` | $($appended.ContainsKey($configCandidates[$name])) |" }
    Say ''
    $cases = [ordered]@{
        'HOME and XDG_CONFIG_HOME set'               = @{ Environment = @{ HOME = $home1; XDG_CONFIG_HOME = $xdg }; Unset = @('GIT_CONFIG_NOSYSTEM') }
        'HOME unset, XDG_CONFIG_HOME unset'          = @{ Environment = @{}; Unset = @('HOME', 'XDG_CONFIG_HOME', 'GIT_CONFIG_NOSYSTEM') }
        'HOME unset, HOMEDRIVE and HOMEPATH unset'   = @{ Environment = @{}; Unset = @('HOME', 'HOMEDRIVE', 'HOMEPATH', 'XDG_CONFIG_HOME', 'GIT_CONFIG_NOSYSTEM') }
        'HOME set, XDG_CONFIG_HOME unset'            = @{ Environment = @{ HOME = $home1 }; Unset = @('XDG_CONFIG_HOME', 'GIT_CONFIG_NOSYSTEM') }
        'HOME unset, XDG_CONFIG_HOME and APPDATA unset' = @{ Environment = @{}; Unset = @('HOME', 'XDG_CONFIG_HOME', 'APPDATA', 'GIT_CONFIG_NOSYSTEM') }
        'HOME unset, HOMEDRIVE+HOMEPATH naming the isolated home' = @{ Environment = @{ HOMEDRIVE = $home1.Substring(0, 2); HOMEPATH = $home1.Substring(2) }; Unset = @('HOME', 'XDG_CONFIG_HOME', 'GIT_CONFIG_NOSYSTEM') }
        'HOME unset, HOMEDRIVE+HOMEPATH naming a missing directory' = @{ Environment = @{ HOMEDRIVE = $home1.Substring(0, 2); HOMEPATH = $home1.Substring(2) + '\missing' }; Unset = @('HOME', 'XDG_CONFIG_HOME', 'GIT_CONFIG_NOSYSTEM') }
    }
    foreach ($case in $cases.Keys) {
        $c = $cases[$case]
        $r = G @('config', '--get-regexp', '--show-origin', '--show-scope', '^probe\.') -Directory $repo -Environment $c.Environment -Unset $c.Unset
        Show "Sentinels read, in order: $case" $r
    }
    $r = G @('config', '--get-regexp', '--show-origin', '--show-scope', '^probe\.') -Directory $repo -Environment @{ HOME = $home1; XDG_CONFIG_HOME = $xdg; GIT_CONFIG_NOSYSTEM = '1' }
    Show 'Sentinels read with GIT_CONFIG_NOSYSTEM=1' $r

    Say 'Attribute sentinels (each candidate sets `probe-attr-<name>` on probe-target.txt):'
    [System.IO.File]::WriteAllText((Join-Path $repo 'probe-target.txt'), "x`n")
    Show 'git check-attr -a probe-target.txt (HOME and XDG set)' (G @('check-attr', '-a', 'probe-target.txt') -Directory $repo -Environment @{ HOME = $home1; XDG_CONFIG_HOME = $xdg } -Unset @('GIT_CONFIG_NOSYSTEM'))
    Show 'git check-attr -a probe-target.txt (GIT_ATTR_NOSYSTEM=1)' (G @('check-attr', '-a', 'probe-target.txt') -Directory $repo -Environment @{ HOME = $home1; XDG_CONFIG_HOME = $xdg; GIT_ATTR_NOSYSTEM = '1' } -Unset @('GIT_CONFIG_NOSYSTEM'))
    Say 'Ignore sentinels:'
    foreach ($name in $ignoreCandidates.Keys) { [System.IO.File]::WriteAllText((Join-Path $repo "probe-ignored-$name.txt"), "x`n") }
    Show 'git check-ignore -v probe-ignored-*.txt' (G (@('check-ignore', '-v', '--no-index') + ($ignoreCandidates.Keys | ForEach-Object { "probe-ignored-$_.txt" })) -Directory $repo -Environment @{ HOME = $home1; XDG_CONFIG_HOME = $xdg } -Unset @('GIT_CONFIG_NOSYSTEM'))
    Show 'git check-attr -a probe-target.txt (HOME set, XDG_CONFIG_HOME unset)' (G @('check-attr', '-a', 'probe-target.txt') -Directory $repo -Environment @{ HOME = $home1 } -Unset @('XDG_CONFIG_HOME', 'GIT_CONFIG_NOSYSTEM'))
    Show 'git check-ignore -v probe-ignored-*.txt (HOME set, XDG_CONFIG_HOME unset)' (G (@('check-ignore', '-v', '--no-index') + ($ignoreCandidates.Keys | ForEach-Object { "probe-ignored-$_.txt" })) -Directory $repo -Environment @{ HOME = $home1 } -Unset @('XDG_CONFIG_HOME', 'GIT_CONFIG_NOSYSTEM'))
    # Only one of the two user-wide locations present: the APPDATA one alone.
    $homeXdgFiles = @((Join-Path $home1 '.config\git\config'), (Join-Path $home1 '.config\git\attributes'), (Join-Path $home1 '.config\git\ignore'))
    $saved = @{}
    foreach ($f in $homeXdgFiles) { if (Test-Path -LiteralPath $f) { $saved[$f] = [System.IO.File]::ReadAllBytes($f); Remove-Item -Force -LiteralPath $f } }
    Show 'Sentinels read, HOME set, XDG_CONFIG_HOME unset, only APPDATA\Git present' (G @('config', '--get-regexp', '--show-origin', '--show-scope', '^probe\.') -Directory $repo -Environment @{ HOME = $home1 } -Unset @('XDG_CONFIG_HOME', 'GIT_CONFIG_NOSYSTEM'))
    Show 'git check-attr -a probe-target.txt, only APPDATA\Git present' (G @('check-attr', '-a', 'probe-target.txt') -Directory $repo -Environment @{ HOME = $home1 } -Unset @('XDG_CONFIG_HOME', 'GIT_CONFIG_NOSYSTEM'))
    foreach ($f in $saved.Keys) { [System.IO.File]::WriteAllBytes($f, $saved[$f]) }

    Say 'GIT_TRACE2 of one status, for the files Git opens that trace2 reports:'
    $trace = Join-Path $WorkDir "trace2-$Label.txt"
    Remove-Item -Force -LiteralPath $trace -ErrorAction SilentlyContinue
    [void](G @('status', '--porcelain') -Directory $repo -Environment @{ HOME = $home1; XDG_CONFIG_HOME = $xdg; GIT_TRACE2_PERF = $trace; GIT_TRACE2_CONFIG_PARAMS = 'core.*,init.*,safe.*' } -Unset @('GIT_CONFIG_NOSYSTEM'))
    if (Test-Path -LiteralPath $trace) {
        $lines = Get-Content -LiteralPath $trace | Where-Object { $_ -match 'def_param|cmd_name|version|start' } | ForEach-Object { ($_ -replace '^\S+\s+\S+\s+', '') }
        Block (Redact (($lines | Select-Object -First 60) -join "`n"))
    }
} finally {
    foreach ($path in $planted) { Remove-Item -Force -LiteralPath $path -ErrorAction SilentlyContinue }
    foreach ($path in $appended.Keys) { [System.IO.File]::WriteAllBytes($path, $appended[$path]) }
}

} catch { Fail 'sources' $_ }

# ---------------------------------------------------------- (3) defaults
try {
Say '## (3) Git for Windows defaults and their effect'
Say ''
Say 'Contents of the installation''s own configuration files:'
foreach ($path in @((Join-Path $root 'etc\gitconfig'), (Join-Path $mingw 'etc\gitconfig'), (Join-Path $programData 'Git\config'),
        (Join-Path $root 'etc\gitattributes'), (Join-Path $mingw 'etc\gitattributes'))) {
    if (Test-Path -LiteralPath $path) { Say "``$path``:"; Block (Redact (Get-Content -Raw -LiteralPath $path)) }
    else { Say "``$path``: absent"; Say '' }
}
$keys = 'core.autocrlf', 'core.symlinks', 'core.fscache', 'core.longpaths', 'core.filemode', 'core.ignorecase', 'core.eol',
'core.safecrlf', 'core.fsync', 'core.fsyncmethod', 'core.fsmonitor', 'core.untrackedcache', 'core.useBuiltinFSMonitor',
'core.editor', 'core.pager', 'core.sshcommand', 'init.defaultbranch', 'credential.helper', 'filter.lfs.process',
'filter.lfs.clean', 'filter.lfs.smudge', 'filter.lfs.required', 'http.sslbackend', 'http.sslcainfo', 'pull.rebase',
'diff.astextplain.textconv', 'safe.directory', 'gc.auto', 'maintenance.auto', 'feature.manyfiles', 'index.skiphash'
Say '| Key | Value and origin (isolated HOME, in a repository git init made) |'
Say '|---|---|'
foreach ($key in $keys) {
    $r = G @('config', '--show-origin', '--show-scope', '--get-all', $key) -Directory $repo -Environment @{ HOME = $home1; XDG_CONFIG_HOME = $xdg } -Unset @('GIT_CONFIG_NOSYSTEM')
    $value = if ($r.Code -eq 0) { ((Redact $r.Out).Trim() -replace "`r?`n", '<br>' -replace '\|', '\|') } else { "unset (exit $($r.Code))" }
    Say "| ``$key`` | $value |"
}
Say ''
$env3 = @{ HOME = $home1; XDG_CONFIG_HOME = $xdg }
Push-Location $repo
try {
    [System.IO.File]::WriteAllText((Join-Path $repo 'lf.txt'), "a`nb`n")
    [System.IO.File]::WriteAllText((Join-Path $repo 'crlf.txt'), "a`r`nb`r`n")
    [System.IO.File]::WriteAllBytes((Join-Path $repo 'bin.dat'), [byte[]](0, 1, 2, 13, 10, 0))
    Show 'git add lf.txt crlf.txt bin.dat' (G @('add', 'lf.txt', 'crlf.txt', 'bin.dat') -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    Show 'git ls-files --eol' (G @('ls-files', '--eol') -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    Show 'git hash-object lf.txt crlf.txt (with filters) and --no-filters' (G @('hash-object', 'lf.txt', 'crlf.txt') -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    Show 'git hash-object --no-filters lf.txt crlf.txt' (G @('hash-object', '--no-filters', 'lf.txt', 'crlf.txt') -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    Show 'git status --porcelain=v2 --untracked-files=all' (G @('status', '--porcelain=v2', '--untracked-files=all') -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    # A symbolic link in the index, then checked out with the defaults.
    $linkTarget = Join-Path $WorkDir 'link-target'
    [System.IO.File]::WriteAllText($linkTarget, 'lf.txt')
    $blob = (G @('hash-object', '-w', '--no-filters', $linkTarget) -Directory $repo -Environment $env3).Out.Trim()
    Show 'git update-index --add --cacheinfo 120000 (symlink link.txt -> lf.txt)' (G @('update-index', '--add', '--cacheinfo', "120000,$blob,link.txt") -Directory $repo -Environment $env3)
    Show 'git checkout-index --force link.txt' (G @('checkout-index', '--force', 'link.txt') -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    $link = Join-Path $repo 'link.txt'
    if (Test-Path -LiteralPath $link) {
        $item = Get-Item -LiteralPath $link -Force
        Say "link.txt after checkout: attributes $($item.Attributes), link type '$($item.LinkType)', length $(if ($item.PSIsContainer) { 'dir' } else { $item.Length })."
        Say ''
    }
    Show 'git status --porcelain=v2 after the symlink checkout' (G @('status', '--porcelain=v2') -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    # A long path beyond MAX_PATH.
    $deep = $repo
    foreach ($i in 1..12) { $deep = Join-Path $deep ('d' * 24) }
    try {
        [void][System.IO.Directory]::CreateDirectory($deep)
        [System.IO.File]::WriteAllText((Join-Path $deep 'long.txt'), "x`n")
        Say "A file at a path of $((Join-Path $deep 'long.txt').Length) characters was created."
        Say ''
        Show 'git status --porcelain=v2 --untracked-files=all (long path, defaults)' (G @('status', '--porcelain=v2', '--untracked-files=all') -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
        $longRel = ($deep.Substring($repo.Length + 1) -replace '\\', '/') + '/long.txt'
        Show 'git -c core.longpaths=true status --porcelain=v2 --untracked-files=all (long path)' (G @('-c', 'core.longpaths=true', 'status', '--porcelain=v2', '--untracked-files=all') -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
        Show 'git -c core.longpaths=false add (long path)' (G @('-c', 'core.longpaths=false', 'add', '--', $longRel) -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
        Show 'git -c core.longpaths=true add (long path)' (G @('-c', 'core.longpaths=true', 'add', '--', $longRel) -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
        Show 'git -c core.longpaths=true ls-files --stage (long path)' (G @('-c', 'core.longpaths=true', 'ls-files', '--stage', '--', $longRel) -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    } catch { Say "Long path: $($_.Exception.Message)"; Say '' }
    Show 'git -c core.fscache=false status --porcelain=v2 (same result expected)' (G @('-c', 'core.fscache=false', 'status', '--porcelain=v2', '--untracked-files=no') -Directory $repo -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    Show 'git init --ref-format=files, --object-format=sha1 in a new directory' (G @('init', '-q', '--ref-format=files', '--object-format=sha1', '--initial-branch=main', (Join-Path $WorkDir 'repo2')) -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    Say 'Its local configuration:'
    Block (Get-Content -Raw -LiteralPath (Join-Path $WorkDir 'repo2\.git\config'))
    Show 'git rev-parse --path-format=absolute --git-dir --git-common-dir --show-toplevel' (G @('rev-parse', '--path-format=absolute', '--git-dir', '--git-common-dir', '--show-toplevel') -Directory $repo -Environment $env3)
    $short = (New-Object -ComObject Scripting.FileSystemObject).GetFolder($repo).ShortPath
    if ($short -and $short -ne $repo) {
        Show "git rev-parse --show-toplevel from the 8.3 name $short" (G @('rev-parse', '--path-format=absolute', '--show-toplevel') -Directory $short -Environment $env3)
    }
} finally { Pop-Location }

} catch { Fail 'defaults' $_ }

# ---------------------------------------------------------- (4) ownership
try {
Say '## (4) Ownership and safe.directory'
Say ''
Block ((Run -File 'whoami.exe' -Arguments @('/user', '/fo', 'list')).Out + "`n" + ((Run -File 'whoami.exe' -Arguments @('/groups', '/fo', 'csv', '/nh')).Out -split "`n" | Where-Object { $_ -match 'Administrators|Mandatory Label' }) -join "`n")
Show 'safe.directory as configured on the runner (its own HOME)' (G @('config', '--show-origin', '--show-scope', '--get-all', 'safe.directory') -Directory $WorkDir)
$owners = [ordered]@{
    'the current user'                 = $null
    'BUILTIN\Administrators'           = '*S-1-5-32-544'
    'NT AUTHORITY\LOCAL SERVICE'       = '*S-1-5-19'
}
foreach ($label in $owners.Keys) {
    $dir = Join-Path $WorkDir ('own-' + ($label -replace '[^A-Za-z]', ''))
    Remove-Item -Recurse -Force -LiteralPath $dir -ErrorAction SilentlyContinue
    [void](G @('init', '-q', $dir) -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    if ($owners[$label]) {
        $set = Run -File 'icacls.exe' -Arguments @($dir, '/setowner', $owners[$label], '/T', '/C', '/Q')
        if ($set.Code -ne 0) { Say "icacls /setowner $label failed: $($set.Out) $($set.Err)"; Say '' }
    }
    $acl = Get-Acl -LiteralPath $dir
    Say "Repository owned by $label (owner reported: $($acl.Owner)):"
    Show '  git status, isolated HOME (no safe.directory)' (G @('status', '--porcelain') -Directory $dir -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    Show '  git status, -c safe.directory=* (command line)' (G @('-c', 'safe.directory=*', 'status', '--porcelain') -Directory $dir -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
    Show '  git status, GIT_CONFIG_PARAMETERS safe.directory=*' (G @('status', '--porcelain') -Directory $dir -Environment @{ HOME = $home1; XDG_CONFIG_HOME = $xdg; GIT_CONFIG_COUNT = '1'; GIT_CONFIG_KEY_0 = 'safe.directory'; GIT_CONFIG_VALUE_0 = '*' } -Unset @('GIT_CONFIG_NOSYSTEM'))
    Show '  git status, the runner''s own HOME' (G @('status', '--porcelain') -Directory $dir)
    Show '  git status, GIT_CONFIG_NOSYSTEM=1 and isolated HOME (no system safe.directory)' (G @('status', '--porcelain') -Directory $dir -Environment @{ HOME = $home1; XDG_CONFIG_HOME = $xdg; GIT_CONFIG_NOSYSTEM = '1' })
    Show '  git rev-parse --git-dir, GIT_CONFIG_NOSYSTEM=1 and isolated HOME' (G @('rev-parse', '--git-dir') -Directory $dir -Environment @{ HOME = $home1; XDG_CONFIG_HOME = $xdg; GIT_CONFIG_NOSYSTEM = '1' })
}

} catch { Fail 'ownership' $_ }

# ------------------------------------------------- (5) faults and interruption
try {
Say '## (5) Faults, interruption and sharing on NTFS'
Say ''
$fault = Join-Path $WorkDir 'fault'
Remove-Item -Recurse -Force -LiteralPath $fault -ErrorAction SilentlyContinue
[void](G @('init', '-q', '--initial-branch=main', $fault) -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
[System.IO.File]::WriteAllText((Join-Path $fault 'a.txt'), "a`n")
$ident = @{ HOME = $home1; XDG_CONFIG_HOME = $xdg; GIT_AUTHOR_NAME = 'p'; GIT_AUTHOR_EMAIL = 'p@example.invalid'; GIT_COMMITTER_NAME = 'p'; GIT_COMMITTER_EMAIL = 'p@example.invalid' }
[void](G @('add', 'a.txt') -Directory $fault -Environment $ident -Unset @('GIT_CONFIG_NOSYSTEM'))
Show 'git commit (baseline)' (G @('commit', '-q', '-m', 'a') -Directory $fault -Environment $ident -Unset @('GIT_CONFIG_NOSYSTEM'))
$head = (G @('rev-parse', 'HEAD') -Directory $fault -Environment $ident).Out.Trim()
$tree = (G @('rev-parse', 'HEAD^{tree}') -Directory $fault -Environment $ident).Out.Trim()
$next = (G @('commit-tree', '-p', $head, '-m', 'b', $tree) -Directory $fault -Environment $ident).Out.Trim()

Say 'A stale `index.lock` (as a killed Git leaves it):'
[System.IO.File]::WriteAllText((Join-Path $fault '.git\index.lock'), '')
Show '  git add a.txt' (G @('add', 'a.txt') -Directory $fault -Environment $ident -Unset @('GIT_CONFIG_NOSYSTEM'))
Remove-Item -Force -LiteralPath (Join-Path $fault '.git\index.lock')

Say 'A stale `refs/heads/main.lock`:'
[System.IO.File]::WriteAllText((Join-Path $fault '.git\refs\heads\main.lock'), '')
Show '  git update-ref refs/heads/main <new> <old>' (G @('update-ref', 'refs/heads/main', $next, $head) -Directory $fault -Environment $ident -Unset @('GIT_CONFIG_NOSYSTEM'))
Remove-Item -Force -LiteralPath (Join-Path $fault '.git\refs\heads\main.lock')

# The ref file held open without FILE_SHARE_DELETE, as an indexer or a
# scanner may hold it: Git for Windows retries and may ask "Should I try
# again? (y/n)"; stdin is closed here, with and without GIT_ASK_YESNO.
$refFile = Join-Path $fault '.git\refs\heads\main'
foreach ($variant in @(@{ Name = 'stdin closed'; Env = @{} }, @{ Name = 'GIT_ASK_YESNO=false'; Env = @{ GIT_ASK_YESNO = 'false' } })) {
    $stream = [System.IO.File]::Open($refFile, 'Open', 'Read', 'Read')
    try {
        $e = $ident.Clone(); foreach ($k in $variant.Env.Keys) { $e[$k] = $variant.Env[$k] }
        $sw = [System.Diagnostics.Stopwatch]::StartNew()
        $r = G @('update-ref', 'refs/heads/main', $next, $head) -Directory $fault -Environment $e -Unset @('GIT_CONFIG_NOSYSTEM') -TimeoutSeconds 90
        $sw.Stop()
        Show "  ref file held open (share Read only), $($variant.Name): update-ref took $([int]$sw.Elapsed.TotalMilliseconds) ms" $r
    } finally { $stream.Dispose() }
    Show '  afterwards: git rev-parse refs/heads/main; ls .git/refs/heads' ([pscustomobject]@{ Code = 0; Out = ((G @('rev-parse', 'refs/heads/main') -Directory $fault).Out + (Get-ChildItem -Force -Name (Join-Path $fault '.git\refs\heads') | Out-String)); Err = '' })
    [void](G @('update-ref', 'refs/heads/main', $head) -Directory $fault -Environment $ident)
}
# A tracked file held open without FILE_SHARE_DELETE while git rm
# deletes it: Git for Windows retries an unlink and may ask "Unlink of file
# ... failed. Should I try again? (y/n)".
[System.IO.File]::WriteAllText((Join-Path $fault 'held.txt'), "h`n")
[void](G @('add', 'held.txt') -Directory $fault -Environment $ident -Unset @('GIT_CONFIG_NOSYSTEM'))
[void](G @('commit', '-q', '-m', 'held') -Directory $fault -Environment $ident -Unset @('GIT_CONFIG_NOSYSTEM'))
foreach ($variant in @(@{ Name = 'stdin closed'; Env = @{} }, @{ Name = 'GIT_ASK_YESNO=false'; Env = @{ GIT_ASK_YESNO = 'false' } })) {
    $stream = [System.IO.File]::Open((Join-Path $fault 'held.txt'), 'Open', 'Read', 'Read')
    try {
        $e = $ident.Clone(); foreach ($k in $variant.Env.Keys) { $e[$k] = $variant.Env[$k] }
        $sw = [System.Diagnostics.Stopwatch]::StartNew()
        $r = G @('rm', '-q', '--', 'held.txt') -Directory $fault -Environment $e -Unset @('GIT_CONFIG_NOSYSTEM') -TimeoutSeconds 90
        $sw.Stop()
        Show "  working-tree file held open (share Read only), git rm, $($variant.Name): $([int]$sw.Elapsed.TotalMilliseconds) ms" $r
    } finally { $stream.Dispose() }
    Show '  afterwards: git ls-files held.txt; held.txt exists' ([pscustomobject]@{ Code = 0; Out = ((G @('ls-files', '--', 'held.txt') -Directory $fault).Out + "exists: $(Test-Path -LiteralPath (Join-Path $fault 'held.txt'))"); Err = '' })
    if (-not (Test-Path -LiteralPath (Join-Path $fault 'held.txt'))) { [System.IO.File]::WriteAllText((Join-Path $fault 'held.txt'), "h`n") }
    [void](G @('reset', '-q', '--hard') -Directory $fault -Environment $ident -Unset @('GIT_CONFIG_NOSYSTEM'))
}
# Same with the index held open, for git add.
$index = Join-Path $fault '.git\index'
$stream = [System.IO.File]::Open($index, 'Open', 'Read', 'Read')
try {
    [System.IO.File]::WriteAllText((Join-Path $fault 'a.txt'), "a2`n")
    $sw = [System.Diagnostics.Stopwatch]::StartNew()
    $r = G @('add', 'a.txt') -Directory $fault -Environment ($ident + @{ GIT_ASK_YESNO = 'false' }) -Unset @('GIT_CONFIG_NOSYSTEM') -TimeoutSeconds 90
    $sw.Stop()
    Show "  index held open (share Read only), git add with GIT_ASK_YESNO=false: $([int]$sw.Elapsed.TotalMilliseconds) ms" $r
} finally { $stream.Dispose() }
Show '  afterwards: ls .git' ([pscustomobject]@{ Code = 0; Out = (Get-ChildItem -Force -Name (Join-Path $fault '.git') | Out-String); Err = '' })

# A Git process terminated in the middle of writing objects.
Say 'A Git process terminated while writing (hash-object -w of a 256 MiB stream, killed after 300 ms):'
$big = Join-Path $WorkDir 'big.bin'
$fs = [System.IO.File]::Create($big); $fs.SetLength(256MB); $fs.Dispose()
$info = [System.Diagnostics.ProcessStartInfo]::new($Git)
foreach ($a in 'hash-object', '-w', '--no-filters', $big) { $info.ArgumentList.Add($a) }
$info.WorkingDirectory = $fault; $info.UseShellExecute = $false; $info.RedirectStandardOutput = $true; $info.RedirectStandardError = $true
$p = [System.Diagnostics.Process]::Start($info)
Start-Sleep -Milliseconds 300
$exited = $p.HasExited
if (-not $exited) { $p.Kill($true) }
$p.WaitForExit()
Say "  exited before the kill: $exited; exit code $($p.ExitCode)."
Say '  objects directory afterwards (temporary files left behind):'
Block ((Get-ChildItem -Recurse -Force -File (Join-Path $fault '.git\objects') | Where-Object { $_.Name -like 'tmp*' } | ForEach-Object { "$($_.FullName.Substring($fault.Length)) $($_.Length)" }) -join "`n")
Show '  git fsck --no-dangling' (G @('fsck', '--no-dangling') -Directory $fault -Environment $ident -Unset @('GIT_CONFIG_NOSYSTEM') -TimeoutSeconds 120)
Remove-Item -Force -LiteralPath $big

Show 'core.fsync and core.fsyncMethod effective defaults (git config --get, then the compiled default per git help config is not reported)' (G @('config', '--show-origin', '--get-regexp', '^core\.fsync') -Directory $fault -Environment $env3 -Unset @('GIT_CONFIG_NOSYSTEM'))
Say "Volume of the work directory:"
Block ((Run -File 'fsutil.exe' -Arguments @('fsinfo', 'volumeinfo', ([System.IO.Path]::GetPathRoot($WorkDir).TrimEnd('\')))).Out)

} catch { Fail 'faults' $_ }

# ------------------------------------------- (6) ai-dev's controlled environment
Say '## (6) The controlled environment of 008'
Say ''
Say 'Every row of 008 runs Git with nothing inherited: the entries below only (internal/gitprocess controlledEnvironment), HOME and XDG_CONFIG_HOME naming absent leaves. On Windows that also leaves out PATH, SystemRoot, TEMP and the rest; each row is tried with exactly those entries, and again with SystemRoot added.'
Say ''
try {
    $absent = Join-Path $WorkDir 'absent-home\leaf'
    $controlled = [ordered]@{
        GCM_INTERACTIVE = 'never'; GIT_ASKPASS = ''; GIT_CONFIG_GLOBAL = '/dev/null'; GIT_CONFIG_NOSYSTEM = '1'
        GIT_CONFIG_SYSTEM = '/dev/null'; GIT_EDITOR = 'true'; GIT_LITERAL_PATHSPECS = '1'; GIT_NO_REPLACE_OBJECTS = '1'
        GIT_PAGER = 'cat'; GIT_SEQUENCE_EDITOR = 'true'; GIT_TERMINAL_PROMPT = '0'; PAGER = 'cat'; SSH_ASKPASS = ''
        HOME = $absent; XDG_CONFIG_HOME = (Join-Path $WorkDir 'absent-xdg\leaf')
    }
    $baseline = @('-c', 'core.fsmonitor=false', '-c', "core.hooksPath=$absent/hooks", '-c', 'credential.helper=', '-c', 'credential.interactive=never',
        '-c', 'core.askPass=', '-c', 'core.editor=true', '-c', 'sequence.editor=true', '-c', 'core.pager=cat', '-c', 'diff.external=',
        '-c', 'commit.gpgSign=false', '-c', 'tag.gpgSign=false', '-c', 'core.sshCommand=false', '-c', 'protocol.allow=never')
    $ctl = Join-Path $WorkDir 'controlled'
    Remove-Item -Recurse -Force -LiteralPath $ctl -ErrorAction SilentlyContinue
    New-Item -ItemType Directory -Force -Path $ctl | Out-Null
    [System.IO.File]::WriteAllText((Join-Path $ctl 'f.txt'), "f`n")
    foreach ($variant in @(@{ Name = 'exactly the controlled entries'; Extra = @{} }, @{ Name = 'plus SystemRoot'; Extra = @{ SystemRoot = $env:SystemRoot } })) {
        $e = @{}; foreach ($k in $controlled.Keys) { $e[$k] = $controlled[$k] }; foreach ($k in $variant.Extra.Keys) { $e[$k] = $variant.Extra[$k] }
        $ident2 = $e.Clone(); $ident2.GIT_AUTHOR_NAME = 'p'; $ident2.GIT_AUTHOR_EMAIL = 'p@example.invalid'; $ident2.GIT_COMMITTER_NAME = 'p'; $ident2.GIT_COMMITTER_EMAIL = 'p@example.invalid'
        $ident2.GIT_AUTHOR_DATE = '2026-01-01T00:00:00Z'; $ident2.GIT_COMMITTER_DATE = '2026-01-01T00:00:00Z'
        Say "### $($variant.Name)"
        Say ''
        Remove-Item -Recurse -Force -LiteralPath (Join-Path $ctl '.git') -ErrorAction SilentlyContinue
        Show 'git version' (G @('version') -Directory $ctl -Environment $e -Clean)
        Show 'git --exec-path' (G @('--exec-path') -Directory $ctl -Environment $e -Clean)
        Show 'git init --initial-branch=main --object-format=sha1 --ref-format=files' (G ($baseline + @('init', '-q', '--initial-branch=main', '--object-format=sha1', '--ref-format=files', $ctl)) -Directory $ctl -Environment $e -Clean)
        Show 'git config --list --show-origin --show-scope' (G ($baseline + @('config', '--list', '--show-origin', '--show-scope')) -Directory $ctl -Environment $e -Clean)
        Show 'git status --porcelain=v2 -z (NUL shown as |)' ([pscustomobject]@{ Code = 0; Out = ((G ($baseline + @('status', '--porcelain=v2', '-z', '--untracked-files=all')) -Directory $ctl -Environment $e -Clean).Out -replace "`0", '|'); Err = '' })
        $blob = G ($baseline + @('hash-object', '-w', '--no-filters', '--', 'f.txt')) -Directory $ctl -Environment $e -Clean
        Show 'git hash-object -w --no-filters' $blob
        $index = Join-Path $WorkDir 'controlled-index'
        Remove-Item -Force -LiteralPath $index -ErrorAction SilentlyContinue
        $ie = $e.Clone(); $ie.GIT_INDEX_FILE = $index
        Show 'GIT_INDEX_FILE=<private> git update-index --add --cacheinfo' (G ($baseline + @('update-index', '--add', '--cacheinfo', "100644,$($blob.Out.Trim()),f.txt")) -Directory $ctl -Environment $ie -Clean)
        $tree = G ($baseline + @('write-tree')) -Directory $ctl -Environment $ie -Clean
        Show 'git write-tree (private index)' $tree
        $commit = G ($baseline + @('commit-tree', '-m', 'init', $tree.Out.Trim())) -Directory $ctl -Environment $ident2 -Clean
        Show 'git commit-tree (explicit identities and dates)' $commit
        Show 'git update-ref refs/heads/main <commit> <zero>' (G ($baseline + @('update-ref', 'refs/heads/main', $commit.Out.Trim(), '0000000000000000000000000000000000000000')) -Directory $ctl -Environment $e -Clean)
        Show 'git config --local ai-dev.probe true' (G ($baseline + @('config', '--local', 'ai-dev.probe', 'true')) -Directory $ctl -Environment $e -Clean)
        Show 'git rev-parse HEAD; git cat-file -t HEAD' (G ($baseline + @('rev-parse', 'HEAD')) -Directory $ctl -Environment $e -Clean)
    }
} catch { Fail 'controlled' $_ }

if ($sections.Count) { Say "Sections that failed: $($sections -join ', ')." }
New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Out) | Out-Null
[System.IO.File]::WriteAllText($Out, ($report -join "`n") + "`n")
Write-Output "wrote $Out"
if ($sections.Count) { exit 1 }
