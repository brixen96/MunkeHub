# E2E test: RP chat log upload/read + privacy isolation (0.8.60).
# Run against a throwaway API:
#   $env:MUNKEHUB_DB="api/test-rpchat.db"; $env:MUNKEHUB_PORT="4713"; $env:MUNKEHUB_ADMIN_TOKEN="testadmin"
#   go -C api run .
#   powershell -File scripts\test-rp-chatlog.ps1
$ErrorActionPreference = "Stop"
$base = "http://localhost:4713/api/v1"
$fail = 0
function Check($name, $cond, $detail = "") {
    if ($cond) { Write-Host "  PASS  $name" -ForegroundColor Green }
    else { Write-Host "  FAIL  $name  $detail" -ForegroundColor Red; $script:fail++ }
}

# Mint two member tokens via the admin token.
$admin = @{ "X-Admin-Token" = "testadmin" }
$run = Get-Random
$tA = (Invoke-RestMethod -Method Post -Uri "$base/tokens" -Headers $admin -Body (@{label="alice-$run"} | ConvertTo-Json)).token
$tB = (Invoke-RestMethod -Method Post -Uri "$base/tokens" -Headers $admin -Body (@{label="bob-$run"} | ConvertTo-Json)).token
$hA = @{ Authorization = "Bearer $tA" }
$hB = @{ Authorization = "Bearer $tB" }
Check "minted two tokens" ($tA -and $tB)

# 1. Upload chat lines as alice.
$body = @{
    character = "Thrakmar"
    lines = @(
        @{ channel = "say";   speaker = "Elowen";   body = "You dare speak to me of honour?" },
        @{ channel = "emote"; speaker = "Elowen";   body = "draws her blade slowly" },
        @{ channel = "whisper"; speaker = "Elowen"; body = "meet me behind the inn" }
    )
} | ConvertTo-Json -Depth 5
$r = Invoke-RestMethod -Method Post -Uri "$base/rp/chatlog" -Headers $hA -Body $body
Check "upload stored 3 lines" ($r.stored -eq 3) "stored=$($r.stored)"

# 2. Alice reads her own lines back.
$mine = Invoke-RestMethod "$base/rp/chatlog?character=Thrakmar" -Headers $hA
Check "alice sees 3 lines" ($mine.lines.Count -eq 3) "count=$($mine.lines.Count)"
Check "whisper preserved" (@($mine.lines | Where-Object { $_.channel -eq "whisper" }).Count -eq 1) "channels=$(($mine.lines | ForEach-Object { $_.channel }) -join ',')"
Check "chronological order" ($mine.lines[0].body -like "You dare*") "first=$($mine.lines[0].body)"

# 3. Bob must NOT see alice's chat (privacy isolation).
$bob = Invoke-RestMethod "$base/rp/chatlog?character=Thrakmar" -Headers $hB
Check "bob sees 0 lines (isolated)" ($bob.lines.Count -eq 0) "count=$($bob.lines.Count)"

# 4. No token -> 401.
try {
    Invoke-RestMethod "$base/rp/chatlog" | Out-Null
    Check "chatlog requires token" $false "(no error)"
} catch {
    Check "chatlog requires token" ($_.Exception.Response.StatusCode.value__ -eq 401)
}

# 5. Empty upload is a no-op, not an error.
$r = Invoke-RestMethod -Method Post -Uri "$base/rp/chatlog" -Headers $hA -Body '{"character":"Thrakmar","lines":[]}'
Check "empty upload ok" ($r.ok -eq $true)

# 6. Coach without a question -> 400.
try {
    Invoke-RestMethod -Method Post -Uri "$base/rp/coach" -Headers $hA -Body '{"character":"Thrakmar","question":""}' | Out-Null
    Check "coach rejects empty question" $false "(no error)"
} catch {
    Check "coach rejects empty question" ($_.Exception.Response.StatusCode.value__ -eq 400)
}

# 7. Coach: 503 when no key is configured, 502 when the upstream call fails.
#    Either way it must fail cleanly with a JSON error, never a crash.
try {
    $c = Invoke-RestMethod -Method Post -Uri "$base/rp/coach" -Headers $hA -Body '{"character":"Thrakmar","question":"what do I say?"}'
    Check "coach responds" ($null -ne $c.reply -or $null -ne $c.suggestions)
} catch {
    $code = $_.Exception.Response.StatusCode.value__
    Check "coach fails cleanly (502/503)" ($code -eq 502 -or $code -eq 503) "code=$code"
}

Write-Host ""
if ($fail -eq 0) { Write-Host "ALL TESTS PASSED" -ForegroundColor Green; exit 0 }
Write-Host "$fail TEST(S) FAILED" -ForegroundColor Red; exit 1
