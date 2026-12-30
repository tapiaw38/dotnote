$ErrorActionPreference = 'Stop'

$repository = Resolve-Path (Join-Path $PSScriptRoot '..\..')
$root = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid().ToString('N'))
$oldLocalAppData = $env:LOCALAPPDATA
$env:LOCALAPPDATA = Join-Path $root 'Local App Data'
$asset = 'dotnote-windows-amd64.exe'
$installed = Join-Path $env:LOCALAPPDATA 'Programs\Dotnote\dotnote.exe'
$link = Join-Path ([Environment]::GetFolderPath('Programs')) 'Dotnote.lnk'
$profileMarker = Join-Path $env:APPDATA 'Dotnote\installer-test-marker'

function Publish-Release($version, $extra) {
    $directory = Join-Path $root "download\v$version"
    New-Item -ItemType Directory -Force -Path $directory | Out-Null
    $file = Join-Path $directory $asset
    Copy-Item (Join-Path $repository 'build\bin\dotnote.exe') $file
    if ($extra) { [IO.File]::AppendAllText($file, $extra) }
    $hash = (Get-FileHash -Algorithm SHA256 -Path $file).Hash.ToLower()
    Set-Content -Path (Join-Path $directory 'SHA256SUMS') -Value "$hash  $asset" -Encoding ascii
}

function Assert($condition, $message) {
    if (-not $condition) { throw "FAIL $message" }
    Write-Host "PASS $message"
}

function Install($version) {
    $env:DOTNOTE_VERSION = $version
    Invoke-RestMethod -Uri "$env:DOTNOTE_RELEASES_URL/install.ps1" | Invoke-Expression
}

Publish-Release '0.1.0' $null
Publish-Release '0.2.0' 'newer'
Publish-Release '0.3.0' $null
Set-Content -Path (Join-Path $root 'download\v0.3.0\SHA256SUMS') -Value "$('0' * 64)  $asset" -Encoding ascii
Copy-Item (Join-Path $repository 'install.ps1') $root

$server = Start-Process python -ArgumentList '-m', 'http.server', '8765', '--bind', '127.0.0.1' -WorkingDirectory $root -PassThru -WindowStyle Hidden
try {
    $env:DOTNOTE_RELEASES_URL = 'http://127.0.0.1:8765'
    foreach ($attempt in 1..40) {
        try { Invoke-WebRequest -UseBasicParsing "$env:DOTNOTE_RELEASES_URL/install.ps1" | Out-Null; break }
        catch { Start-Sleep -Milliseconds 250 }
    }

    Remove-Item (Split-Path $installed) -Recurse -Force -ErrorAction SilentlyContinue
    Install '0.1.0'
    Assert (Test-Path $installed) 'fresh install copies the binary'
    Assert (Test-Path $link) 'fresh install creates the Start menu shortcut'
    $protocol = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Software\Classes\dotnote')
    Assert ($null -ne $protocol) 'fresh install registers the protocol in HKCU'
    try {
        Assert ($null -ne $protocol.GetValue('URL Protocol', $null)) 'protocol marker exists'
        $command = $protocol.OpenSubKey('shell\open\command')
        try { Assert ($command.GetValue('') -eq ('"{0}" "%1"' -f $installed)) 'protocol command quotes the executable and URI' }
        finally { $command.Close() }
    }
    finally { $protocol.Close() }
    Assert (([Environment]::GetEnvironmentVariable('Path', 'User') -split ';') -contains (Split-Path $installed)) 'fresh install adds the folder to the user PATH'
    Assert ((& $installed --version | Out-String).Trim()) 'the installed binary reports a version'

    New-Item -ItemType Directory -Force -Path (Split-Path $profileMarker) | Out-Null
    Set-Content -Path $profileMarker -Value 'keep'
    $first = (Get-FileHash $installed).Hash
    Install '0.2.0'
    $second = (Get-FileHash $installed).Hash
    Assert ($first -ne $second) 'running the installer again updates the binary'
    Assert ((Get-Content $profileMarker) -eq 'keep') 'updating keeps the profile'
    $entries = @([Environment]::GetEnvironmentVariable('Path', 'User') -split ';' | Where-Object { $_ -eq (Split-Path $installed) })
    Assert ($entries.Count -eq 1) 'updating does not repeat the PATH entry'

    $message = ''
    try { Install '0.3.0' } catch { $message = "$_" }
    Assert ($message -like '*Checksum mismatch*') 'a wrong checksum is reported'
    Assert ((Get-FileHash $installed).Hash -eq $second) 'a wrong checksum keeps the installed version'

    $message = ''
    try { Install '9.9.9' } catch { $message = "$_" }
    Assert ($message -like '*Download failed*') 'a failed download is reported'
    Assert ((Get-FileHash $installed).Hash -eq $second) 'a failed download keeps the installed version'
}
finally {
    $env:LOCALAPPDATA = $oldLocalAppData
    Stop-Process -Id $server.Id -Force -ErrorAction SilentlyContinue
    Remove-Item $root -Recurse -Force -ErrorAction SilentlyContinue
    Remove-Item $profileMarker -Force -ErrorAction SilentlyContinue
}
