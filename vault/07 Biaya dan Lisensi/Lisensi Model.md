---
type: license
status: checked
checked: 2026-12-01
tags: [ptbji, lisensi]
---

# Lisensi Model

Berdasarkan halaman lisensi Roboflow (versi 27 Oktober 2026), dicek 1 Desember 2026. Bukan nasihat hukum.

| Model | Lisensi | Self-host komersial di paket Free/Core |
|---|---|---|
| RF-DETR Nano - Large | Apache 2.0 | Boleh |
| ViT, ResNet (classification) | Apache 2.0 | Boleh |
| RF-DETR Atto, Femto, Pico, XL, 2XL | PML 1.0 | Perlu add-on Enterprise |
| YOLOv5, v8, v10, v11, v12, YOLO26 | GPL/AGPL-3.0 | Perlu add-on Enterprise |
| YOLOv7, YOLOv9 | - | Tidak bisa dilisensikan lewat Roboflow |

## Keputusan
Pakai **RF-DETR Nano/Small + ViT/ResNet**. Rencana awal "Roboflow + YOLO" diganti karena sistem dijalankan lokal untuk klien komersial.

## Sebelum produksi
- [ ] Cek ulang halaman lisensi
- [ ] Cek lisensi PaddleOCR dan dependency lain jika dipakai
- [ ] Pastikan siapa pemilik dataset dan model (DIVINE atau PT BJI), tulis di kontrak

## Sumber
- https://roboflow.com/licensing
- https://roboflow.com/pricing
