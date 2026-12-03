---
type: spec
status: draft
tags: [ptbji, arsitektur, logika]
---

# Logika Verifikasi

## Status

| Status | Arti | Lampu | Tindakan |
|---|---|---|---|
| MATCH | Semua SKU dan qty sesuai | Hijau | Lanjut masuk kardus |
| MISMATCH | Ada lebih atau kurang | Merah + buzzer | Koreksi, VERIFY ulang |
| NEED_REVIEW | AI tidak yakin | Kuning | Perbaiki susunan atau cek manual |
| ERROR | Kamera atau service gagal | Kuning | Lapor, proses manual |

> [!danger] Prinsip utama
> Kalau ragu, jangan hijau. Salah MATCH jauh lebih mahal daripada minta cek ulang.

## Urutan aturan
Dievaluasi berurutan, berhenti di aturan pertama yang kena.

1. Service atau kamera gagal, atau timeout → `ERROR`
2. Order berisi SKU yang belum dikenali model aktif → `NEED_REVIEW`
3. Kurang dari 2 frame lolos cek kualitas (blur, terlalu gelap, silau, tangan di area) → `NEED_REVIEW`
4. Ada kemasan terpotong tepi area atau overlap melewati ambang → `NEED_REVIEW`
5. Ada deteksi dengan confidence di bawah ambang, atau SKU `unknown` → `NEED_REVIEW`
6. Hitungan per SKU berbeda antar frame yang lolos → `NEED_REVIEW`
7. Hitungan per SKU sama dengan order → `MATCH`
8. Selain itu → `MISMATCH`

## Perbandingan
```
untuk setiap sku dalam (sku_order ∪ sku_terdeteksi):
    selisih = terdeteksi[sku] - order[sku]    # default 0
MATCH hanya jika semua selisih == 0
```
SKU yang tidak ada di order tetapi terdeteksi = kelebihan.

Jangan menjumlahkan deteksi antar frame. Tiap frame dihitung sendiri.

## Ambang (dikalibrasi di Fase 5)

| Parameter | Nilai awal | Hasil kalibrasi |
|---|---|---|
| Confidence detector | 0.50 | |
| Confidence classifier | 0.90 | |
| Margin top1 - top2 classifier | 0.30 | |
| IoU maksimal antar kemasan | 0.15 (kamera) / 0.40 (foto Roboflow) | foto: dinaikkan setelah uji 20 foto, lihat D16 |
| Jumlah frame | 3 | |
| Timeout | 5 detik | |

Nilai awal hanya titik mulai, bukan hasil pengujian. Confidence tinggi tidak menjamin benar, jadi ambang wajib dikalibrasi dengan data uji.

## Override
- Hanya supervisor
- Wajib pilih alasan: salah deteksi, salah order, lainnya
- Status asli AI tidak ditimpa, override dicatat terpisah
- Foto kasus override masuk antrian retraining ([[Dataset dan Labeling]])

## Pengaman tambahan
- Satu verifikasi aktif per station (tombol ditekan berulang diabaikan)
- Lampu hijau padam saat order berganti
- Status order `verified` hanya dari MATCH atau override
