---
type: guide
status: active
checked: 2026-12-01
tags: [ptbji, ai, roboflow, panduan]
---

# Panduan Roboflow: dari Foto sampai Hitung Otomatis

Target uji pertama: **3 produk**, sekitar **100 foto**, satu model Object Detection.

> [!note] Nama tombol
> Berdasarkan dokumentasi Roboflow per 1 Desember 2026. Halaman upload dan pembuatan versi dataset tidak diperiksa, jadi nama tombol di bagian itu bisa berbeda.

## Peta langkah
- [ ] 1. Siapkan akun dan project
- [ ] 2. Ambil foto
- [ ] 3. Upload dan labeling
- [ ] 4. Training
- [ ] 5. Sambungkan ke aplikasi
- [ ] 6. Uji dan catat hasil

---

## 1. Akun dan project

> [!danger] Sebelum upload foto apa pun
> 1. Halaman harga Roboflow menyebut workspace baru **mengizinkan lisensi data dan training model pada project private secara default**. Admin bisa mematikannya di Settings. **Matikan dulu.**
> 2. Dokumentasi saling bertentangan soal paket Free: halaman harga menyebut project private secara default, dokumen "create a project" menyebut dimulai **Public**. Saat membuat project, **klik Private** dan cek lagi sesudahnya.
> 3. Foto produk PT BJI butuh izin mereka. Untuk latihan, boleh pakai produk contoh milik sendiri.

- [ ] Buat akun di roboflow.com
- [ ] Matikan opsi lisensi data di Settings
- [ ] **Create New Project**
  - Project type: **Object Detection**
  - Project name: `bji-packing`
  - Annotation group: `produk`
  - Visibility: **Private**

## 2. Ambil foto

### Produk uji
Barang latihan untuk membuktikan alur, **bukan** produk PT BJI. Hasilnya tidak menggambarkan akurasi untuk produk PT BJI.

| Class (persis begini) | Produk | Jumlah fisik |
|---|---|---:|
| `SKU_001` | Botol Cleo 1 liter | 2 |
| `SKU_002` | Rol rambut hijau mint | 3 |
| `SKU_003` | Lem stick (Alfamart dan Kenko) | 3 |

### Susunan 100 foto training
| Seri | Isi tiap foto | Jumlah |
|---|---|---:|
| A | Satu jenis saja | 24 |
| B | Campuran 2 jenis | 25 |
| C | Campuran 3 jenis, 3 sampai 8 buah | 46 |
| D | Meja kosong atau barang lain | 5 |

### Cara memotret
- [ ] Dari **atas**, tegak lurus, tinggi kamera tetap
- [ ] Latar meja polos
- [ ] Label menghadap atas dan terbaca
- [ ] Kemasan **tidak menumpuk** dan sebaiknya tidak saling menempel
- [ ] **Beri jarak dari tepi foto.** Aplikasi menandai kemasan yang menyentuh tepi sebagai PERLU CEK
- [ ] Tiap foto berisi campuran produk, jumlah berbeda-beda (misalnya 2 sampai 15 kemasan)
- [ ] Ubah posisi dan arah kemasan di setiap foto. **Acak barisnya**, jangan selalu botol di atas dan lem di bawah
- [ ] Foto di beberapa waktu atau kondisi cahaya
- [ ] Sertakan beberapa foto meja kosong

Cara termudah: halaman **Foto** di aplikasi → **Nyalakan upload HP** → potret langsung dari HP. Nama file diatur otomatis.

Atau pindahkan manual: simpan file asli di `foto/training` dan `foto/uji` (nama `uji-01.jpg` sampai `uji-20.jpg`), lalu periksa:

```bash
python3 deploy/cek_foto.py
```

> [!tip] iPhone
> Settings → Camera → Formats → **Most Compatible**, supaya hasilnya JPG. Aplikasi menerima JPG dan PNG.

### Jumlah
| Kegunaan | Jumlah | Diupload ke Roboflow? |
|---|---:|---|
| Training | sekitar 100 | Ya |
| Uji akhir | 20, difoto di sesi lain ([[Lembar Uji Foto]]) | **Tidak.** Simpan untuk langkah 6 |

Angka ini titik awal, belum menjamin akurat.

