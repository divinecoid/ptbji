---
type: index
status: prototype
updated: 2026-12-01
tags: [ptbji, moc]
---

# AI Packing Verification — PT BJI

Sistem yang membandingkan **order** dengan **barang aktual di meja packing**, lalu memberi peringatan sebelum barang masuk kardus.

> [!info] Status
> Aplikasi sudah menghitung barang dari foto memakai model Roboflow (RF-DETR Small, 3 produk uji). Belum ada kamera meja. Cara menjalankan dan deploy: `README.md` di folder proyek.

## Kondisi yang sudah diketahui
- Klien: PT BJI, wholesale ready-to-eat food
- 10 SKU, bentuk kemasan sama, beda label atau tulisan
- Barang disusun berjajar di meja sebelum masuk kardus
- Pilot: 1 packing station, trigger manual (tombol VERIFY)
- Delivery: DIVINE

## Peta catatan

### Proyek
- [[Ringkasan Proyek]]
- [[Scope Pilot]]
- [[Pertanyaan Terbuka]]
- [[Checklist Survei Lapangan]]

### Arsitektur
- [[Arsitektur Sistem]]
- [[Logika Verifikasi]]
- [[Database]]
- [[Kontrak API]]
- [[Hardware dan Kamera]]

### AI
- [[Strategi Model]]
- [[Daftar SKU]]
- [[Dataset dan Labeling]]
- [[Training dan Eksperimen]]
- [[Fitur Training di App]]
- [[Panduan Roboflow]] ← **mulai dari sini**

### Rencana kerja
- [[Roadmap]]
- [[Fase 0 - Discovery]]
- [[Fase 1 - Dataset]]
- [[Fase 2 - Training]]
- [[Fase 3 - Backend]]
- [[Fase 4 - Dashboard dan Hardware]]
- [[Fase 6 - Training di App]] (dikerjakan sebelum Fase 5)
- [[Fase 5 - UAT]]

### Kontrol
- [[Acceptance Test]]
- [[Lembar Uji Foto]]
- [[Biaya Roboflow]]
- [[Lisensi Model]]
- [[Risiko]]
- [[Log Keputusan]]

### Template
- [[Template Sesi Foto]]
- [[Template Eksperimen]]
- [[Template Notulen]]

## Langkah berikutnya
- [ ] Minta foto 10 SKU dari atas, label terlihat jelas
- [ ] Cek apakah setiap kemasan punya barcode unik
- [ ] Jadwalkan survei lapangan ([[Checklist Survei Lapangan]])
- [ ] Jawab pertanyaan prioritas di [[Pertanyaan Terbuka]]
