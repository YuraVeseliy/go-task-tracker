$ErrorActionPreference = 'Stop'

function Invoke-Checked {
    param([string]$Program, [string[]]$Arguments)
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Program $($Arguments -join ' ') exited with code $LASTEXITCODE"
    }
}

$modules = @('task', 'academic', 'stats', 'internal')
$services = @('task-service', 'academic-service', 'stats-service')
$ports = @{ task = 8080; academic = 8081; stats = 8082 }
$modulePrefix = 'github.com/student/go-task-tracker'
$coverageImage = 'golang:1.25-bookworm'
$project = "tracker-cov-$([guid]::NewGuid().ToString('N').Substring(0, 12))"
$tempRoot = (Resolve-Path -LiteralPath ([IO.Path]::GetTempPath())).Path.TrimEnd('\', '/')
$scratch = Join-Path $tempRoot $project
$overridePath = Join-Path $scratch 'coverage.yaml'
$compose = @('compose', '-p', $project, '-f', 'docker-compose.yaml', '-f', $overridePath)
$previousURLs = @{}
$toolContainer = $null
$started = $false

Push-Location (Join-Path $PSScriptRoot '..')
try {
    $packages = foreach ($module in $modules) {
        Invoke-Checked go @('-C', $module, 'list', '-f', '{{if .GoFiles}}{{.ImportPath}}{{end}}', './...') |
            Where-Object { $_ -and $_ -notmatch '/(mocks|internal/pb/(task_api|academic_api|stats_api))$' }
    }
    $linked = foreach ($module in $modules[0..2]) {
        Invoke-Checked go @('-C', $module, 'list', '-deps', './cmd/app')
    }
    $unlinked = @($packages | Where-Object { $_ -notin $linked })
    if ($unlinked.Count -gt 0) {
        throw "These packages are not linked to any service: $($unlinked -join ', ')"
    }

    $outputDir = New-Item -ItemType Directory -Path (Join-Path $scratch 'data') -Force
    $override = @'
x-coverage: &coverage
  environment:
    GOCOVERDIR: /tmp/tracker-cover
  entrypoint: ["/bin/sh", "-ec", "mkdir -p /tmp/tracker-cover && exec /usr/local/bin/service"]

services:
  task-db:
    ports: !override []
  academic-db:
    ports: !override []
  stats-db:
    ports: !override []
  kafka:
    ports: !override []
  redis:
    ports: !override []
'@
    foreach ($module in $modules[0..2]) {
        $override += [Environment]::NewLine + @"
  $module-service:
    <<: *coverage
    ports: !override ["127.0.0.1::$($ports[$module])"]
    build:
      args:
        COVERAGE_FLAGS: "-cover -covermode=atomic -coverpkg=$modulePrefix/$module/...,$modulePrefix/internal/..."
"@
    }
    Set-Content -LiteralPath $overridePath -Value $override -Encoding ascii

    $started = $true
    Invoke-Checked docker ($compose + @('up', '--build', '-d') + $services)
    foreach ($module in $modules[0..2]) {
        $key = "TRACKER_TEST_$($module.ToUpperInvariant())_URL"
        $previousURLs[$key] = [Environment]::GetEnvironmentVariable($key)
        $endpoint = (Invoke-Checked docker ($compose + @('port', "$module-service", "$($ports[$module])"))).Trim()
        [Environment]::SetEnvironmentVariable($key, "http://$endpoint")
    }

    foreach ($module in $modules[0..2]) {
        $database = Invoke-Checked docker ($compose + @(
            'exec', '-T', "$module-db", 'psql', '-X', '-v', 'ON_ERROR_STOP=1', '-U', "$($module)_app",
            '-d', "$($module)_db", '-Atc', 'SELECT current_database(), current_user'
        ))
        if ($database -ne "$($module)_db|$($module)_app") {
            throw "$module-db returned an unexpected database or role: $database"
        }
    }
    Write-Host 'Three PostgreSQL databases verified.'

    foreach ($module in $modules) {
        Invoke-Checked go @('-C', $module, 'test', '-count=1', '-v', './...')
    }

    Invoke-Checked docker ($compose + @('stop', '-t', '25') + $services)
    $coveragePaths = foreach ($service in $services) {
        $serviceID = Invoke-Checked docker ($compose + @('ps', '-aq', $service))
        $exitCode = Invoke-Checked docker @('inspect', '--format', '{{.State.ExitCode}}', $serviceID)
        if ($exitCode -ne '0') {
            throw "$service exited with code $exitCode while collecting coverage"
        }
        $destination = Join-Path $outputDir.FullName $service
        Invoke-Checked docker ($compose + @('cp', ('{0}:/tmp/tracker-cover' -f $service), $destination)) | Out-Host
        if (-not (Get-ChildItem -LiteralPath $destination -Filter 'covcounters.*')) {
            throw "$service did not emit coverage counters"
        }
        "/tmp/input/$service"
    }

    $toolContainer = Invoke-Checked docker @('create', '--network', 'none', $coverageImage,
        'go', 'tool', 'covdata', 'textfmt', "-i=$($coveragePaths -join ',')", '-o=/tmp/profile.out')
    Invoke-Checked docker @('cp', $outputDir.FullName, ('{0}:/tmp/input' -f $toolContainer))
    Invoke-Checked docker @('start', '-a', $toolContainer)
    $profile = Join-Path $scratch 'profile.out'
    Invoke-Checked docker @('cp', ('{0}:/tmp/profile.out' -f $toolContainer), $profile)

    $blocks = @{}
    foreach ($line in (Get-Content -LiteralPath $profile | Select-Object -Skip 1)) {
        if ($line -notmatch '^(?<block>(?<file>.+):\d+\.\d+,\d+\.\d+)\s+(?<size>\d+)\s+(?<count>\d+)$') {
            throw "Unexpected coverage line: $line"
        }
        $block = $Matches.block
        $file = $Matches.file
        $size = [int]$Matches.size
        $hit = [long]$Matches.count -gt 0
        if ($blocks.ContainsKey($block)) {
            if ($blocks[$block].Size -ne $size) { throw "Inconsistent coverage for $block" }
            $blocks[$block].Hit = $blocks[$block].Hit -or $hit
        } else {
            $package = $file.Substring(0, $file.LastIndexOf('/'))
            $module = ($package.Substring($modulePrefix.Length + 1) -split '/')[0]
            $blocks[$block] = @{ Package = $package; Module = $module; Size = $size; Hit = $hit }
        }
    }

    $total = 0
    $covered = 0
    foreach ($module in $modules) {
        $production = @($blocks.Values | Where-Object { $_.Module -eq $module -and $_.Package -in $packages })
        if ($production.Count -eq 0) { throw "No coverage data for $module" }
        $size = ($production | ForEach-Object { $_.Size } | Measure-Object -Sum).Sum
        $hit = ($production | Where-Object { $_.Hit } | ForEach-Object { $_.Size } | Measure-Object -Sum).Sum
        Write-Host ('{0,-10} {1,5:F1}% ({2}/{3} statements)' -f $module, (100 * $hit / $size), $hit, $size)
        $total += $size
        $covered += $hit
    }
    Write-Host ('Total      {0,5:F1}% ({1}/{2} statements)' -f (100 * $covered / $total), $covered, $total)
    $generated = @($blocks.Values | Where-Object { $_.Package -notin $packages })
    if ($generated.Count -gt 0) {
        $size = ($generated | ForEach-Object { $_.Size } | Measure-Object -Sum).Sum
        $hit = ($generated | Where-Object { $_.Hit } | ForEach-Object { $_.Size } | Measure-Object -Sum).Sum
        Write-Host ('Generated  {0,5:F1}% ({1}/{2} statements)' -f (100 * $hit / $size), $hit, $size)
    }
    if (100 * $covered -lt 60 * $total) { throw 'Go statement coverage is below 60%.' }
} catch {
    if ($started) { & docker @compose logs --no-color --tail 15 @services | Out-Host }
    throw
} finally {
    foreach ($key in $previousURLs.Keys) { [Environment]::SetEnvironmentVariable($key, $previousURLs[$key]) }
    if ($toolContainer) { & docker rm $toolContainer | Out-Null }
    if ($started) { & docker @compose down --volumes --rmi local | Out-Host }
    if (Test-Path -LiteralPath $scratch) {
        $resolved = (Resolve-Path -LiteralPath $scratch).Path
        if ((Split-Path -Parent $resolved) -eq $tempRoot -and (Split-Path -Leaf $resolved) -eq $project) {
            Remove-Item -LiteralPath $resolved -Recurse -Force
        }
    }
    Pop-Location
}
