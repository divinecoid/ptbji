---
type: ai
status: draft
tags: [ptbji, ai, dataset]
---

# Dataset dan Labeling

## Dataset A: deteksi kemasan
- Project Roboflow: `bji-package-detection`, tipe Object Detection
- 1 class: `food_package`
- Target awal: 300-500 foto
- Variasi: 1 sampai jumlah maksimal item, posisi acak, berdekatan, beda jam
- Negatif: meja kosong, tangan, lakban, kardus, alat tulis

## Dataset B: klasifikasi SKU
- Project Roboflow: `bji-sku-classifier`, tipe Classification
- Awal 11 class: `SKU_001` sampai `SKU_010` plus `unknown`. Daftar class mengikuti tabel SKU, bisa bertambah lewat [[Fitur Training di App]]
- Target awal: 200-300 crop per SKU
- Sumber: crop dari bounding box dataset A, dari kamera dan lampu yang sama dengan produksi
- Variasi: orientasi, kerutan, silau ringan, embun (jika relevan), beberapa batch produksi

Angka target adalah titik mulai. Tambah data pada pasangan yang sering tertukar.

## Aturan labeling bounding box
- [ ] Kotak rapat mengelilingi seluruh kemasan
- [ ] Semua kemasan yang terlihat wajib dilabeli
- [ ] Kemasan terpotong tepi tetap dilabeli
- [ ] Konsisten antar orang yang melabeli
- [ ] Review silang minimal 10% hasil label

## Split
- 70% train, 20% validation, 10% test
- **Split per sesi foto atau per hari**, bukan acak per gambar
- Foto burst yang mirip harus di split yang sama
- Sisihkan 1 hari penuh sebagai holdout, tidak pernah dipakai training

## Augmentasi

| Augmentasi | Detector | Classifier |
|---|---|---|
| Brightness / exposure | Ya | Ya |
| Blur ringan | Ya | Ya |
| Rotasi | Sesuai kondisi nyata | Sesuai kondisi nyata |
| Flip | Boleh dicoba | **Tidak** |
| Perubahan hue | Hati-hati | **Tidak**, warna bisa jadi pembeda |

## Penamaan file
```
{tanggal}_{sesi}_{urutan}.jpg
contoh: 20261208_s02_0014.jpg
```
Catat tiap sesi dengan [[Template Sesi Foto]].

## Loop perbaikan
Kasus NEED_REVIEW dan override → review mingguan → label → versi dataset baru → latih → uji regresi sebelum dipakai.
