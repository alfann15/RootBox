# Test Phase 4 - Search and Admin Panel
# Usage: .\tests\test-phase4.ps1

$ErrorActionPreference = "Continue"
Set-Location $PSScriptRoot\..

Write-Host "`n========== SETUP ==========" -ForegroundColor Magenta

$env:PGPASSWORD = "alfanzaid"
psql -U postgres -d rootbox -c "TRUNCATE users, folders, files, upload_sessions, activity_logs, shares RESTART IDENTITY CASCADE;" | Out-Null

# Re-seed system_settings yang ke-cascade saat truncate users
psql -U postgres -d rootbox -f tests\fixtures\seed_settings.sql | Out-Null

if (Test-Path storage\users) {
    Get-ChildItem storage\users -Force | Where-Object { $_.Name -ne ".gitkeep" } | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
}

Get-Process rootbox -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Seconds 1

$proc = Start-Process ".\bin\rootbox.exe" -PassThru -WindowStyle Hidden -RedirectStandardOutput "tmp\out.log" -RedirectStandardError "tmp\err.log"
Start-Sleep -Seconds 2

try {
    $h = Invoke-RestMethod "http://localhost:8080/health" -ErrorAction Stop
    Write-Host "  [OK] Server running" -ForegroundColor Green
} catch {
    Write-Host "  [FAIL] Server failed to start" -ForegroundColor Red
    Get-Content tmp\err.log -Tail 20
    exit 1
}

function Invoke-API {
    param($Name, $Method, $Url, $Body, $Token)
    Write-Host "`n=== $Name ===" -ForegroundColor Cyan
    $headers = @{}
    if ($Token) { $headers["Authorization"] = "Bearer $Token" }
    try {
        if ($Body) {
            $r = Invoke-RestMethod -Uri $Url -Method $Method -ContentType 'application/json' -Body ($Body | ConvertTo-Json -Compress) -Headers $headers
        } else {
            $r = Invoke-RestMethod -Uri $Url -Method $Method -Headers $headers
        }
        $r | ConvertTo-Json -Depth 6 -Compress | Out-Host
        return $r
    } catch {
        Write-Host "[Status: $($_.Exception.Response.StatusCode.value__)]" -ForegroundColor Yellow
        if ($_.ErrorDetails.Message) { Write-Host $_.ErrorDetails.Message }
        return $null
    }
}

# ============================================================================
# Setup admin & user
# ============================================================================
Write-Host "`n========== USER SETUP ==========" -ForegroundColor Magenta

# Buat user normal via register
Invoke-API "REGISTER user1" POST "http://localhost:8080/api/v1/auth/register" @{
    username = "alice"; email = "alice@example.com"
    password = "TestPass123"; full_name = "Alice"
} | Out-Null
psql -U postgres -d rootbox -c "UPDATE users SET status='active' WHERE username='alice';" | Out-Null

# Login alice
$aliceLogin = Invoke-API "LOGIN alice" POST "http://localhost:8080/api/v1/auth/login" @{
    identifier = "alice"; password = "TestPass123"
}
$aliceToken = $aliceLogin.data.tokens.access_token

# Buat admin via SQL (untuk testing)
$adminPwdHash = "`$2a`$12`$YourBcryptHash"  # placeholder
psql -U postgres -d rootbox -c "INSERT INTO users (username, email, password_hash, full_name, role, status, storage_quota) VALUES ('admin', 'admin@example.com', 'placeholder', 'Administrator', 'admin', 'active', 107374182400);" | Out-Null

# Update password via API admin reset
# Easier: pakai bcrypt hash yang valid. Generate via go run kalau perlu.
# Untuk test, kita pakai cara lain: register admin sebagai user, lalu promote ke admin via SQL
psql -U postgres -d rootbox -c "DELETE FROM users WHERE username='admin';" | Out-Null

Invoke-API "REGISTER admin" POST "http://localhost:8080/api/v1/auth/register" @{
    username = "admin"; email = "admin@example.com"
    password = "AdminPass123"; full_name = "Administrator"
} | Out-Null
psql -U postgres -d rootbox -c "UPDATE users SET status='active', role='admin' WHERE username='admin';" | Out-Null

$adminLogin = Invoke-API "LOGIN admin" POST "http://localhost:8080/api/v1/auth/login" @{
    identifier = "admin"; password = "AdminPass123"
}
$adminToken = $adminLogin.data.tokens.access_token

# ============================================================================
# Upload some files for search
# ============================================================================
Write-Host "`n========== UPLOAD FILES ==========" -ForegroundColor Magenta

"Invoice for project alpha" | Set-Content tmp\invoice-alpha.txt
"Invoice for project beta" | Set-Content tmp\invoice-beta.txt
"Meeting notes 2026" | Set-Content tmp\meeting-notes.txt
"Photo description" | Set-Content tmp\photo.jpg

$f1 = curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $aliceToken" -F "file=@tmp/invoice-alpha.txt"
$f2 = curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $aliceToken" -F "file=@tmp/invoice-beta.txt"
$f3 = curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $aliceToken" -F "file=@tmp/meeting-notes.txt"
$f4 = curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $aliceToken" -F "file=@tmp/photo.jpg"
Write-Host "Uploaded 4 files"

# ============================================================================
# SEARCH
# ============================================================================
Write-Host "`n========== SEARCH ==========" -ForegroundColor Magenta

Invoke-API "SEARCH 'invoice'" GET "http://localhost:8080/api/v1/search?q=invoice" $null $aliceToken | Out-Null

