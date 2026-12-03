---
type: phase
phase: 1
status: todo
estimate_days: 3-5
tags: [ptbji, rencana, fase]
---

# Fase 1 - Dataset

**Prasyarat:** gate [[Fase 0 - Discovery]] lolos.

## Tugas
- [ ] Pasang kamera dan lampu final ([[Hardware dan Kamera]])
- [ ] Buat skrip capture dengan penamaan baku
- [ ] Ambil foto minimal 3 sesi di hari berbeda ([[Template Sesi Foto]])
- [ ] Label dataset A (bounding box)
- [ ] Generate crop untuk dataset B
- [ ] Label dan review crop per SKU
- [ ] Sisihkan holdout 1 hari penuh
- [ ] Generate dataset version v1

## Selesai jika
- [ ] Dataset A 300 foto atau lebih
- [ ] Tiap SKU 200 crop atau lebih
- [ ] Review silang 10% label lulus

Aturan lengkap: [[Dataset dan Labeling]]
