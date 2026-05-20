# Test Phase 3 - Sharing and Trash
# Usage: .\tests\test-phase3.ps1

$ErrorActionPreference = "Continue"
Set-Location $PSScriptRoot\..

Write-Host "`n========== SETUP ==========" -ForegroundColor Magenta

$env:PGPASSWORD = "alfanzaid"
psql -U postgres -d rootbox -c "TRUNCATE users, folders, files, upload_sessions, activity_logs, shares RESTART IDENTITY CASCADE;" | Out-Null

if (Test-Path storage\users) {
    Get-ChildItem storage\users -Force | Where-Object { $_.Name -ne ".gitkeep" } | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
}

Get-Process rootbox -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Seconds 1

$proc = Start-Process ".\bin\rootbox.exe" -PassThru -WindowStyle Hidden -RedirectStandardOutput "tmp\out.log" -RedirectStandardError "tmp\err.log"
Start-Sleep -Seconds 2

try {
    $h = Invoke-RestMethod "http://localhost:8080/health" -ErrorAction Stop
    Write-Host "  [OK] Server running, DB: $($h.data.services.database)" -ForegroundColor Green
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
# AUTH
# ============================================================================
Write-Host "`n========== AUTH ==========" -ForegroundColor Magenta

Invoke-API "REGISTER user1" POST "http://localhost:8080/api/v1/auth/register" @{
    username = "alice"; email = "alice@example.com"
    password = "TestPass123"; full_name = "Alice"
} | Out-Null
psql -U postgres -d rootbox -c "UPDATE users SET status='active' WHERE username='alice';" | Out-Null

$loginR = Invoke-API "LOGIN" POST "http://localhost:8080/api/v1/auth/login" @{
    identifier = "alice"; password = "TestPass123"
}
$token = $loginR.data.tokens.access_token

# ============================================================================
# UPLOAD FILE
# ============================================================================
Write-Host "`n========== UPLOAD ==========" -ForegroundColor Magenta

"This is a shared document!" | Set-Content tmp\share-test.txt
$uploadR = curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $token" -F "file=@tmp/share-test.txt"
Write-Host $uploadR
$fileId = ($uploadR | ConvertFrom-Json).data.id

# ============================================================================
# SHARING - Public no password
# ============================================================================
Write-Host "`n========== SHARE (public) ==========" -ForegroundColor Magenta

$share1 = Invoke-API "CREATE public share (download)" POST "http://localhost:8080/api/v1/shares/" @{
    file_id = $fileId; is_public = $true; permission = "download"
} $token
$share1Token = $share1.data.token
$share1Id = $share1.data.id

# Public access
Invoke-API "PUBLIC GET share" GET "http://localhost:8080/api/v1/s/$share1Token" | Out-Null

Write-Host "`n=== PUBLIC DOWNLOAD ===" -ForegroundColor Cyan
$dl = curl.exe -s "http://localhost:8080/api/v1/s/$share1Token/download"
Write-Host "Downloaded: $dl"

# ============================================================================
# SHARING - Public with password
# ============================================================================
Write-Host "`n========== SHARE (password protected) ==========" -ForegroundColor Magenta

$share2 = Invoke-API "CREATE password-protected share" POST "http://localhost:8080/api/v1/shares/" @{
    file_id = $fileId; is_public = $true; permission = "view"; password = "secret123"
} $token
$share2Token = $share2.data.token

# Try without password (should 401)
Invoke-API "ACCESS without password" GET "http://localhost:8080/api/v1/s/$share2Token" | Out-Null

# Verify password
Invoke-API "VERIFY wrong password" POST "http://localhost:8080/api/v1/s/$share2Token/verify" @{
    password = "wrong"
} | Out-Null

Invoke-API "VERIFY correct password" POST "http://localhost:8080/api/v1/s/$share2Token/verify" @{
    password = "secret123"
} | Out-Null

# Access with password via query
Invoke-API "ACCESS with password (query)" GET "http://localhost:8080/api/v1/s/$share2Token`?password=secret123" | Out-Null

# ============================================================================
# SHARING - Expiry
# ============================================================================
Write-Host "`n========== SHARE (expiry) ==========" -ForegroundColor Magenta

# Create with past expiry (we'll set in DB)
$share3 = Invoke-API "CREATE share with future expiry" POST "http://localhost:8080/api/v1/shares/" @{
    file_id = $fileId; is_public = $true; permission = "view"
    expires_at = "2030-01-01T00:00:00Z"
} $token
$share3Token = $share3.data.token

# Force expire it
psql -U postgres -d rootbox -c "UPDATE shares SET expires_at = NOW() - INTERVAL '1 hour' WHERE token = '$share3Token';" | Out-Null

Invoke-API "ACCESS expired share" GET "http://localhost:8080/api/v1/s/$share3Token" | Out-Null

# ============================================================================
# LIST & UPDATE & REVOKE
# ============================================================================
Write-Host "`n========== MANAGE SHARES ==========" -ForegroundColor Magenta

Invoke-API "LIST my shares" GET "http://localhost:8080/api/v1/shares/" $null $token | Out-Null

Invoke-API "UPDATE share permission" PATCH "http://localhost:8080/api/v1/shares/$share1Id" @{
    permission = "view"
} $token | Out-Null

# Try download with view-only permission (should 403)
Write-Host "`n=== DOWNLOAD with view-only (should fail) ===" -ForegroundColor Cyan
$dl2 = curl.exe -s -w "%{http_code}" "http://localhost:8080/api/v1/s/$share1Token/download"
Write-Host "Result: $dl2"

Invoke-API "REVOKE share" DELETE "http://localhost:8080/api/v1/shares/$share1Id" $null $token | Out-Null

Invoke-API "ACCESS revoked share" GET "http://localhost:8080/api/v1/s/$share1Token" | Out-Null

# ============================================================================
# TRASH
# ============================================================================
Write-Host "`n========== TRASH ==========" -ForegroundColor Magenta

# Upload more files
"file2 content" | Set-Content tmp\file2.txt
"file3 content" | Set-Content tmp\file3.txt
$f2 = (curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $token" -F "file=@tmp/file2.txt" | ConvertFrom-Json).data.id
$f3 = (curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $token" -F "file=@tmp/file3.txt" | ConvertFrom-Json).data.id

# Soft delete files
Invoke-API "DELETE file2 (soft)" DELETE "http://localhost:8080/api/v1/files/$f2" $null $token | Out-Null
Invoke-API "DELETE file3 (soft)" DELETE "http://localhost:8080/api/v1/files/$f3" $null $token | Out-Null

# Storage before
Invoke-API "STORAGE before cleanup" GET "http://localhost:8080/api/v1/users/me/storage" $null $token | Out-Null

# List trash
Invoke-API "LIST trash" GET "http://localhost:8080/api/v1/trash/" $null $token | Out-Null

# Restore one
Invoke-API "RESTORE file2" POST "http://localhost:8080/api/v1/trash/$f2/restore" $null $token | Out-Null

# Permanent delete
Invoke-API "PERMANENT DELETE file3" DELETE "http://localhost:8080/api/v1/trash/$f3" $null $token | Out-Null

# Storage after permanent delete (should be less)
Invoke-API "STORAGE after permanent delete" GET "http://localhost:8080/api/v1/users/me/storage" $null $token | Out-Null

# Empty trash (should be empty since only file3 was there)
# But let's add one more & test empty
$f4 = (curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $token" -F "file=@tmp/file2.txt" | ConvertFrom-Json).data.id
Invoke-API "DELETE file4" DELETE "http://localhost:8080/api/v1/files/$f4" $null $token | Out-Null
Invoke-API "EMPTY trash" DELETE "http://localhost:8080/api/v1/trash/" $null $token | Out-Null

# ============================================================================
# DB STATE
# ============================================================================
Write-Host "`n========== DB STATE ==========" -ForegroundColor Magenta

Write-Host "`n--- Files ---" -ForegroundColor Yellow
psql -U postgres -d rootbox -c "SELECT filename, size, deleted_at IS NOT NULL as deleted FROM files;"

Write-Host "`n--- Shares ---" -ForegroundColor Yellow
psql -U postgres -d rootbox -c "SELECT LEFT(token, 16) as token, is_public, password_hash IS NOT NULL as has_pwd, permission, view_count, download_count, revoked_at IS NOT NULL as revoked FROM shares;"

Write-Host "`n--- Storage ---" -ForegroundColor Yellow
psql -U postgres -d rootbox -c "SELECT username, storage_used FROM users;"

Write-Host "`n--- Storage filesystem ---" -ForegroundColor Yellow
Get-ChildItem storage\users -Recurse -File | Select-Object Name, Length | Format-Table

# ============================================================================
# CLEANUP
# ============================================================================
Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
Write-Host "`n[DONE] Test selesai." -ForegroundColor Green
