# MunkeAI autocomplete tests.
#
# Expects the API running on $Base with a throwaway DB. Seeds one auction
# page + one quest log, then checks the suggestion endpoint.
#
#   $env:MUNKEHUB_DB="api/test-auto.db"; $env:MUNKEHUB_PORT="4722"
#   $env:MUNKEHUB_ADMIN_TOKEN="testadmin"
#   go -C api run .
#   powershell -File scripts\test-munkeai-autocomplete.ps1

param(
    [string]$Base = "http://127.0.0.1:4722"
)

$ErrorActionPreference = "Stop"
$pass = 0; $fail = 0

function Check($name, $cond, $detail = "") {
    if ($cond) {
        $script:pass++
        Write-Host "  PASS  $name" -ForegroundColor Green
    } else {
        $script:fail++
        Write-Host "  FAIL  $name $detail" -ForegroundColor Red
    }
}

function Suggest($q, $limit = 8) {
    $url = "$Base/api/v1/ai/autocomplete?q=$([uri]::EscapeDataString($q))&limit=$limit"
    return (Invoke-RestMethod -Uri $url -TimeoutSec 20).suggestions
}

Write-Host "`n=== MunkeAI autocomplete tests ($Base) ===" -ForegroundColor Cyan

# --- seed ----------------------------------------------------------------
$admin = @{ "X-Admin-Token" = "testadmin" }
$tok = (Invoke-RestMethod -Uri "$Base/api/v1/tokens" -Method Post -Headers $admin `
    -ContentType "application/json" -Body '{"label":"auto-test"}').token
$h = @{ "Authorization" = "Bearer $tok"; "Content-Type" = "application/json" }

$quests = @{
    name = "Kragor"; realm = "Forever"; level = 42; race = "Orc"; class = "Warrior"
    xp = 1000; xp_max = 5000
    quests = @(
        @{ id = 4001; title = "Benediction of the Damned"; level = 60; complete = $false },
        @{ id = 4002; title = "The Benediction Ritual"; level = 58; complete = $false }
    )
} | ConvertTo-Json -Depth 6
Invoke-RestMethod -Uri "$Base/api/v1/characters/quests" -Method Post -Headers $h `
    -Body $quests -TimeoutSec 20 | Out-Null

# --- short query ---------------------------------------------------------
$r = @(Suggest "b")
Check "1-char query returns nothing" ($r.Count -eq 0) "got $($r.Count)"

$r = @(Suggest "")
Check "empty query returns nothing" ($r.Count -eq 0) "got $($r.Count)"

# --- quest suggestions ---------------------------------------------------
$r = @(Suggest "benedi")
Check "quest titles are suggested" (@($r | Where-Object { $_.kind -eq "quest" }).Count -ge 1) `
    "got $($r.Count) total"
Check "quest suggestion has the right name" `
    (@($r | Where-Object { $_.name -eq "Benediction of the Damned" }).Count -eq 1)
Check "quest suggestion carries its id" `
    (@($r | Where-Object { $_.name -eq "Benediction of the Damned" })[0].id -eq 4001)

# --- shape ---------------------------------------------------------------
Check "every suggestion has a name" (@($r | Where-Object { -not $_.name }).Count -eq 0)
Check "every suggestion has a kind" `
    (@($r | Where-Object { $_.kind -ne "item" -and $_.kind -ne "quest" }).Count -eq 0)

# --- limit ---------------------------------------------------------------
$r = @(Suggest "benedi" 2)
Check "limit is respected" ($r.Count -le 2) "got $($r.Count)"

$r = @(Suggest "benedi" 999)
Check "limit above max falls back to 8" ($r.Count -le 8) "got $($r.Count)"

# --- no match ------------------------------------------------------------
$r = @(Suggest "zzzznotathing")
Check "no match returns empty" ($r.Count -eq 0) "got $($r.Count)"

# --- public (no token) ---------------------------------------------------
$r = Invoke-RestMethod -Uri "$Base/api/v1/ai/autocomplete?q=benedi" -TimeoutSec 20
Check "works without a token" ($null -ne $r.suggestions)

Write-Host "`n=== $pass passed, $fail failed ===" -ForegroundColor $(if ($fail -eq 0) { "Green" } else { "Red" })
if ($fail -gt 0) { exit 1 }
