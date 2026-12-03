---
type: phase
phase: 4
status: in-progress
estimate_days: 3-5
tags: [ptbji, rencana, fase]
---

# Fase 4 - Dashboard dan Hardware

## Layar
- [x] **Packing monitor:** nomor order, tabel expected vs detected, status besar berwarna
- [x] Foto hasil dengan bounding box dan label SKU
- [x] Pesan tindakan jelas: "SKU_001 kelebihan 1, SKU_002 kurang 1"
- [x] **Riwayat:** filter, detail, foto
- [x] **Override** supervisor
- [x] **Admin:** SKU, import order

## Hardware
- [ ] Tombol VERIFY — tombol F8 sudah jalan, perangkat fisik belum diuji
- [ ] Stack light dan buzzer — belum, baru suara dari browser
- [ ] Barcode scanner untuk nomor order — input siap, perangkat belum diuji
- [ ] Auto start semua service saat PC menyala
- [ ] Fallback jika lampu tidak terhubung: status tetap tampil di monitor

## Selesai jika
- [x] Alur [[Ringkasan Proyek]] jalan end-to-end — baru dengan simulasi
- [ ] Status terbaca dari posisi operator berdiri
- [x] Tidak hanya mengandalkan warna (ada teks dan ikon)
