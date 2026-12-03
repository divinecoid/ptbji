---
type: ai
status: todo
tags: [ptbji, ai, training]
---

# Training dan Eksperimen

## Langkah di Roboflow
1. Buat project sesuai [[Dataset dan Labeling]]
2. Upload foto (setelah klien setuju) dan label
3. Generate dataset version: split dan augmentasi
4. Custom Training, mulai dari pretrained checkpoint
5. Cek precision, recall, mAP (detector), confusion matrix (classifier)
6. **Uji download weight dan jalankan lokal sejak model pertama**, jangan ditunda ke akhir

> [!warning] Cek lebih awal
> Halaman harga Roboflow menyebut download weight tidak tersedia untuk semua tipe model. Pastikan model yang dipilih bisa dijalankan lokal sebelum investasi training banyak.

## Log eksperimen

| ID | Pipeline | Dataset ver | Model | Akurasi per item | Order benar | Waktu proses | Catatan |
|---|---|---|---|---:|---:|---:|---|
| EXP-001 | A (3 class uji: botol, rol, lem) | 2026-12-02 v1, 100 foto | RF-DETR Small, 512x512 stretch, tanpa augmentasi | mAP test 94,8% (hanya 6 foto test, terlalu optimis) | belum diukur, tunggu 20 foto uji | 49,9 ms (Roboflow); 14 detik pertama lewat API cloud | Model ID `ptbji-demo/bji-packing-1-rfdetr-small-t1`, 0,71 credit |
| EXP-002 | B | | RF-DETR Nano + ResNet | | | | |
| EXP-003 | B | | RF-DETR Nano + ViT | | | | |

Detail tiap eksperimen pakai [[Template Eksperimen]].

## Benchmark hardware
| Perangkat | Detector (ms) | 21 crop classifier (ms) | Total 3 frame (ms) |
|---|---:|---:|---:|
| PC CPU | | | |
| PC GPU | | | |

Target: hasil keluar maksimal 3 detik sejak tombol ditekan.
