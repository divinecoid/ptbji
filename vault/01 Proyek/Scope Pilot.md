---
type: scope
status: draft
tags: [ptbji, proyek, scope]
---

# Scope Pilot

## Masuk scope
- 1 packing station, 1 kamera overhead
- 10 SKU ([[Daftar SKU]])
- Trigger manual lewat tombol fisik, tombol web sebagai cadangan
- Input order manual atau import CSV
- Hasil: MATCH, MISMATCH, NEED REVIEW, ERROR ([[Logika Verifikasi]])
- Lampu indikator dan buzzer
- Monitor packing dan riwayat verifikasi dengan snapshot
- Inference lokal di gudang
- Tambah produk dan foto, lalu latih ulang classifier dari app ([[Fitur Training di App]])

## Di luar scope
- Analisa video terus-menerus dan pengawasan pekerja
- Hitung barang yang ditumpuk atau sudah di dalam kardus
- Cek tanggal kedaluwarsa, batch, atau kerusakan kemasan
- Integrasi ERP otomatis (dinilai setelah pilot)
- Multi station
- Training detector dari app (hanya perlu jika bentuk kemasan baru)
- Menghentikan conveyor atau mesin

## Batasan yang harus dipahami klien
> [!warning] Yang diverifikasi adalah susunan di meja
> Sistem tidak melihat apa yang akhirnya masuk kardus. Jika barang diubah setelah VERIFY, operator wajib VERIFY ulang. Ini harus masuk SOP.

- Semua kemasan harus terlihat penuh, tidak menumpuk, label menghadap atas
- Tidak ada janji angka akurasi sebelum [[Acceptance Test]] dijalankan

## Deliverable
- [ ] Model detector dan classifier terlatih
- [ ] Aplikasi backend dan dashboard
- [ ] Perakitan station (kamera, lampu, tombol, indikator)
- [ ] Laporan hasil uji
- [ ] SOP operator dan supervisor
- [ ] Rekomendasi lanjut atau tidak ke multi station
