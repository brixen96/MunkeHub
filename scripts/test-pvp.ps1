$ErrorActionPreference = "Stop"
$tok = "1dd148ba7f72abda6c2a4e86bce4efbf"
$h = @{ "Authorization" = "Bearer $tok"; "Content-Type" = "application/json" }
$base = "http://127.0.0.1:4771/api/v1"

$kills = '{"name":"Brix","realm":"Forever","kills":[{"k":"Brix","v":"Grok","z":"Durotar","t":1765700000,"d":false},{"k":"Grok","v":"Brix","z":"Durotar","t":1765700100,"d":true},{"k":"Brix","v":"Grok","z":"Durotar","t":1765700200,"d":false}]}'
$r1 = Invoke-RestMethod -Uri "$base/pvp/kills" -Method Post -Headers $h -Body $kills
Write-Output "KILLS added=$($r1.added)"

$bgs = '{"name":"Brix","realm":"Forever","bgs":[{"map":"Warsong Gulch","result":"win","kb":8,"deaths":2,"honor":1200,"t":1765700300},{"map":"Arathi Basin","result":"loss","kb":3,"deaths":7,"honor":400,"t":1765700400}]}'
$r2 = Invoke-RestMethod -Uri "$base/pvp/battlegrounds" -Method Post -Headers $h -Body $bgs
Write-Output "BGS added=$($r2.added)"

$r3 = Invoke-RestMethod -Uri "$base/pvp/kills" -Method Post -Headers $h -Body $kills
Write-Output "KILLS resend added=$($r3.added) (must be 0)"

Write-Output "--- GET /pvp ---"
$p = Invoke-RestMethod -Uri "$base/pvp"
Write-Output "leaderboard rows: $($p.leaderboard.Count)"
Write-Output "kills rows:       $($p.kills.Count)"
Write-Output "nemesis:          $($p.nemesis | ConvertTo-Json -Compress)"
Write-Output "prey:             $($p.prey | ConvertTo-Json -Compress)"
Write-Output "battlegrounds:    $($p.battlegrounds.Count)"
Write-Output "zones:            $($p.zones | ConvertTo-Json -Compress)"
Write-Output "readiness:        $($p.readiness.Count)"
Write-Output "totals:           $($p.totals | ConvertTo-Json -Compress)"
Write-Output "--- leaderboard row 1 ---"
Write-Output ($p.leaderboard[0] | ConvertTo-Json -Compress)

Write-Output "--- GET /pvp/me ---"
$me = Invoke-RestMethod -Uri "$base/pvp/me?name=Brix" -Headers @{ "Authorization" = "Bearer $tok" }
Write-Output ($me | ConvertTo-Json -Compress -Depth 5)
