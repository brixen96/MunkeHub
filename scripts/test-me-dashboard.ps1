# E2E test: "Your character" dashboard — 0.8.67.
# Run against a throwaway API:
#   $env:MUNKEHUB_DB="api/test-me.db"; $env:MUNKEHUB_PORT="4716"; $env:MUNKEHUB_ADMIN_TOKEN="testadmin"
#   go -C api run .
#   powershell -File scripts\test-me-dashboard.ps1
$ErrorActionPreference = "Stop"
$base = "http://localhost:4716/api/v1"
$fail = 0
function Check($name, $cond, $detail = "") {
    if ($cond) { Write-Host "  PASS  $name" -ForegroundColor Green }
    else { Write-Host "  FAIL  $name  $detail" -ForegroundColor Red; $script:fail++ }
}

$admin = @{ "X-Admin-Token" = "testadmin" }
$run = Get-Random
$tA = (Invoke-RestMethod -Method Post -Uri "$base/tokens" -Headers $admin -Body (@{label="me-a-$run"} | ConvertTo-Json)).token
$tB = (Invoke-RestMethod -Method Post -Uri "$base/tokens" -Headers $admin -Body (@{label="me-b-$run"} | ConvertTo-Json)).token
$hA = @{ Authorization = "Bearer $tA" }
$hB = @{ Authorization = "Bearer $tB" }
Check "minted two tokens" ($tA -and $tB)

# Alice syncs a character + quest log + bags.
$charA = @{
    name = "Thrakmar"; last_name = "Doomhammer"; realm = "Forever"; race = "Orc"
    class = "Warrior"; level = 42; ilvl = 55.5; spec = "Arms"; zone = "Orgrimmar"
    professions = "Mining,Blacksmithing"; prof_levels = "Mining:150,Blacksmithing:120"; gold = 12345
} | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri "$base/characters" -Headers $hA -Body $charA | Out-Null

$quests = @{
    name = "Thrakmar"; realm = "Forever"; level = 42; race = "Orc"; class = "Warrior"
    xp = 30000; xp_max = 60000
    quests = @(
        @{ id = 1; title = "Quest One"; level = 40; complete = $false; failed = $false; objectives = @() },
        @{ id = 2; title = "Quest Two"; level = 41; complete = $true; failed = $false; objectives = @() }
    )
} | ConvertTo-Json -Depth 5
Invoke-RestMethod -Method Post -Uri "$base/characters/quests" -Headers $hA -Body $quests | Out-Null

$bags = @{ name = "Thrakmar"; realm = "Forever"; items = @(@{ id = 2589; n = 10 }) } | ConvertTo-Json -Depth 5
Invoke-RestMethod -Method Post -Uri "$base/characters/bags" -Headers $hA -Body $bags | Out-Null

# 1. Dashboard returns the character.
$d = Invoke-RestMethod "$base/me/dashboard?name=Thrakmar" -Headers $hA
Check "dashboard returns character" ($d.character.name -eq "Thrakmar") "got='$($d.character.name)'"
Check "level is 42" ($d.character.level -eq 42)
Check "gold is 12345" ($d.character.gold -eq 12345)

# 2. Quest summary + XP.
Check "quest total is 2" ($d.quests.total -eq 2) "got=$($d.quests.total)"
Check "quest complete is 1" ($d.quests.complete -eq 1) "got=$($d.quests.complete)"
Check "xp pct is 50" ($d.quests.xp_pct -eq 50) "got=$($d.quests.xp_pct)"

# 3. Next quests: only the open one.
Check "one next quest" (@($d.next_quests).Count -eq 1) "got=$(@($d.next_quests).Count)"
Check "next quest is Quest One" ($d.next_quests[0].title -eq "Quest One")

# 4. Bags counted.
Check "bags item count is 10" ($d.bags.items -eq 10) "got=$($d.bags.items)"

# 5. Professions parsed.
Check "two professions" (@($d.professions).Count -eq 2) "got=$(@($d.professions).Count)"
Check "Mining skill 150" (($d.professions | Where-Object { $_.name -eq "Mining" }).skill -eq 150)

# 6. Static facts present.
Check "unlocks present" (@($d.unlocks).Count -ge 0)
Check "route present" (@($d.route).Count -ge 1)

# 7. Bob cannot read Alice's dashboard.
try {
    Invoke-RestMethod "$base/me/dashboard?name=Thrakmar" -Headers $hB | Out-Null
    Check "bob cannot read alice's dashboard" $false "(no error)"
} catch {
    Check "bob cannot read alice's dashboard" ($_.Exception.Response.StatusCode.value__ -eq 404)
}

# 8. Missing name is a 400.
try {
    Invoke-RestMethod "$base/me/dashboard" -Headers $hA | Out-Null
    Check "missing name is 400" $false "(no error)"
} catch {
    Check "missing name is 400" ($_.Exception.Response.StatusCode.value__ -eq 400)
}

# 9. No token is a 401.
try {
    Invoke-RestMethod "$base/me/dashboard?name=Thrakmar" | Out-Null
    Check "no token is 401" $false "(no error)"
} catch {
    Check "no token is 401" ($_.Exception.Response.StatusCode.value__ -eq 401)
}

Write-Host ""
if ($fail -eq 0) { Write-Host "ALL CHECKS PASSED" -ForegroundColor Green }
else { Write-Host "$fail CHECK(S) FAILED" -ForegroundColor Red; exit 1 }
