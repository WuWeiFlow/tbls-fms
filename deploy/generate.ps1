$ErrorActionPreference = 'Stop'
Push-Location -LiteralPath $PSScriptRoot
$previousDsn = $env:TBLS_DSN
try {
    $exe = if (Test-Path -LiteralPath '.\FMS-DBDoc.exe' -PathType Leaf) { '.\FMS-DBDoc.exe' } else { '.\tbls-fms.exe' }
    foreach ($file in '.env', '.tbls.yml', $exe) {
        if (!(Test-Path -LiteralPath $file -PathType Leaf)) {
            throw "Missing $file in $PSScriptRoot. See .env.example and README.zh-CN.md."
        }
    }
    # Read only the connection URL. Never evaluate the file as shell code.
    $lines = @(Get-Content -LiteralPath .env -Encoding UTF8 |
        Where-Object { $_ -match '^\s*(?:export\s+)?TBLS_DSN\s*=' })
    if ($lines.Count -ne 1) { throw 'Expected one TBLS_DSN=... line in .env.' }
    $dsn = ($lines[0] -split '=', 2)[1].Trim()
    if ($dsn -match '^([\x22\x27])(.*)\1$') { $dsn = $Matches[2] }
    if (!$dsn -or $dsn -like '*USER:PASSWORD@HOST*') {
        throw 'Set the actual TBLS_DSN in .env first.'
    }
    $env:TBLS_DSN = $dsn
    & $exe doc --config .tbls.yml --force
    if ($LASTEXITCODE -ne 0) { throw "tbls-fms failed (exit $LASTEXITCODE)." }
    Write-Host "Generated database documentation in $PSScriptRoot (see docPath in .tbls.yml)."
} finally {
    $env:TBLS_DSN = $previousDsn
    Pop-Location
}
