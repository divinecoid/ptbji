---
type: architecture
status: draft
tags: [ptbji, arsitektur]
---

# Arsitektur Sistem

```mermaid
flowchart TD
    O[Order: manual / CSV] --> API
    BTN[Tombol VERIFY] --> UI[Web Packing Monitor - Svelte]
    UI --> API[Backend - Go Fiber]
    API --> VS[Vision Service - Python]
    CAM[IP Camera overhead] --> VS
    VS --> DET[Detector: food_package]
    DET --> CLS[Classifier: 10 SKU]
    CLS -. hanya jika perlu .-> OCR[OCR]
    VS -- hasil per frame --> API
    API --> RULE[Verification Engine]
    RULE --> DB[(PostgreSQL)]
    RULE --> UI
    RULE --> HW[Lampu + buzzer]
    ADM[Admin: tambah foto] --> API
    API --> TR[Trainer Service - Python]
    TR --> REG[Uji regresi]
    REG -- diaktifkan admin --> CLS
```

## Pembagian tanggung jawab

| Komponen | Tugas | Tidak boleh |
|---|---|---|
| Vision Service | Ambil frame, cek kualitas, deteksi, klasifikasi | Memutuskan MATCH |
| Backend Go | Order, aturan verifikasi, audit, perangkat | Menjalankan model |
| Trainer Service | Latih classifier, uji regresi ([[Fitur Training di App]]) | Mengaktifkan model sendiri |
| Frontend Svelte | Tampilkan hasil, input order, override | Menghitung status sendiri |
| PostgreSQL | Order, hasil, riwayat | Menyimpan file foto (cukup path) |

## Deployment pilot
- Satu PC lokal menjalankan semua service
- Foto disimpan di disk lokal
- Internet hanya untuk ambil model dan maintenance
- Sistem harus tetap jalan saat internet mati (diuji di [[Fase 5 - UAT]])

## Struktur repo (rencana)
```
ptbji/
├── vault/          # catatan ini
├── backend/        # Go Fiber
├── vision/         # Python, inference
├── web/            # Svelte
├── dataset/        # skrip crop dan split, bukan fotonya
└── deploy/         # docker compose, service
```

## Terkait
[[Logika Verifikasi]] · [[Database]] · [[Kontrak API]] · [[Hardware dan Kamera]] · [[Strategi Model]]
