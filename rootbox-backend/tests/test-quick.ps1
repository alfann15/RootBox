# Targeted test: verify admin middleware works
# Run after seeded user/admin exists from full test

Set-Location $PSScriptRoot\..

$env:PGPASSWORD = "alfanzaid"

# Reset
psql -U postgres -d rootbox -c "TRUNCATE users, folders, files, upload_sessions, activity_logs, shares RESTART IDENTITY CASCADE;" 2>$null | Out-Null
psql -U postgres -d rootbox -f tests\fixtures\seed_settings.sql 2>$null | Out-Null

Get-Process rootbox -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Seconds 1

$proc = Start-Process ".\bin\rootbox.exe" -PassThru -WindowStyle Hidden -RedirectStandardOutput "tmp\out.log" -RedirectStandardError "tmp\err.log"
Start-Sleep -Seconds 2

# Setup users
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/register" -Method POST -ContentType 'application/json' -Body '{"username":"alice","email":"alice@example.com","password":"TestPass123","full_name":"Alice"}' | Out-Null
psql -U postgres -d rootbox -c "UPDATE users SET status='active' WHERE username='alice';" 2>$null | Out-Null

Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/register" -Method POST -ContentType 'application/json' -Body '{"username":"admin","email":"admin@example.com","password":"AdminPass123","full_name":"Administrator"}' | Out-Null
psql -U postgres -d rootbox -c "UPDATE users SET status='active', role='admin' WHERE username='admin';" 2>$null | Out-Null

# Login alice (USER role)
$aliceR = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" -Method POST -ContentType 'application/json' -Body '{"identifier":"alice","password":"TestPass123"}'
$aliceToken = $aliceR.data.tokens.access_token

# Login admin
$adminR = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" -Method POST -ContentType 'application/json' -Body '{"identifier":"admin","password":"AdminPass123"}'
$adminToken = $adminR.data.tokens.access_token

Write-Host "`n========== TEST 1: alice access /admin/users (expect 403) ==========" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/admin/users" -Method GET -Headers @{Authorization="Bearer $aliceToken"}
    Write-Host "[BUG] Got 200 with data:" -ForegroundColor Red
    $r | ConvertTo-Json -Depth 4 -Compress
} catch {
    Write-Host "[OK] Status: $($_.Exception.Response.StatusCode.value__)" -ForegroundColor Green
    if ($_.ErrorDetails.Message) { Write-Host $_.ErrorDetails.Message }
}

Write-Host "`n========== TEST 2: admin access /admin/users (expect 200) ==========" -ForegroundColor Cyan
try {
    $r = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/admin/users" -Method GET -Headers @{Authorization="Bearer $adminToken"}
    Write-Host "[OK] Got 200" -ForegroundColor Green
    Write-Host "Total users: $($r.meta.total)"
} catch {
    Write-Host "[BUG] Status: $($_.Exception.Response.StatusCode.value__)" -ForegroundColor Red
    if ($_.ErrorDetails.Message) { Write-Host $_.ErrorDetails.Message }
}

Write-Host "`n========== TEST 3: search invioce typo (expect 2 results) ==========" -ForegroundColor Cyan
"Invoice for project alpha" | Set-Content tmp\invoice-alpha.txt
"Invoice for project beta" | Set-Content tmp\invoice-beta.txt
curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $aliceToken" -F "file=@tmp/invoice-alpha.txt" | Out-Null
curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $aliceToken" -F "file=@tmp/invoice-beta.txt" | Out-Null

$r = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/search?q=invioce" -Method GET -Headers @{Authorization="Bearer $aliceToken"}
Write-Host "Search 'invioce' results: $($r.meta.total)"
if ($r.meta.total -gt 0) {
    Write-Host "[OK] Word similarity works!" -ForegroundColor Green
    $r.data | ForEach-Object { Write-Host "  - $($_.filename)" }
} else {
    Write-Host "[BUG] No results for typo" -ForegroundColor Red
}

Write-Host "`n========== AdminOnly debug logs ==========" -ForegroundColor Magenta
Get-Content tmp\err.log | Select-String "AdminOnly check" | ForEach-Object { Write-Host $_.Line -ForegroundColor Yellow }

Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
