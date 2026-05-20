# RootBox API Documentation

> **Base URL**: `http://localhost:8080/api/v1`
> **Auth**: Bearer Token (JWT) via `Authorization: Bearer {access_token}` header
> **Content-Type**: `application/json` (kecuali upload file → `multipart/form-data`)

---

## Table of Contents

1. [Conventions](#conventions)
2. [Authentication](#1-authentication)
3. [User & Profile](#2-user--profile)
4. [Files](#3-files)
5. [Folders](#4-folders)
6. [Sharing](#5-sharing)
7. [Trash](#6-trash)
8. [Search](#7-search)
9. [Admin](#8-admin)
10. [Error Codes](#error-codes)

---

## Conventions

### Standard Response Format

**Success Response:**
```json
{
  "success": true,
  "message": "Operation successful",
  "data": { ... }
}
```

**Error Response:**
```json
{
  "success": false,
  "message": "Error description",
  "error": {
    "code": "ERROR_CODE",
    "details": { ... }
  }
}
```

**Paginated Response:**
```json
{
  "success": true,
  "data": [ ... ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

### HTTP Status Codes

| Code | Meaning |
|------|---------|
| 200 | OK |
| 201 | Created |
| 204 | No Content |
| 400 | Bad Request (validation error) |
| 401 | Unauthorized (token missing/invalid) |
| 403 | Forbidden (no permission) |
| 404 | Not Found |
| 409 | Conflict (duplicate data) |
| 413 | Payload Too Large (quota/size exceeded) |
| 422 | Unprocessable Entity |
| 429 | Too Many Requests (rate limit) |
| 500 | Internal Server Error |

### Pagination Query Params

```
?page=1&per_page=20&sort=created_at&order=desc
```

---

## 1. Authentication

### 1.1 Register

Register user baru. Mengirim email verifikasi.

```
POST /auth/register
```

**Request Body:**
```json
{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "SecurePass123!",
  "full_name": "John Doe"
}
```

**Validation:**
- `username`: 3-30 chars, lowercase, alphanumeric + `_` `.`
- `email`: valid email format
- `password`: min 8 chars, mengandung huruf & angka
- `full_name`: 2-100 chars

**Response 201:**
```json
{
  "success": true,
  "message": "Registration successful. Please check your email to verify your account.",
  "data": {
    "user": {
      "id": "uuid",
      "username": "johndoe",
      "email": "john@example.com",
      "full_name": "John Doe",
      "status": "unverified"
    }
  }
}
```

**Errors:**
- `409 USERNAME_TAKEN` — Username sudah dipakai
- `409 EMAIL_TAKEN` — Email sudah terdaftar
- `400 VALIDATION_ERROR` — Format input invalid

---

### 1.2 Login

Login dengan email atau username.

```
POST /auth/login
```

**Request Body:**
```json
{
  "identifier": "johndoe",
  "password": "SecurePass123!"
}
```

> `identifier` bisa **email** atau **username**

**Response 200:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": "uuid",
      "username": "johndoe",
      "email": "john@example.com",
      "full_name": "John Doe",
      "role": "user",
      "avatar_url": null
    },
    "tokens": {
      "access_token": "eyJhbGc...",
      "refresh_token": "eyJhbGc...",
      "expires_in": 900
    }
  }
}
```

**Errors:**
- `401 INVALID_CREDENTIALS` — Email/username/password salah
- `403 ACCOUNT_UNVERIFIED` — Email belum diverifikasi
- `403 ACCOUNT_SUSPENDED` — Akun di-suspend admin
- `429 ACCOUNT_LOCKED` — Terlalu banyak gagal login (15 menit)

---

### 1.3 Refresh Token

```
POST /auth/refresh
```

**Request Body:**
```json
{
  "refresh_token": "eyJhbGc..."
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "expires_in": 900
  }
}
```

---

### 1.4 Logout

🔒 Auth required.

```
POST /auth/logout
```

**Response 204** (no content)

---

### 1.5 Verify Email

```
GET /auth/verify-email?token={token}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Email verified successfully"
}
```

**Errors:**
- `400 INVALID_TOKEN` — Token tidak valid
- `400 TOKEN_EXPIRED` — Token sudah expired

---

### 1.6 Resend Verification Email

```
POST /auth/resend-verification
```

**Request Body:**
```json
{
  "email": "john@example.com"
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Verification email sent"
}
```

---

### 1.7 Forgot Password

```
POST /auth/forgot-password
```

**Request Body:**
```json
{
  "identifier": "john@example.com"
}
```

**Response 200:** (selalu success, untuk security)
```json
{
  "success": true,
  "message": "If the account exists, a reset link has been sent to the email"
}
```

---

### 1.8 Reset Password

```
POST /auth/reset-password
```

**Request Body:**
```json
{
  "token": "reset-token-from-email",
  "new_password": "NewSecurePass123!"
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Password reset successful. Please login with new password."
}
```

**Errors:**
- `400 INVALID_TOKEN`
- `400 TOKEN_EXPIRED`
- `400 TOKEN_USED`

---

## 2. User & Profile

### 2.1 Get Current User

🔒 Auth required.

```
GET /users/me
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "username": "johndoe",
    "email": "john@example.com",
    "full_name": "John Doe",
    "avatar_url": "/avatars/uuid.jpg",
    "role": "user",
    "status": "active",
    "storage": {
      "used": 2147483648,
      "quota": 5368709120,
      "percentage": 40
    },
    "created_at": "2026-05-17T10:00:00Z"
  }
}
```

---

### 2.2 Update Profile

🔒 Auth required.

```
PATCH /users/me
```

**Request Body:** (semua field optional)
```json
{
  "full_name": "John Smith",
  "email": "newemail@example.com"
}
```

> Jika email diubah → status berubah ke `unverified` & email verifikasi dikirim.

**Response 200:**
```json
{
  "success": true,
  "message": "Profile updated",
  "data": { ...user object... }
}
```

---

### 2.3 Change Password

🔒 Auth required.

```
POST /users/me/change-password
```

**Request Body:**
```json
{
  "current_password": "OldPass123!",
  "new_password": "NewPass456!"
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "Password changed successfully"
}
```

---

### 2.4 Upload Avatar

🔒 Auth required.

```
POST /users/me/avatar
Content-Type: multipart/form-data
```

**Form Data:**
- `avatar`: file (image only, max 2 MB)

**Response 200:**
```json
{
  "success": true,
  "data": {
    "avatar_url": "/avatars/uuid.jpg"
  }
}
```

---

### 2.5 Get Storage Info

🔒 Auth required.

```
GET /users/me/storage
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "used": 2147483648,
    "quota": 5368709120,
    "percentage": 40,
    "files_count": 245,
    "folders_count": 18
  }
}
```

---

### 2.6 Get Activity Log (My Activity)

🔒 Auth required.

```
GET /users/me/activity?page=1&per_page=20
```

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "action": "file.upload",
      "resource": "document.pdf",
      "ip_address": "192.168.1.1",
      "user_agent": "Mozilla/5.0...",
      "created_at": "2026-05-17T10:00:00Z"
    }
  ],
  "meta": { "page": 1, "per_page": 20, "total": 50, "total_pages": 3 }
}
```

---

## 3. Files

### 3.1 Upload File

🔒 Auth required.

```
POST /files/upload
Content-Type: multipart/form-data
```

**Form Data:**
- `file`: file (required)
- `folder_id`: string (optional, default = root)

**Response 201:**
```json
{
  "success": true,
  "message": "File uploaded successfully",
  "data": {
    "id": "uuid",
    "filename": "document.pdf",
    "size": 1048576,
    "mime_type": "application/pdf",
    "folder_id": null,
    "checksum": "sha256-hash",
    "created_at": "2026-05-17T10:00:00Z"
  }
}
```

**Errors:**
- `413 QUOTA_EXCEEDED` — Storage penuh
- `413 FILE_TOO_LARGE` — File lebih besar dari max
- `400 INVALID_FILE_TYPE` — Tipe tidak diizinkan

---

### 3.2 Chunked Upload (untuk file besar > 100 MB)

#### Step 1: Initialize Upload

```
POST /files/upload/init
```

**Request Body:**
```json
{
  "filename": "video.mp4",
  "size": 524288000,
  "mime_type": "video/mp4",
  "folder_id": "uuid-or-null",
  "chunk_size": 5242880
}
```

**Response 201:**
```json
{
  "success": true,
  "data": {
    "upload_id": "uuid",
    "total_chunks": 100,
    "chunk_size": 5242880
  }
}
```

#### Step 2: Upload Chunk

```
POST /files/upload/{upload_id}/chunk
Content-Type: multipart/form-data
```

**Form Data:**
- `chunk_number`: int (0-indexed)
- `chunk`: binary

**Response 200:**
```json
{
  "success": true,
  "data": {
    "uploaded_chunks": 1,
    "total_chunks": 100
  }
}
```

#### Step 3: Complete Upload

```
POST /files/upload/{upload_id}/complete
```

**Response 201:**
```json
{
  "success": true,
  "data": { ...file object... }
}
```

#### Cancel Upload

```
DELETE /files/upload/{upload_id}
```

---

### 3.3 List Files

🔒 Auth required.

```
GET /files?folder_id={folder_id}&page=1&per_page=20&sort=name&order=asc
```

**Query Params:**
- `folder_id`: filter by folder (omit = root)
- `sort`: `name` | `size` | `created_at` | `updated_at`
- `order`: `asc` | `desc`

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "filename": "document.pdf",
      "size": 1048576,
      "mime_type": "application/pdf",
      "folder_id": "uuid",
      "thumbnail_url": "/thumbnails/uuid.jpg",
      "is_shared": false,
      "created_at": "2026-05-17T10:00:00Z",
      "updated_at": "2026-05-17T10:00:00Z"
    }
  ],
  "meta": { "page": 1, "per_page": 20, "total": 100, "total_pages": 5 }
}
```

---

### 3.4 Get File Detail

🔒 Auth required.

```
GET /files/{id}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "filename": "document.pdf",
    "size": 1048576,
    "mime_type": "application/pdf",
    "checksum": "sha256-hash",
    "folder": {
      "id": "uuid",
      "name": "Documents"
    },
    "owner": {
      "id": "uuid",
      "username": "johndoe"
    },
    "shares": [
      {
        "id": "uuid",
        "is_public": true,
        "expires_at": "2026-06-17T10:00:00Z"
      }
    ],
    "created_at": "2026-05-17T10:00:00Z",
    "updated_at": "2026-05-17T10:00:00Z"
  }
}
```

---

### 3.5 Download File

🔒 Auth required (atau valid share token).

```
GET /files/{id}/download
```

**Response 200:** Binary file stream
- Header: `Content-Disposition: attachment; filename="document.pdf"`
- Header: `Content-Type: application/pdf`

---

### 3.6 Get File Preview / Stream

🔒 Auth required.

```
GET /files/{id}/preview
```

**Response 200:** Binary file stream
- Header: `Content-Type: {original mime_type}`
- Header: `Content-Disposition: inline`
- Support `Range` header untuk video streaming

---

### 3.7 Get Thumbnail

🔒 Auth required.

```
GET /files/{id}/thumbnail?size=small
```

**Query Params:**
- `size`: `small` (128px) | `medium` (256px) | `large` (512px)

**Response 200:** Image binary

---

### 3.8 Rename File

🔒 Auth required.

```
PATCH /files/{id}
```

**Request Body:**
```json
{
  "filename": "new-name.pdf"
}
```

**Response 200:**
```json
{
  "success": true,
  "data": { ...file object... }
}
```

---

### 3.9 Move File

🔒 Auth required.

```
POST /files/{id}/move
```

**Request Body:**
```json
{
  "folder_id": "target-folder-uuid-or-null"
}
```

**Response 200:**
```json
{
  "success": true,
  "message": "File moved successfully",
  "data": { ...file object... }
}
```

---

### 3.10 Copy File

🔒 Auth required.

```
POST /files/{id}/copy
```

**Request Body:**
```json
{
  "folder_id": "target-folder-uuid-or-null",
  "new_filename": "copy-of-document.pdf"
}
```

**Response 201:**
```json
{
  "success": true,
  "data": { ...new file object... }
}
```

---

### 3.11 Delete File (Soft Delete → Trash)

🔒 Auth required.

```
DELETE /files/{id}
```

**Response 204** (no content)

---

### 3.12 Bulk Operations

🔒 Auth required.

```
POST /files/bulk
```

**Request Body:**
```json
{
  "action": "delete",
  "file_ids": ["uuid1", "uuid2", "uuid3"]
}
```

**Action options:** `delete` | `move` | `copy`

For `move` / `copy`, include:
```json
{
  "action": "move",
  "file_ids": ["uuid1", "uuid2"],
  "folder_id": "target-uuid"
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "succeeded": ["uuid1", "uuid2"],
    "failed": []
  }
}
```

---

## 4. Folders

### 4.1 Create Folder

🔒 Auth required.

```
POST /folders
```

**Request Body:**
```json
{
  "name": "Documents",
  "parent_id": "uuid-or-null"
}
```

**Response 201:**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "name": "Documents",
    "parent_id": null,
    "path": "/Documents",
    "created_at": "2026-05-17T10:00:00Z"
  }
}
```

---

### 4.2 Get Folder Detail & Contents

🔒 Auth required.

```
GET /folders/{id}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "folder": {
      "id": "uuid",
      "name": "Documents",
      "parent_id": null,
      "path": "/Documents",
      "breadcrumb": [
        { "id": null, "name": "Home" },
        { "id": "uuid", "name": "Documents" }
      ]
    },
    "subfolders": [ ... ],
    "files": [ ... ]
  }
}
```

---

### 4.3 List Root Folders

```
GET /folders?parent_id=null
```

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "name": "Documents",
      "parent_id": null,
      "files_count": 12,
      "subfolders_count": 3
    }
  ]
}
```

---

### 4.4 Rename Folder

🔒 Auth required.

```
PATCH /folders/{id}
```

**Request Body:**
```json
{
  "name": "New Name"
}
```

---

### 4.5 Move Folder

🔒 Auth required.

```
POST /folders/{id}/move
```

**Request Body:**
```json
{
  "parent_id": "uuid-or-null"
}
```

---

### 4.6 Delete Folder

🔒 Auth required. Hapus folder beserta isinya (recursive) ke trash.

```
DELETE /folders/{id}
```

**Response 204**

---

## 5. Sharing

### 5.1 Create Share Link

🔒 Auth required.

```
POST /shares
```

**Request Body:**
```json
{
  "file_id": "uuid",
  "is_public": true,
  "password": "optional-password",
  "expires_at": "2026-06-17T10:00:00Z",
  "permission": "view",
  "shared_with_user_id": null
}
```

**Notes:**
- `permission`: `view` | `download` | `edit`
- `is_public: true` → siapa saja bisa akses dengan link
- `is_public: false` + `shared_with_user_id` → hanya user tersebut
- `password`: optional, akan di-hash
- `expires_at`: optional, ISO 8601

**Response 201:**
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "token": "share-token-random-string",
    "url": "https://rootbox.com/s/share-token-random-string",
    "is_public": true,
    "has_password": false,
    "expires_at": "2026-06-17T10:00:00Z",
    "permission": "view",
    "created_at": "2026-05-17T10:00:00Z"
  }
}
```

---

### 5.2 List My Shares

🔒 Auth required.

```
GET /shares?page=1&per_page=20
```

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "file": { "id": "uuid", "filename": "document.pdf" },
      "token": "xxx",
      "url": "https://rootbox.com/s/xxx",
      "is_public": true,
      "expires_at": "2026-06-17T10:00:00Z",
      "view_count": 15,
      "created_at": "2026-05-17T10:00:00Z"
    }
  ],
  "meta": { ... }
}
```

---

### 5.3 Update Share

🔒 Auth required.

```
PATCH /shares/{id}
```

**Request Body:**
```json
{
  "expires_at": "2026-07-17T10:00:00Z",
  "password": "newpassword",
  "permission": "download"
}
```

---

### 5.4 Revoke Share

🔒 Auth required.

```
DELETE /shares/{id}
```

**Response 204**

---

### 5.5 Access Public Share

```
GET /s/{token}
```

**Response 200 (public, no password):**
```json
{
  "success": true,
  "data": {
    "file": {
      "filename": "document.pdf",
      "size": 1048576,
      "mime_type": "application/pdf"
    },
    "permission": "view",
    "requires_password": false,
    "shared_by": "John Doe"
  }
}
```

**Response 401 (password required):**
```json
{
  "success": false,
  "message": "Password required",
  "error": { "code": "PASSWORD_REQUIRED" }
}
```

**Response 410 (expired):**
```json
{
  "success": false,
  "message": "Share link has expired",
  "error": { "code": "SHARE_EXPIRED" }
}
```

---

### 5.6 Verify Share Password

```
POST /s/{token}/verify
```

**Request Body:**
```json
{
  "password": "share-password"
}
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "access_token": "temporary-token-for-this-share",
    "expires_in": 3600
  }
}
```

---

### 5.7 Download Shared File

```
GET /s/{token}/download
Authorization: Bearer {temporary-share-token}  (jika password-protected)
```

**Response 200:** Binary file stream

---

## 6. Trash

### 6.1 List Trash

🔒 Auth required.

```
GET /trash?page=1&per_page=20
```

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "type": "file",
      "filename": "old-document.pdf",
      "size": 1048576,
      "deleted_at": "2026-05-10T10:00:00Z",
      "auto_delete_at": "2026-06-09T10:00:00Z",
      "original_folder_id": "uuid"
    }
  ],
  "meta": { ... }
}
```

---

### 6.2 Restore from Trash

🔒 Auth required.

```
POST /trash/{id}/restore
```

**Response 200:**
```json
{
  "success": true,
  "message": "File restored",
  "data": { ...file object... }
}
```

---

### 6.3 Permanent Delete

🔒 Auth required.

```
DELETE /trash/{id}
```

**Response 204**

---

### 6.4 Empty Trash

🔒 Auth required. Hapus semua isi trash secara permanen.

```
DELETE /trash
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "deleted_count": 25,
    "freed_space": 524288000
  }
}
```

---

## 7. Search

### 7.1 Search Files

🔒 Auth required.

```
GET /search?q=invoice&type=document&date_from=2026-01-01&date_to=2026-05-17&size_min=1000000
```

**Query Params:**
- `q`: keyword
- `type`: `image` | `video` | `audio` | `document` | `archive` | `other`
- `date_from`, `date_to`: ISO 8601
- `size_min`, `size_max`: bytes
- `folder_id`: search in specific folder
- `page`, `per_page`

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "filename": "invoice-2026.pdf",
      "size": 1048576,
      "mime_type": "application/pdf",
      "folder": { "id": "uuid", "name": "Invoices" },
      "highlight": "...keyword <mark>invoice</mark>...",
      "created_at": "2026-05-17T10:00:00Z"
    }
  ],
  "meta": { ... }
}
```

