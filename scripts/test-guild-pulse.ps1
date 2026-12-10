# E2E test: Guild pulse activity feed — 0.8.68.
# Run against a throwaway API:
#   $env:MUNKEHUB_DB="api/test-pulse.db"; $env:MUNKEHUB_PORT="4717"; $env:MUNKEHUB_ADMIN_TOKEN="testadmin"
#   go -C api run .
#   powershell -File scripts\test-guild-pulse.ps1
$ErrorActionPreference = "Stop"
$base = "http://localhost:4717/api/v1"
$fail = 0
function Check($name, $cond, $detail = "") {
    if ($cond) { Write-Host "  PASS  $name" -ForegroundColor Green }
    else { Write-Host "  FAIL  $name  $detail" -ForegroundColor Red; $script:fail++ }
}

$admin = @{ "X-Admin-Token" = "testadmin" }
$run = Get-Random
$tok = (Invoke-RestMethod -Method Post -Uri "$base/tokens" -Headers $admin -Body (@{label="pulse-$run"} | ConvertTo-Json)).token
$h = @{ Authorization = "Bearer $tok" }
Check "minted a token" ([bool]$tok)

# --- seed one row in every source -----------------------------------------
Invoke-RestMethod -Method Post -Uri "$base/rp/profiles" -Headers $h -Body (@{
    character = "Kragor"; author = "Kragor"; summary = "A grim orc warrior."
} | ConvertTo-Json) | Out-Null

Invoke-RestMethod -Method Post -Uri "$base/rp/journals" -Headers $h -Body (@{
    character = "Kragor"; author = "Kragor"; title = "The Long March"; body = "We walked north."
} | ConvertTo-Json) | Out-Null

Invoke-RestMethod -Method Post -Uri "$base/rp/scenes" -Headers $h -Body (@{
    title = "Tavern Brawl"; participants = "Kragor, Lira"; body = "Chairs flew."
} | ConvertTo-Json) | Out-Null

Invoke-RestMethod -Method Post -Uri "$base/rp/lore" -Headers $h -Body (@{
    title = "The Ashen Pact"; category = "History"; body = "An old oath."
} | ConvertTo-Json) | Out-Null

Invoke-RestMethod -Method Post -Uri "$base/board/orders" -Headers $h -Body (@{
    item_name = "Thorium Bar"; qty = 40; wanted_by = "Lira"
} | ConvertTo-Json) | Out-Null

Invoke-RestMethod -Method Post -Uri "$base/board/orders" -Headers $h -Body (@{
    item_name = "LFM: Scholomance"; qty = 1; wanted_by = "Kragor"
} | ConvertTo-Json) | Out-Null

Invoke-RestMethod -Method Post -Uri "$base/board/events" -Headers $h -Body (@{
    title = "Raid Night"; when_text = "Sunday 20:00"
} | ConvertTo-Json) | Out-Null

Invoke-RestMethod -Method Post -Uri "$base/announcements" -Headers $h -Body (@{
    title = "Guild Meeting"; body = "Everyone come."
} | ConvertTo-Json) | Out-Null

# --- assertions ------------------------------------------------------------
$feed = Invoke-RestMethod "$base/activity?limit=50"
$items = @($feed.items)
Check "feed returns items" ($items.Count -ge 8) "got=$($items.Count)"

$kinds = $items | ForEach-Object { $_.kind }
foreach ($k in @("journal", "scene", "lore", "profile", "order", "lfm", "event", "announcement")) {
    Check "feed contains kind '$k'" ($kinds -contains $k)
}

# Every item must carry an icon + verb text (the UI renders these directly).
$bad = @($items | Where-Object { -not $_.icon -or -not $_.text })
Check "every item has icon + text" ($bad.Count -eq 0) "bad=$($bad.Count)"

# Every item must carry a ref so the UI can jump to the source row.
$noRef = @($items | Where-Object { -not $_.ref })
Check "every item has a ref" ($noRef.Count -eq 0) "missing=$($noRef.Count)"

# Profile refs are character names; everything else is a numeric row id.
$prof = $items | Where-Object { $_.kind -eq "profile" } | Select-Object -First 1
Check "profile ref is the character name" ($prof.ref -eq "Kragor") "got='$($prof.ref)'"
$jrn = $items | Where-Object { $_.kind -eq "journal" } | Select-Object -First 1
Check "journal ref is numeric" ($jrn.ref -match '^\d+$') "got='$($jrn.ref)'"

