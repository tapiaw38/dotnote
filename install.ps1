& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'

    $architecture = $env:PROCESSOR_ARCHITEW6432
    if (-not $architecture) { $architecture = $env:PROCESSOR_ARCHITECTURE }
    if ($architecture -ne 'AMD64') {
        throw "Dotnote releases are built for x86-64 only; this machine is $architecture. Nothing was installed."
    }

    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $releases = $env:DOTNOTE_RELEASES_URL
    if (-not $releases) { $releases = 'https://github.com/tapiaw38/dotnote/releases' }
    $version = $env:DOTNOTE_VERSION
    if ($version) {
        $source = "$releases/download/v$($version -replace '^v', '')"
    }
    else {
        $source = "$releases/latest/download"
    }
    $asset = 'dotnote-windows-amd64.exe'

    $work = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $work | Out-Null
    try {
        Write-Host "Downloading Dotnote $(if ($version) { $version } else { '(latest release)' })..."
        $sums = Join-Path $work 'SHA256SUMS'
        $download = Join-Path $work $asset
        foreach ($file in @(@{ Name = 'SHA256SUMS'; Path = $sums }, @{ Name = $asset; Path = $download })) {
            try {
                Invoke-WebRequest -UseBasicParsing -Uri "$source/$($file.Name)" -OutFile $file.Path
            }
            catch {
                throw "Download failed: $source/$($file.Name). Nothing was changed."
            }
        }

        $expected = $null
        foreach ($line in Get-Content -Path $sums) {
            $fields = $line.Trim() -split '\s+', 2
            if ($fields.Count -eq 2 -and $fields[1].TrimStart('*') -eq $asset) { $expected = $fields[0] }
        }
        if (-not $expected) { throw "SHA256SUMS has no entry for $asset. Nothing was changed." }
        if ((Get-FileHash -Algorithm SHA256 -Path $download).Hash -ne $expected) {
            throw "Checksum mismatch for $asset. Nothing was changed."
        }

        $directory = Join-Path $env:LOCALAPPDATA 'Programs\Dotnote'
        New-Item -ItemType Directory -Force -Path $directory | Out-Null
        $binary = Join-Path $directory 'dotnote.exe'
        $previous = $null
        if (Test-Path $binary) {
            Get-ChildItem -Path $directory -Filter 'dotnote.exe.old*' | Remove-Item -Force -ErrorAction SilentlyContinue
            $previous = "$binary.old-$([Guid]::NewGuid().ToString('N'))"
            Move-Item -Path $binary -Destination $previous
        }
        try {
            Move-Item -Path $download -Destination $binary
        }
        catch {
            if ($previous) { Move-Item -Path $previous -Destination $binary }
            throw
        }
        if ($previous) { Remove-Item -Path $previous -Force -ErrorAction SilentlyContinue }
    }
    finally {
        Remove-Item -Path $work -Recurse -Force -ErrorAction SilentlyContinue
    }

    $protocol = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Software\Classes\dotnote')
    try {
        $protocol.SetValue('', 'URL:Dotnote Protocol')
        $protocol.SetValue('URL Protocol', '')
        $command = $protocol.CreateSubKey('shell\open\command')
        try { $command.SetValue('', ('"{0}" "%1"' -f $binary)) }
        finally { $command.Close() }
    }
    finally { $protocol.Close() }

    $shortcut = (New-Object -ComObject WScript.Shell).CreateShortcut((Join-Path ([Environment]::GetFolderPath('Programs')) 'Dotnote.lnk'))
    $shortcut.TargetPath = $binary
    $shortcut.WorkingDirectory = $directory
    $shortcut.Description = 'Markdown notes'
    $shortcut.Save()

    $environment = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
    try {
        $path = [string]$environment.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
        $entries = @($path -split ';' | Where-Object { $_ })
        if ($entries -notcontains $directory) {
            $environment.SetValue('Path', (($entries + $directory) -join ';'), [Microsoft.Win32.RegistryValueKind]::ExpandString)
            [Environment]::SetEnvironmentVariable('DOTNOTE_PATH_REFRESH', $null, 'User')
        }
    }
    finally {
        $environment.Close()
    }
    if (($env:Path -split ';') -notcontains $directory) { $env:Path = "$env:Path;$directory" }

    Write-Host "Installed: $binary"
    Write-Host 'Dotnote is in the Start menu. Open a new terminal to run dotnote.'

    $webView = '{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'
    $installed = @(
        "HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\$webView",
        "HKLM:\SOFTWARE\Microsoft\EdgeUpdate\Clients\$webView",
        "HKCU:\Software\Microsoft\EdgeUpdate\Clients\$webView"
    ) | Where-Object {
        $runtime = Get-ItemProperty -Path $_ -ErrorAction SilentlyContinue
        $runtime -and $runtime.pv -and $runtime.pv -ne '0.0.0.0'
    }
    if (-not $installed) {
        Write-Warning 'Dotnote needs the Microsoft Edge WebView2 Runtime. Download it from https://developer.microsoft.com/microsoft-edge/webview2/#download-section'
    }
}
