---
type: phase
phase: 6
status: in-progress
estimate_days: 5-8
tags: [ptbji, rencana, fase]
---

# Fase 6 - Training di App

**Prasyarat:** [[Fase 2 - Training]] selesai dan [[Fase 4 - Dashboard dan Hardware]] jalan. Spesifikasi: [[Fitur Training di App]].

Nomor fase menandai tambahan scope. Urutan pengerjaan: **sebelum [[Fase 5 - UAT]]** supaya ikut diuji.

## Tugas
- [x] Layar Tambah Produk: capture, grid crop, hapus, tandai training atau uji
- [x] Tabel data training dan versi model ([[Database]])
- [ ] Trainer service Python dengan antrian job — baru tiruan, satu job sekaligus
- [ ] Training level 1, level 2 jika diperlukan
- [ ] Uji regresi otomatis dan laporan — gerbang sudah jalan, angka akurasi masih tiruan
- [x] Aktivasi dan rollback model
- [ ] Role admin — ditunda, PIN admin dihapus (D10)
- [ ] Backup dataset dan model

## Selesai jika
- [x] Admin bisa menambah SKU ke-11 tanpa bantuan developer — simulasi
- [x] Model yang sengaja dibuat buruk (label salah) ditolak gerbang aktivasi — simulasi
- [x] Rollback berhasil
- [ ] Verifikasi tetap jalan selama training
