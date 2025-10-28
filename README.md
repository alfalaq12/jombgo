<div align="center">

# 🏛️ JombGo Framework

### Framework Go Modular Ringan Rasa Jombang 🇮🇩

**Dibangun oleh rakyat, untuk rakyat developer**

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Version](https://img.shields.io/badge/version-0.8-blue.svg)](https://github.com/yourusername/jombgo)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

</div>

---

## 📖 Tentang JombGo

**JombGo** adalah framework web ringan berbasis Golang dengan konsep unik pemerintahan lokal Jombang. Didesain modular, scalable, dan mudah dipahami — cocok untuk membangun aplikasi modern dengan filosofi lokal.

### 🎯 Fitur Unggulan

- 🧠 **ORM Generik** — Insert, FindAll, Delete via struct tanpa query manual
- 🧩 **Auto Module Loader** — Sistem kecamatan yang register otomatis
- ⚙️ **CLI Bupati Style** — Command intuitif ala pemerintahan daerah
- 🔥 **Hot Reload** — Development lebih cepat dengan `--watch` mode
- 📝 **Smart Logger** — Arsip Bupati mencatat semua aktivitas
- 🌾 **Production Ready** — Struktur modular siap deploy

---

## 🏗️ Arsitektur "Pemerintahan"

| 🏢 Elemen | 📋 Peran | 🎯 Fungsi |
|-----------|----------|-----------|
| **Bupati** | Pemerintah Pusat | Server, routing, konfigurasi |
| **Kyai** | Penasehat Spiritual | Middleware & logger |
| **Pasar** | Ekonomi Daerah | ORM & database layer |
| **Kecamatan** | Wilayah Kerja | Modul independen (fitur) |
| **Rakyat** | Pengguna | Data di database |

---

## 📂 Struktur Folder

```
jombgo/
├── 📄 main.go              # Entry point aplikasi
├── 📦 go.mod               # Dependencies
├── 🔐 .env                 # Environment config
├── 🛠️  Makefile            # Build commands
│
├── 💼 cli/                 # CLI Bupati Tools
│   ├── root.go
│   ├── serve.go
│   ├── migrate.go
│   └── make_surat.go
│
├── 🏛️  bupati/             # Core Pemerintahan
│   ├── server.go          # HTTP server
│   ├── router.go          # Route handler
│   ├── env.go             # Env loader
│   └── config.go          # Config manager
│
├── 📿 kyai/                # Middleware Layer
│   └── logger.go          # Request logger
│
├── 🏪 pasar/               # Database Layer
│   ├── database.go        # Connection
│   └── orm.go             # Generic ORM
│
├── 🗺️  kecamatan/          # Module System
│   ├── registry/
│   │   └── registry.go    # Auto-register
│   └── penduduk/          # Contoh module
│       ├── init.go
│       ├── route.go
│       └── handler.go
│
└── 📋 migrasi/             # SQL Migrations
    ├── 001_create_rakyat.sql
    └── 002_create_pegawai.sql
```

---

## 🚀 Quick Start

### 1️⃣ Clone Repository

```bash
git clone https://github.com/<username>/jombgo.git
cd jombgo
```

### 2️⃣ Setup Environment

Buat file `.env` di root folder:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASS=root
DB_NAME=jombgo_db
JOMBGO_PORT=8080
```

### 3️⃣ Jalankan Migrasi

```bash
./jombgo migrate
```

### 4️⃣ Start Server

**Mode Normal:**
```bash
./jombgo serve
```

**Mode Hot Reload (Development):**
```bash
./jombgo serve --watch
```

### ✅ Output Server

```
📿 Kyai membaca doa: Semoga server JombGo berjalan lancar 🙏
🔌 Tersambung ke Pasar Data JombGo!
🛣️  Inisialisasi rute utama JombGo...
 -> Mendaftarkan kecamatan: penduduk
🚦 JombGo Server jalan di port 8080...
```

---

## 🧩 Sistem Module "Kecamatan"

Setiap module bisa auto-register dengan mudah:

### Struktur Module

```go
// kecamatan/penduduk/init.go
package penduduk

import "jombgo/kecamatan/registry"

func init() {
    registry.Register("penduduk", Route)
}
```

### Komponen Module

- **`init.go`** — Register module otomatis
- **`route.go`** — Daftar endpoint
- **`handler.go`** — Business logic

---

## 💾 ORM "Pasar Data"

ORM generik yang bekerja dengan struct apapun!

### Define Struct

```go
type Pegawai struct {
    ID      int    `db:"id"`
    Nama    string `db:"nama"`
    Jabatan string `db:"jabatan"`
}
```

### Insert Data

```go
data := Pegawai{
    Nama:    "Budi",
    Jabatan: "Kasir",
}
pasar.InsertStruct(data)
```

### Ambil Semua Data

```go
var pegawai []Pegawai
pasar.FindAllStruct(&pegawai)
```

### Hapus Data

```go
pasar.DeleteStruct("pegawai", 3)
```

---

## 🧾 CLI Commands

| Command | Fungsi |
|---------|--------|
| `jombgo serve` | Jalankan server |
| `jombgo serve --watch` | Jalankan dengan hot reload |
| `jombgo migrate` | Jalankan migrasi SQL |
| `jombgo make surat <nama>` | Buat file migrasi baru |
| `jombgo info` | Info framework |
| `jombgo version` | Cek versi |

### Contoh: Buat Migrasi Baru

```bash
./jombgo make surat pegawai
```

**Output file migrasi:**

```sql
-- Surat migrasi JombGo
-- Buat tabel untuk: pegawai

CREATE TABLE pegawai (
    id SERIAL PRIMARY KEY,
    nama VARCHAR(100)
);
```

---

## 📝 Arsip Log Bupati

Semua request tercatat otomatis di `arsip_bupati.log`:

```log
2025-10-28T21:02:13+07:00 | GET /penduduk
2025-10-28T21:02:15+07:00 | POST /penduduk/tambah
2025-10-28T21:02:18+07:00 | DELETE /penduduk/3
```

---

## 🛠️ Makefile Commands

```bash
make build      # Build binary ./jombgo
make install    # Install ke Go bin folder
make clean      # Hapus binary
make help       # Lihat daftar perintah
```

### Build & Deploy

**Build lokal:**
```bash
make build
./jombgo serve
```

**Install global:**
```bash
make install
```

Lalu jalankan di mana saja:
```bash
jombgo serve
```

---

## 🎨 Design Philosophy

JombGo mengadopsi konsep pemerintahan lokal Indonesia dengan pendekatan modern:

- **Modular** — Setiap "kecamatan" independen
- **Scalable** — Tambah module tanpa ubah core
- **Familiar** — Konsep lokal, mudah dipahami
- **Production Ready** — Siap untuk aplikasi serius

---

## 🤝 Contributing

Kontribusi sangat diterima! Silakan:

1. Fork repository ini
2. Buat branch fitur (`git checkout -b fitur-keren`)
3. Commit perubahan (`git commit -m 'Tambah fitur keren'`)
4. Push ke branch (`git push origin fitur-keren`)
5. Buat Pull Request

---

## 📄 License

MIT License - bebas digunakan untuk project apapun!

---

<div align="center">

**Dibuat dengan ❤️ oleh Bintang**

⭐ Star repo ini kalau berguna!

[Documentation](https://github.com/yourusername/jombgo/wiki) • [Issues](https://github.com/yourusername/jombgo/issues) • [Discussions](https://github.com/yourusername/jombgo/discussions)

</div>