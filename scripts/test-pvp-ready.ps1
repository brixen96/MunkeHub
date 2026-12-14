$ErrorActionPreference = "Stop"
$tok = "1dd148ba7f72abda6c2a4e86bce4efbf"
$h = @{ "Authorization" = "Bearer $tok"; "Content-Type" = "application/json" }
$base = "http://127.0.0.1:4771/api/v1"

# gear with two empty slots (OffHand, Trinket2) and one weak slot (Feet ilvl 20)
$detail = '{"name":"Brix","realm":"Forever","spec":"Combat","spec_icon":0,"zone":"Durotar","played":1000,"gear":[{"slot":"Head","name":"Helm","ilvl":60,"q":3,"id":1,"fid":1},{"slot":"Neck","name":"Neck","ilvl":58,"q":3,"id":2,"fid":2},{"slot":"Shoulder","name":"S","ilvl":59,"q":3,"id":3,"fid":3},{"slot":"Back","name":"B","ilvl":57,"q":3,"id":4,"fid":4},{"slot":"Chest","name":"C","ilvl":61,"q":3,"id":5,"fid":5},{"slot":"Wrist","name":"W","ilvl":56,"q":3,"id":6,"fid":6},{"slot":"Hands","name":"H","ilvl":60,"q":3,"id":7,"fid":7},{"slot":"Waist","name":"Wa","ilvl":58,"q":3,"id":8,"fid":8},{"slot":"Legs","name":"L","ilvl":60,"q":3,"id":9,"fid":9},{"slot":"Feet","name":"F","ilvl":20,"q":2,"id":10,"fid":10},{"slot":"Ring1","name":"R1","ilvl":57,"q":3,"id":11,"fid":11},{"slot":"Ring2","name":"R2","ilvl":57,"q":3,"id":12,"fid":12},{"slot":"Trinket1","name":"T1","ilvl":55,"q":3,"id":13,"fid":13},{"slot":"MainHand","name":"MH","ilvl":62,"q":3,"id":14,"fid":14}]}'
$r = Invoke-RestMethod -Uri "$base/characters/detail" -Method Post -Headers $h -Body $detail
Write-Output "detail ok=$($r.ok)"

$p = Invoke-RestMethod -Uri "$base/pvp"
Write-Output "readiness rows: $($p.readiness.Count)"
Write-Output ($p.readiness | ConvertTo-Json -Compress -Depth 5)
