# E2E test: RP profile ownership + /rp/me + relay non-claim (0.8.57).
# Requires the test API running on :4711 with MUNKEHUB_ADMIN_TOKEN=testadmin.
$ErrorActionPreference = "Stop"
$base = "http://localhost:4711/api/v1"
$admin = @{ "X-Admin-Token" = "testadmin" }
$fail = 0

function Check($name, $cond, $detail = "") {
    if ($cond) { Write-Host "  PASS  $name" -ForegroundColor Green }
    else { Write-Host "  FAIL  $name $detail" -ForegroundColor Red; $script:fail++ }
}

# 1. Mint two member tokens
$alice = (Invoke-RestMethod -Method Post -Uri "$base/tokens" -Headers $admin -ContentType "application/json" -Body '{"label":"alice"}').token
$bob   = (Invoke-RestMethod -Method Post -Uri "$base/tokens" -Headers $admin -ContentType "application/json" -Body '{"label":"bob"}').token
$hA = @{ "Authorization" = "Bearer $alice"; "Content-Type" = "application/json" }
$hB = @{ "Authorization" = "Bearer $bob";   "Content-Type" = "application/json" }

# 2. Each syncs their own character
Invoke-RestMethod -Method Post -Uri "$base/characters" -Headers $hA -Body '{"name":"Thrakmar","realm":"Forever","race":"Orc","class":"Warrior","level":60}' | Out-Null
Invoke-RestMethod -Method Post -Uri "$base/characters" -Headers $hB -Body '{"name":"Elowen","realm":"Forever","race":"Night Elf","class":"Priest","level":44}' | Out-Null

# 3. Alice claims a profile
$r = Invoke-RestMethod -Method Post -Uri "$base/rp/profiles" -Headers $hA -Body '{"character":"Thrakmar","author":"alice","summary":"Test summary"}'
Check "alice creates profile" ($r.ok -eq $true)

# 4. Bob tries to overwrite Alice's profile -> 403
try {
    Invoke-RestMethod -Method Post -Uri "$base/rp/profiles" -Headers $hB -Body '{"character":"Thrakmar","author":"bob","summary":"Hijacked!"}' | Out-Null
    Check "bob blocked from editing alice's profile" $false "(no error thrown)"
} catch {
    Check "bob blocked from editing alice's profile" ($_.Exception.Response.StatusCode.value__ -eq 403) "(got $($_.Exception.Response.StatusCode.value__))"
}

# 5. Bob tries to delete Alice's profile -> 403
try {
    Invoke-RestMethod -Method Delete -Uri "$base/rp/profiles/Thrakmar" -Headers $hB | Out-Null
    Check "bob blocked from deleting alice's profile" $false "(no error thrown)"
} catch {
    Check "bob blocked from deleting alice's profile" ($_.Exception.Response.StatusCode.value__ -eq 403) "(got $($_.Exception.Response.StatusCode.value__))"
}

# 6. Profile still intact with Alice's content
$rp = Invoke-RestMethod "$base/rp"
$p = $rp.profiles | Where-Object { $_.character -eq "Thrakmar" }
Check "profile survived bob's attempts" ($p -and $p.author -eq "alice" -and $p.summary -eq "Test summary")

# 7. /rp/me for each
$meA = Invoke-RestMethod "$base/rp/me" -Headers $hA
$meB = Invoke-RestMethod "$base/rp/me" -Headers $hB
Check "alice /rp/me: her character" ($null -ne ($meA.characters | Where-Object { $_.name -eq "Thrakmar" }))
Check "alice /rp/me: her profile" (($meA.profiles -contains "Thrakmar"))
Check "bob /rp/me: his character" ($null -ne ($meB.characters | Where-Object { $_.name -eq "Elowen" }))
Check "bob /rp/me: no profiles" ($meB.profiles.Count -eq 0)
Check "alice token_id set" ($meA.token_id -gt 0)

# 8. Relay must NOT steal ownership: alice relays bob's character
Invoke-RestMethod -Method Post -Uri "$base/relay" -Headers $hA -Body '[{"name":"Elowen","realm":"Forever","race":"Night Elf","class":"Priest","level":45}]' | Out-Null
$meB2 = Invoke-RestMethod "$base/rp/me" -Headers $hB
Check "relay keeps bob's ownership of Elowen" ($null -ne ($meB2.characters | Where-Object { $_.name -eq "Elowen" }))

# 9. /rp/me without token -> 401
try {
    Invoke-RestMethod "$base/rp/me" | Out-Null
    Check "/rp/me requires token" $false "(no error)"
} catch {
    Check "/rp/me requires token" ($_.Exception.Response.StatusCode.value__ -eq 401)
}

Write-Host ""
if ($fail -eq 0) { Write-Host "ALL TESTS PASSED" -ForegroundColor Green; exit 0 }
else { Write-Host "$fail TEST(S) FAILED" -ForegroundColor Red; exit 1 }