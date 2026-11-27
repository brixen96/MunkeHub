# Round-trip test for the Craft Planner endpoints (v0.8.38).
# Needs the API running on 127.0.0.1:4711 with a polled auction cache.
$ErrorActionPreference = "Stop"
$api = "http://127.0.0.1:4711/api/v1"
$token = Get-Content "C:\Repos\MunkeHub\api\.testtoken" -Raw -ErrorAction SilentlyContinue
if (-not $token) { $token = "testadmin" }
$token = $token.Trim()
$auth = @{ Authorization = "Bearer $token" }

# 1. POST craft state (helper path, Bearer token)
$body = '{"name":"Brix","realm":"RPPVP","skills":"171:225,185:150","legacy":{"masterChef":3,"bartering":2}}'
$res = Invoke-RestMethod -Uri "$api/characters/craft" -Method Post -Headers $auth -ContentType "application/json" -Body $body
"POST: ok=$($res.ok) skills=$($res.skills) legacy=$($res.legacy)"

# 2. GET the state back
$st = Invoke-RestMethod -Uri "$api/craft/state?name=Brix"
"GET state: skills=$($st.skills) masterChef=$($st.legacy.masterChef) bartering=$($st.legacy.bartering)"

# 3. GET the talent table with ranks applied
$t = Invoke-RestMethod -Uri "$api/craft/talents?name=Brix"
"GET talents: $($t.talents.Count) rows | masterChef rank=$($t.talents[0].rank) effect=$($t.talents[0].effect)"

# 4. GET the plan for Cooking (185) — Master Chef 3 => +30% yield
$p = Invoke-RestMethod -Uri "$api/craft/plan?profession=185&name=Brix"
"GET plan cook: rows=$($p.rows.Count) skill=$($p.skill) yield=$($p.yield_bonus) cut=$($p.auction_cut)"
if ($p.rows.Count -gt 0) {
  $r = $p.rows[0]
  "  top: $($r.name) cost=$($r.cost_copper) sale=$($r.sale_copper) profit=$($r.profit_copper) learned=$($r.learned)"
}

# 5. Filters + sort
$k = Invoke-RestMethod -Uri "$api/craft/plan?profession=185&name=Brix&filter=known"
"GET plan known: rows=$($k.rows.Count)"
$m = Invoke-RestMethod -Uri "$api/craft/plan?profession=171&name=Brix&sort=margin"
"GET plan margin: rows=$($m.rows.Count) topMargin=$($m.rows[0].margin)"

# 6. Bad profession -> 400
try {
  Invoke-RestMethod -Uri "$api/craft/plan?profession=abc" -Method Get
  "GET bad prof: UNEXPECTED SUCCESS"
} catch {
  "GET bad prof: $($_.Exception.Response.StatusCode.value__) (expect 400)"
}

# 7. Bad token -> 401
try {
  Invoke-RestMethod -Uri "$api/characters/craft" -Method Post -Headers @{ Authorization = "Bearer wrong" } -ContentType "application/json" -Body $body
  "POST bad token: UNEXPECTED SUCCESS"
} catch {
  "POST bad token: $($_.Exception.Response.StatusCode.value__) (expect 401)"
}

"done"