---

## 8. Admin

> 🔒 Semua endpoint admin require role = `admin`.

### 8.1 List Users

```
GET /admin/users?page=1&per_page=20&status=active&search=john
```

**Query Params:**
- `status`: `active` | `unverified` | `suspended`
- `search`: by username/email/full_name

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "username": "johndoe",
      "email": "john@example.com",
      "full_name": "John Doe",
      "role": "user",
      "status": "active",
      "storage": { "used": 2147483648, "quota": 5368709120 },
      "last_login_at": "2026-05-17T09:00:00Z",
      "created_at": "2026-01-01T00:00:00Z"
    }
  ],
  "meta": { ... }
}
```

---

### 8.2 Create User (by Admin)

```
POST /admin/users
```

**Request Body:**
```json
{
  "username": "newuser",
  "email": "new@example.com",
  "password": "TempPass123!",
  "full_name": "New User",
  "role": "user",
  "quota": 5368709120,
  "send_invitation": true
}
```

**Response 201:**
```json
{
  "success": true,
  "data": { ...user object... }
}
```

---

### 8.3 Get User Detail

```
GET /admin/users/{id}
```

---

### 8.4 Update User

```
PATCH /admin/users/{id}
```

**Request Body:**
```json
{
  "full_name": "Updated Name",
  "email": "newemail@example.com",
  "role": "admin"
}
```

---

### 8.5 Suspend User

```
POST /admin/users/{id}/suspend
```

**Request Body:**
```json
{
  "reason": "Violation of terms"
}
```

---

### 8.6 Activate User

```
POST /admin/users/{id}/activate
```

---

### 8.7 Update User Quota

```
PATCH /admin/users/{id}/quota
```

**Request Body:**
```json
{
  "quota": 10737418240
}
```

---

### 8.8 Delete User

```
DELETE /admin/users/{id}
```

> Hapus user beserta semua file (permanent).

---

### 8.9 Reset User Password (by Admin)

```
POST /admin/users/{id}/reset-password
```

**Response 200:**
```json
{
  "success": true,
  "message": "Reset password email sent to user"
}
```

---

### 8.10 Get System Analytics

```
GET /admin/analytics
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "users": {
      "total": 150,
      "active": 120,
      "unverified": 20,
      "suspended": 10,
      "new_this_month": 25
    },
    "storage": {
      "total_used": 53687091200,
      "total_quota": 805306368000,
      "files_count": 12500,
      "folders_count": 850
    },
    "activity": {
      "logins_today": 45,
      "uploads_today": 120,
      "downloads_today": 380
    }
  }
}
```

---

### 8.11 Get System Activity Log

```
GET /admin/activity-log?page=1&per_page=50&user_id=uuid&action=login
```

**Response 200:**
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "user": { "id": "uuid", "username": "johndoe" },
      "action": "user.login",
      "resource_type": null,
      "resource_id": null,
      "ip_address": "192.168.1.1",
      "user_agent": "Mozilla/5.0...",
      "metadata": { "device": "Desktop" },
      "created_at": "2026-05-17T10:00:00Z"
    }
  ],
  "meta": { ... }
}
```