# LFM marker must be stripped from the subject.
$lfm = $items | Where-Object { $_.kind -eq "lfm" } | Select-Object -First 1
Check "LFM subject has no 'LFM: ' prefix" ($lfm.subject -eq "Scholomance") "got='$($lfm.subject)'"

# Newest first: timestamps must be non-increasing.
$ats = @($items | ForEach-Object { $_.at })
$sorted = @($ats | Sort-Object -Descending)
Check "feed is newest-first" (($ats -join "|") -eq ($sorted -join "|"))

# limit is honoured.
$small = Invoke-RestMethod "$base/activity?limit=3"
Check "limit=3 returns 3" (@($small.items).Count -eq 3) "got=$(@($small.items).Count)"

# since= filters to newer rows only.
$future = [uri]::EscapeDataString("2099-01-01 00:00:00")
$none = Invoke-RestMethod "$base/activity?since=$future"
Check "since=future returns nothing" (@($none.items).Count -eq 0) "got=$(@($none.items).Count)"

# bad limit falls back to the default instead of erroring.
$badLimit = Invoke-RestMethod "$base/activity?limit=99999"
Check "limit=99999 falls back safely" (@($badLimit.items).Count -le 200)

# public read: no token needed.
$anon = Invoke-RestMethod "$base/activity"
Check "public read works without a token" (@($anon.items).Count -ge 8)

# --- level-up tracking -----------------------------------------------------
# A character's level is overwritten on every sync, so the API records a
# level_ups row when a KNOWN character gains levels. First sighting must NOT
# produce a level-up (nothing to compare against).
$charBase = @{
    name = "Kragor"; last_name = "Doomhammer"; realm = "Forever"; race = "Orc"
    class = "Warrior"; level = 40; ilvl = 50; professions = ""; prof_levels = ""; gold = 0
}
Invoke-RestMethod -Method Post -Uri "$base/characters" -Headers $h -Body ($charBase | ConvertTo-Json) | Out-Null
$afterFirst = Invoke-RestMethod "$base/activity?limit=50"
$lv1 = @($afterFirst.items | Where-Object { $_.kind -eq "levelup" })
Check "first sighting makes no level-up" ($lv1.Count -eq 0) "got=$($lv1.Count)"

# Same level again — still nothing.
Invoke-RestMethod -Method Post -Uri "$base/characters" -Headers $h -Body ($charBase | ConvertTo-Json) | Out-Null
$afterSame = Invoke-RestMethod "$base/activity?limit=50"
Check "same level makes no level-up" (@($afterSame.items | Where-Object { $_.kind -eq "levelup" }).Count -eq 0)

# Level 40 -> 42: exactly one level-up row, reading "reached level 42".
$charUp = $charBase.Clone(); $charUp.level = 42
Invoke-RestMethod -Method Post -Uri "$base/characters" -Headers $h -Body ($charUp | ConvertTo-Json) | Out-Null
$afterUp = Invoke-RestMethod "$base/activity?limit=50"
$lv2 = @($afterUp.items | Where-Object { $_.kind -eq "levelup" })
Check "level-up recorded" ($lv2.Count -eq 1) "got=$($lv2.Count)"
Check "level-up actor is the character" ($lv2[0].actor -eq "Kragor") "got='$($lv2[0].actor)'"
Check "level-up text reads 'reached level 42'" ($lv2[0].text -eq "reached level 42") "got='$($lv2[0].text)'"
Check "level-up has no quoted subject" (-not $lv2[0].subject) "got='$($lv2[0].subject)'"
Check "level-up has a ref" ([bool]$lv2[0].ref)

# A level DOWN (e.g. a deleted/re-created character) must not log anything.
$charDown = $charBase.Clone(); $charDown.level = 30
Invoke-RestMethod -Method Post -Uri "$base/characters" -Headers $h -Body ($charDown | ConvertTo-Json) | Out-Null
$afterDown = Invoke-RestMethod "$base/activity?limit=50"
Check "level-down makes no level-up" (@($afterDown.items | Where-Object { $_.kind -eq "levelup" }).Count -eq 1) "got=$(@($afterDown.items | Where-Object { $_.kind -eq 'levelup' }).Count)"

Write-Host ""
if ($fail -eq 0) { Write-Host "ALL CHECKS PASSED" -ForegroundColor Green }
else { Write-Host "$fail CHECK(S) FAILED" -ForegroundColor Red; exit 1 }
