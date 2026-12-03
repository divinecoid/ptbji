---
type: spec
status: draft
tags: [ptbji, ai, training, fitur]
---

# Fitur Training di App

Admin bisa menambah foto produk dan melatih ulang model dari aplikasi, tanpa membuka Roboflow.

## Kenapa bisa dibuat sederhana
Pada pipeline B ([[Strategi Model]]):
- Detector hanya mencari "kemasan". Produk baru dengan **bentuk yang sama** tidak perlu training detector
- Yang dilatih ulang hanya **classifier SKU**
- Detector memotong tiap kemasan otomatis, jadi admin **tidak perlu menggambar bounding box**

Produk dengan bentuk kemasan baru tetap perlu data dan training detector (di luar alur ini).

## Alur "Tambah Produk / Tambah Foto"
1. Admin pilih SKU atau buat SKU baru
2. Susun beberapa kemasan **dari SKU itu saja** di meja
3. Tekan **Capture**, sistem memotong tiap kemasan
4. Crop tampil dalam grid, buang yang blur, salah, atau bukan SKU itu
5. Acak posisi dan arah, ulangi sampai target tercapai
6. Tandai sesi sebagai **training** atau **uji**
7. Tekan **Latih Model**
8. Sistem melatih di background dan menjalankan uji regresi
9. Admin melihat laporan, lalu **Aktifkan** atau **Tolak**

## Target foto per SKU

| Data | Minimum awal |
|---|---|
| Crop training | 200 |
| Crop uji (sesi terpisah) | 50 |
| Kemasan fisik berbeda | 20 |
| Sesi foto | 2 |

200 crop dengan 15 kemasan per capture berarti sekitar 14 kali capture. Angka ini titik mulai, disesuaikan dari hasil uji. Lima puluh crop uji tidak cukup untuk membuktikan akurasi 99,9%, jadi [[Acceptance Test]] tetap terpisah.

## Metode training (lokal)

| Level | Cara | Hardware | Dipakai jika |
|---|---|---|---|
| 1 | Backbone beku (mis. DINOv2 kecil) + latih lapisan klasifikasi saja | CPU mungkin cukup | Default, cepat |
| 2 | Fine-tune ResNet atau ViT | GPU disarankan | Level 1 tidak lulus uji |

Level mana yang cukup untuk label mirip **harus dibuktikan di [[Fase 2 - Training]]**. Waktu training diukur di hardware asli.

## Gerbang aktivasi
Model baru hanya boleh diaktifkan jika:
- [ ] Setiap SKU lama tidak lebih buruk dari model aktif pada set uji tetap
- [ ] Tidak ada pasangan tertukar baru
- [ ] SKU baru lulus pada sesi uji terpisah
- [ ] Ambang confidence dikalibrasi ulang

Aturan tambahan:
- Model lama tetap dipakai selama training
- Versi lama disimpan, bisa **rollback** satu klik
- Order berisi SKU yang belum ada di model aktif → `NEED_REVIEW`
- Training tidak boleh memperlambat verifikasi, jalankan saat station idle
- Tanpa PIN atau login selama pilot (D10)

## Pengaman data
- Satu capture satu SKU, nama SKU tampil besar di layar
- Peringatkan jika crop sangat mirip SKU lain (kemungkinan salah pilih)
- Foto set uji tidak pernah masuk training
- Foto kasus override masuk antrian review, tidak otomatis masuk dataset

## Alternatif lewat Roboflow
App bisa upload foto dan memicu training lewat API Roboflow. Tidak dipilih sebagai default karena butuh internet, memakai credit, dan cara download weight classification belum terkonfirmasi.

Referensi: https://docs.roboflow.com/developer/recipes/upload-train-and-deploy

## Terkait
[[Dataset dan Labeling]] · [[Database]] · [[Kontrak API]] · [[Fase 6 - Training di App]]