---

### 8.12 Get System Settings

```
GET /admin/settings
```

**Response 200:**
```json
{
  "success": true,
  "data": {
    "default_quota": 5368709120,
    "max_file_size": 2147483648,
    "trash_retention_days": 30,
    "registration_open": true,
    "email_verification_required": true,
    "allowed_file_types": "*",
    "maintenance_mode": false
  }
}
```

---

### 8.13 Update System Settings

```
PATCH /admin/settings
```

**Request Body:** (semua optional)
```json
{
  "default_quota": 10737418240,
  "max_file_size": 5368709120,
  "registration_open": false,
  "maintenance_mode": true
}
```

---

## Error Codes

| Code | HTTP | Description |
|------|------|-------------|
| `VALIDATION_ERROR` | 400 | Input validation failed |
| `INVALID_CREDENTIALS` | 401 | Wrong email/username or password |
| `TOKEN_INVALID` | 401 | JWT invalid or malformed |
| `TOKEN_EXPIRED` | 401 | JWT expired |
| `UNAUTHORIZED` | 401 | Authentication required |
| `FORBIDDEN` | 403 | No permission |
| `ACCOUNT_UNVERIFIED` | 403 | Email not verified |
| `ACCOUNT_SUSPENDED` | 403 | Account suspended |
| `ACCOUNT_LOCKED` | 429 | Too many failed attempts |
| `NOT_FOUND` | 404 | Resource not found |
| `USERNAME_TAKEN` | 409 | Username already exists |
| `EMAIL_TAKEN` | 409 | Email already registered |
| `DUPLICATE_RESOURCE` | 409 | Resource already exists |
| `QUOTA_EXCEEDED` | 413 | Storage quota full |
| `FILE_TOO_LARGE` | 413 | File exceeds max size |
| `INVALID_FILE_TYPE` | 422 | File type not allowed |
| `RATE_LIMIT_EXCEEDED` | 429 | Too many requests |
| `SHARE_EXPIRED` | 410 | Share link expired |
| `PASSWORD_REQUIRED` | 401 | Share requires password |
| `INTERNAL_ERROR` | 500 | Server error |

