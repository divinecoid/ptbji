# PTBJI Packing Verification

Membandingkan order dengan barang di meja packing sebelum masuk kardus.

Alurnya: foto meja diambil dari HP, model Roboflow menghitung barang per produk,
lalu hasilnya dicocokkan dengan order. Kamera meja dan lampu belum ada; yang
dipakai sekarang adalah foto yang diunggah.

## Menjalankan
Butuh Go, Node, Python 3, dan PostgreSQL (`initdb`, `pg_ctl`) di PATH.

```bash
(cd web && npm install)
```

```bash
bash deploy/dev.sh
```

Buka http://localhost:5173 (tanpa login, hanya untuk komputer ini). PIN supervisor
(untuk override) dibuat otomatis di `deploy/.env`. Hentikan dengan Ctrl+C. Untuk mulai dari nol, hapus
`deploy/.local` dan `data`.

### Coba alurnya
1. **Produk & Training**: isi API key dan Model ID Roboflow
2. **Packing**: pilih foto, klik **Hitung saja**, atau buka order dan **Hitung dan cocokkan dengan order**
3. **Foto**: ambil foto training dan uji dari HP, lalu upload ke Roboflow

`vision/mock_service.py` adalah layanan tiruan dari tahap awal. Hanya dipakai oleh
uji end-to-end dan fitur lama (training tiruan); tidak dipakai di server.

## Roboflow
Di halaman **Produk & Training**, kartu **Koneksi Roboflow**:

1. Isi **Private API Key** (Roboflow > Settings > API Keys)
2. Isi **Model ID** model Object Detection (menu Models > Copy Model ID).
   Format lama `project/versi` juga diterima
3. Simpan. Tidak perlu menjalankan ulang

Nama class di model harus sama dengan kode SKU (tidak peka huruf besar).
Lalu di halaman **Packing**, buka order dan pakai **Hitung dari foto**.

- Foto dikirim ke `serverless.roboflow.com` (memakai credit). Untuk server
  lokal, set environment `ROBOFLOW_INFERENCE_URL=http://127.0.0.1:9001`
- Ambang confidence awal 0,70 (`ROBOFLOW_MIN_CONF`), belum dikalibrasi
- **Hitung saja** (halaman Packing): hitung barang di foto tanpa order, tidak masuk Riwayat
- MATCH dari foto upload tidak menandai order terverifikasi
- API key disimpan sebagai teks biasa di tabel `settings`

## Foto dari HP
Halaman **Foto** menampilkan susunan yang harus difoto berikutnya (produk dan
jumlah maksimalnya diambil dari order `UJI-01`..`UJI-20`).
**Nyalakan upload HP**, lalu ketik alamat yang tampil di
browser HP (satu Wi-Fi dengan komputer). Foto masuk ke `foto/training` atau
`foto/uji`. Foto yang dihapus atau diganti dipindahkan ke `foto/dihapus`.

- Server terpisah di port 8091 (`UPLOAD_ADDR`), hanya berisi upload foto
- Mati secara default, mati sendiri setelah 2 jam (`UPLOAD_TTL_MIN`) atau 30
  kali kode salah. Kode alamat baru setiap dinyalakan
- Memakai HTTP tanpa enkripsi: gunakan di jaringan yang dipercaya

## Upload foto training ke Roboflow
1. Isi Private API Key (Produk & Training → Koneksi Roboflow)
2. Buat project Object Detection **Private** di app.roboflow.com
3. Halaman **Foto** → pilih project → centang konfirmasi → **Upload**

Hanya `foto/training` yang dikirim (sekitar 70% train, 20% valid, 10% test).
Foto yang sudah terkirim tidak dikirim lagi. Labeling dan training dilakukan di
web Roboflow.

## Deploy (Dokploy)
Aplikasi dipasang sebagai **Compose service** dari repository Git. Isi file
`docker-compose.yml` dan `Dockerfile` sudah siap.

1. Di Dokploy: Project > Create Service > **Compose**, sumber Git (repo publik tidak
   butuh token), branch `main`, compose path `./docker-compose.yml`
2. Tab Environment, isi variabel dari `deploy/dokploy.env.example`:
   `APP_HOST` (IP server), `PUBLISH_PORT` (bawaan 28088), `AUTH_PASSWORD` (minimal 10 karakter),
   `POSTGRES_PASSWORD`, `SUPERVISOR_PIN`
3. Deploy, lalu buka `http://<IP>:<PUBLISH_PORT>`

**Tanpa HTTPS** (IP dan port), cookie login tidak bisa memakai flag Secure, jadi
compose menyalakan `ALLOW_INSECURE_HTTP=1`: password dan sesi lewat jaringan sebagai
teks biasa. Pakai sementara saja. Dengan domain dan HTTPS (Traefik), isi
`COOKIE_SECURE=1`, `ALLOW_INSECURE_HTTP=0`, `TRUST_PROXY=1`.

Server menolak start jika `AUTH_PASSWORD` kosong. Semua halaman, foto, dan API
memakai login. Dari HP, buka `<alamat>/hp` (masuk dengan akun yang sama).

Data ada di tiga volume: database, foto, dan data aplikasi. Cadangkan ketiganya.
API key Roboflow disimpan di database sebagai teks biasa.

## Pengujian
```bash
(cd backend && go test ./...)
```

```bash
python3 deploy/e2e.py
```

Uji foto sungguhan (20 foto di `foto/uji`, memakai model Roboflow yang tersimpan; laporan
masuk ke `vault/06 Pengujian/Hasil Uji Foto.md`):

```bash
python3 deploy/uji_foto.py
```

`e2e.py` memakai database sementara sendiri (port 18080, 18090, 18091, 18099).

## Struktur
| Folder | Isi |
|---|---|
| `backend/` | Go Fiber. Aturan verifikasi di `internal/verify`, gerbang model di `internal/gate` |
| `vision/` | Vision service tiruan (Python) |
| `web/` | Dashboard Svelte |
| `deploy/` | Skrip dev dan uji end-to-end |
| `vault/` | Perencanaan (Obsidian) |

## Belum ada
- Kamera, model detector dan classifier, trainer asli
- Lampu indikator dan buzzer fisik
- Akun per pengguna (override baru memakai PIN bersama), HTTPS
- Pembatasan akses halaman Produk & Training
- Kalibrasi ambang per versi model
- Antrian review foto dari kasus override
- Penjadwalan training saat station idle
- Ubah atau hapus SKU, batalkan order
- Retensi foto, backup, auto start saat PC menyala