## 3. Upload dan labeling
- [ ] Upload foto training: aplikasi → halaman **Foto** → **Upload foto training ke Roboflow** (pembagian 70/20/10 diatur otomatis)
- [ ] Pilih labeling manual
- [ ] Gambar kotak di **setiap** kemasan, rapat, beri class `SKU_001` / `SKU_002` / `SKU_003`
- [ ] Foto meja kosong: tandai null (tombol `n`)

### Aturan kotak untuk produk uji
| Produk | Isi kotak |
|---|---|
| Botol | Seluruh botol dari tutup sampai dasar, termasuk bagian bening |
| Rol rambut | Seluruh rol **termasuk penjepitnya** |
| Lem stick | Seluruh batang termasuk tutup, depan maupun belakang |

- Bayangan **tidak** ikut di dalam kotak
- Semua merek lem diberi `SKU_003`
- Periksa ulang 10 foto acak sebelum training

### Tombol cepat
| Tombol | Fungsi |
|---|---|
| `b` | Alat kotak |
| `d` | Pilih / geser |
| `←` `→` | Foto sebelumnya / berikutnya |
| `Enter` | Simpan class |
| `r` | Salin anotasi foto sebelumnya |
| `n` | Tandai tanpa objek |
| `Cmd+Z` | Undo |

Fitur AI labeling (Auto Label dan lainnya) memakai credit, dan hasilnya tetap harus diperiksa. Untuk label yang mirip, manual lebih aman.

## 4. Training
- [ ] Menu **Train** → **Custom Training**
- [ ] Arsitektur **RF-DETR**, ukuran **Small**. Nano lebih murah, ukuran lebih besar bisa dicoba jika produk sering tertukar
- [ ] Data: **Current Dataset**
- [ ] Di pengaturan augmentasi: **matikan flip dan perubahan warna (hue)**. Brightness dan blur ringan boleh. Lihat [[Dataset dan Labeling]]
- [ ] Pembagian train / valid / test: awal 70 / 20 / 10
- [ ] Opsional: isi **Credit Cap** supaya biaya terkunci
- [ ] Cek perkiraan durasi dan credit, lalu **Start Training**
- [ ] Tunggu email selesai (dokumentasi: umumnya dalam 24 jam)

Paket Free: 10 credit per bulan. Pakai RF-DETR Nano sampai Large supaya sesuai [[Lisensi Model]].

## 5. Sambungkan ke aplikasi
- [ ] Menu **Models** di project → **Copy Model ID**
- [ ] Ambil **Private API Key** di https://app.roboflow.com/settings/api
- [ ] Aplikasi → **Produk & Training** → **Koneksi Roboflow** → isi keduanya → **Simpan**
- [ ] Status harus **TERHUBUNG**

Jangan kirim API key lewat chat atau simpan di catatan ini.

## 6. Uji
- [ ] Order `UJI-01` sampai `UJI-20` (tanpa 19) sudah ada di aplikasi
- [ ] Jalankan 20 foto uji dan uji salah packing, catat di [[Lembar Uji Foto]]

### Kalau hasilnya bermasalah
| Gejala | Kemungkinan | Tindakan |
|---|---|---|
| API key ditolak | Key salah, atau publishable key | Salin Private API Key lagi |
| Model tidak ditemukan | Model ID salah atau training belum selesai | Copy Model ID lagi |
| Roboflow gagal memproses foto | Tipe model bukan Object Detection, atau format permintaan perlu disesuaikan | Kirim pesan error ke developer |
| PERLU CEK: AI tidak yakin | Skor di bawah 70%, atau nama class tidak cocok | Cek nama class, tambah foto |
| PERLU CEK: terpotong atau menumpuk | Kemasan di tepi atau menempel | Beri jarak |
| Produk tertukar | Label terlalu mirip atau resolusi kurang | Tambah foto pasangan itu, foto lebih dekat, model lebih besar, atau dua model ([[Strategi Model]]) |

Hasil uji dicatat dengan [[Template Eksperimen]].

## Sumber
- https://roboflow.com/pricing
- https://docs.roboflow.com/datasets/create-and-upload/create-a-project
- https://docs.roboflow.com/datasets/annotate/annotate/use-roboflow-annotate/keyboard-shortcuts
- https://docs.roboflow.com/models/train/train-a-model
- https://docs.roboflow.com/models/model-ids
