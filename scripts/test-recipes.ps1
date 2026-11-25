# Round-trip test for the learned-recipes endpoints (v0.8.37).
$ErrorActionPreference = "Stop"
$api = "http://127.0.0.1:4711/api/v1"
$token = Get-Content "C:\Repos\MunkeHub\api\.testtoken" -Raw -ErrorAction SilentlyContinue
if (-not $token) { $token = "testadmin" }
$token = $token.Trim()

# 1. POST learned recipes (helper path, Bearer token)
$body = '{"name":"Brix","realm":"RPPVP","ids":[2329,8240,6617,3321]}'
$res = Invoke-RestMethod -Uri "$api/characters/recipes" -Method Post -Headers @{ Authorization = "Bearer $token" } -ContentType "application/json" -Body $body
"POST: ok=$($res.ok) ids=$($res.ids)"

# 2. GET them back
$got = Invoke-RestMethod -Uri "$api/recipes?name=Brix"
"GET: name=$($got.name) ids=$($got.ids -join ',') updated=$($got.updated_at)"

# 3. Unknown character -> empty list, not an error
$none = Invoke-RestMethod -Uri "$api/recipes?name=Nobody"
"GET unknown: ids=$($none.ids.Count) (expect 0)"

# 4. Missing name -> 400
try {
  Invoke-RestMethod -Uri "$api/recipes" -Method Get
  "GET no name: UNEXPECTED SUCCESS"
} catch {
  "GET no name: $($_.Exception.Response.StatusCode.value__) (expect 400)"
}

# 5. Bad token -> 401
try {
  Invoke-RestMethod -Uri "$api/characters/recipes" -Method Post -Headers @{ Authorization = "Bearer wrong-token" } -ContentType "application/json" -Body $body
  "POST bad token: UNEXPECTED SUCCESS"
} catch {
  "POST bad token: $($_.Exception.Response.StatusCode.value__) (expect 401)"
}

"done"