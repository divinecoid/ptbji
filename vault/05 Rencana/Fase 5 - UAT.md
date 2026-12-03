---
type: phase
phase: 5
status: todo
estimate_days: 3-5
tags: [ptbji, rencana, fase]
---

# Fase 5 - UAT

## Tahap 1: uji terkontrol
- [ ] Skenario salah packing sengaja ([[Acceptance Test]])
- [ ] Kalibrasi ambang di data validasi
- [ ] Kunci ambang, lalu uji ulang dengan data baru

## Tahap 2: shadow mode
- [ ] Operator kerja seperti biasa, sistem hanya mencatat
- [ ] Pemeriksa manusia mencatat hasil sebenarnya tiap order
- [ ] Bandingkan harian

## Tahap 3: live terbatas
- [ ] Hasil sistem dipakai operator
- [ ] Supervisor siap override
- [ ] Review kasus gagal tiap hari

## Uji gangguan
- [ ] Internet mati
- [ ] Kamera dicabut
- [ ] Listrik mati dan hidup lagi
- [ ] Cahaya berubah
- [ ] Kamera tersenggol

## Serah terima
- [ ] SOP operator (termasuk VERIFY ulang jika susunan berubah)
- [ ] SOP supervisor
- [ ] Training pengguna
- [ ] Laporan hasil dan rekomendasi scale

> [!note] Durasi
> 3-5 hari adalah estimasi minimum. Jika volume order rendah, jumlah sampel uji mungkin belum tercapai.
