# WebDAV Access Guide

> Mount your RootBox storage as a network drive on your computer.
> Files will sync automatically — drag & drop in your file manager.

---

## What is WebDAV?

WebDAV adalah protokol yang memungkinkan Anda **akses file di server seperti folder lokal**. Setelah dimount, Anda bisa:

- Browse file di File Explorer / Finder
- Drag & drop untuk upload
- Edit file langsung (auto-sync)
- Copy-paste antar folder
- Tidak perlu buka browser

---

## Server URL

```
http://YOUR-SERVER:8080/webdav
```

Untuk production (HTTPS):
```
https://your-domain.com/webdav
```

**Credentials**: pakai username + password RootBox Anda. Tidak perlu generate token khusus.

> ⚠️ **Catatan Keamanan**: Tanpa HTTPS, password Anda dikirim plaintext. Gunakan **hanya untuk development lokal** atau setelah setup HTTPS.

---

## Mount di Windows

### Cara 1: File Explorer GUI

1. Buka **File Explorer** (Windows + E)
2. Klik kanan **"This PC"** di sidebar
3. Pilih **"Map network drive..."**
4. Pilih drive letter (misal `Z:`)
5. **Folder**: ketik URL WebDAV:
   ```
   http://localhost:8080/webdav
   ```
6. Centang **"Connect using different credentials"**
7. Klik **Finish**
8. Masukkan **username** dan **password** RootBox

> 💡 Centang "Remember my credentials" agar tidak perlu login ulang.

### Cara 2: Command Line

```cmd
net use Z: http://localhost:8080/webdav /user:USERNAME PASSWORD
```

### ⚠️ Windows BasicAuth via HTTP

By default, Windows **memblokir BasicAuth via HTTP** (tanpa SSL). Untuk dev/lokal, perlu enable lewat registry:

1. Tekan **Windows + R** → ketik `regedit`
2. Navigate ke:
   ```
   HKEY_LOCAL_MACHINE\SYSTEM\CurrentControlSet\Services\WebClient\Parameters
   ```
3. Edit `BasicAuthLevel` → set value ke `2`
4. Restart **WebClient** service:
   ```cmd
   net stop WebClient
   net start WebClient
   ```

Atau pakai HTTPS reverse proxy (Caddy/Nginx).

---

## Mount di macOS

### Cara 1: Finder

1. Buka **Finder**
2. Menu **Go** → **Connect to Server...** (atau `Cmd+K`)
3. Server Address:
   ```
   http://localhost:8080/webdav
   ```
4. Klik **Connect**
5. Pilih **Registered User**, masukkan username & password RootBox
6. Klik **Connect**

### Cara 2: Terminal (mount sebagai device)

```bash
mkdir -p ~/rootbox
mount_webdav http://localhost:8080/webdav ~/rootbox
```

---

## Mount di Linux

### Pakai davfs2 (paling populer)

```bash
# Install
sudo apt install davfs2  # Debian/Ubuntu
sudo dnf install davfs2  # Fedora
sudo pacman -S davfs2    # Arch

# Allow user mount (sekali setup)
sudo usermod -a -G davfs2 $USER

# Logout / login ulang biar group active

# Mount
mkdir -p ~/rootbox
sudo mount -t davfs http://localhost:8080/webdav ~/rootbox
```

Akan diminta username & password. Untuk auto-login, edit `/etc/davfs2/secrets`:

```
http://localhost:8080/webdav  YOUR_USERNAME  YOUR_PASSWORD
```

Permission file harus 600:
```bash
sudo chmod 600 /etc/davfs2/secrets
```

### Pakai GVfs (GNOME / Files)

1. Buka **Files** (Nautilus)
2. Sidebar → **+ Other Locations**
3. Server Address:
   ```
   dav://localhost:8080/webdav
   ```
4. Klik **Connect**, masukkan credentials

---

## Mount di Mobile

### iOS / iPadOS

1. **Files** app
2. Tap **...** (titik tiga) → **Connect to Server**
3. Server: `http://your-server:8080/webdav`
4. Login

### Android (third-party app)

Aplikasi yang support WebDAV:
- **Solid Explorer** (best, paid)
- **X-plore File Manager** (free)
- **CX File Explorer** (free)
- **RCX (Rclone)** untuk advanced

Setup di Solid Explorer:
1. Tambah cloud
2. Pilih **WebDAV**
3. URL: `http://your-server:8080/webdav`
4. Credentials

---

## Yang Bisa Dilakukan

✅ Browse files & folders
✅ Upload (drag-drop)
✅ Download (drag-drop)
✅ Create folder (Mkdir)
✅ Rename
✅ Move
✅ Delete (masuk Trash di RootBox)

❌ Tidak bisa: thumbnail, sharing (pakai web UI)
❌ Tidak bisa: file versioning (pakai web UI)

---

## Troubleshooting

### "Cannot connect to server"

- Pastikan backend RootBox running: `curl http://localhost:8080/health`
- Cek firewall tidak blokir port 8080
- Coba akses URL via browser, harus tampil prompt login

### "Authentication failed"

- Pastikan username & password benar
- User harus **status = active** (verify email dulu)
- 2FA aktif? WebDAV **tidak support 2FA challenge**. Disable 2FA atau pakai web UI saja.

### Upload lambat / file corrupt

- Cek `MAX_FILE_SIZE` di `.env` backend (default 2GB)
- Untuk file > 2GB, pakai web UI yang support chunked upload

### Windows: "Folder is not accessible"

- Enable BasicAuth via HTTP di registry (lihat di atas)
- Atau pakai HTTPS

### macOS: koneksi disconnect setelah idle

```bash
# Edit /etc/auto_master untuk auto-reconnect
# Atau remount manual saat butuh
```

### Linux: lock files lambat

```bash
# Disable file locks di /etc/davfs2/davfs2.conf
use_locks 0
```

---

## Developer Notes

WebDAV server di RootBox menggunakan:
- **Basic Auth** untuk authentication (compatible dengan all major WebDAV clients)
- **In-memory lock system** (per-instance, tidak persist)
- **Mounting**: `/webdav` di base URL backend
- **Filesystem**: virtual, mapped ke RootBox's storage layer + DB

Tidak support:
- 2FA (Basic Auth tidak punya challenge mechanism)
- File versioning (WebDAV PUT replaces file)
- Sharing (pakai web UI)
- Search/filter (pakai web UI)

---

## Best Practice

1. **Gunakan HTTPS** di production (`https://your-domain.com/webdav`)
2. **Disable 2FA** untuk akun yang dipakai mount WebDAV (atau pakai akun terpisah)
3. **Backup credentials** di password manager
4. **Mount di drive letter konsisten** (Windows) untuk shortcut/scripts
5. **Test backup-restore** kalau pakai WebDAV untuk sync penting
