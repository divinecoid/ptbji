---
type: phase
phase: 0
status: todo
estimate_days: 3-5
tags: [ptbji, rencana, fase]
---

# Fase 0 - Discovery

**Tujuan:** memastikan masalahnya bisa diselesaikan dengan kamera sebelum keluar biaya.

## Tugas
- [ ] Survei dengan [[Checklist Survei Lapangan]]
- [ ] Lengkapi [[Daftar SKU]]
- [ ] Jawab [[Pertanyaan Terbuka]] prioritas tinggi
- [ ] Uji cepat: 20-30 foto per SKU, latih classifier kecil
- [ ] Bandingkan dengan opsi scan barcode per item (waktu, biaya, akurasi)
- [ ] Sepakati target di [[Acceptance Test]]
- [ ] Izin tertulis untuk upload foto ke cloud

## Gate keputusan

| Hasil | Keputusan |
|---|---|
| Label terbaca jelas, uji cepat menjanjikan | Lanjut, kamera |
| Hanya sebagian pasangan sulit | Lanjut, tambah OCR atau barcode untuk pasangan itu |
| Label tidak terbaca dari atas | Ubah kamera/area, atau barcode |
| Barcode per item cukup cepat dan jauh lebih murah | Tawarkan barcode, kamera opsional |

## Output
Laporan feasibility 1-2 halaman dan keputusan di [[Log Keputusan]].
