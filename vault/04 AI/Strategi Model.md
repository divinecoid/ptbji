---
type: ai
status: draft
tags: [ptbji, ai]
---

# Strategi Model

Pilih arsitektur dari **hasil uji**, mulai dari yang paling sederhana.

## Tiga kandidat

| Kode | Pipeline | Kelebihan | Kekurangan |
|---|---|---|---|
| A | Satu detector 10 class | Paling sederhana, cepat | Tambah SKU = latih ulang detector, lemah untuk label mirip |
| B | Detector 1 class → classifier 10 SKU | Classifier melihat crop resolusi penuh, mudah tambah SKU | Dua model |
| C | B + OCR untuk pasangan yang membingungkan | Membaca beda tulisan | Butuh huruf cukup besar, paling rumit |

**Hipotesis awal:** B cukup. OCR hanya ditambahkan jika confusion matrix menunjukkan pasangan SKU yang tidak bisa dipisahkan classifier.

## Model yang dipakai
- Detector: **RF-DETR Nano atau Small** (Apache 2.0)
- Classifier: **ViT atau ResNet** (Apache 2.0)
- OCR (opsional): PaddleOCR pretrained, plus aturan mapping teks ke SKU
- YOLO dihindari untuk deployment lokal komersial, lihat [[Lisensi Model]]

## Catatan classifier
- Crop diambil dari gambar asli, bukan gambar yang sudah di-resize untuk detector
- Kemasan bisa terputar: normalisasi orientasi atau latih dengan rotasi
- **Matikan flip horizontal dan vertikal**, karena tulisan jadi terbalik
- Tambahkan kelas `unknown` (barang lain, kemasan terbalik, SKU di luar daftar)

## Aturan keputusan arsitektur
1. Latih A dan B pada data yang sama
2. Bandingkan di test set per sesi: akurasi per item, confusion matrix, waktu proses
3. Jika selisih kecil, pilih yang lebih mudah dirawat
4. C hanya jika B gagal pada pasangan tertentu dan huruf pembeda cukup besar
5. Jika semua gagal: barcode per item, atau ubah susunan kamera

## Target akurasi per item vs per order
Asumsi error antar item saling bebas, order berisi 21 item:

| Akurasi per item | Order yang semua itemnya benar |
|---:|---:|
| 99% | 81% |
| 99,9% | 97,9% |
| 99,95% | 99,0% |

Target "99% per item" belum cukup: sekitar 1 dari 5 order akan punya minimal satu item salah baca. Targetkan **99,9% atau lebih**, dan ukur di level order ([[Acceptance Test]]).

## Terkait
[[Dataset dan Labeling]] · [[Training dan Eksperimen]]
