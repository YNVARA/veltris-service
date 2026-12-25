# VELTRIS SERVICE

## Setup Awal

```bash
git clone https://github.com/YNVARA/veltris-service.git
cd veltris-service
go mod tidy
```

Pastikan PostgreSQL dan Redis sudah berjalan, lalu sesuaikan konfigurasi di file `.env`.

---

## Daftar Perintah

### Windows (PowerShell / CMD)

| Perintah | Penjelasan |
| --- | --- |
| `.\run.cmd dev` | Menjalankan server dalam mode `development` (`APP_ENV=development`) menggunakan `go run .`. |
| `.\run.cmd start` | Mem-build binary jika belum ada, lalu menjalankan server dalam mode `production` (`APP_ENV=production`). |
| `.\run.cmd build` | Mengompilasi project menjadi binary di `bin\veltris-service.exe`. |
| `.\run.cmd migrate` | Menjalankan migrasi database (`AutoMigrate`) tanpa menyalakan HTTP server. |
| `.\run.cmd help` | Menampilkan daftar perintah yang tersedia. |

### Linux / macOS / WSL (`Makefile`)

| Perintah | Penjelasan |
| --- | --- |
| `make dev` | Menjalankan server dalam mode `development` (`APP_ENV=development`). |
| `make start` | Mem-build binary lalu menjalankan server dalam mode `production` (`APP_ENV=production`). |
| `make build` | Mengompilasi project menjadi binary di `bin/veltris-service`. |
| `make migrate` | Menjalankan migrasi database (`AutoMigrate`) tanpa menyalakan HTTP server. |

### Perintah Go Langsung

```bash
# Menjalankan migrasi database saja
go run . migrate

# Menjalankan server langsung
go run .

# Build binary
go build -o bin/veltris-service .
```

---

## Panduan Database Migration

Project ini mendukung dua pendekatan migrasi: **GORM AutoMigrate** (berbasis struct model) dan **SQL Migration Manual** (file `.sql` di folder `migrations/`).

### Apakah Harus Membuat File Migration atau Cukup Model Saja?

- **Cukup Model Saja (GORM `AutoMigrate`) — Direkomendasikan untuk Development**
  - Anda cukup membuat atau mengubah struct model GORM (contoh: `modules/developer/model.go`) lalu mendaftarkannya di `database.Migrate(...)` pada `main.go`.
  - Saat menjalankan `.\run.cmd migrate` (atau saat server startup), GORM otomatis membuat tabel, kolom baru, dan index yang belum ada.
  - **Catatan:** `AutoMigrate` tidak menghapus kolom lama dan tidak mengganti nama kolom secara otomatis demi keamanan data.

- **Perlu File SQL Migration (`migrations/`) — Direkomendasikan untuk Perubahan Kompleks / Production**
  - Gunakan file `.up.sql` dan `.down.sql` jika Anda butuh kontrol penuh, seperti:
    - Mengubah nama kolom (`ALTER TABLE ... RENAME COLUMN ...`) tanpa kehilangan data.
    - Menghapus kolom atau tabel (`DROP COLUMN` / `DROP TABLE`).
    - Membuat *partial unique index*, trigger, atau extension PostgreSQL khusus.
    - Membutuhkan skrip rollback (`.down.sql`) yang terstruktur.

### Cara Menambah Migration Baru (Pakai Model / `AutoMigrate`)

1. **Buat struct model** di modul terkait (contoh `modules/<modul>/model.go`):

   ```go
   type Example struct {
       ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
       Name      string         `gorm:"type:varchar(255);not null"`
       CreatedAt time.Time      `gorm:"autoCreateTime"`
       UpdatedAt time.Time      `gorm:"autoUpdateTime"`
       DeletedAt gorm.DeletedAt `gorm:"index"`
   }
   ```

2. **Daftarkan model** ke pemanggilan `database.Migrate(...)` di `main.go`:

   ```go
   if err := database.Migrate(db, log,
       &developer.Developer{},
       &example.Example{},
   ); err != nil {
       log.Error("Failed to run database migration", "error", err)
       os.Exit(1)
   }
   ```

3. **Jalankan perintah migrate**:

   ```powershell
   # Windows
   .\run.cmd migrate
   ```

   ```bash
   # Linux / macOS / WSL
   make migrate
   ```

### Cara Membuat File SQL Migration Manual (Opsional)

Jika ingin mendokumentasikan atau menjalankan migrasi SQL secara manual, buat pasangan file di folder `migrations/` dengan format penomoran berurutan:

```text
migrations/
├── 000001_create_developers_table.up.sql
├── 000001_create_developers_table.down.sql
├── 000002_nama_perubahan.up.sql
└── 000002_nama_perubahan.down.sql
```

- File `*.up.sql` berisi query untuk menerapkan perubahan (misalnya `CREATE TABLE`, `ALTER TABLE`).
- File `*.down.sql` berisi query kebalikannya untuk rollback (misalnya `DROP TABLE`).
