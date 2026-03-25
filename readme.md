# 🌳 Sistem Silsilah Keluarga

Aplikasi tracking silsilah keluarga dengan sistem penomoran hierarki otomatis.

## Sistem Penomoran ID

| Posisi         | Format            | Contoh           |
| -------------- | ----------------- | ---------------- |
| Root           | (tidak diberi ID) | Andi             |
| Gen 1          | `XX`              | `01`, `02`       |
| Gen 2          | `XX-XX`           | `01-01`, `02-01` |
| Gen 3          | `XX-XX-XX`        | `01-01-01`       |
| Mantu/Pasangan | `[ID]-S[N]`       | `02-01-S1`       |

Aturan:

- Nomor menunjukkan urutan anak ke-N (01 = pertama, 02 = kedua, dst)
- Pasangan (mantu) mendapat sufiks `-S1`, `-S2`, dst
- Anak hanya mengikuti garis darah, bukan mengikuti ID mantu

## Tech Stack

- **Backend**: Go + Gorilla Mux (REST API, in-memory store)
- **Frontend**: Vue 3 + Pinia + Vite

## Cara Menjalankan

### Backend (Go)

```bash
cd backend
go mod download
go run main.go
# Server berjalan di http://localhost:8080
```

### Frontend (Vue)

```bash
cd frontend
npm install
npm run dev
# Berjalan di http://localhost:5173
```

### Dengan Docker Compose

```bash
docker-compose up
```

## API Endpoints

| Method | Endpoint             | Deskripsi                      |
| ------ | -------------------- | ------------------------------ |
| GET    | `/api/tree`          | Ambil seluruh pohon            |
| GET    | `/api/tree/config`   | Konfigurasi pohon (nama, root) |
| PUT    | `/api/tree/config`   | Update nama pohon              |
| GET    | `/api/members`       | Daftar semua anggota           |
| POST   | `/api/members`       | Tambah anggota baru            |
| GET    | `/api/members/:id`   | Detail satu anggota            |
| PUT    | `/api/members/:id`   | Update anggota                 |
| DELETE | `/api/members/:id`   | Hapus anggota (cascade)        |
| GET    | `/api/search?q=nama` | Cari berdasarkan nama/ID       |

### Contoh POST /api/members

```json
{
  "name": "Budi",
  "gender": "male",
  "birth_year": 1977,
  "parent_id": "root",
  "relation_type": "child"
}
```

```json
{
  "name": "Dewi",
  "gender": "female",
  "parent_id": "02-01",
  "relation_type": "spouse"
}
```

## Fitur

- ✅ CRUD lengkap (Create, Read, Update, Delete)
- ✅ Sistem ID hierarki otomatis
- ✅ Visualisasi pohon per generasi
- ✅ Tampilan tabel
- ✅ Pencarian nama / ID
- ✅ Detail anggota (orangtua, anak, saudara, pasangan)
- ✅ Hapus cascade (anak & keturunan ikut terhapus)
- ✅ Preview ID sebelum tambah anggota
- ✅ Data contoh "Bani Andi" sudah tersedia
