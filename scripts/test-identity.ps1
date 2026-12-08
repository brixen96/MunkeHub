# E2E test: site-wide identity ("who am I") — 0.8.61.
# Run against a throwaway API:
#   $env:MUNKEHUB_DB="api/test-identity.db"; $env:MUNKEHUB_PORT="4715"; $env:MUNKEHUB_ADMIN_TOKEN="testadmin"
#   go -C api run .
#   powershell -File scripts\test-identity.ps1
$ErrorActionPreference = "Stop"
$base = "http://localhost:4715/api/v1"
$fail = 0
function Check($name, $cond, $detail = "") {
    if ($cond) { Write-Host "  PASS  $name" -ForegroundColor Green }
    else { Write-Host "  FAIL  $name  $detail" -ForegroundColor Red; $script:fail++ }
}

$admin = @{ "X-Admin-Token" = "testadmin" }
$run = Get-Random
$tA = (Invoke-RestMethod -Method Post -Uri "$base/tokens" -Headers $admin -Body (@{label="alice-$run"} | ConvertTo-Json)).token
$tB = (Invoke-RestMethod -Method Post -Uri "$base/tokens" -Headers $admin -Body (@{label="bob-$run"} | ConvertTo-Json)).token
$hA = @{ Authorization = "Bearer $tA" }
$hB = @{ Authorization = "Bearer $tB" }
Check "minted two tokens" ($tA -and $tB)

# Sync a character for alice (the helper path posts this shape).
$charA = @{
    name = "Thrakmar"; last_name = "Doomhammer"; realm = "Forever"; race = "Orc"
    class = "Warrior"; level = 42; ilvl = 55.5; spec = "Arms"; zone = "Orgrimmar"
    professions = "Mining:150,Blacksmithing:120"; gold = 12345
} | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri "$base/characters" -Headers $hA -Body $charA | Out-Null

# Sync a different character for bob.
$charB = @{
    name = "Elowen"; last_name = ""; realm = "Forever"; race = "Night Elf"
    class = "Druid"; level = 30; ilvl = 40; spec = "Feral"; zone = "Darnassus"
    professions = "Herbalism:100"; gold = 500
} | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri "$base/characters" -Headers $hB -Body $charB | Out-Null

# 1. No active character yet.
$me = Invoke-RestMethod "$base/rp/me" -Headers $hA
Check "active_character empty initially" ($me.active_character -eq "") "got='$($me.active_character)'"
Check "alice sees her character" (@($me.characters | Where-Object { $_.name -eq "Thrakmar" }).Count -eq 1)

# 2. Alice picks her character.
$r = Invoke-RestMethod -Method Post -Uri "$base/rp/active" -Headers $hA -Body '{"character":"Thrakmar"}'
Check "set active ok" ($r.ok -eq $true)
Check "set active echoes name" ($r.active_character -eq "Thrakmar")

# 3. It persists across requests (server-side, not just the browser).
$me = Invoke-RestMethod "$base/rp/me" -Headers $hA
Check "active_character persisted" ($me.active_character -eq "Thrakmar") "got='$($me.active_character)'"

# 4. Bob cannot claim alice's character.
try {
    Invoke-RestMethod -Method Post -Uri "$base/rp/active" -Headers $hB -Body '{"character":"Thrakmar"}' | Out-Null
    Check "bob cannot claim alice's char" $false "(no error)"
} catch {
    Check "bob cannot claim alice's char" ($_.Exception.Response.StatusCode.value__ -eq 403)
}

# 5. Bob's identity is independent.
$meB = Invoke-RestMethod "$base/rp/me" -Headers $hB
Check "bob's active is still empty" ($meB.active_character -eq "") "got='$($meB.active_character)'"
Invoke-RestMethod -Method Post -Uri "$base/rp/active" -Headers $hB -Body '{"character":"Elowen"}' | Out-Null
$meB = Invoke-RestMethod "$base/rp/me" -Headers $hB
Check "bob set his own" ($meB.active_character -eq "Elowen")
$meA = Invoke-RestMethod "$base/rp/me" -Headers $hA
Check "alice unaffected by bob" ($meA.active_character -eq "Thrakmar")

# 6. Unknown character -> 403.
try {
    Invoke-RestMethod -Method Post -Uri "$base/rp/active" -Headers $hA -Body '{"character":"Nobody"}' | Out-Null
    Check "unknown character rejected" $false "(no error)"
} catch {
    Check "unknown character rejected" ($_.Exception.Response.StatusCode.value__ -eq 403)
}

# 7. Empty character -> 400.
try {
    Invoke-RestMethod -Method Post -Uri "$base/rp/active" -Headers $hA -Body '{"character":""}' | Out-Null
    Check "empty character rejected" $false "(no error)"
} catch {
    Check "empty character rejected" ($_.Exception.Response.StatusCode.value__ -eq 400)
}

# 8. No token -> 401.
try {
    Invoke-RestMethod -Method Post -Uri "$base/rp/active" -Body '{"character":"Thrakmar"}' | Out-Null
    Check "active requires token" $false "(no error)"
} catch {
    Check "active requires token" ($_.Exception.Response.StatusCode.value__ -eq 401)
}

Write-Host ""
if ($fail -eq 0) { Write-Host "ALL TESTS PASSED" -ForegroundColor Green; exit 0 }
Write-Host "$fail TEST(S) FAILED" -ForegroundColor Red; exit 1
