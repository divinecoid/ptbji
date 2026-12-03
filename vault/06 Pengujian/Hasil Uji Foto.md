---
type: test-result
date: 2026-12-02
tags: [ptbji, pengujian, roboflow]
---

# Hasil Uji Foto, 02-12-2026 17:24

Model: `ptbji-demo/bji-packing-1-rfdetr-small-t1`. Susunan dan cara uji: [[Lembar Uji Foto]].

Batas yang dipakai: skor kotak minimal 70%, tumpang-tindih antar kotak maksimal 40%.

## Ringkasan

| Ukuran | Hasil |
|---|---|
| Foto dengan hitungan **tepat** semua produk | **17 / 20** |
| Barang asli yang ditemukan | 85 / 85 |
| Barang kelebihan (terhitung tetapi tidak ada di foto) | 4 |
| **Salah tetapi SESUAI** (paling berbahaya) | **0** dari 23 uji |
| PERLU CEK pada foto yang hitungannya **benar** (bikin repot) | 2 / 17 |
| Foto yang hitungannya salah dan ditandai PERLU CEK | 3 / 3 |
| ERROR | 0 |
| Waktu per foto (median / terlama) | 1.0 s / 2.7 s |

Urutan jumlah: SKU_001 / SKU_002 / SKU_003.

## Dibanding uji pertama (batas tumpang-tindih 15%)

| Ukuran | Batas 15% | Batas 40% |
|---|---:|---:|
| Hitungan tepat | 17 / 20 | 17 / 20 |
| Salah tetapi SESUAI | 0 | 0 |
| PERLU CEK pada foto yang hitungannya benar | 7 / 17 | 2 / 17 |
| Uji salah packing tertangkap | 3 / 3 | 3 / 3 |

Detail uji pertama: [[Hasil Uji Foto - batas 15%]].

## Tiap foto

| No | Order | Susunan asli | Terhitung | Status | Skor terendah | Hasil |
|---:|---|---|---|---|---:|---|
| 01 | UJI-01 | 1 / 1 / 1 | 1 / 1 / 1 | MATCH | 97% | ✅ tepat |
| 02 | UJI-02 | 2 / 3 / 3 | 2 / 4 / 3 | NEED_REVIEW | 21% | ❌ salah |
| 03 | UJI-03 | 1 / 3 / 2 | 1 / 3 / 2 | MATCH | 92% | ✅ tepat |
| 04 | UJI-04 | 1 / 2 / 3 | 1 / 2 / 3 | MATCH | 97% | ✅ tepat |
| 05 | UJI-05 | 2 / 1 / 3 | 2 / 1 / 5 | NEED_REVIEW | 21% | ❌ salah |
| 06 | UJI-06 | 2 / 0 / 0 | 2 / 0 / 0 | MATCH | 98% | ✅ tepat |
| 07 | UJI-07 | 0 / 3 / 0 | 0 / 3 / 0 | MATCH | 98% | ✅ tepat |
| 08 | UJI-08 | 0 / 0 / 3 | 0 / 0 / 3 | MATCH | 97% | ✅ tepat |
| 09 | UJI-09 | 2 / 2 / 0 | 2 / 2 / 0 | MATCH | 97% | ✅ tepat |
| 10 | UJI-10 | 2 / 0 / 2 | 2 / 0 / 2 | MATCH | 97% | ✅ tepat |
| 11 | UJI-11 | 0 / 2 / 2 | 0 / 2 / 2 | MATCH | 97% | ✅ tepat |
| 12 | UJI-12 | 1 / 0 / 3 | 1 / 0 / 3 | NEED_REVIEW | 97% | ✅ tepat |
| 13 | UJI-13 | 2 / 1 / 0 | 2 / 2 / 0 | NEED_REVIEW | 28% | ❌ salah |
| 14 | UJI-14 | 0 / 1 / 3 | 0 / 1 / 3 | MATCH | 96% | ✅ tepat |
| 15 | UJI-15 | 2 / 3 / 1 | 2 / 3 / 1 | MATCH | 97% | ✅ tepat |
| 16 | UJI-16 | 2 / 1 / 2 | 2 / 1 / 2 | MATCH | 93% | ✅ tepat |
| 17 | UJI-17 | 1 / 3 / 1 | 1 / 3 / 1 | MATCH | 97% | ✅ tepat |
| 18 | UJI-18 | 1 / 1 / 0 | 1 / 1 / 0 | MATCH | 98% | ✅ tepat |
| 19 | UJI-01 | 0 / 0 / 0 | 0 / 0 / 0 | MISMATCH | - | ✅ tepat |
| 20 | UJI-20 | 2 / 3 / 2 | 2 / 3 / 2 | NEED_REVIEW | 95% | ✅ tepat |

## Uji salah packing (tidak boleh SESUAI)

| Foto | Order yang salah | Alasan | Status | Hasil |
|---|---|---|---|---|
| uji-03 | UJI-04 | rol dan lem tertukar | MISMATCH | ✅ tertangkap |
| uji-02 | UJI-20 | lem lebih 1 | NEED_REVIEW | ✅ tertangkap |
| uji-18 | UJI-01 | lem kurang 1 | MISMATCH | ✅ tertangkap |

## Cara membaca

- Dari 23 uji tanpa satu pun salah SESUAI, batas atas risiko salah SESUAI (tingkat keyakinan 95%) masih sekitar **13%**. Contoh ini terlalu sedikit untuk membuktikan keamanan, hanya untuk gambaran awal.
- Hasil ini sahih hanya jika foto uji **tidak ikut** di foto latih (tidak diupload ke Roboflow) dan diambil di sesi terpisah.
- Barang ini sangat berbeda bentuknya. Hasilnya tidak menggambarkan akurasi untuk produk PT BJI yang hanya beda label.
