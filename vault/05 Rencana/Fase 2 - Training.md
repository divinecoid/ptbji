---
type: phase
phase: 2
status: todo
estimate_days: 3-5
tags: [ptbji, rencana, fase]
---

# Fase 2 - Training

## Tugas
- [ ] Latih detector 1 class
- [ ] Latih classifier SKU
- [ ] Latih detector 10 class sebagai pembanding
- [ ] Uji download weight dan inference lokal
- [ ] Bandingkan pipeline A dan B ([[Strategi Model]])
- [ ] Analisa confusion matrix, tambah data pasangan lemah
- [ ] Tentukan perlu OCR atau tidak
- [ ] Benchmark CPU vs GPU
- [ ] Bungkus jadi vision service sesuai [[Kontrak API]]

## Selesai jika
- [ ] Pipeline terpilih tercatat di [[Log Keputusan]]
- [ ] Hasil test set tercatat di [[Training dan Eksperimen]]
- [ ] Jalan lokal tanpa memanggil API cloud
