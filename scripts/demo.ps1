param(
    [string]$BaseUrl = 'http://127.0.0.1:8080',
    [string]$StatsUrl = 'http://127.0.0.1:8082'
)

$ErrorActionPreference = 'Stop'
$BaseUrl = $BaseUrl.TrimEnd('/')

function Invoke-Tracker {
    param([string]$Method, [string]$Route, [hashtable]$Data, [string]$Url = $BaseUrl)
    $request = @{ Method = $Method; Uri = "$($Url.TrimEnd('/'))$Route"; TimeoutSec = 5 }
    if ($null -ne $Data) {
        $request.ContentType = 'application/json; charset=utf-8'
        $request.Body = $Data | ConvertTo-Json -Compress
    }
    Invoke-RestMethod @request
}

$ready = $false
for ($i = 0; $i -lt 20; $i++) {
    try {
        $null = Invoke-Tracker -Method Get -Route '/users'
        $ready = $true
        break
    } catch {
        Start-Sleep -Seconds 1
    }
}
if (-not $ready) { throw "The HTTP gateway at $BaseUrl is unavailable. Check docker compose ps and logs." }

$profile = Invoke-Tracker -Method Post -Route '/users' -Data @{ name = 'Demo student' }
$task = Invoke-Tracker -Method Post -Route '/tasks' -Data @{ user_id = $profile.id; title = 'Read Go arrays' }
$null = Invoke-Tracker -Method Post -Route '/tasks' -Data @{ user_id = $profile.id; title = 'Prepare the slides' }
$null = Invoke-Tracker -Method Patch -Route "/tasks/$($task.id)/status" -Data @{ status = 'done' }

$statsRoute = "/users/$($profile.id)/stats"
for ($i = 0; $i -lt 30; $i++) {
    try {
        $progress = Invoke-Tracker -Method Get -Route $statsRoute -Url $StatsUrl
        if ([long]$progress.total -eq 2 -and [long]$progress.done -eq 1 -and $progress.percent -eq 50) {
            Write-Host "Progress: $($progress.done) of $($progress.total) ($($progress.percent)%)"
            Write-Host 'Repeating GET to read the cached counts:'
            Invoke-Tracker -Method Get -Route $statsRoute -Url $StatsUrl | ConvertTo-Json -Depth 5
            return
        }
    } catch {
        Write-Verbose $_.Exception.Message
    }
    Start-Sleep -Seconds 1
}
throw 'The statistics did not reach 50%. Check docker compose logs task-service stats-service.'
