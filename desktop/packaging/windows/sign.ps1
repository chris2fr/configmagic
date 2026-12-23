# sign.ps1 FILE... : signs Windows programs with Authenticode. Used by the release workflow and,
# for the installer and its uninstaller, by installer.nsi. How is set by WINDOWS_SIGNING:
#   azure  Azure Artifact Signing (formerly Trusted Signing): AZURE_TENANT_ID, AZURE_CLIENT_ID,
#          AZURE_CLIENT_SECRET, AZURE_SIGNING_ENDPOINT, AZURE_SIGNING_ACCOUNT, AZURE_SIGNING_PROFILE
#   pfx    a certificate file: WINDOWS_CERT_PFX_BASE64, WINDOWS_CERT_PASSWORD. Public authorities no
#          longer hand out such files: this is for trying the pipeline, or a company's own authority.
# Anything else: nothing is signed. A signature asked for and not made stops the build.
param([Parameter(Mandatory, ValueFromRemainingArguments)][string[]]$Files)
$ErrorActionPreference = 'Stop'
$mode = $env:WINDOWS_SIGNING
if ($mode -ne 'azure' -and $mode -ne 'pfx') { Write-Host 'sign: signing is off'; exit 0 }

function Need([string[]]$names) {
    foreach ($n in $names) {
        if (-not [Environment]::GetEnvironmentVariable($n)) { throw "sign: $n is not set" }
    }
}
$tools = Join-Path ($env:RUNNER_TEMP ?? $env:TEMP) 'signing'
New-Item -ItemType Directory -Force $tools | Out-Null

# A NuGet package, pinned, unpacked once.
function Package($id, $version) {
    $dir = Join-Path $tools "$id.$version"
    if (-not (Test-Path $dir)) {
        $zip = "$dir.zip"
        Invoke-WebRequest "https://api.nuget.org/v3-flatcontainer/$id/$version/$id.$version.nupkg" -OutFile $zip
        Expand-Archive $zip $dir
    }
    $dir
}

$sdk = Package 'microsoft.windows.sdk.buildtools' '10.0.28000.2705'
$signtool = (Get-ChildItem $sdk -Recurse -Filter signtool.exe | Where-Object { $_.Directory.Name -eq 'x64' } | Select-Object -First 1).FullName
if (-not $signtool) { throw 'sign: signtool.exe not found' }

$common = @('sign', '/v', '/fd', 'SHA256', '/td', 'SHA256', '/d', 'ConfigMagic', '/du', 'https://www.configmagic.com/')
if ($mode -eq 'azure') {
    Need 'AZURE_TENANT_ID', 'AZURE_CLIENT_ID', 'AZURE_CLIENT_SECRET', 'AZURE_SIGNING_ENDPOINT', 'AZURE_SIGNING_ACCOUNT', 'AZURE_SIGNING_PROFILE'
    $client = Package 'microsoft.artifactsigning.client' '1.0.128'
    $metadata = Join-Path $tools 'metadata.json'
    @{ Endpoint = $env:AZURE_SIGNING_ENDPOINT; CodeSigningAccountName = $env:AZURE_SIGNING_ACCOUNT; CertificateProfileName = $env:AZURE_SIGNING_PROFILE } |
        ConvertTo-Json | Set-Content $metadata
    $how = @('/tr', 'http://timestamp.acs.microsoft.com', '/dlib', (Join-Path $client 'bin\x64\Azure.CodeSigning.Dlib.dll'), '/dmdf', $metadata)
    & $signtool @common @how @Files
    if ($LASTEXITCODE -ne 0) { throw 'sign: signtool failed' }
    & $signtool verify /pa @Files
    if ($LASTEXITCODE -ne 0) { throw 'sign: the signature does not verify' }
} else {
    Need 'WINDOWS_CERT_PFX_BASE64', 'WINDOWS_CERT_PASSWORD'
    $pfx = Join-Path $tools 'cert.pfx'
    try {
        [IO.File]::WriteAllBytes($pfx, [Convert]::FromBase64String($env:WINDOWS_CERT_PFX_BASE64))
        & $signtool @common /tr http://timestamp.digicert.com /f $pfx /p $env:WINDOWS_CERT_PASSWORD @Files
        if ($LASTEXITCODE -ne 0) { throw 'sign: signtool failed' }
    } finally {
        Remove-Item $pfx -ErrorAction SilentlyContinue
    }
}
