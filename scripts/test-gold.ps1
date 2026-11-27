# Round-trip test for the Gold tab endpoints (v0.8.39).
$ErrorActionPreference = "Stop"
$api = "http://127.0.0.1:4711/api/v1"
$token = Get-Content "C:\Repos\MunkeHub\api\.testtoken" -Raw -ErrorAction SilentlyContinue
if (-not $token) { $token = "testadmin" }
$token = $token.Trim()
$auth = @{ Authorization = "Bearer $token" }

# 1. POST a fake full scan (helper path)
$body = '{"name":"Brix","realm":"RPPVP","at":' + [int][double]::Parse((Get-Date -UFormat %s)) + ',"items":[{"i":2592,"p":100,"c":20},{"i":13512,"p":500000,"c":3}]}'
$res = Invoke-RestMethod -Uri "$api/ah/scan" -Method Post -Headers $auth -ContentType "application/json" -Body $body
"POST scan: ok=$($res.ok) items=$($res.items)"

# 2. Scan status
$st = Invoke-RestMethod -Uri "$api/ah/scan/status"
"scan status: items=$($st.items) age=$($st.age_seconds)s"

# 3. Live flips (needs the scan + blackwater cache)
$fl = Invoke-RestMethod -Uri "$api/ah/live-flips"
"live flips: $($fl.items.Count) rows cut=$($fl.auction_cut)"

# 4. Alerts
Invoke-RestMethod -Uri "$api/gold/alerts" -Method Post -ContentType "application/json" -Body '{"item_id":2592,"target":150,"note":"test"}' | Out-Null
$al = Invoke-RestMethod -Uri "$api/gold/alerts"
"alerts: $($al.items.Count) first=$($al.items[0].name) target=$($al.items[0].target) hit=$($al.items[0].hit)"

# 5. Buy list
Invoke-RestMethod -Uri "$api/gold/buylist" -Method Post -ContentType "application/json" -Body '{"item_id":2592,"qty":40,"budget":0,"note":"test"}' | Out-Null
$bl = Invoke-RestMethod -Uri "$api/gold/buylist"
"buylist: $($bl.items.Count) rows total=$($bl.total)"

# 6. Ledger
Invoke-RestMethod -Uri "$api/gold/ledger" -Method Post -ContentType "application/json" -Body '{"name":"Brix","kind":"sale","item_name":"Wool Cloth","qty":40,"copper":100000,"note":"test"}' | Out-Null
$lg = Invoke-RestMethod -Uri "$api/gold/ledger"
"ledger: $($lg.items.Count) rows income=$($lg.income) expense=$($lg.expense) net=$($lg.net)"

# 7. Bad scan token -> 401
try {
  Invoke-RestMethod -Uri "$api/ah/scan" -Method Post -Headers @{ Authorization = "Bearer wrong" } -ContentType "application/json" -Body $body
  "POST scan bad token: UNEXPECTED SUCCESS"
} catch {
  "POST scan bad token: $($_.Exception.Response.StatusCode.value__) (expect 401)"
}

"done"