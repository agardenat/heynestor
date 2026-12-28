& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    $releases = 'https://github.com/agardenat/heynestor/releases'
    $dir = Join-Path $env:LOCALAPPDATA 'Programs\heynestor'
    $exe = Join-Path $dir 'heynestor.exe'

    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    $request = [Net.WebRequest]::Create("$releases/latest")
    $request.AllowAutoRedirect = $false
    $request.UserAgent = 'heynestor-install'
    $response = $request.GetResponse()
    $latest = "$($response.Headers['Location'])" -replace '^.*/v', ''
    $response.Close()
    if ($latest -notmatch '^\d+\.\d+\.\d+$') { throw "heynestor : dernière version introuvable ($releases)" }

    $current = ''
    if (Test-Path $exe) { $current = ("$(& $exe version)" -split ' ')[1] }
    if ($current -eq "v$latest") {
        Write-Host "==> heynestor $latest : à jour"
    } else {
        $arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
        $name = "heynestor_$($latest)_windows_$arch.zip"
        $tmp = Join-Path ([IO.Path]::GetTempPath()) "heynestor-$([guid]::NewGuid())"
        New-Item -ItemType Directory $tmp | Out-Null
        $zip = Join-Path $tmp $name
        $sums = Join-Path $tmp 'SHA256SUMS'
        Write-Host "==> téléchargement de $name"
        Invoke-WebRequest -UseBasicParsing -Uri "$releases/download/v$latest/$name" -OutFile $zip
        Invoke-WebRequest -UseBasicParsing -Uri "$releases/download/v$latest/SHA256SUMS" -OutFile $sums
        $want = Get-Content $sums | ForEach-Object { $f = -split $_; if ($f[1] -eq $name) { $f[0] } } | Select-Object -First 1
        if (-not $want -or (Get-FileHash -Algorithm SHA256 $zip).Hash -ne $want) { throw "heynestor : empreinte de $name incorrecte" }
        New-Item -ItemType Directory -Force $dir | Out-Null
        try {
            Expand-Archive -Force -Path $zip -DestinationPath $dir
        } catch {
            throw "heynestor : écriture dans $dir impossible, fermer heynestor puis relancer ($_)"
        }
        Remove-Item $zip, $sums
        Remove-Item $tmp
        Write-Host "==> $(& $exe version) : $exe"
    }

    $user = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (("$user" -split ';') -notcontains $dir) {
        $value = if ($user) { "$($user.TrimEnd(';'));$dir" } else { $dir }
        [Environment]::SetEnvironmentVariable('Path', $value, 'User')
        Write-Host "==> $dir ajouté au PATH de l'utilisateur"
    }
    if (($env:Path -split ';') -notcontains $dir) { $env:Path = "$($env:Path.TrimEnd(';'));$dir" }
}
