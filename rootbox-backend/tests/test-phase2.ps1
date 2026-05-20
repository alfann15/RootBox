# Test Phase 2 - File and Folder Management
# Usage: .\tests\test-phase2.ps1

$ErrorActionPreference = "Continue"
Set-Location $PSScriptRoot\..

# ============================================================================
# Setup
# ============================================================================
Write-Host "`n========== SETUP ==========" -ForegroundColor Magenta

$env:PGPASSWORD = "alfanzaid"
Write-Host "1. Reset database..." -ForegroundColor Cyan
psql -U postgres -d rootbox -c "TRUNCATE users, folders, files, upload_sessions, activity_logs RESTART IDENTITY CASCADE;" | Out-Null

Write-Host "2. Clean storage..." -ForegroundColor Cyan
if (Test-Path storage\users) {
    Get-ChildItem storage\users -Force | Where-Object { $_.Name -ne ".gitkeep" } | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue
}

Write-Host "3. Stop existing server..." -ForegroundColor Cyan
Get-Process rootbox -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Seconds 1

Write-Host "4. Start server..." -ForegroundColor Cyan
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

# ============================================================================
# Helper functions
# ============================================================================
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

Invoke-API "REGISTER" POST "http://localhost:8080/api/v1/auth/register" @{
    username = "testuser"
    email = "test@example.com"
    password = "TestPass123"
    full_name = "Test User"
} | Out-Null

psql -U postgres -d rootbox -c "UPDATE users SET status='active' WHERE username='testuser';" | Out-Null

$loginR = Invoke-API "LOGIN" POST "http://localhost:8080/api/v1/auth/login" @{
    identifier = "testuser"
    password = "TestPass123"
}
$token = $loginR.data.tokens.access_token

if (-not $token) {
    Write-Host "Login failed, exiting" -ForegroundColor Red
    Stop-Process -Id $proc.Id -Force
    exit 1
}

# ============================================================================
# FOLDERS
# ============================================================================
Write-Host "`n========== FOLDERS ==========" -ForegroundColor Magenta

$root = Invoke-API "CREATE folder Documents" POST "http://localhost:8080/api/v1/folders/" @{
    name = "Documents"
} $token
$rootId = $root.data.id

Invoke-API "CREATE folder Photos" POST "http://localhost:8080/api/v1/folders/" @{
    name = "Photos"
} $token | Out-Null

$nested = Invoke-API "CREATE nested folder Work" POST "http://localhost:8080/api/v1/folders/" @{
    name = "Work"
    parent_id = $rootId
} $token
$nestedId = $nested.data.id

Invoke-API "CREATE duplicate (expect 409)" POST "http://localhost:8080/api/v1/folders/" @{
    name = "Documents"
} $token | Out-Null

Invoke-API "LIST root folders" GET "http://localhost:8080/api/v1/folders/" $null $token | Out-Null

Invoke-API "GET folder contents" GET "http://localhost:8080/api/v1/folders/$rootId" $null $token | Out-Null

Invoke-API "RENAME folder" PATCH "http://localhost:8080/api/v1/folders/$rootId" @{
    name = "MyDocs"
} $token | Out-Null

# ============================================================================
# FILE UPLOAD
# ============================================================================
Write-Host "`n========== FILE UPLOAD ==========" -ForegroundColor Magenta

# Create test files
"Hello RootBox! This is a test file." | Set-Content tmp\test.txt
"This file goes into folder" | Set-Content tmp\nested.txt

Write-Host "`n=== UPLOAD test.txt to root ===" -ForegroundColor Cyan
$uploadR = curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $token" -F "file=@tmp/test.txt"
Write-Host $uploadR
$uploadObj = $uploadR | ConvertFrom-Json
$fileId = $uploadObj.data.id

Write-Host "`n=== UPLOAD nested.txt to Work folder ===" -ForegroundColor Cyan
$uploadR2 = curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $token" -F "file=@tmp/nested.txt" -F "folder_id=$nestedId"
Write-Host $uploadR2

Write-Host "`n=== UPLOAD duplicate (expect auto-rename) ===" -ForegroundColor Cyan
$uploadR3 = curl.exe -s -X POST "http://localhost:8080/api/v1/files/upload" -H "Authorization: Bearer $token" -F "file=@tmp/test.txt"
Write-Host $uploadR3

# ============================================================================
# FILE OPERATIONS
# ============================================================================
Write-Host "`n========== FILE OPS ==========" -ForegroundColor Magenta

Invoke-API "GET file info" GET "http://localhost:8080/api/v1/files/$fileId" $null $token | Out-Null

Invoke-API "LIST files in root" GET "http://localhost:8080/api/v1/files/?folder_id=" $null $token | Out-Null

Write-Host "`n=== DOWNLOAD file ===" -ForegroundColor Cyan
$download = curl.exe -s -H "Authorization: Bearer $token" "http://localhost:8080/api/v1/files/$fileId/download"
Write-Host "Downloaded content: $download"

Invoke-API "RENAME file" PATCH "http://localhost:8080/api/v1/files/$fileId" @{
    filename = "renamed.txt"
} $token | Out-Null

Invoke-API "MOVE file to Work" POST "http://localhost:8080/api/v1/files/$fileId/move" @{
    folder_id = $nestedId
} $token | Out-Null

Invoke-API "COPY file back to root" POST "http://localhost:8080/api/v1/files/$fileId/copy" @{
    folder_id = $null
    new_filename = "copy-of-renamed.txt"
} $token | Out-Null

# ============================================================================
# STORAGE
# ============================================================================
Write-Host "`n========== STORAGE ==========" -ForegroundColor Magenta
Invoke-API "GET storage" GET "http://localhost:8080/api/v1/users/me/storage" $null $token | Out-Null

# ============================================================================
# DELETE
# ============================================================================
Write-Host "`n========== DELETE ==========" -ForegroundColor Magenta
Invoke-API "DELETE file (soft)" DELETE "http://localhost:8080/api/v1/files/$fileId" $null $token | Out-Null

# ============================================================================
# DB VERIFICATION
# ============================================================================
Write-Host "`n========== DB STATE ==========" -ForegroundColor Magenta
Write-Host "`n--- Folders ---" -ForegroundColor Yellow
psql -U postgres -d rootbox -c "SELECT name, path, parent_id IS NOT NULL as has_parent, deleted_at IS NOT NULL as deleted FROM folders ORDER BY path;"

Write-Host "`n--- Files ---" -ForegroundColor Yellow
psql -U postgres -d rootbox -c "SELECT filename, size, mime_type, folder_id IS NOT NULL as in_folder, deleted_at IS NOT NULL as deleted FROM files;"

Write-Host "`n--- Storage used ---" -ForegroundColor Yellow
psql -U postgres -d rootbox -c "SELECT username, storage_used, storage_quota FROM users;"

# ============================================================================
# CLEANUP
# ============================================================================
Write-Host "`n========== CLEANUP ==========" -ForegroundColor Magenta
Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
Write-Host "Server stopped." -ForegroundColor Green
Write-Host "`n[DONE] Test selesai. Cek hasil di atas." -ForegroundColor Green