---

## Authentication Flow

```
1. Register
   POST /auth/register
   → User created (status: unverified)
   → Verification email sent via SendGrid

2. Verify Email
   GET /auth/verify-email?token={token}
   → User status: active

3. Login
   POST /auth/login
   → Returns access_token (15min) + refresh_token (7d)

4. Access Protected Endpoints
   Header: Authorization: Bearer {access_token}

5. Token Expired
   POST /auth/refresh with refresh_token
   → New access_token + refresh_token

6. Logout
   POST /auth/logout
   → Refresh token invalidated
```

---

## Rate Limits

| Endpoint Group | Limit |
|---------------|-------|
| Auth (`/auth/*`) | 5 req/min per IP |
| General API | 100 req/min per user |
| File upload | 30 req/min per user |
| Search | 30 req/min per user |
| Admin | 200 req/min per admin |

---

## File Upload Notes

### Limits
- Max file size: **2 GB** (configurable)
- For files > 100 MB: gunakan **chunked upload**
- Chunk size: 5 MB (recommended)
- Allowed types: configurable, default `*` (semua)

### Reserved Filename Characters
Tidak boleh: `/ \ : * ? " < > |`

### Filename Conflict
Jika filename sudah ada di folder yang sama:
- Otomatis rename: `document.pdf` → `document (1).pdf`

---

## Future Endpoints (Phase 2)

Akan ditambahkan di versi mendatang:

- `GET /files/{id}/versions` — List file versions
- `POST /files/{id}/versions/{version_id}/restore` — Restore version
- `POST /auth/2fa/enable` — Enable 2FA
- `POST /auth/2fa/verify` — Verify TOTP
- `GET /webdav/*` — WebDAV protocol support
- `GET /files/{id}/comments` — File comments
- `POST /files/{id}/tags` — File tagging