Invoke-API "SEARCH typo 'invioce'" GET "http://localhost:8080/api/v1/search?q=invioce" $null $aliceToken | Out-Null

Invoke-API "SEARCH 'meet'" GET "http://localhost:8080/api/v1/search?q=meet" $null $aliceToken | Out-Null

Invoke-API "FILTER type=text" GET "http://localhost:8080/api/v1/search?type=text" $null $aliceToken | Out-Null

Invoke-API "SEARCH + filter size_min" GET "http://localhost:8080/api/v1/search?q=invoice&size_min=10" $null $aliceToken | Out-Null

# ============================================================================
# ADMIN: User Management
# ============================================================================
Write-Host "`n========== ADMIN USERS ==========" -ForegroundColor Magenta

Invoke-API "LIST users (alice token, should 403)" GET "http://localhost:8080/api/v1/admin/users" $null $aliceToken | Out-Null

Invoke-API "LIST users (admin)" GET "http://localhost:8080/api/v1/admin/users" $null $adminToken | Out-Null

Invoke-API "FILTER status=active" GET "http://localhost:8080/api/v1/admin/users?status=active" $null $adminToken | Out-Null

Invoke-API "SEARCH user 'alice'" GET "http://localhost:8080/api/v1/admin/users?search=alice" $null $adminToken | Out-Null

# Create new user via admin
$newUser = Invoke-API "ADMIN CREATE user" POST "http://localhost:8080/api/v1/admin/users" @{
    username = "bob"; email = "bob@example.com"
    password = "BobPass123"; full_name = "Bob Smith"
    role = "user"; quota = 1073741824
} $adminToken
$bobId = $newUser.data.id

# Suspend
Invoke-API "ADMIN SUSPEND bob" POST "http://localhost:8080/api/v1/admin/users/$bobId/suspend" @{
    reason = "Testing suspension"
} $adminToken | Out-Null

# Try login bob (should fail)
Invoke-API "Login bob (should 403)" POST "http://localhost:8080/api/v1/auth/login" @{
    identifier = "bob"; password = "BobPass123"
} | Out-Null

# Activate
Invoke-API "ADMIN ACTIVATE bob" POST "http://localhost:8080/api/v1/admin/users/$bobId/activate" $null $adminToken | Out-Null

# Update quota
Invoke-API "ADMIN UPDATE QUOTA bob" PATCH "http://localhost:8080/api/v1/admin/users/$bobId/quota" @{
    quota = 2147483648
} $adminToken | Out-Null

# Reset password
Invoke-API "ADMIN RESET PASSWORD bob" POST "http://localhost:8080/api/v1/admin/users/$bobId/reset-password" $null $adminToken | Out-Null

# ============================================================================
# ADMIN: Analytics
# ============================================================================
Write-Host "`n========== ADMIN ANALYTICS ==========" -ForegroundColor Magenta

Invoke-API "GET analytics" GET "http://localhost:8080/api/v1/admin/analytics" $null $adminToken | Out-Null

Invoke-API "ACTIVITY LOG (all)" GET "http://localhost:8080/api/v1/admin/activity-log?per_page=10" $null $adminToken | Out-Null

Invoke-API "ACTIVITY LOG (login only)" GET "http://localhost:8080/api/v1/admin/activity-log?action=user.login" $null $adminToken | Out-Null

# ============================================================================
# ADMIN: Settings
# ============================================================================
Write-Host "`n========== ADMIN SETTINGS ==========" -ForegroundColor Magenta

Invoke-API "GET settings" GET "http://localhost:8080/api/v1/admin/settings" $null $adminToken | Out-Null

Invoke-API "UPDATE settings" PATCH "http://localhost:8080/api/v1/admin/settings" @{
    default_quota = 10737418240
    registration_open = $false
} $adminToken | Out-Null

Invoke-API "GET settings (verify update)" GET "http://localhost:8080/api/v1/admin/settings" $null $adminToken | Out-Null

# ============================================================================
# ADMIN: Delete user
# ============================================================================
Write-Host "`n========== ADMIN DELETE ==========" -ForegroundColor Magenta

Invoke-API "DELETE bob" DELETE "http://localhost:8080/api/v1/admin/users/$bobId" $null $adminToken | Out-Null

# Verify
Invoke-API "GET deleted bob (should 404)" GET "http://localhost:8080/api/v1/admin/users/$bobId" $null $adminToken | Out-Null

# ============================================================================
# DB STATE
# ============================================================================
Write-Host "`n========== DB STATE ==========" -ForegroundColor Magenta

Write-Host "`n--- Users ---" -ForegroundColor Yellow
psql -U postgres -d rootbox -c "SELECT username, role, status, storage_quota FROM users ORDER BY created_at;"

Write-Host "`n--- Settings ---" -ForegroundColor Yellow
psql -U postgres -d rootbox -c "SELECT key, value FROM system_settings WHERE key IN ('default_quota', 'registration_open');"

Write-Host "`n--- Activity log count ---" -ForegroundColor Yellow
psql -U postgres -d rootbox -c "SELECT action, COUNT(*) FROM activity_logs GROUP BY action ORDER BY action;"

# ============================================================================
# CLEANUP
# ============================================================================
Write-Host "`n========== SERVER LOG (AdminOnly debug) ==========" -ForegroundColor Magenta
Get-Content tmp\err.log | Select-String "AdminOnly" | ForEach-Object { Write-Host $_.Line -ForegroundColor Yellow }

Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
Write-Host "`n[DONE] Test selesai." -ForegroundColor Green
